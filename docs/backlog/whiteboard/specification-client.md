# The whiteboard, grown up — the client's specification

**For** the worker who builds the concept's client in concept mode: `packages/whiteboard`,
`apps/webapp/src/lib/whiteboards`, the board's data layer and the design-system blocks the board
needs. **Read before it:** the concept [`README.md`](./README.md) (the product decision), the
mockups (the look; this file says behaviour and structure, never pixels), and
[`specification.md`](./specification.md) (the scene's wire format §2, the contract, the server's
conversion §4). Where this file needs a wire detail it says "as `specification.md` §2 sets it"
and invents none.

Every statement about today's code was read in the code at `4ef5b1b9a` and is cited `path:line`.
`CANVAS` is `apps/webapp/src/lib/whiteboards/BoardCanvas.svelte`, `PKG` is
`packages/whiteboard/src/`, `WB` is `apps/webapp/src/lib/whiteboards/`. The research the concept
rests on is in [`research/`](./research/): `client-inventory.md`, `design.md`, `issues.md`,
`market.md`, `user-reports.md`, `walk.md`.

The owner's bar holds for every section: nothing is left for the builder to guess, the
performance is planned, and no concurrency case is handled that does not occur in practice.

---

## 1. Premises

Each statement the concept makes about today's client, where it was checked, and what holds.

### 1.1 The concept's §2.2 findings

| # | Verdict | Where checked | What is true |
|---|---|---|---|
| S-1 | holds | `CANVAS:2615` (`.words` at `--fs-100`, 14 units), `CANVAS:1429-1433` (`sizeTo` writes width and height only), `CANVAS:526-530` (resize writes the box) | Also: the export draws a TEXT at 16 (`PKG/svg.ts:185`), every other text at 14, so an exported text is larger than on the screen today |
| S-2 | holds | `PKG/svg.ts:77-92` (characters per line `width / (size·0.55)`), `CANVAS:1706` (`slice` to the rows the height holds) | Words beyond the box are cut with no mark |
| S-3 | holds | `CANVAS:1858-1861` (box scaled by zoom), `CANVAS:2673` (`font: inherit`, not scaled) | |
| S-4 | server | — | `specification.md` |
| S-5 | holds | `CANVAS:1056-1080` (`inlined`, `crossOrigin = 'anonymous'`, every failure swallowed at `:1075-1077`), `apps/webapp/src/lib/data/whiteboards.ts:29` (label `bg` in the export) against `CANVAS:1289-1292` (label `fg` on the screen) | The marker is made amber (`CANVAS:590`) and exported in amber's `bg` too, so it is lighter (L-2) |
| S-6 | holds | `CANVAS:759-766`, `PKG/scene.ts:251-261` (no `locked` check); no `.locked` rule in `CANVAS:2331-2684` though the class is set at `CANVAS:1697` | `sizeTo` (`CANVAS:1429`), the outline and route items of ⋯ (`CANVAS:1491-1492`) and `group` (`PKG/scene.ts:227`) change a locked object as well |
| S-7 | holds | `CANVAS:505-514` (a press on a frame chooses it and pans) | `PKG/scene.ts:239-248` moves only the ids it is given |
| S-8 | holds | `CANVAS:512-514` | `inside` exists (`PKG/geometry.ts:220`) and is used only by `withinFrame` |
| S-9 | holds | `CANVAS:450-453` (a second touch drops the gesture), `CANVAS:1556-1559` (no `onpointercancel`, no `onlostpointercapture`) | |
| S-10 | holds | `CANVAS:404` (no edit of a connector), `CANVAS:1470` (no *Edit words* for it), `CANVAS:508-509` (not dragged), `PKG/geometry.ts:96-104` (ends aim at the other centre, so they move round the outline) | Only `NONE` and `ARROW` exist (`PKG/scene.ts:20`) |
| S-11 | holds | `PKG/scene.ts:70` (320 × 200), `CANVAS:841-857` (one file, at the view's centre), `CANVAS:1370-1378` (no `multiple`); no drop handler in any board file; `CANVAS:797-805` reads `text/plain` only | |
| S-12 | holds | `CANVAS:1886-1888` draws the hint; `CANVAS:1561-1565` edits only a hit object | |
| S-13 | holds | `CANVAS:697` runs before `toolOfKey` at `CANVAS:699` | |
| S-14 | holds | `WB/BoardView.svelte:131-136` | Also: no start head (`:122`), no connector label, shapes' words left-aligned |
| S-15, S-17, S-18 | server | — | `specification.md` |
| S-16 | holds for the client | `CANVAS:212-214` (every writable live client schedules a save) | |
| S-19 | holds | `CANVAS:205-211` (`model.elements()` sorts every object on every change), `CANVAS:179-181` (`byId`, `culled`, `frames` rebuilt), `CANVAS:455` (`hit` over all objects) | `culled` builds its own `byId` per call (`PKG/geometry.ts:146`) |
| S-20 | holds | 2,684 lines; no component test exists because the web app has no component harness: `apps/webapp/package.json:20` runs `node --test` over `*.test.ts`, and no DOM or Svelte test library is a dependency | §2.6 says how modules are tested without one |
| S-21 | holds | dock and fan restyled locally (`CANVAS:2349-2360`); two local switches `.modes`, `.kinds` (`CANVAS:2368-2381`, `:2515-2518`); focus rings without offset (`CANVAS:2381, 2384, 2452, 2518`); swatches 16 px (`CANVAS:2679`); no `Tooltip` imported (`CANVAS:25`); no board scope in `apps/webapp/src/lib/shortcuts.ts:25` | |
| S-22 | server | — | `specification.md` |
| S-23 | holds | `WB/BoardTemplates.svelte:24-25, 74-95` | |

### 1.2 The concept's §2.3 walk (L-1 … L-12), checked in the code

| # | Verdict | What the code shows |
|---|---|---|
| L-1 | holds as far as the code can say | `media.downloadUrl` mints the address (`apps/webapp/src/lib/data/media.svelte.ts:112-123`), the picture is read with a CORS request (`CANVAS:1064`). On local storage the target is minted on the page's own host (`core/port/storage/Port.go:110-118`), so no CORS is asked and it works, as the walk saw. With object storage the bucket must answer GET with the page's origin; Hubtask writes that rule (`infrastructure/storage/BucketCORS.go:190-196`), an operator's own bucket may not hold it |
| L-2 | holds | first page: the export's FILE draws name and caption only (`PKG/svg.ts:219-224`); makers: `toSvg` takes no maker; marker colour: S-5; frames dashed: `PKG/svg.ts:171`; order: both use `elements()` order, but the screen draws pins, votes and handles after every object (`CANVAS:1713-1776`) and a frame's fill is half transparent on the screen (`CANVAS:2605`) and none in the export — the order of objects is the same, what lies over what looks different |
| L-3 | partly holds | *Create* offers a whiteboard only where the reader stands in a hub (`apps/webapp/src/lib/create/kinds.ts:53`) and names it `app.create.untitled` (`apps/webapp/src/lib/create/CreateMenu.svelte:145-147`); *Contents* has a dialog with a title (`apps/webapp/src/views/ContentsView.svelte:180-200`); the home has tiles (`apps/webapp/src/views/ProductHomeView.svelte:388`) |
| L-4 | could not determine | the template's words are taken with `t` at the moment of putting (`CANVAS:910`, `WB/make.ts:16`), so in the putter's interface language. Why the walk saw German titles with English words is not visible in the code; the seeded demo boards may have been made by the server. §12.1 sets the rule and its test |
| L-5 | holds | `putFile` (`CANVAS:842`), `putEntry` (`CANVAS:965`) and `putLink` from the menu (`CANVAS:735`) use `centre()`. For the comment tool the code keeps the click (`CANVAS:478`) and `pinHere` uses it (`CANVAS:1253`); why the walk saw the pin at the centre could not be determined from the code — §12.1 adds the walk that holds it |
| L-6 | holds | the frame tool puts a default 800 × 560 frame at the press (`CANVAS:493-497`, `PKG/scene.ts:66`) on top of everything (`PKG/scene.ts:196`) |
| L-7 | holds | the bar is placed by script pixels (`CANVAS:1781-1785`) with no knowledge of the dock or of a frame's name above the frame (`CANVAS:1581`); the *Task from it* part is an absolute box `layout.pane.width` wide at the bar's end (`CANVAS:2498-2512`) holding a radio per entry type (`CANVAS:1838-1842`) |
| L-8 | holds | no `oncontextmenu` on the canvas (`CANVAS:1556-1565`); the fan draws words (`CANVAS:2082`); the bar's arrow act (`app.whiteboards.arrow_from`, `CANVAS:1807-1809`) picks the connector tool (`CANVAS:1438-1442`), whose gesture starts on the object pressed (`CANVAS:464-465`), so a click on the target makes it both ends and `CANVAS:601` refuses it |
| L-9 | client part holds | §12.2 |
| L-10 | partly false | A page **does** draw a board live where its Markdown holds an image of a link to `hubtask:whiteboard/<id>#<frame>`: `apps/webapp/src/lib/pages/PageEditor.svelte:146-149` mounts `LiveEmbed`, which draws `BoardView` (`apps/webapp/src/lib/pages/LiveEmbed.svelte:80`). What is missing is the way in: the "/" list has no board (`PageEditor.svelte:527-555`), and no paste rule turns a board's address into the block (no hit for a paste of an address in `PageEditor.svelte` or `packages/editor/src/editor.ts`). The only insert of an address is the mention dialog's (`PageEditor.svelte:776-782`) |
| L-11, L-12 | not the code's to say | look and tour; §11 and the mockups |

### 1.3 Statements of the concept's §5–§8 and §11 about today

| Statement | Verdict | Where |
|---|---|---|
| "M is what every object has today" (§5.2) | holds on the screen (14 units, `CANVAS:2615`); false for the export of a TEXT (16, `PKG/svg.ts:185`) | |
| Tab while typing puts a neighbour today (§5.6) | holds only **inside the editing field of a STICKY or a SHAPE** (`CANVAS:1866-1871`, an unconnected neighbour). In a TEXT's field Tab is not handled: the browser moves the focus on, and the field's blur commits the words (`CANVAS:1863`). On a chosen object outside the field Tab walks the objects (`CANVAS:641-656`, `WB/keys.ts:16-22`) and Enter edits (`CANVAS:695`) | §5.6 of this file keeps all three; the concept says so (§5.6) |
| "A connector is drawn with *Connect to…* as today" (§6.11) | holds (`CANVAS:1476, 1493, 2307-2319`) | its picker lists every object in a native select (`CANVAS:753-757`), 5,000 rows on a full board; §5.9 replaces it with a searchable list |
| "Moving shows the guides of today" (§6.2) | holds (`CANVAS:544-572`, `PKG/guides.ts:29-64`) | frames and strokes are left out of guides (`CANVAS:563`) |
| "The list view and the keyboard walk exist" (§3) | holds (`WB/BoardList.svelte`, `WB/list.ts`, `CANVAS:641-656`) | |
| "Voting (open or anonymous), a timer, both in the live document" (§2.1) | holds (`PKG/facilitation.ts:56-57`) | votes are visible while the vote runs (`CANVAS:1713`) |
| "saved whole … 1.2 seconds after the drawing rests" (§2.1) | holds (`CANVAS:102, 212-214`); a drawing that never rests 1.2 s is never saved while it goes on (`clearTimeout` at `CANVAS:213`) | §3.5 adds a longest wait |
| A-1 "5,000 objects are measured at 60 frames a second (QS-32)" | the walk asserts a median frame of at most 20 ms, that is 50 frames a second, and a 95th percentile of at most 100.5 ms (`apps/webapp/e2e/whiteboardframes.test.mjs:113-114`). QS-32 was not read. The walk opens the board as a **reader** (`writable: false`, `:49`) and pans by a mouse drag on the empty board (`:91-94`); it measures no drag of objects and no writer | §15.3 extends it |
| A-6 / S-19 "every press tests every object" | holds (`CANVAS:455`) | |
| The live document's awareness limit of 16 KiB | **holds and is enforced.** `MaxAwarenessBytes = 16 << 10` (`core/domain/model/realtime/Document.go:59`); `CheckAwareness` refuses an empty or larger message (`Document.go:149-155`), called for every awareness message (`core/application/service/realtime/Documents.go:272`; `presentation/realtime/Handler.go:452-455`), as `specification.md` §1.4 cites. The 16 MiB read limit (`Handler.go:156`) is the frame's, set for snapshots | §3.7 keeps each state under 2 KiB, inside the bound |
| The emoji picker (§5.2) | holds as the web app's: `apps/webapp/src/lib/pages/EmojiPicker.svelte` (`specification.md` §1.4); `@hubtask/editor` exports shortcodes only | the format bar and *Insert* use the web app's picker (§4.5) |
| *Make it a dependency* needs the planning module (§5.9) | **false**: `LinkEntries` declares no module (`core/application/service/work/Links.go:438-466`, `specification.md` §1.4) | offered without a module (§11.6) |

### 1.4 What the build depends on, checked

**An unknown kind or member in the live document.**

| Where | Today | Code |
|---|---|---|
| `Board.elements()` | An unknown **kind** is kept: `kind` is read as any string (`PKG/scene.ts:370`). An unknown **member** is dropped from the projection: `read` copies a fixed list of fields (`PKG/scene.ts:376-385`) | |
| The live document | An unknown member stays in the object's `Y.Map`: `update` writes only `FIELDS` (`PKG/scene.ts:74, 358-365`) and nothing deletes other keys — except `replace` (restoring a version), which builds every map anew from the projection (`PKG/scene.ts:309-317`) and so drops them | |
| The renderer | An unknown kind falls into the generic branch (`CANVAS:1696-1711`): its box outline with no fill and its words, cut to the box | |
| The save | `save` sends `model.scene()` = `elements()` (`CANVAS:221`, `PKG/scene.ts:186-188`). **A save by a client of today drops every member it does not know**, and keeps an unknown kind with only the members it knows | |
| Paste | `readCopied` refuses an unknown kind (`PKG/clipboard.ts:56, 70`) | |

Consequence for the build (A-10): the new client reads and writes members it does not know
(§3.4), from stage F2 on. Every client of today that is still open — a tab left open over the
update, an installed app not yet updated — keeps saving a scene without the new members, and
names no scene version. The server refuses such a save while the board's saved scene holds
anything of version 2 (`specification.md` §2.10, the concept's D-10), so it is never stored; the
old client shows its save-failed toast (`CANVAS:227`). The live document keeps everything, and the
new saver's next save stores it whole.

**What `@hubtask/editor` offers for words edited in place.**

| Offer | Where | Use here |
|---|---|---|
| `parseInline(text)`: bold (`**`, `__`), italic (`*`, `_`), strike (`~~`), code, links, references (links to `hubtask:<kind>/<id>`) as `reference` nodes, hard breaks, `:date[…]`, `:status[…]{…}` | `packages/editor/src/markdown.ts:499-605`; pure, imports nothing | the tokeniser of §4.1 |
| `fromMarkdown` / `toMarkdown` for lists, paragraphs | `markdown.ts:74, 267` | the in-place editor's seed and its result |
| `Reference` inline node, `EmojiShortcodes` | `packages/editor/src/editor.ts:93`, `packages/editor/src/emoji.ts:66-75` | the in-place editor |
| `StarterKit` with link, lists, no underline | `editor.ts:458-464` | the in-place editor |
| `createPageEditor` | `editor.ts:454` | **not** used: it carries page blocks, block ids and the page's live document |
| The emoji picker | the web app's (`apps/webapp/package.json` carries `emojibase-data`); `emoji.ts:8-9` names "the application's emoji picker" | offered in the format bar and under *Insert* (§4.5) |

`@hubtask/editor` exports `.` and `./libraries` only (`packages/editor/package.json:8-11`).
`packages/whiteboard` may depend on it (`build/lint-workspace-map.mjs:11`: package to package,
acyclic; the editor depends on no board). The build adds the subpath export
`"./markdown": "./src/markdown.ts"`, so the board's pure code and its node tests load the pure
grammar without TipTap.

**Reading a picture's bytes for an export (#1921).** The engine already reads a download's
bytes: `engine.receive({ url, timeoutMs })` answers a `Blob` (`packages/sync-engine/src/SyncEngine.ts:955-960`),
a `GET` with `credentials: 'omit'` (`packages/sync-engine/src/FetchTransport.ts:291-305`). The board
uses it today for a PDF's first page (`apps/webapp/src/lib/files/firstPage.ts:33-35`). The
policy's `connect-src` holds the media origin where media lives elsewhere
(`presentation/webui/Handler.go:67-75`).

| Cause candidate of #1921 | Read | Verdict |
|---|---|---|
| A bucket that answers a CORS read without the page's origin; `crossOrigin = 'anonymous'` then fails the load | `CANVAS:1064`; the rule Hubtask writes allows GET (`infrastructure/storage/BucketCORS.go:190-196`) | the likely trigger (L-1) |
| `Content-Disposition: attachment` on the download | signed into the target (`core/port/storage/Port.go:103-106`) | does not stop an image or a `fetch` |
| The policy's `img-src` | includes the media origin (`Handler.go:67-75`) | the screen shows the picture, so not the cause |
| An installed app on another origin than local storage | not read | could not determine |

**The fix, and why it is safe in every configuration:** read the bytes with `engine.receive` and
turn the `Blob` into a `data:` address with `FileReader.readAsDataURL`, in its own encoding; no
`<img crossOrigin>`, no canvas read-back. On local storage it is a same-origin read. On object
storage with Hubtask's rule it is an allowed CORS read. On a bucket without the rule it fails —
**and says so** (§9.2): the picture is named in a message, never silently dropped. A read that
works on every bucket needs the server to pass the bytes through its own origin; that is
`specification.md`'s to decide (O-2).

**The content security policy** (`presentation/webui/Handler.go:35-54`): `style-src 'self'`,
`img-src 'self' data: blob:` (+ media origin), `worker-src 'self' blob:`, `connect-src 'self'`
(+ media origin), no `'unsafe-inline'`, no `'unsafe-eval'`.

| What this file uses | Allowed | Why |
|---|---|---|
| Svelte `style:` directives in the web app (positions of the editing field, stroke colours) | yes | Svelte 5.59 writes them through the CSSOM: `element.style.cssText` or `style.setProperty` (`node_modules/.pnpm/svelte@5.59.1/node_modules/svelte/src/internal/client/dom/operations.js:711-735`); the policy governs style attributes in markup and style elements, which `apps/webapp/build/check-csp.js:31-35` refuses in the bundle. The board uses them today (`CANVAS:1538, 1597, 1858`). Design-system components keep their own rule: no inline style, a `data-` attribute or the constructed stylesheet (`packages/design-system/AGENTS.md`) |
| `blob:` and `data:` addresses for pictures | yes | `img-src` |
| A `<style>` with `@font-face` inside an **exported** SVG | yes | an SVG loaded as an image is its own document; the policy protects the page (`apps/webapp/build/check-csp.js:65-67`) |
| `OffscreenCanvas` | no directive governs it | used for measuring only where `document` is absent; §4.2 measures on the main thread |
| A worker | `'self'` and `blob:` | **not used**: layout at 5,000 objects is measured to fit the main thread (§4.8); pdf.js keeps its own worker (`apps/webapp/src/lib/files/pdf.ts:18`) |
| `navigator.clipboard.write` with an image | no directive | §9.6 |

---

## 2. Module structure (A-5)

### 2.1 The cut, and which way it depends

```text
packages/whiteboard/src/      pure: no DOM, no Svelte, node-tested
  scene.ts        Board over Y.Doc (extended), members pass-through
  members.ts      known kinds, members, bounds as the client knows them
  sceneindex.ts   incremental order, byId, attachments
  spatial.ts      the grid that answers "what is here" and "what is in view"
  rotation.ts     local and world frames, rotated boxes
  shapes.ts       the twenty outlines: path, polygon, inner box
  sides.ts        sides, anchor points, automatic side choice
  route.ts        straight, angled, curved paths with sides; label point
  text.ts         runs, layout, the Measurer interface
  table.ts        table layout, TSV and table grids
  arrange.ts      align, distribute, grid, equal gaps
  tree.ts         tidy as tree
  facilitation.ts votes (+ shown at the end), timer, private mode
  saver.ts        who saves (A-4)
  svg.ts          the export drawing, from the same layout
  pdf.ts          pages of JPEG pictures
  zip.ts csv.ts   the native package, notes as values
  clipboard.ts draw.ts guides.ts templates.ts geometry.ts   (as today, extended)

apps/webapp/src/lib/whiteboards/
  BoardCanvas.svelte            the shell: composes store, stage, chrome (kept at this path)
  store/BoardStore.svelte.ts    the board's state and its commands; A-4's save and its schedule
  store/livescene.ts            the scene over the live document: its index, a press, the culling
  store/placing.ts              where a new object lands, and the grid's step
  store/presence.svelte.ts      awareness: peers, follow, summon, trail, editing
  store/sessionstate.svelte.ts  votes, timer, private mode for the screen
  stage/Stage.svelte            the SVG, the viewport, pointer and key routing
  stage/BoardSvg.svelte         the layers; also drawn by BoardView
  stage/render/*.svelte         one renderer per kind + Words, Overlays, Handles
  stage/measure.ts              the canvas measurer, font readiness
  tools/*.ts                    one state machine per tool, the router, gestures
  keymap.ts                     every key of the board → a command id
  commands.ts                   the command registry (bar, menu, palette, keys), from F4
  bars.ts                       §6.3's bar as data
  chrome/*.svelte               islands, dock, bar, panes, dialogs, find, presenter
  media/*.ts                    drop, paste, choose, proportions, PDF pages
  export/*.ts                   bytes, raster, PDF, package, CSV, clipboard
  import/*.ts, chrome/ImportDialog.svelte
```

Direction: `chrome/*` and `stage/*` → `store/*` and `commands.ts` → `packages/whiteboard`.
`tools/*` → `store/*` (they call commands) and `packages/whiteboard` (geometry). A renderer reads
its element and a render context and calls nothing. Nothing in `store/` imports a component.
`BoardView.svelte` → `stage/BoardSvg.svelte` → `stage/render/*`.

**As F3 built it.** The save's schedule lives in `BoardStore` beside the live document, with no
`store/saving.svelte.ts`: the schedule needs the connection, the awareness and the scene the
store already holds, and `saver.ts` keeps the decisions pure (`isSaver`, `owesSave`). The command
registry `commands.ts` of this tree comes with the chrome in F4, at `whiteboards/commands.ts`;
until then the store's methods are its commands, and `store/placing.ts` holds the one pure part
they share today, `placed()` and `GRID`. `stage/measure.ts`, `bars.ts`, `media/`, `export/` and
`import/` come with the stages that need them (B, A.1, E.1, E.2, F-3). `BoardView.svelte` draws
`BoardSvg` from stage E.1 on; until then it draws its own SVG and shares only `render/Unknown.svelte`
(§2.4).

### 2.2 `packages/whiteboard` — the pure modules

Signatures are the public API; every function is pure unless it names a `Y.Doc`.

```ts
// members.ts
export const KNOWN_KINDS: readonly ElementKind[];          // the ten of today + 'TABLE'
export const LIVE_ONLY = ['z', 'by', 'covered'] as const;  // never in the saved scene (§3.1)
export function isKnownKind(kind: string): kind is ElementKind;

// scene.ts (extended; today's API stays)
export interface Element { /* today's members + §3.1's; plus */ extra?: Record<string, unknown> }
export class Board {
  elements(): Element[];                       // stays: full projection, in drawing order (§3.3)
  get(id: string): Element | undefined;
  add(e: Element, by?: string, covered?: boolean): boolean;
  addAll(es: readonly Element[], by?: string, covered?: boolean): boolean;
  update(id: string, patch: Partial<Omit<Element, 'id'>>): boolean; // refuses a locked object unless patch is { locked } or a frame's { slide }
  move(ids: readonly string[], dx: number, dy: number): void;      // skips locked (today)
  remove(ids: readonly string[]): string[];    // answers what it removed; skips locked; frees a locked connector's end
  setZ(id: string, z: number): void;
  table(id: string): TableCells | undefined;   // §3.2
  setCells(id: string, cells: ReadonlyMap<string, string>): void;
  observe(changed: (ids: ReadonlySet<string>, structural: boolean) => void): () => void;
  history(): BoardHistory;                     // + hold() / release() (§3.6)
}

// sceneindex.ts
export interface Placed { element: Element; layer: 0 | 1; rank: number }   // layer 0 frames, 1 the rest
export class SceneIndex {
  constructor(elements: readonly Element[]);
  apply(changed: ReadonlyMap<string, Element | undefined>): void;   // undefined = removed
  readonly ordered: readonly Element[];          // drawing order, frames first (§3.3)
  get(id: string): Element | undefined;
  rankOf(id: string): number;                    // position in `ordered`
  connectorsOf(id: string): readonly string[];   // connectors attached to an object
  framesHolding(box: Box): readonly Element[];
}

// spatial.ts
export class GridIndex {
  constructor(cell?: number);                    // 512 board units
  put(id: string, box: Box): void;               // replaces the id's former box
  delete(id: string): void;
  at(point: Point, reach: number): readonly string[];   // candidates, unordered
  within(box: Box): readonly string[];
}

// rotation.ts
export function toLocal(e: Element, p: Point): Point;
export function toWorld(e: Element, p: Point): Point;
export function worldBox(e: Element): Box;       // axis-aligned box of the rotated object
export function cornersOf(e: Element): [Point, Point, Point, Point];

// shapes.ts
export const OUTLINES: readonly Shape[];         // the twenty of the concept's §5.4, in its order
export const OUTLINE_GROUPS: Record<'basic' | 'flowchart', readonly Shape[]>;
export function outlinePath(e: Element): string; // replaces svg.ts's, same name
export function polygonOf(e: Element): Point[] | undefined;   // straight-edged outlines, local frame
export function innerBox(e: Element): Box;       // where the words stand, local frame

// sides.ts
export type Side = 'TOP' | 'RIGHT' | 'BOTTOM' | 'LEFT';
export function anchorOf(e: Element, side: Side): { at: Point; normal: Point };  // world
export function autoSides(a: Element, b: Element): [Side, Side];
export function nearestSide(e: Element, p: Point): { side: Side; distance: number };

// route.ts
export interface Path { d: string; points: Point[]; length: number }
export function routeOf(c: Element, byId: ReadonlyMap<string, Element>): Path;
export function pointAlong(path: Path, t: number): Point;      // the label's place, t = 0.5

// text.ts — §4
export interface Measurer { width(text: string, font: FontKey): number; epoch: number }
export function runsOf(markdown: string): Paragraph[];
export function layoutText(markdown: string, box: TextBox, measure: Measurer): TextLayout;

// arrange.ts — §5.7
export function alignBoxes(boxes: readonly Item[], how: Align): Map<string, Point>;
export function distribute(boxes: readonly Item[], axis: 'x' | 'y'): Map<string, Point>;
export function tidyGrid(boxes: readonly Item[], gap: number): Map<string, Point>;
export function equalGaps(moving: Box, others: readonly Box[], tolerance: number): GapSnap;

// tree.ts — §5.6
export function tidyTree(root: string, elements: readonly Element[], direction: TreeDirection): Map<string, Point>;

// saver.ts — §3.5
export function isSaver(states: ReadonlyMap<number, unknown>, self: number, silenced?: boolean): boolean;
export function owesSave(saver: { was: boolean; now: boolean; reconnected: boolean }, scene: () => string, held: string): boolean;
export function pauseFor(sceneBytes: number): number;   // ms: 1,200 up to 1 MiB, evenly to 10,000 at 4 MiB

// zip.ts, csv.ts, pdf.ts — §9
export function zipStore(files: readonly { name: string; bytes: Uint8Array; modified: Date }[]): Uint8Array;
export function notesCsv(head: NoteRow, rows: readonly NoteRow[]): string;
export function pdfOfPages(pages: readonly PdfPage[], title: string): Uint8Array;
```

### 2.3 The board store

`store/BoardStore.svelte.ts` owns the `Y.Doc`, the `Board`, the `BoardHistory`, the
`Facilitation`, the `LiveDocument`, the `SceneIndex`, the `GridIndex`, and the screen's state.

| State (runes) | Type | Today at |
|---|---|---|
| `elements` | `$state.raw<readonly Element[]>` — `index.ordered`, a new array per flush, unchanged objects keep their identity | `CANVAS:117, 205-211` |
| `version` | `$state(0)`, bumped per flush | — |
| `selected` | `$state<readonly string[]>` | `CANVAS:136` |
| `editing` | `$state<{ id: string; cell?: string } | undefined>` | `CANVAS:137-138` |
| `view` | `$state<Viewport>` | `CANVAS:139` |
| `tool`, `held`, `spaceHeld`, `shape` | as today | `CANVAS:125-130` |
| `status`, `unsent`, `isLive`, `failedAttempts` | as today | `CANVAS:120-124` |
| `canUndo`, `canRedo` | as today | `CANVAS:114-115` |
| `mode` | `'surface' | 'list'` | `CANVAS:133` |
| `pane` | `'comments' | 'history' | 'frames' | 'session' | 'pointing' | 'export' | 'import'` or `undefined` | `CANVAS:1297-1298` |
| `isGridOn`, `isMapShown` | as today | `CANVAS:164-166` |
| `lastPoint` | `Point | undefined` — the last board point the person pressed or hovered, for §8.1's placement | — |

**Commands.** Every change is a command: `store.run(id: CommandId, args)`. A command that writes
runs as **one undoable step**: `history.stopCapturing()`, one `doc.transact`, `stopCapturing()`
again. A command refuses — and answers `{ refused: messageCode }`, which the caller shows as a
toast (G5) — where W-10 or a limit forbids it. The registry `commands.ts` is the one list the
bar (§11.3), the object's menu, the keymap (§11.5) and the palette read:

```ts
export interface Command {
  id: CommandId;                       // e.g. 'order.front', 'align.left', 'text.bold'
  label: string;                       // message code
  icon?: IconName;
  keys?: readonly string[];            // as drawn; the keymap holds the binding
  applies(s: BoardStore): boolean;     // whether it is offered now (absent where false: P-05)
  reason?(s: BoardStore): string | undefined;   // offered but not now: the disabledReason
  run(s: BoardStore, args?: unknown): Promise<void> | void;
  isDestructive?: boolean;
}
```

**What moves into the store from today's component:** the live document and save
(`CANVAS:108-123, 202-279`), put and choose (`:352-412`), remove, undo, redo, duplicate, clipboard
(`:759-811`), groups (`:813-823`), links (`:825-834`), files (`:836-904`), templates (`:906-914`),
entries (`:916-966`), voting and timer (`:968-1035` into `sessionstate.svelte.ts`), history
(`:1153-1215`), backlinks (`:1217-1227`), comments' subscription and pins (`:1229-1262`), the bar's
acts (`:1429-1511`). Presence (`:281-311, 1513-1523`) moves into `presence.svelte.ts`.

**The flush.** `Board.observe` collects the ids every transaction touched (the first key of each
`observeDeep` event's path, and the keys of the top map's own events). On `afterTransaction` the
store re-reads only those ids, applies them to `SceneIndex` and `GridIndex`, and schedules one
flush in the next animation frame; several transactions in one frame are one flush (A-6, "the
changes of one frame are drawn once"). The flush sets `elements` and bumps `version`. Saving,
presence and announcements never wait for an animation frame: a hidden tab gets none, and the
board must still save there.

### 2.4 One renderer per kind

`stage/BoardSvg.svelte` draws the layers; each kind has one component with one prop shape:

```ts
interface RenderProps { element: Element; ctx: RenderContext }
interface RenderContext {
  byId: (id: string) => Element | undefined;
  zoom: number;                          // for marks drawn at screen size and A-7's detail
  chosen: ReadonlySet<string>;
  editing?: { id: string; cell?: string };
  layout: (e: Element) => TextLayout;    // cached per element and measurer epoch (§4.2)
  media: (id: string) => { href?: string; small?: string; name?: string; pages?: number; firstPage?: string };
  card: (target: Element['target']) => ReferenceTarget | undefined;
  maker: (id: string) => string | undefined;   // the first name
  covered: (e: Element) => boolean;      // private mode (§10.2)
  isInteractive: boolean;                // false in BoardView and the import preview
  colours: 'screen' | Colours;           // custom properties on the screen; values for a picture
}
```

| Component | Draws | Today at | Class kept for the walks |
|---|---|---|---|
| `render/Frame.svelte` | outline, fill in its colour, name above (as a `Words` at the frame's `text_size`, 14 by default) | `CANVAS:1578-1582` | `g.frame` |
| `render/Connector.svelte` | path, heads, label | `CANVAS:1583-1590` | `g.connector` |
| `render/Stroke.svelte` | the stroke | `CANVAS:1591-1599` | `path.stroke` |
| `render/Link.svelte` | the web link's card | `CANVAS:1600-1608` | `g.card` |
| `render/Picture.svelte` | the picture, its caption | `CANVAS:1609-1621` | `g.card` |
| `render/File.svelte` | the file's card with its first page | `CANVAS:1622-1648` | `g.card.file`, `[data-board-file]` |
| `render/Card.svelte` | an entry, page or board card | `CANVAS:1649-1695` | `g.card`, `[data-card-person]`, `.open-key`, `g.state` |
| `render/Sticky.svelte` | the note, its words, its maker | `CANVAS:1696-1711` | `g.object.sticky`, `[data-note-maker]` |
| `render/Shape.svelte` | the outline, fill, line, words | same | `g.object.shape` |
| `render/Text.svelte` | words only; when chosen its box outline | same | `g.object.text` |
| `render/Table.svelte` | §7 | — | `g.object.table` |
| `render/Unknown.svelte` | an unknown kind: its world box dashed in `border.default`, the words "An object from a newer Hubtask" (`app.whiteboards.kind_unknown`), never its members | — | `g.object.unknown` |
| `render/Words.svelte` | a `TextLayout` as `<text>` lines with `<tspan>` runs, chips, bars far out | `CANVAS:1699-1709` | `.words` |
| `render/Overlays.svelte` | votes, pins, peers' cursors and trails, guides, drafts | `CANVAS:1713-1776` | `g.votes`, `g.pin`, `g.peer`, `.guide`, `.drafting` |
| `render/Handles.svelte` | the selection's box and its handles (§5.2, design-system `HandleSet` §11.1) | `CANVAS:1734-1750` | `.handle`, `.dot-handle`, `[data-board-handle]`, `[data-board-plus]` |

Every object `<g>` carries `transform="rotate(r cx cy)"` when rotated (§5.1) and the classes
`chosen` and `locked`. `BoardView.svelte` draws `BoardSvg` with `isInteractive: false` (§8.6),
from stage E.1 on.

**As F3 built it.** `stage/render/context.ts` holds the `RenderContext` today's markup needs:
`byId` as a `ReadonlyMap`, `chosen`, `editing` as an id, `isWritable`, and functions for a fill
and an ink, a note's maker, its words, a card's target, a person's name, a picture's cover, a
file's record, name, first page and second line, and the three presses a renderer hands back
(open an entry, tick it, open a file). `zoom`, `layout`, `covered`, `isInteractive` and `colours`
join it with the stages that draw by them. `BoardSvg` picks a renderer by
`rendererOf` (`stage/render/pick.ts`): a kind the client does not know (`isKnownKind`) is drawn
by `Unknown`, whatever its word. `Unknown` takes `isQuiet`, which the read-only embed sets: there
its words stand in `text.secondary`, on the board in `text.primary`, as before F3.

### 2.5 One state machine per tool

Each tool is a pure reducer in `tools/<name>.ts`:

```ts
type Step<S> = { state: S; effects: readonly Effect[] };
type Effect =
  | { kind: 'command'; id: CommandId; args?: unknown }
  | { kind: 'view'; view: Viewport }
  | { kind: 'draft'; draft: Draft | undefined }   // what the stage draws while the gesture runs
  | { kind: 'capture' | 'release'; pointer: number }
  | { kind: 'menu'; at: Point; target?: string } | { kind: 'announce'; code: string };
interface Tool<S> { initial: S; on(state: S, event: ToolEvent, world: World): Step<S> }
type ToolEvent =
  | { kind: 'down' | 'move' | 'up'; pointer: PointerInfo } | { kind: 'cancel'; pointerId: number }
  | { kind: 'hold' /* 300 ms still, coarse */ } | { kind: 'longpress' /* 500 ms still */ }
  | { kind: 'key'; key: KeyInfo } | { kind: 'wheel'; wheel: WheelInfo };
```

`World` is read-only: the index, the grid, the view, the selection, `isWritable`, the locked
test. The stage turns DOM events into `ToolEvent`s and effects into store calls. Because the
reducers are pure, every table below is a node test.

**`select`** (V)

| State | Event | Condition | Next | Effects |
|---|---|---|---|---|
| idle | down | on a handle | resizing / rotating / reattaching | capture |
| idle | down | on an object, not locked-only | pressing(target) | choose per §5.3 |
| idle | down | on a frame's name or edge band | pressing(frame) | choose frame |
| idle | down | empty, fine pointer | boxing(start) | clear unless Shift |
| idle | down | empty, touch | panning(start) | — |
| panning | longpress | touch, not moved more than 4 screen px since down | boxing(start) | clear unless Shift; announce |
| panning | up / cancel | — | idle | — |
| pressing | move > 4 screen px | fine pointer, writable | moving | `history.hold()`, carry set (§5.5) |
| pressing | move > 4 screen px | touch, before `hold` | panning | — |
| pressing | hold | touch | armed | — |
| armed | move | writable | moving | as above |
| pressing / armed | longpress | touch | idle | menu at the point |
| pressing | up | — | idle | (choice already made) |
| moving | move | — | moving | `move.by` (one write per frame), guides draft |
| moving | up / cancel | — | idle | `history.release()`, clear draft |
| boxing | move | — | boxing | draft rectangle |
| boxing | up | — | idle | choose what the box holds (§5.2) |
| boxing | cancel | — | idle | clear draft |
| resizing / rotating | move | — | same | `resize.to` / `rotate.to`, one write per frame |
| resizing / rotating | up / cancel | — | idle | release |
| any | key Escape | — | idle | clear draft; a running gesture ends where it stands |

**`hand`** (H), the held space bar, the middle button: idle → panning on down; panning → idle on
up or cancel; the view moves by the pointer's delta divided by the zoom (`CANVAS:523`).

**`place`** (N, R, T, F, and *Insert*'s table): idle --down--> placing(start); placing --move
> 4 px--> sizing (F and the table only: a dragged rectangle, at least the kind's minimum);
placing/sizing --up--> idle with `put` at the press (or the dragged box) and editing opened for
N, R, T; the tool springs back unless held (`WB/dock.ts:51-54`).

**`connect`** (L) and a handle's drag (§6.1): idle --down--> drafting(from: hit object or the free
point); drafting --move--> drafting (draft line, target highlighted within the snap radius);
drafting --up on an object--> idle, `connector.add` attached; --up on empty, started from a
handle--> menu at the point (§5.8); --up on empty, started with L--> idle, a line with a free end;
--cancel--> idle. L springs back to select after a line it drew; a press let go within 4 px draws
nothing and leaves L chosen, so the drag after it draws. Without a drag, *Connect to…* in the object's menu joins the chosen object to
another chosen from a list (§5.9), and the four handles of §5.8 draw from it (L-8).

**`draw`** (P, M) and **`erase`** (E): as today (`CANVAS:468-476, 589-593`); `cancel` drops the
stroke being drawn. While one of them is chosen a press draws or erases where it lands: the choice
keeps its box without grips or quick handles, a chosen table without its edges, and the comments'
pins, a card's tick, an entry's key and a card's or a web link's open mark take no press.

**`comment`** (C): down → idle with `comment.place` at the press point or at the object; the pane
opens with a new thread there (L-5).

**The router** (`tools/router.ts`) applies §5.3's table before the tool sees the event: two
touches go to `gestures.ts` (pinch and two-finger pan) whatever the tool; a pen with select or
hand is `draw`; the right button and the context-menu key open the menu.

### 2.6 The chrome components

| File | Holds | Today at |
|---|---|---|
| `chrome/TitleIsland.svelte` | back, title and star (the `heading` snippet), saving state, board menu | `CANVAS:1919-1937` |
| `chrome/PeopleIsland.svelte` | faces with follow, *Present*, *Session*, *Comments*, *History* | `CANVAS:1939-1978` |
| `chrome/BoardDock.svelte` | the `Dock` (§11.1) with the tools and *Insert* | `CANVAS:2038-2086` |
| `chrome/SelectionBar.svelte` | the bar from `bars.ts` | `CANVAS:1778-1852` |
| `chrome/StepsIsland.svelte` | undo, redo | `CANVAS:2031-2036` |
| `chrome/ViewIsland.svelte` | find, frames, zoom with *Fit*, map, *Help and shortcuts* | `CANVAS:2092-2114` |
| `chrome/SessionStrip.svelte` | the `SessionBar` (§11.1) | `CANVAS:1993-2023` |
| `chrome/panes/*.svelte` | one per pane, in `CanvasPane` | `CANVAS:2116-2272` |
| `chrome/dialogs/*.svelte` | connect, address, entry, template, restore, task, import, who can see | `CANVAS:2276-2329` |
| `chrome/TextEditor.svelte` | the field of §4.5 | `CANVAS:1853-1875` |
| `chrome/FindBar.svelte`, `chrome/Presenter.svelte`, `chrome/FirstUse.svelte` | §12.4, §10.3, §6.4 | `CANVAS:1877-1910` |

### 2.7 The order of the restructuring

The first stage changes no behaviour (A-5) and keeps every class and `data-` attribute the five
walks find (§2.4's last column; and `[data-board-bar]`, `[data-bar=…]`, `[data-board-island]`,
`[data-board-tools]`, `[data-tool]`, `[data-board-sheet]`, `[data-board-side]`,
`[data-board-part]`, `[data-board-session]`, `[data-board-insert]`, `[data-board-menu]`,
`[data-board-begin]`, `[data-board-first-use]`, `[data-board-start]`, `[data-board-here]`,
`[data-board-people]`, `[data-board-following]`, `[data-board-mode]`, `[data-board-list]`,
`[data-board-make]`, `[data-board-status]`, `[data-board-blank]`, `textarea.editor`, `.stage`,
`.corner`, `.zoombar`, `.zoom`). Each step is one commit; after each,
`make e2e SUITES="whiteboardwork whiteboardscreen whiteboardpeers whiteboardtemplate"` and
`pnpm --filter @hubtask/webapp test` are green, and `whiteboardframes` is run at the end of the
stage.

| Step | Moves | Test added beside it |
|---|---|---|
| R-1 | `SceneIndex`, `GridIndex` in `packages/whiteboard`; `Board.observe` reports ids. `BoardCanvas` keeps calling `elements()` | `test/sceneindex.test.ts`, `test/spatial.test.ts` (§15.1) |
| R-2 | `BoardStore` with the live document, save, put, choose, remove, undo; `BoardCanvas` reads the store | `store/livescene.test.ts` and `store/placing.test.ts` against a `Y.Doc` without a socket |
| R-3 | `presence.svelte.ts`, `sessionstate.svelte.ts` | `peers.test.ts` extended |
| R-4 | `BoardSvg` and the renderers, drawing exactly today's markup | the five walks |
| R-5 | tools and router as reducers reproducing today's gestures (`CANVAS:446-634`) | `tools/*.test.ts` |
| R-6 | `keymap.ts` reproducing `CANVAS:638-743` | `keymap.test.ts` |
| R-7 | chrome components, still today's markup and design | the five walks |
| R-8 | `BoardCanvas.svelte` is the shell, under 400 lines; dead helpers removed in their own commit (`WB/keys.ts:50-53` `sizeOf`, `WB/dock.ts:42-45` `shortcutOf`, `WB/dock.ts` `coverOf`). `PKG/scene.ts` `scene()` stays: since F2 it is the projection the save sends, `elements()` passed through `wire`, not a second name for `elements()` | `pnpm -r lint` |

Behaviour changes start after R-8, each with its walk written to fail before it (e2e `AGENTS.md`).

---

## 3. The live document, version 2

### 3.1 The shape of every kind

The top map `elements` holds one `Y.Map` per object, keyed by its identifier, as today
(`PKG/scene.ts:142`). Keys are the wire members `specification.md` §2 sets, plus three live-only
keys. `specification.md` §2.1 is the authority for every wire name; this table follows it.

| Key | Kinds | Value in the map | Live only |
|---|---|---|---|
| today's members | as today | as today (`PKG/scene.ts:23-49`) | — |
| `text_size` | STICKY, SHAPE, TEXT, CONNECTOR (label), FRAME (name), TABLE | an integer from 12 to 144; absent is 14 for every kind | — |
| `text_align` | STICKY, SHAPE, TEXT, TABLE | `'LEFT' | 'CENTER' | 'RIGHT'` | — |
| `rotation` | STICKY, SHAPE, TEXT, IMAGE | number, degrees | — |
| `color_token` | every kind | the object's one colour, as today: a connector's, a stroke's and a frame's line colour too | — |
| `stroke_token` | SHAPE only | its outline colour, beside its fill (`color_token`) | — |
| `stroke_width`, `stroke_style` | SHAPE, CONNECTOR, STROKE, FRAME | as `specification.md` §2 | — |
| `fill` | SHAPE | as `specification.md` §2 | — |
| `from_side`, `to_side` | CONNECTOR | `Side` or absent (automatic) | — |
| `shape` | SHAPE | the twenty values | — |
| `head` | TABLE | boolean | — |
| `row_ids`, `col_ids` | TABLE | **a nested `Y.Array<string>` each**: the rows' and the columns' ids in their order (§3.2); `rows` and `cols` are their lengths | yes |
| `cells` | TABLE | **a nested `Y.Map<string>`** keyed `"<row id>:<column id>"` (§3.2) | — |
| `col_widths` | TABLE | **a nested `Y.Map<number>`** keyed by column id (§3.2) | — |
| `slide` | FRAME | number | — |
| `z` | all | number | yes |
| `by` | all | account id | yes |
| `covered` | STICKY, SHAPE, TEXT | `true` while private mode covers it (§10.2) | yes |
| any other key | any | kept as it is | — |

**Text stays a plain string per object** (and per cell), written whole when the editing field
commits. No `Y.Text`: a board's words are told to the others once written, not while typed — the
rule comments already follow (`docs/backlog/work-surface/README.md` §6.7, "told … once written,
not while typed") — and a plain string keeps the projection, the save and the undo step one value.
Two people who edit the same object's words at once each commit their own; the later commit wins
whole, and the earlier writer finds their words in their own undo. To make that rare and visible,
the editing person's awareness carries `editing: <id>` (§3.7), and every other client draws that
person's name at the object while it stands open; a second person may still open it.

### 3.2 A table's cells

A table keeps **stable ids** for its rows and columns: one nested `Y.Array` of row ids and one of
column ids, each in its order; its cells in one nested `Y.Map` keyed `"<row id>:<column id>"`, each
value the cell's Markdown; its columns' widths in one nested `Y.Map` keyed by column id. An id is
twelve random hexadecimal characters, made by the device that adds the row or column, and never
reaches the saved scene. A flat array of cells, written whole, would make two people who type in
two cells at once overwrite each other — the case a team filling a table in a meeting has; a
nested map merges them, because each cell is its own key.

Cells are not keyed by their place. Keyed by place, a row put in re-keys every cell below it: words
another person types below at the same moment land beside the row that moved into their place, and
where that row brings words to the same key one of the two writes is lost. Keyed by ids, a row put
in is one id inserted into the order; no other cell's key changes, so the typed words stay with
their row. Two rows put in at one place both stand, in the order the document gives every device. A
row taken out is its id taken out and its cells' keys deleted, in one transaction; words another
person types in that row at the same moment go with the row. A cell or a width whose row or column
is gone is deleted when a device next settles the table (`Board.settleTable`, below). Columns work
the same way; a column's width is keyed by its id, so a width set while another person puts a
column before it stays with its column. Both people writing one cell keep one of the two words, the
same on every device (the document's last write).

The board store keeps addressing a cell by its row and column number. `table.ts` answers a change
of shape as the grid after it, with the edit it is (`TABLE_EDIT`: a row or a column, put in or taken
out, at a place); `Board.update` applies the edit to the order of ids and writes no grid. Any other
grid — words in a cell, a paste, widths — is written by places as the writer sees them now: only the
cells and widths that changed, through `normal.ts`, and rows or columns added or taken out at the
end. A table copied, pasted, duplicated or brought back is written as a new table, with ids of its
own.

**The saved scene** is the projection: the first 100 rows and the first 20 columns in their order,
at least one of each, `cells` the grid of their words, `col_widths` the widths where a column has
one (a column put in without one is as wide as the one before it), `rows` and `cols` the grid's
size. The server's `checkTable` takes every projection.

**Past the limits at once.** Two people who each add a row to a table of 99 rows leave 101 ids. The
projection keeps the first 100, so the save never holds a table the server refuses. A device that
receives another writer's change settles the table: a row or a column past the limits that holds no
words is taken out; one that holds words is kept in the live document, neither drawn nor saved, and
the toast says so on every writer's device (`app.whiteboards.table_past_limit`); once a row or a
column is removed it stands again and is saved. Settling changes nothing drawn, so it saves nothing,
and nobody undoes it. A table both people emptied to no rows draws one empty row, its id made by the
first word written in it.

### 3.3 Order, `z`, and the saved scene

* **Drawing order** is two layers: every frame (by `z`, then id), then every other object (by
  `z`, then id). A frame therefore lies under what it holds whenever it is drawn (§5.7, L-6). A
  frame put round other frames lies under every frame it wholly holds and over every frame that
  wholly holds it: `z = (max(z of the frames holding it) + min(z of the frames it holds)) / 2`,
  or `min − 1` where no frame holds it (`nestedFrameZ`), so no tie between nested frames is left
  to the identifiers and an inner frame stays over the outer one.
* **The saved scene** is the objects in drawing order, without `z`, `by` and `covered`, with every
  other key as the live document holds it — the known members and any member or kind the client
  does not know (A-10). A table is written as its projection (§3.2): `rows`, `cols`, the
  `cells` grid and `col_widths` as `specification.md` §2 sets them, without its ids.
* **Seeding** a version-1 scene (`Board.seed`, `PKG/scene.ts:323-334`): every member as it stands,
  `z` = the array index. A version-2 scene seeds the same way; its array order already is the
  drawing order. A member absent from a version-1 object means its default (`text_size` M,
  `text_align` as the kind draws it today, no rotation, today's line and fill).
* `replace` (restoring a version) builds every map from the scene's objects with all their keys,
  so a restore no longer drops what it does not know.

**As G built it.** Until the live document has arrived - the title says *Connecting…*, or that
live editing cannot connect - a writer's board is read from the saved scene and takes no change
(`BoardStore.isConnecting`). Choosing, Tab, the view, the list, an export of what is shown and
the panes stay; every act that would change the board does nothing: the store's changing acts,
the changing keys (`keymap.ts`), a press with any tool but select and the hand, paste, drop and
the text field. Where an act already says why it is not offered - undo and redo, the object's
menu, the chosen object's bar, the session pane's starts - it says the title's sentence for the
connection's state: *Connecting…*, *Not connected – trying again.*, that live editing cannot
connect, or that the board can no longer be changed (`connectingReason`); where the title counts
unsent changes instead, it says the connection's state. A note under the title island says it at
the first refused act - a press with a tool that puts or draws, a changing key, a paste, a drop -
or after 2 seconds, whichever comes first, in the information tone (`role="status"`): that the
board is still connecting and can be looked at and commented on already, that there is no
connection and the board is as last saved, or the title's sentence where live editing cannot
connect or the board can no longer be changed (D-30, `waitsign.ts`, `BoardNotes`); the usual wait
of a few milliseconds shows nothing. The board draws the saved scene
with the live document's own entries on top - unsent changes kept on the device from an earlier
visit - so none of them hides it (`LiveScene.refresh`). What the server hands out - its snapshot
and each logged change, one message each - is not drawn until it has all arrived, then read once,
whole (`LiveScene.handingOut`): a log of 500 changes is not 500 readings of the board, and an
object covered since the last save shows none of its words meanwhile. From then on the board draws
the document alone. A board that was live and lost its connection is not connecting: it is drawn on
and merges when the connection is back (UC-CNV-01).

### 3.4 Reading and writing what the client does not know

`read` copies every key but the live-only ones into the element: the known ones typed, the rest
into `extra`. `write` writes the known ones and, for an element carrying `extra`, those keys as
they are. `seed`, `replace` and paste (`readCopied`, which refuses an unknown kind today,
`PKG/clipboard.ts:56, 70`) keep every key and every kind. A kind not in `KNOWN_KINDS` is an object
from a newer Hubtask: `render/Unknown.svelte` draws its place; it can be chosen, moved, locked and
removed, and offers nothing else (its bar, §11.3); its members are never changed by this client.
Every create and save sends `scene_version: 2` (`specification.md` §2.10). This section and that
member ship in stage F2 (`build-plan.md` §4), before any stage writes a version-2 member.

### 3.5 Who saves (A-4)

* **The saver** is the writer whose live document connection is up and whose awareness client
  identifier (`Y.Doc.clientID`, the key of `awareness.getStates()`) is the lowest among the writers
  of the highest scene version announced (`writes`). A writer announces in `writes` the scene
  version it saves, 2 in this release; a reader announces nothing of the kind. `isSaver(states,
  self)` is that test, pure.
* **When:** the saver waits for a pause after the last change. The pause grows with the scene's
  size: 1,200 ms (as today) up to 1 MiB, then evenly up to 10 s at 4 MiB — `1.2 s + 8.8 s ×
  (size − 1 MiB) / 3 MiB`. It saves **at the latest 10 seconds after the first unsaved change**,
  at every size, so a drawing that never rests is still saved and no change waits longer than
  10 seconds. `specification.md` §11.2 counts what this writes. Only a scene whose `sceneKey`
  differs from the last one the server holds is sent (`WB/scene.ts`). A save asked for the scene
  whose save is under way - the pause's and an export's save first (§9.5) - is not sent again: it
  waits for that save's answer (`store/onesave.ts`).
* **The size it knows:** the store keeps each object's length in compact JSON in a `Map` from id
  to bytes, and their sum plus the array's commas and brackets. The flush (§2.3) re-measures only
  the objects that changed, by `JSON.stringify` of that one object; the whole scene is never
  encoded between saves. `sceneKey` and the request body are computed at the save only. Each
  save's answer, `scene_bytes`, sets the sum to the server's measure; the fullness message (W-14)
  and the pause read the sum.
* **The others** save only when they leave with changes of their own the saver may not have had:
  on leaving, a writer that is not the saver saves once if it made a change in the last 10 seconds.
* **The saver leaves:** a clean leave removes its awareness state at once
  (`packages/editor/src/live.ts:177`), sent to the others before the socket closes; a lost connection removes it after the awareness timeout.
  The next lowest writer is the saver from then on. It does not wait for its next change: when
  the peers change or its connection comes back and it is the saver only now, it compares the
  scene's `sceneKey` with the one last saved and, where they differ, saves after the usual pause.
  So a change made while another was the saver is not left unsaved when that one leaves before
  saving it. `owesSave` in `saver.ts` is that test, pure; the scene's key is computed only on such
  a change of saver, never on every awareness update.
* **One writer** is its own saver.
* **No election is needed:** every client reads the same awareness states, and the lowest
  identifier is a fact of them. For the moment two clients disagree — one has seen a newcomer's
  state and the other has not yet — both save; two saves of the same scene are harmless, because a
  save replaces the scene whole and the server answers both. That is the only case of two savers,
  and it ends with the next awareness update.
* **A seed in parts:** a large saved scene is seeded in updates of at most 256 KiB of its objects'
  JSON, and a table past that size in parts of its rows (§3.2), so a document can hold some parts
  and not the rest. **As D built it.** Where a seed has several parts, its first sets a live-only
  marker, the seeder's client identifier in the document's `seeding` map, and its last takes it
  away (`Board.seed`, `Board.seeder`); the marker is no object's member, so it never reaches the
  saved scene, the size sum or `sceneKey`. While it stands, no writer saves (`keep`) and `owesSave`
  owes nothing. A writer that finds a marker whose client is not among the awareness states - once
  it saw that client leave, or `AWARENESS_TIMEOUT_MS` (30 s) after its document arrived, by which
  time every client present has renewed its state - seeds the saved scene again in its place if it
  is the saver (`Board.reseed`, `seedLeft`), replacing what stands and what was written over it
  meanwhile. A reader does nothing with it. A seeder that reconnects mid-seed sends what was unsent
  as one update, which can pass the server's 1 MiB bound; that case is not built against.
* **Offline:** a client whose connection is down is not a saver; its changes reach the saver when
  it reconnects. It never sends a save while its live document's status is not `connected`.
* **A newer writer** - a client of a later release, announcing a higher `writes` - saves before
  every writer of this release from its first change, since only it can save the kinds a writer of
  this release is refused for (`whiteboards.element_kind_unknown`). A writer counts only where
  `writes` is a whole number from 2 (`isSaver`; `peersOf` reads a writer as one where it is a number
  from 2).
* **An old client** (§1.4) announces nothing and saves as today. Over a board whose saved scene
  holds anything of version 2 its saves are refused (`specification.md` §2.10) and store nothing;
  over a board of version 1 they store what it knows, which is all the board holds. A writer of
  this release meets the same on a board that holds an object of a newer kind: its save is refused
  for that kind, or `whiteboards.scene_version_old` where a newer release refuses version 2.
* **A saver whose saves fail** (a session that ran out while the socket stayed up, a server
  error) announces `saves: false` after its second failure in a row - at once where the save was
  refused for an object of a newer kind or for `whiteboards.scene_version_old` -, so the next
  writer saves; it announces it again after its next successful save. While no other writer announces, it
  still saves, or nobody would. This keeps the work of everyone present from waiting on one
  failing client. A failed save is said once, in the note below the title island with the
  server's reason where it refused (scene `states`), until a save succeeds; no toast repeats it.
  **As J3 built it** (D-29). A save refused for an object of a newer kind, or with
  `whiteboards.scene_version_old`, is no failure of this device: the note below the title island
  says it in the information tone (`role="status"`) - that the board holds an object of a newer
  version, that the changes reach the others live and are saved once someone with the newer
  version has the board open, or, while a writer of a newer version is present, that their version
  saves it - with *Show the object*, which chooses it, and *Reload* once three answers in a row
  named another build (`frame/release.ts`, `isReleaseDue`). The title says *Not saved* without the
  danger tone, or *Saved* while a newer writer saves. The note goes with a save that succeeds or
  with the object (`heldbynewer.ts`, `BoardStore.heldByNewer`).

### 3.6 Undo of commands with several objects

Every command is one transaction between two `stopCapturing()` calls (§2.3), so *Align*, *Tidy as
tree*, a paste, a template, an import put on the board, a PDF's pages and a frame carried with its
content are one step each. A gesture (move, resize, rotate, a column's width) holds the capture
open for as long as it runs: `BoardHistory.hold()` sets the `Y.UndoManager`'s `captureTimeout` to
`Number.MAX_SAFE_INTEGER` after a `stopCapturing()`, and `release()` sets it back to 500 ms and
stops capturing, so a slow drag with pauses is still one step. Votes, the timer and private mode
stay out of undo (separate maps, `PKG/facilitation.ts:56-57`). A message's *Undo* takes back its
own step wherever it stands; Ctrl+Z takes the newest.

### 3.7 The facilitation map and awareness

**The `facilitation` map gains:**

| Key | Value | Written by |
|---|---|---|
| `voting.shownAtEnd` | boolean in the `voting` object; `true` by default when started from the pane | the starter |
| `private` | `{ on: true, by: account, since: epoch ms }` or absent | a writer |

**Awareness, the local state of each client** (`CANVAS:263` today: `name`, `view`, `cursor`):

| Field | Value | Bound | Sent |
|---|---|---|---|
| `account` | the account's id | 64 characters | at connect, and when it becomes known |
| `name` | display name | 120 characters | at connect |
| `view` | `{ x, y, zoom }` | — | as today, every 50 ms at most |
| `cursor` | `{ x, y }` integers | — | as today |
| `writes` | the scene version the writer saves, 2 in this release | — | at connect |
| `editing` | object id, or the table's id and `cell` | 64 + 16 characters | at open and close of the field |
| `presenting` | `{ frame: id }` while presenting | 64 characters | at each frame |
| `trail` | `number[]`, x and y pairs, the pointer's last 24 positions in the last 600 ms, while presenting | 48 numbers | with the cursor, every 50 ms at most |
| `summon` | `{ seq: number }` — *Bring everyone to me* asked for the seq-th time | — | on the act |
| `restore` | `{ seq: number; at: string; version?: number }` — a version brought back for the seq-th time, `at` its time, `version` its number in the history | at most 40 characters for `at` | on the act |

The server's relay stamps `account` and `writes` on every state it passes on, from the connection
that owns the client identifier: `writes` is absent for whoever may not write the board, and never
higher than the scene version the server saves. What a client puts there itself counts for nothing
(D-20; `offline-sync.md` §13).

A state stays under 2 KiB, inside the server's enforced bound of 16 KiB per awareness message
(`core/domain/model/realtime/Document.go:59`, §1.3); the client trims `name` and drops `trail`
before it sends one larger.

**As G built it.** The server keeps no awareness, so each device answers a client it sees for the
first time with its own state, once and unchanged (`LiveDocument` in `packages/editor`): a device
that opens hears from everyone present within a round trip, and the others ignore the answer,
whose clock they already hold. One answer covers every newcomer of a burst and carries their
states beside its own, in several answers where together they would pass the 16 KiB bound; a
message that carries a device's own state is not answered, so a device that opens sends its
opening alone and each one present answers it once. The server's relay holds
16 messages per connection and drops what comes past them (`presentation/realtime/Relay.go`): with
more people opening at once than that, an answer can be lost, and the device is heard at its next
renewal, about 15 seconds later. Since J3 (D-22) the island of who is here, its accessible list, its
count and the vote's count of writers list people, one per account however many tabs or devices
they have, one's own other tabs left out (`peopleOf`, `peers.ts`); a state without an account is a
person of its own. One's own other tabs draw no pointer, and their start of presenting is neither
said nor followed (`othersOf`, `presentingStarts`); their *Bring everyone to me* still brings this
tab, which then draws their trail, and the follow bar says "This screen follows your other one".
A start of presenting waits while one's own account is read; where the read ends without one,
every view is another person's, as the island draws it.
*Follow* follows a person to the view that presents, else the one this device last saw move; the
name, when it arrives after the live document, is sent with the account. A version brought back
(UC-CNV-06 check 3) is told to the others once, as a *Reveal* is (§10.6): the restorer raises
`restore.seq`, and each device that saw that writer before says "{name} brought back the version of
{when}; what stood before is kept in the history." with *History*, naming the
version `restore.version` counts by its own name where it has one; a device that opens the board
later says nothing (D-28, `restorer` in `peers.ts`).

**As Z1 built it** (`build-plan.md` §10): an undo on the restorer's device that takes its restore
back, by the message's *Undo* or by Ctrl/⌘ Z, withdraws `restore` from its awareness, and each other
device closes the message of that restore, which is no longer true (`Presence.restoreUndone`). It is
the restore's step leaving the undo stack in that undo: also where Ctrl/⌘ Z goes past a restore
another writer emptied, never where another step is undone. The count stays with the restorer, so
the next restore is told again; a redo of the restore is not told.

---

## 4. Text

### 4.1 Runs

`runsOf(markdown)` reads a text into paragraphs of runs:

The grammar is `specification.md` §2.4; this section reads it and adds nothing.

1. Split into lines at `\n`. A line starting with `- ` is a bulleted item; one starting with
   `<n>. ` a numbered item (its number kept). There is one level: leading spaces before `- ` or
   `<n>. ` are read as that one level.
2. Each line's rest goes through `parseInline` from `@hubtask/editor/markdown` (§1.4; the package's
   subpath for its pure Markdown module, added with this section), each `_` and each backslash
   that escapes nothing on a board handed on so it keeps them. A `text`
   node becomes a run with its marks `bold`, `italic`, `strike` and `link`; a `code` mark is
   dropped and its words drawn plain; `_` is no mark (`specification.md` §2.4); a `reference` becomes a chip run (`{ chip: ref }`); a `hardBreak`
   ends the visual line; `date` and `status` nodes become plain runs of their words.
3. A run is cut into tokens at break opportunities: after a run of spaces, after a hyphen or an en
   dash that follows a letter, and between two ideographs. Spaces stay with the word before them.

```ts
interface Run { text: string; bold?: true; italic?: true; strike?: true; href?: string; chip?: ReferenceAttrs }
interface Paragraph { list?: { kind: 'bullet' | 'number'; n: number }; runs: Run[] }
```

The size steps: `S 12`, `M 14`, `L 18`, `XL 24`, then `32, 48, 64, 96, 144` (the concept's "larger
steps to 144"). M is the default. The line height is `1.3 × size` (as `PKG/svg.ts:128`).

### 4.2 Measuring

* **One measurer for the screen and the export:** `stage/measure.ts` builds a `Measurer` on one
  `CanvasRenderingContext2D` of a detached canvas. `width(text, font)` sets `ctx.font` to the
  font's string at a **reference size of 100 px** and answers `measureText(text).width × size /
  100`. The font family is read once from the custom property `--font-ui`
  (`getComputedStyle(document.documentElement)`), weight 450 for words and 600 for bold (the
  tokens' `fw` values), italic for italic.
* **Cache:** a `Map` keyed `fontKey + '\u0000' + token`, holding the width at 100 px. At 20,000
  entries it is cleared whole. A board of 5,000 notes of 30 words measures about 40,000 distinct
  tokens once; after that a re-layout is additions.
* **Fonts loaded:** layout waits for `document.fonts.ready` before its first measure. When
  `document.fonts` fires `loadingdone`, the cache is cleared, `measurer.epoch` rises and every
  layout is computed again in the next flush — a fallback font never leaves wrong lines behind.
* **Layout cache:** `layout(e)` is cached per element by `(text, size, align, inner width, epoch)`;
  a moved object keeps its layout.

### 4.3 Wrapping, lists, links, chips, alignment

`layoutText(markdown, box, measure)` with `box = { width, size, align, padding }`:

1. For each paragraph, the available width is `width − 2·padding − indent`, where `indent` is
   `1.5 × size` for a list item plus the marker's width (`•` or `n.`).
2. Greedy wrapping: tokens are added to the line while their summed width fits. A token wider than
   a whole line is broken between graphemes (`Intl.Segmenter` with `granularity: 'grapheme'`).
   Trailing spaces do not count towards the fit.
3. A chip is one token: its width is the measured name plus `size × 0.8` of padding; the name is
   the reference's resolved key or title (`resolveRequest`, as cards do, `CANVAS:323-329`), a
   person's name after `@`, else `app.whiteboards.card_unavailable`, the words a card out of reach
   already draws.
4. Each line gets `x` by `align`: left at `padding + indent`, centre at `(width − lineWidth) / 2`,
   right at `width − padding − lineWidth`. Its baseline is `padding + size + i × 1.3 × size`.
5. The result:

```ts
interface TextLayout {
  lines: { x: number; baseline: number; width: number; runs: { text: string; x: number; run: Run }[]; marker?: string }[];
  height: number;   // 2·padding + lines·1.3·size
}
```

Links are drawn in `text.brand` with an underline and are an `<a>` on the screen only where the
object is not being edited; a chip is a rounded rect in `bg.surface-sunken` with its name.

### 4.4 Growing and sizing

| Kind | Grows | Minimum | Corner drag | Side drag |
|---|---|---|---|---|
| STICKY | downwards: `height = max(height, layout.height + maker line)` after each commit | 80 × 80 | scales box **and** `text_size` by the same factor; `text_size` is the nearest integer, clamped to 12–144, and the drag stops where it would leave them | changes width; height grows or stays |
| SHAPE | downwards, keeping the outline's inner box round the words | 48 × 32 | as STICKY | width or height |
| TEXT | downwards; its width is what it was put or dragged to (240 when put, `PKG/scene.ts:64`) | 40 × one line | **scales the words** (#1919): §4.4's maths | re-wraps, words keep their size |
| CONNECTOR label | to its lines, no box | — | — | — |
| FRAME name | one line, cut never: the name's box is as wide as its words | — | — | — |
| TABLE cell | the row (§7.2) | — | — | — |

Nothing shrinks by itself: a text that loses words keeps its height until a person drags it
smaller; the drag stops at `layout.height`.

**Corner-scaling a TEXT**, in the object's own frame (§5.1). With the opposite corner `O` fixed,
the pointer at `P`, the start box `w0 × h0` and size `s0`:

```text
factor = max( |P.x − O.x| / w0 , |P.y − O.y| / h0 )    (Shift: free, the ratio kept anyway)
factor = clamp(factor, 12 / s0, 144 / s0)                 (the drag stops at the bounds)
size = clamp(round(s0 · factor), 12, 144)                 (an integer, shown live and stored)
w = max(min width, w0 · factor)
h = layoutText(text, { width: w, size }).height
```

On release `text_size` takes that integer, the one the wire carries (`specification.md` §2.1); a
fraction is never written, so a corner drag can never make the server refuse the save. The bar's
size control shows the nearest step. The size control itself (§6.3) sets a step and keeps the
width; the height follows the layout.

**Side-resizing a TEXT** sets `width = max(min, |P.x − O.x|)` in the local frame; `size` stays;
`height = layout.height`.

### 4.5 Editing in place

* **The component** is `chrome/TextEditor.svelte` over a new export of `@hubtask/editor`:
  `createTextEditor({ element, doc, label?, onChange?, accepts?, onRefused?, keys? })` — TipTap with
  `StarterKit` (headings, code blocks, quotes and rules off; lists, bold, italic, strike, link on;
  its own undo while the field is open), `Reference`, `EmojiShortcodes`; no collaboration. A
  page's `fromMarkdown` and `markdownOf` read a newline as a soft break and separate blocks by an
  empty line, which a board's grammar does not (§2.4 of `specification.md`: a line break is `\n`),
  so the field seeds with `docOfText(markdown)` and the board reads it back with `textOfDoc(doc)`,
  both in `packages/whiteboard/src/text.ts`; `accepts` refuses a change past the 2,000 characters.
* **Placed to match the drawing:** the field is laid out at **one board unit per CSS pixel** —
  `font-size: <size>px`, `line-height: 1.3`, its width the object's inner width, the same padding
  and font — and then transformed: `transform: translate(screen x, screen y) rotate(r) scale(zoom)`
  with `transform-origin: 0 0`, through Svelte `style:` (CSP-safe, §1.4). Its lines are therefore
  the lines of zoom 1, at every zoom and rotation. The board's own drawing of that object is hidden
  while the field is open.
* **Its size while typing:** the field's height follows its content; the object's height in the
  document changes only on commit (§4.4).
* **Keys** (all in §11.4's table): the marks are TipTap's own keys, as in a page — Ctrl/⌘ B bold
  (`Mod-b`), I italic (`Mod-i`), Shift+S strike (`Mod-Shift-s`, `@tiptap/extension-strike`
  `strike.ts:113`), Shift+8 bullets and Shift+7 numbers (`@tiptap/extension-list`
  `bullet-list.ts:127`, `ordered-list.ts:288`); Ctrl/⌘ K link, bound by this field (TipTap binds
  none), opens a small address field in the format bar. Enter is a new line. Escape commits and
  returns focus to the board with the object chosen. In a STICKY's or a SHAPE's field, Tab commits
  and puts a connected child and Ctrl/⌘ Enter commits and puts a connected sibling (§5.6). In a
  TEXT's field Tab is not bound: the browser moves the focus on and the blur commits, as today
  (`CANVAS:1863-1871`). In a table's cell Tab commits and goes to the next cell (§7.3). A list
  item's own Tab and Shift+Tab (nest and lift) are switched off, since a list has one level.
* **The format bar** is a `FloatingToolbar` above the field (it anchors to the field's box):
  size, bold, italic, strike, list, align, link, emoji. It never takes focus from the field on a
  pointer press (`FloatingToolbar.svelte`'s `keep`).
* **Commit and cancel:** blur, Escape, a press on the board, Tab and Ctrl/⌘ Enter commit. A commit
  writes `text` (and the grown height) in one step; nothing is written while typing. The text is
  bounded to the members' limit (`specification.md` §2); the field refuses input past it and says
  so under the field.
* **IME:** no key above acts while `event.isComposing` or the editor's view is composing; blur
  during composition waits for `compositionend` before it commits.
* **An emoji alone** from *Insert* puts a TEXT at size 48 with that character.
* **An object that leaves the board while its field is open** - a version brought back, another
  person's removal - closes the field (D-28, `editgone.ts`). Where its words differ from what a
  note, a shape or a text stored, a warning says "The object you were writing in is no longer on the
  board." with *Put back*, which puts the object as it was with the whole field as its words under a
  fresh id, as one step. Once the object is back with the words it left with, or empty, the warning
  says "The note you were writing in is back, without your words." with *Add my words*, which writes
  the whole field into it (a note locked meanwhile refuses, and the warning stays); back with other
  words, "The note you were writing in is back, with other words." with *Put mine beside it*, which
  puts the whole field into a new object of the same kind beside it and says "Your words stand in a
  new note beside it.". No one's words are cut or joined. What is put is chosen; the object put back
  and the new one beside are brought into view where they would lie outside it. Each field's words
  have their own warning; it holds the only copy of the words, so it has no end of its own: it goes
  when it is answered, when the object holds the words, or when the board is left, and dismissed it
  says "Your words were discarded.". A frame's name or another kind's words are not offered back:
  the board says they were not kept.

### 4.6 The export draws the same lines

`toSvg` takes the same `TextLayout` (computed by the screen's measurer) and writes each line as a
`<text x y>` with one `<tspan>` per run (`font-weight`, `font-style`, `text-decoration`), chips as
`<rect>` + `<text>`. The SVG embeds the font faces it uses as `@font-face` with `data:` sources in
a `<style>` element (the `IBM Plex Sans` latin and latin-ext, normal and italic, from
`@hubtask/design-system/fonts/*`, `packages/design-system/package.json:20`; about 45 KB and 31 KB
each), so a PNG or PDF drawn from it, and the SVG opened elsewhere, wraps at the same places.

**#1919, as acceptance:** on a TEXT chosen alone, the size control L makes the drawn words 18/14 as
large and keeps the width; dragging its corner to twice the width makes `text_size` twice as large;
dragging its side makes it re-wrap with the size unchanged; the export draws the same lines at the
same size.

### 4.7 Far out (A-7)

"Far out" means zoomed out so far that an object's words would be drawn smaller than 6 screen
pixels. The thresholds are in screen pixels, `size × zoom`:

| Screen size of the words | Drawn |
|---|---|
| ≥ 6 px | the words |
| < 6 px | each line as a bar: a rect `lineWidth × 0.5·size` at its place, `text.primary` at `0.35` fill opacity |
| object < 4 px on screen | its box only |

Pictures: below 96 screen pixels of width, `render/Picture.svelte` draws a small copy made once per
picture (a 128 px wide bitmap from `createImageBitmap(blob, { resizeWidth: 128 })`, kept as a
`blob:` address); at or above it, the picture itself.

**As B built it.** `stage/measure.ts` holds the one measurer and `Layouts`, the per-object cache;
the store is handed the measurer when it is made (`BoardCanvas`), since `store/` imports nothing of
`stage/`, and grows an object to its lines on each commit, size change and grip (`commitEdit`,
`sizeWords`, `placeBoxes`). `render/Words.svelte` draws a layout; the read-only view draws it too
(`BoardView`), and the export takes the same layout through `toSvg`'s `layout` (the font faces in
the SVG, §4.6's last sentence, are §9's, "As E.2 built it"). The
format bar stands before the field in the page's order, so Tab leaves a text's field and Shift+Tab
reaches the bar; beside the list it holds the numbered list, which §11.4 binds a key to. Tab in a
note's or a shape's field puts today's neighbour; the connected child is §5.6's, stage C's. A
corner scales one object and its words by the larger factor, held where the size stops, and
several by the smaller (§5.2). Thumbnails draw no words (`BoardThumb.svelte`), as before. The field holds what it does not edit as
marks — a reference or a mention, a code span, a date, a status, a picture, a link to another
scheme, a `_` of a pair — as one piece that keeps the characters it was written with and shows the
words the board draws, so editing the words around it never changes it; a mention whose person the
reader's workspace does not name draws its own label. Far out the bars' lines are laid out by an estimate,
half a size a character, and nothing is measured for them, so a font that arrives lays out the
words again and never the bars; an object under 4 screen pixels lays out nothing. The per-object
cache is keyed by the words, size, alignment, inner width and padding, and the measurer's epoch
for words only (`stage/measure.ts`). The first measure does not wait for `document.fonts.ready`
(§4.2): measured on the performance walk's opening, `ready` resolves before any face is asked for,
and the faces that arrive while the board opens find only bars laid out, so waiting would remove no
second layout; `loadingdone` alone forgets the widths. *After B's review (the steering session's decision, for the
owner, build-plan §8):* the released text read a board's words with the page's `parseInline`,
which drops `_` pairs as emphasis and a backslash before any punctuation, so `snake_case_name`
was drawn `snakecasename` and `C:\Users\me` `C:Usersme`, and an edit of another word stored the
text without its backslashes. Built now: on a board `_` is no mark (italic is `*` only, in the
reader, the writer and the field's input and paste rules), and a backslash escapes only the
characters `specification.md` §2.4 lists. Why: a person's words never change by being drawn or
by an edit elsewhere. The writer escapes only what would read as a mark, and a line whose words
and marks the field left unchanged is stored as it was written (`textOfDoc(doc, original)`), so
opening and leaving the field changes no character. A numbered item keeps its number as written
(the field's `listItem` carries it as `number`; an item Enter makes takes the next), and a link's
`(` and `)` are written `%28` and `%29`. The field's 2,000-character bound is counted on what
will be stored, and a change that adds nothing always stands. An object whose stored height is
less than its words need — a script's save, a long list in a small note — is drawn, hit and
chosen at the height its words need, measured for the objects in view as §4.8 lays them out;
nothing is written by opening the board, and the first change of it stores that height (§4.4
says nothing of an object that arrives too small). A link in an object's words is a link wherever the object is not being
edited: a reader follows it with a click; a writer's click chooses the object, and Ctrl/⌘ and a
click follow the link (§4.3 names no way for a writer; the address is named on hover). An emoji
alone from *Insert* at size 48 (§4.5) is not built; it comes with stage E.1's *Insert*. The format bar stands in the selection bar's room (§11.2) above the
field, each mark's tooltip with its key; on a phone's width what does not fit folds under ⋯, the
link's and the emoji's pickers then opening as sheets.

### 4.8 What it costs

At 5,000 objects of 30 words the first layout is about 150,000 token look-ups and 40,000 measures;
it runs before the first draw only for the objects in view, and for the rest when they enter the
view. The perf walk of §15.3 holds the opening under 3 seconds with such a board.

---

## 5. Geometry and gestures

### 5.1 Rotation

* `rotation` turns an object round its centre. **Hit-testing** turns the point into the object's
  frame (`toLocal`) and tests the unrotated outline. **The world box** (`worldBox`, the box of
  the four turned corners) is what the grid, culling, frames' containment, guides and the
  selection box use.
* **Handles** stand in the object's frame: the eight resize handles at its turned corners and
  sides, the rotate handle `24 screen px` beyond the top side's middle. **Resize in the turned
  frame:** the pointer is turned into the local frame, the new local box is computed with the
  opposite handle fixed, and the new centre is `toWorld(fixed) + R(θ)·(newHalf)`.
* **Rotating:** the angle from the centre to the pointer, minus the angle at the press, added to
  the start rotation; with Shift held, snapped to 15°; *Rotate by 90°* in the object's menu adds
  90 (it has no key of its own, §11.4).
* **Guides and snapping** with turned objects use their world boxes.
* **Connectors** attach to the turned side's middle; the side's normal is turned with it, and the
  angled router (§6.2) takes the axis nearest that normal.

### 5.2 Choosing

* **The selection box (W-11).** A drag on the empty board with the select tool and a fine pointer
  draws it; on touch, a long press on the empty board starts it. On release it chooses every object
  whose world box lies **wholly** inside; with Ctrl/⌘ held, every object it **touches**. Shift adds
  to the choice. A locked object is chosen (so it can be unlocked) and is not moved. A connector is
  chosen when both its ends are chosen or, with Ctrl/⌘, when its path crosses the box. WCAG 2.5.7's
  alternative: Ctrl/⌘ A, Tab with Shift+click, *Add to the choice…* (§5.9).
* **Several chosen** draw one box round their world boxes with eight handles and the rotate
  handle; scaling several scales each box from the common opposite corner and each text with it.

### 5.3 Every pointer rule, as one table

| Target | Tool | Pointer | Modifier | Gesture |
|---|---|---|---|---|
| empty | select | mouse, left | — | selection box |
| empty | select | mouse, left | Shift | selection box, added |
| empty | any | mouse, middle | — | pan |
| empty | any | any | Space held | pan |
| empty | select | touch, one finger | — | pan |
| empty | select | touch, long press 500 ms without moving | — | selection box from there (§2.5, `panning` → `boxing`) |
| empty | select | mouse, double click | — | a note there, editing (S-12) |
| object | select | mouse, left | — | choose (its group); drag moves the choice |
| object | select | mouse, left | Shift | add or take away; drag moves the choice |
| object | select | mouse, left | Alt | drag puts a copy and moves it |
| object | select | touch | — | tap chooses; a drag pans; a hold of 300 ms then a drag moves (design-system.md §11.9) |
| object | select | touch, long press 500 ms | — | the object's menu |
| object | select | tap or click, while a vote runs | — | chooses it; its bar starts with *Vote* (＋) and, where the person has votes on it, *Take back* (−) (§10.2) |
| object | select | any, double click / double tap | — | edit its words, open its file or its card, enter a table's cell |
| object | any | mouse, right / context-menu key / Shift+F10 | — | the object's menu at the point |
| frame's name or edge band (8 screen px) | select | any | — | as an object: choose, drag carries (§5.5) |
| frame's body, empty | select | any | — | as empty (so a box can choose inside a frame) |
| handle | select | any | — | resize / rotate / a connector's end / quick create (§5.8) |
| any | hand | one pointer | — | pan |
| any | pen, marker | mouse, pen, one finger | — | draw |
| any | select or hand | pen | — | draw (`CANVAS:458-460`, kept) |
| any | eraser | any | — | erase strokes touched |
| any | any | two touches | — | pinch zoom and two-finger pan; a still two-finger tap undoes (`CANVAS:577-583`, kept) |
| any | any | wheel | Ctrl/⌘ or trackpad pinch | zoom at the pointer (`CANVAS:632`) |
| any | any | wheel | — | pan (`CANVAS:633`) |

**Pinch and two-finger pan:** with two touches down, the gesture keeps both start points; each
move sets `zoom = startZoom × distance / startDistance` (bounded by `MIN_ZOOM`, `MAX_ZOOM`) and puts
the board point under the start midpoint under the current midpoint. A third touch is ignored.
When one touch lifts, the other does not start a pan until it lifts too.

**`pointercancel` and `lostpointercapture`** end the gesture: a pan, a move, a resize and a rotate
end where they stand (one step, released); a stroke, a connector's draft, a selection box and a
pinch are dropped. The stage registers both on the SVG.

### 5.4 Locked objects (W-10)

| Command | On a locked object |
|---|---|
| move (drag, arrows, align, distribute, tidy, carried by a frame) | stays; the others move |
| resize, rotate, change words, colour, line, fill, size, outline, route, heads, table cells (a range cleared by Delete included) | refused: `app.whiteboards.locked_refused` |
| remove, cut | stays; the others go; the toast says how many stayed |
| order (front, forward, backward, back) | refused |
| group, ungroup | the locked ones keep their group |
| *Task from it* | refused |
| a connector attached to it | may be drawn and removed; the locked object does not change |
| a locked connector whose end is removed | its end becomes free at the point it last had (`remove` answers this) |
| restore a version | replaces it (a version restores the whole board) |
| unlock | always |

**The mark:** a lock glyph (`lock`, 12 screen px, `text.subtle`) at the world box's top end corner,
drawn at every zoom where the object is drawn and not as bars. Its name is *Locked*; it names no
person, because `locked` is a boolean and nobody's lock is stored (`specification.md` §2.1).
**The bar of a locked object** holds *Unlock* (the lock, pressed), comment and ⋯; ⋯ holds what
still applies (copy, *Connect to…*, comment) and nothing that would change it (§11.3).

### 5.5 Frames

* **What a frame holds** is computed when its drag or its keyboard move starts: every object
  whose world box lies wholly in the frame's box, frames included, and then what those frames hold
  — so nested frames come along. A connector moves with its ends; a free end inside the frame moves
  too (as `withinFrame`, `PKG/geometry.ts:232-240`).
* **Dragged by its name or its edge band** (§5.3), it carries what it holds in the same step;
  a locked object it holds stays.
* **Drawn by dragging** with F (L-6); a click puts the default 800 × 560; the drawn frame keeps its
  size. A frame drawn round objects lies under them (§3.3).
* **Colour:** `color_token` fills it at the label's `bg` at `0.35` fill opacity; none is
  `bg.canvas` at `0.6` as today (`CANVAS:2605`).

### 5.6 Order, Tab and Enter

**Order commands** (one layer each: frames among frames, the rest among the rest): *To front*
`z = top + 1`; *To back* `z = low − 1`; *Forward* puts it just above the next object above it whose
world box overlaps it (`z = (z(next) + z(after next)) / 2`, or `z(next) + 1` at the top); *Backward*
the mirror. Keys `]`, `[`, Shift+`]`, Shift+`[` by `event.code` (`BracketRight`, `BracketLeft`),
§11.4.

**Tab and Enter for trees (§5.6 of the concept), decided:** on a chosen object outside its
editing field, Tab keeps walking the objects (WCAG 2.1.1, `WB/keys.ts:16-22`) and Enter keeps
opening the field. Inside the field of a STICKY or a SHAPE, Tab commits and puts a **connected
child**, Ctrl/⌘ Enter commits and puts a **connected sibling**, each with its field open. Enter
alone stays a new line in the words. In a TEXT's field Tab is not bound and leaves the field, as
today (§4.5). This is the only way the keys can mean both a walk and a tree; the concept says so
(§5.6).

* **The child** is the same kind, colour, size and outline, placed in the tree's direction: the
  direction of the parent's existing children (the side most of its outgoing connectors leave
  from), else to the right; `80` units beyond the parent; along the cross axis below its last
  child (`+24`), else centred on the parent. The connector: `ELBOW`, head `ARROW` at the end, sides
  facing.
* **The sibling** is placed after the current object along the cross axis (`+24`), connected to
  the current object's parent; without a parent it is the current object's child.
* **Collision rule** (also for §5.8): the new box is moved further along its direction by its own
  size plus `24` until its world box overlaps no object (at most 50 steps; then it stands where the
  last step put it).

### 5.7 Align, distribute, equal gaps, grid

* **Align** (six ways) moves each unlocked chosen object's world box to the choice's left, centre,
  right, top, middle or bottom.
* **Distribute** across an axis: sort by box start; the first and the last stay; the gap is
  `(span − Σ sizes) / (n − 1)`; each box goes after the previous one plus the gap.
* **Tidy in a grid:** today's `arrangeGrid` (`CANVAS:1459-1468`) with the gap `24`, columns
  `ceil(√n)`, in reading order (`WB/list.ts:20-30`).
* **Equal gaps while moving:** among the shown objects whose box overlaps the moving box's band on
  the cross axis, take the nearest neighbour on each side and the gaps between neighbours already
  standing; if the moving box's gap to a neighbour is within `6 / zoom` of a standing gap, or the
  two gaps either side of it are within that of each other, snap to make them equal and draw both
  gaps with their measure marks.

**As A.2 built it.** `alignBoxes`, `distribute` and `tidyGrid` answer how far each object moves
(`Moves`), not where it lands; the store drops a locked object's move after the layout, so a locked
object stays and still counts in the choice's box. `SceneIndex.zFor` gives the order commands'
`z`, and `LiveScene.carried` gives what a frame carries by `SceneIndex.framesHolding`. Several
turned together turn about their common box's centre, and an object of a kind that does not turn
is carried round without turning. Several scaled together, a turned one among them keeps its
centre's share of the common box and scales evenly by the smaller of the two factors: pulled
unevenly it would no longer be its rectangle, and so it stays inside the box. A copy of a locked
object — pasted, duplicated or put by Alt and a drag — is not locked (§5.4 rules no copy): the
lock guards the original, and a locked copy would stay on top of it. Alt and an arrow, the grips'
keyboard way, move the side of a turned object that faces the arrow on the screen, along the
object's own axis nearest the arrow's, and the opposite side stays (`sizedByKey`). `Board.update` takes a locked frame's `slide` beside its lock:
the frames' order changes nothing drawn, and a locked frame would otherwise stop the pane from
numbering the frames. A row of the frames pane is dragged by its grip with a mouse, a pen or a
finger (the grip takes no scroll), besides *Move up*, *Move down* and Alt+↑/↓; each writes every
`slide` as one step (`placeFrame`). Undo and redo are the board's keys (§11.4 gives them *the board*): pressed in the
frames pane they do nothing; after a rename by Enter or Escape the focus is back on the row.

### 5.8 Making the next object from the chosen one

The four quick-create handles stand with their centre `layout.quick` (32 screen px) beyond the middle
of each side of a single chosen STICKY, SHAPE, TEXT or CARD (replacing today's "+" at the right, `CANVAS:1738-1743`). They
stand on a **chosen** object, never on hover: a touch screen has no hover, and one rule serves
both pointers. An object that can be turned (STICKY, SHAPE, TEXT) has three: right, bottom and
left. Its top side's middle belongs to the rotate handle (§5.1), and a child above is made by
dragging a connector upwards or from the object's menu. A handle stands that far so the arrowhead
of a medium line at full size that ends on its side stays visible; on a turned object its plus
stays upright, where it would read as a cross.

* **A click** puts a copy (kind, colour, size, outline; no words) `80` units beyond that side,
  moved by the collision rule, connected (`ELBOW`, arrow at the end, sides facing), its field open.
* **A drag** draws a connector from that side. Released on an object, it attaches (the side under
  the pointer within `12 screen px` of a side's middle, else automatic). Released on the empty
  board, a small menu at the point offers *Note*, *Shape* (the last outline), *Text*, *Copy of this*,
  *Just the line*; the arrows choose, Enter puts, Escape leaves the line with a free end. The new
  object is centred on the release point.
* **Keyboard:** the object's menu has *Add after* with four directions; it has no key of its own
  (§11.4).

### 5.9 The spatial index, order and frame batching (A-6)

* **Order:** `SceneIndex` keeps the drawing order as one array and a map from id to its place. A
  change that does not touch `z` or `kind` replaces the element in place, O(1); a change of `z`, an
  addition or a removal moves one element, O(n) array shift — at 5,000 a few microseconds.
* **The grid:** `GridIndex` hashes each world box into square cells of 512 units; a cell holds a
  set of ids. An object covering more than 64 cells (a large frame) goes into a list of its own
  that every query also tests. A move re-hashes only the moved objects and their connectors
  (`connectorsOf`). A board of 5,000 objects across 22,000 × 11,000 units (the perf walk's grid,
  `apps/webapp/e2e/whiteboardframes.test.mjs:35-37`) fills about 950 cells with five objects each.
* **A press** asks the grid for the cell's ids and the large list, tests each precisely (turned
  outline, connector path within `8 screen px`, `22` for a coarse pointer), and takes the one with
  the highest rank: well under 4 ms (§15.3).
* **Culling** asks the grid for the view plus a margin of 200 units (`CANVAS:180`) and sorts the
  answer by rank.
* **Frame batching:** pointer moves are coalesced to one write per animation frame
  (`getCoalescedEvents` is not needed: the last position wins); the store's flush draws once per
  frame (§2.3).
* **The pickers** (*Connect to…*, *Add to the choice…*) become a searchable `MultiSelect`-style
  list in a dialog (`presentation="field"`, filter from eight options) instead of a native select of
  every object (`CANVAS:2312`).

---

## 6. Connectors

### 6.1 Ends, sides and the automatic choice

* An end is **attached** (`from`/`to` an object id) or **free** (the point `(x, y)` for the start,
  `(x + width, y + height)` for the end, as today, `PKG/geometry.ts:96-104`).
* An attached end has a **side** (`from_side`, `to_side`) or none (automatic). Its point is the
  side's middle (`anchorOf`), turned with the object; for an ellipse, a diamond and every
  straight-edged outline it is where the side's axis meets the outline (`polygonOf`, the ellipse
  analytically, as `PKG/geometry.ts:58-89`).
* **Automatic:** `autoSides(a, b)`: with `d` the vector between the centres, the side pair is
  RIGHT/LEFT (or LEFT/RIGHT) when `|d.x| ≥ |d.y|`, else BOTTOM/TOP (or TOP/BOTTOM). A straight
  connector with automatic ends keeps today's look: from the outline toward the other centre
  (`outline`, `PKG/geometry.ts:58`), so existing boards look as they did.
* **Once set, kept:** dropping an end within `12 screen px` of a side's middle sets that side; the
  side stays through moves, resizes, turns and reloads; *Automatic* in the end's menu clears it.

### 6.2 The routes

**Straight:** a line from end to end. **Curved:** a cubic Bézier with its control points
`k` beyond each end along its side's normal, `k = max(40, distance / 2)`; a free or automatic end
takes the normal toward the other end's dominant axis. **Angled** (`ELBOW`), deterministic, no
obstacle avoidance. With `s`, `e` the end points, `ns`, `ne` their outward normals (axis-aligned:
the turned normal snapped to the nearest axis), stub `L = 24`, `s1 = s + ns·L`, `e1 = e + ne·L`:

| Case | Condition | Points |
|---|---|---|
| facing, room between | `ns = −ne`, and `(e − s)·ns > 2L` | `s, m1, m2, e` with the mid-line half way: horizontal `ns`: `m1 = (mx, s.y)`, `m2 = (mx, e.y)`, `mx = (s.x + e.x)/2`; vertical the same in y |
| facing, no room | `ns = −ne`, `(e − s)·ns ≤ 2L` | `s, s1, (s1 ⟂ mid), (e1 ⟂ mid), e1, e`, the mid-line half way between the two objects' boxes on the cross axis; where both boxes overlap on it, the line runs `L` beyond the larger box's far edge |
| perpendicular, direct | `ns ⟂ ne`, `e` lies ahead of `s` along `ns` and `s` ahead of `e` along `ne` | `s, corner, e` (one bend) |
| perpendicular, round | `ns ⟂ ne`, otherwise | `s, s1, (s1 and e1 joined by one bend), e1, e` |
| same way | `ns = ne` | `s, s1′, e1′, e` with `s1′`, `e1′` both at the farther of `s1`, `e1` along `ns` |
| a free end | — | the free end's normal points toward the other end along the dominant axis, then the table above |

Points in a row on one line are merged; segments shorter than `0.5` are dropped. Today's
`ELBOW` (`PKG/geometry.ts:111-114`) equals the first row with automatic horizontal sides, so a
connector saved by today's client keeps its route.

### 6.3 Heads

Heads at each end: none, arrow, triangle, circle, diamond, bar (`specification.md` §2's values).
They are SVG markers with `orient="auto-start-reverse"` and `markerUnits="strokeWidth"`, so one
marker serves both ends and every width. **One marker per head kind and colour actually used**,
defined in the layer's `<defs>` and named `wb-head-<kind>-<colour>`: a marker's fill cannot follow
the line's colour through `context-stroke` in every engine of the support row, and eleven colours
by five kinds are at most fifty-five small definitions. The export writes the same definitions.

### 6.4 The label

* Its place is half way along the path's length (`pointAlong(path, 0.5)`); its text is laid out at
  `text_size` (14 by default, as for every kind) with a maximum width of 240 units, centred, on a pill of the canvas's
  colour so the line does not cross the words.
* It is edited like any text: double click on the connector, or Enter on the chosen connector
  (S-10); the field of §4.5 opens at the label's place, empty for a connector without one.

**As C built it.** §6.4 named the width and not the lines: a long label covered the objects beside
the line. A label draws at most three lines; where its words go on, the third ends with an
ellipsis, and the pill names the whole label in its tooltip; the field holds it whole. A label
takes bold, italic, strike and links, and no list: its field's bar has no list and no alignment
(a label stands centred), `- ` and `1. ` typed stay those characters, and a label stored with list
syntax is drawn as written (`layoutOf`, `LABEL_LINES`).

### 6.5 Choosing, dragging, re-attaching

* **Choosing:** a press within `8 screen px` of the path (`22` coarse) chooses it; objects win over
  connectors and connectors over frames, as today (`PKG/geometry.ts:183-200`).
* **Chosen,** it shows a handle at each end and one at the label's place. Dragging an end moves it:
  within `24 screen px` of an object the object's outline is drawn in `accent.primary` and the end
  attaches on release (side as §6.1); elsewhere it stays free; Ctrl/⌘ held keeps it free. Dragging
  the middle of a connector with two free ends moves it; with an attached end it does nothing.
* **The bar** (§11.3): line (its one colour, `color_token`, and its width and style), route, the
  two heads, label, comment, lock, ⋯ (with *Automatic sides*, *Swap ends*, *Make it a dependency*
  between two entry cards, §11.6).
* **The line tool** draws a line with two free ends; starting on an object attaches the start.

### 6.6 When an end's object changes

| The object | The connector |
|---|---|
| is deleted | is deleted with it (today, `PKG/scene.ts:250-261`), unless the connector is locked: then that end becomes free where it stood (§5.4) |
| is turned | its side turns with it |
| becomes a card (`Board.toCard`, `PKG/scene.ts:280-294`) | stays attached: the id stays; its sides stay |
| is moved by another person while I drag the connector's end | my end follows the new outline on release |

**As C built it.** §6.1 named the ellipse and the straight-edged outlines; a curved outline's end
was met on its box, so a line ended in the air beside a cloud (its top about 0.2·h inside the box)
or a speech bubble (its body ends at 0.75·h). Every outline's end is met on the line drawn:
`edgeOf` (`PKG/shapes.ts`) follows a curved outline's path, the one `shapePath` draws, as a
polygon. §6.2's table is kept, and a route never enters its own end objects: where a row's points
would (facing sides closer than `2L`, a perpendicular row's bend through the other object), the
angled route is the shortest one at right angles, with up to three bends between the stubs, that
leaves and enters along the sides' normals and keeps out of both objects; where none does
(overlapping objects), the row. A curve whose cubic would enter an end object (sides that face away
from each other) follows that angled route with its corners rounded. A curve is sampled at most 8
units apart, so a press on the drawn curve is within reach of it. Every write of a connector's
place passes `placeOfEnds`, within the server's 100,000, and every object written passes
`normalised` (`PKG/normal.ts`), the client's copy of the server's `CheckScene`. *Swap ends* runs the
line the other way: the ends trade objects, sides and free points, and the heads, which belong to
the start and the end, now point at the other object.

---

## 7. Tables

### 7.1 Drawing

A TABLE is a box at `(x, y)` with `cols` widths (`col_widths`, each at least 24 as
`specification.md` §2.1 bounds it, so a file brought in may hold narrow columns; a drag on the
screen stops at 48) and rows whose
heights follow their words. The renderer draws the cell lines in `border.default`, the head row
(`head`) on `bg.surface-sunken` in bold, and each cell's words through `render/Words.svelte` with
the table's `text_size` and `text_align`. Far out, cells draw as bars like any text (§4.7).

### 7.2 Layout

`tableLayout(t, measure)` in `table.ts`: for each cell, `layoutText(cell, { width: col_width,
size, align, padding: 8 })`, so its words stand in `col_width − 16`; the row's height is the largest cell height, at least `2·8 + 1.3·size`;
the table's `height` is the sum. It is written to the element on each commit, so the saved scene's
box is the drawn box.

### 7.3 Choosing and keys

| State | Keys | Pointer |
|---|---|---|
| table chosen | Enter: the first cell chosen; arrows move the table; Delete removes it | a press on the table chooses it |
| cell chosen | arrows: the next cell; Shift+arrows: a range; Tab / Shift+Tab: the next / previous cell, Tab in the last cell adds a row; Enter or typing: edit; Delete: clears the range; Escape: the table | a press on a cell of a chosen table chooses the cell; a drag across cells a range |
| cell editing | the field of §4.5 inside the cell; Tab commits and goes to the next cell; Escape commits and chooses the cell | — |

Ctrl/⌘ C on a range copies it as TSV and as an HTML table; Ctrl/⌘ V into a chosen cell fills cells
from there (§7.5).

### 7.4 Rows and columns

* **Add:** a "+" at the edge between two rows (or columns) when the table is chosen and the pointer
  is near that edge, and at the end of the last; `table.insertRow(at)` / `insertCol(at)`.
* **Remove, and the rest:** a small handle at the start of each row and the top of each column opens
  its menu: *Insert above*, *Insert below* (or left, right), *Remove row* (column), *Head row on*
  (rows only, first row). None of them has a key of its own (§11.4); the menu and the table's bar
  reach them.
* **Width:** a column's right line is a drag handle (8 screen px); Alt with ← or → on a chosen cell
  narrows or widens its column by 8 (WCAG 2.5.7) — the board's resize key, applied to the cell's
  column.
* **Limits:** at most 20 columns and 100 rows (the concept's §5.5); the "+" offers no more, with the
  reason as its bubble.

### 7.5 Paste from a spreadsheet

| Clipboard holds | Read |
|---|---|
| `text/html` with a `<table>` | parsed with `DOMParser` into an inert document (no script runs, nothing is loaded); the first table's rows (`tr`) and cells (`td`, `th`), each cell's `textContent` trimmed; `colspan`/`rowspan` repeat the text; markup is not carried |
| else `text/plain` with a tab in a line | TSV: lines by `\r?\n`, cells by `\t`, a cell quoted in `"` with `""` inside unquoted as spreadsheets write it |
| else | as today (§8.2) |

On the empty board, the paste's own small menu opens at the paste point with three choices, the
three of `values_as` (`specification.md` §4.3): *As a table* (a TABLE with the head row on), *One
note per row* (its non-empty cells as lines) and *One note per cell*, the notes laid out as the
grid. Escape closes the menu and pastes nothing. Into a chosen cell the values fill from there and
the table grows within its limits. A grid larger than the limits is not cut (W-8): the menu says
"This holds 140 rows; a table takes 100" and offers the two kinds of notes only, or nothing where
the notes too pass the board's limit.

### 7.6 The list view

`WB/BoardList.svelte` draws a table as a `<table>` with `<th scope="col">` in its head row (where
`head` is on) and `<td>` cells, under the frame it stands in; *Show* returns to it on the board.

**As D built it.** The store keeps `editing` an object's id and holds the cell beside it
(`editingCell`), with the chosen cells of the one chosen table (`cells`: the corner a range started
at and the cell the keys move); the awareness still carries the id. A press on a cell of the chosen
table chooses the cell, a drag across cells a range, so a chosen table is moved by the arrows or by
a drag before it is chosen. A character typed on a chosen cell opens its field at the end of its
words with that character, which keeps the words; Enter opens it without one. The space bar is no
such character: §11.4 holds Space held as the hand on the whole board and no Space for a cell, so
held it moves the board from a chosen cell too, and a tap of it does nothing. Tab in a cell's
field writes the words and opens the next cell's field in the same flush; Shift+Tab the one
before. The head row's words are measured and drawn bold. The "+" past the last row and the last
column stands while the table is chosen, and one at an inner edge where the pointer is near it; a
column's right line is dragged to its width, short of the corners, and a corner grip scales every column together, the rows still as tall as their words; while it does, no chosen cell is drawn. At the limit the "+" and the bar's *Row* and *Column* stand disabled, the reason their bubble. Far out the grid is drawn and a press hit by one layout, the bars' estimate (`drawnTable`), so a press chooses the cell drawn under it. A value
pasted is written as its words (`wordsOfValue`): a character the board would read as a mark, or a
line start that would read as a list item, is escaped, so `2. Dez.` stands as written. The text
size is the bar's; the field's alignment control sets the table's alignment. The thumbnail draws
the grid with even rows, as it measures no words. The list view draws a table in ARIA's roles
(`table`, `row`, `columnheader` for the head row's cells, `cell`) rather than the elements: a
routed view draws its lists as `DataTable` and no raw table (`apps/webapp/build/pagekinds.test.js`),
and a screen reader reads the roles as it reads the elements; `DataTable` does not fit a board's
table, whose columns have no names or priorities and would give way on a phone, hiding words. Each table
is named in the list by its head row's first words and its size, or by its size alone, so two
tables are told apart; a cell's chips read as their names.
*Insert* → *Table* waits for the board as the web link does: a press puts it three by three,
centred there, a drag as many rows and columns of the new width and the least height as the
rectangle holds (`tableInBox`); the palette, the keyboard's way, puts it at once where things land.
Alt with ← or → on a chosen cell sizes its column by 8, with Shift by 40, as the board's resize goes
by 10 and 50; Alt with ↑ or ↓ does nothing on a cell. A chosen table has its corners only; a row's
and a column's grip stand at the hovered row and column and at the chosen cell's, the "+" past the
ends at the middle of its side with its word, and the row or column whose menu opens is chosen
whole. While the space bar is held or the hand is the tool, the edges stand aside. On a phone (below the
medium width) the ends draw no "+": rows and columns come from the grips' menus, as scene table
says for 390, and a grip opens its menu at a finger's click rather than its press, since the menu
is a sheet there and the click ending the tap would close it. Shift+2 on a writer's chosen table
leaves room for its ends' "+" and their words. Each cell's
layout is kept by its words, width and head, so a word typed or a column dragged lays out those
cells only, and a table draws the rows and columns within the view and its margin; a cell off the
view is laid out once, for its row's height. A table's cells are kept by its rows' and columns' ids
in the live document (§3.2), so a row put in while another person types below it keeps that
person's words with their row (`table.test.ts`, and a walk of two pages on one board,
`whiteboardtable`); a row or a column put in or taken out is one step to undo, its cells and widths
with it. The screen holds a cell the same way: the field's cell, the range's two corners, a row's or a
column's open menu and a column whose line is dragged are kept by their ids from the moment they
open and placed anew after every change, so words typed while another person puts a row in above
go into their own cell, and the menu acts on its own row. A field whose row or column another
person takes out closes and says so, its words gone with the row; a range whose corner goes keeps
the other. Where two people add a row or a column at the limit at once, the person whose line was
left out is told; words typed into it stand past the limit, kept and said by the limit's note. Pasted
values are read to 5,000 rows and 1,000 columns and one past (`READ_ROWS`, `READ_COLS`), a span
cut there, so no paste holds up the page; a grid read to that bound says "more than" its size and
offers nothing, since its notes too would be cut. A byte order mark and one blank line at the end
of TSV are no cell. An HTML table's cell is not read as its `textContent`, which glues
`Line1<br>Line2` and two paragraphs into one word: a `br` and the end of a block break the line,
white space in the markup is one space, and only the table's own rows and cells are read
(`table.rows`, `row.cells`), so a table nested in a cell is that cell's words. A table larger than a seed's part (256 KiB) is seeded in parts
of its own: the table with the rows that fit, then the other rows' cells by their ids, so a full
table near the scene's 4 MiB never sends one update past the server's 1 MiB bound.

---

## 8. Media

### 8.1 Where things land (L-5)

Everything put is put **where the person pointed**: at the press for a tool, at the drop, at the
paste's pointer if the pointer is over the board, else at `lastPoint` (§2.3) when it lies in view,
else at the view's centre. Several things put in one act are laid out as a grid from there
(columns `ceil(√n)`, gap 24, in the order given). A thing put beside what the same act put before
never stands on it: the collision rule of §5.6 applies to every placement. A comment's pin stands
where the comment tool was pressed.

**As E.1 built it: where an act lands, and the view.** A drop never zooms: the board keeps the
zoom the person chose, and the view moves only where the act cannot be seen where it lands
(`media/place.ts`, `actLayout`, `panToShow`). Each box of an act takes a cell at least as large as
a placeholder at the board's zoom (240 × 124 screen pixels, `layout.upload.least` and
`least-block`: a failed placeholder's name on one line, its reason on two at most and *Try again*
beside *Remove* at a finger's size, the whole name and reason in their titles), and the placeholder stands centred on its box, so no two placeholders stand on
each other however far out the board is. The grid keeps `ceil(√n)` columns where they show every
placeholder in the room the islands leave; else the column count that shows the most of them once
the view shows the act's start, and between equals the one that passes the room's width the least
(one column on a phone). The act then steps aside from the board's objects and from the
placeholders of acts still under way, inside the visible room first. Only then, where the act or
its start is not in the room, the view is panned as little as shows it - its start where it is
larger than the room. The act is put where its placeholders stood; while any of it is in the room
the view pans to show what sticks out (a PDF's first page), and where the person panned away while
it uploaded the view stays. Every other act that steps aside - a note by its key, the emoji, a
template, notes from a text, a paste - steps aside from the placeholders of uploads under way too,
and where the room has no free place it lands beside the room and the view pans, never zooms, as
little as shows it (`store/placing.ts`, `landAside`). Moving and zooming out to show an act whole lost the person's place: six files and then
twelve dropped at 100 % left the board at 20 %, the twelve placeholders on each other.

### 8.2 Drop, paste and choosing several

| Way | Events | Read |
|---|---|---|
| drop | `dragover` on the stage: `preventDefault` when `dataTransfer.types` includes `Files`, the stage draws a drop outline; `drop`: `dataTransfer.files` | every file |
| paste | the window's `paste` (`CANVAS:1532`) while the board has focus: `clipboardData.files` first; then the board's own format (`readCopied`, `PKG/clipboard.ts:59`); then a Hubtask address alone (§8.7); then web addresses alone, one per line, written with http or https, each a web link, unless the clipboard's HTML holds a table's cells (one cell or one column copied carries no tab); then a spreadsheet (§7.5); then plain text: one note per line | |
| choose | *Insert* › *Picture or file* opens the platform's chooser with `multiple` (`CANVAS:1371-1373` today without it), no `accept`, so a phone offers the camera and the photos | |

A file of a picture type (`image/png`, `jpeg`, `gif`, `webp`, `svg+xml`, `CANVAS:857`) becomes an
IMAGE; a PDF opens the small menu *As its card* / *As its pages* (§8.4); every other file a FILE —
a HEIC photo from a phone included, since it is none of these types.

### 8.3 Proportions and the upload's states

* **Natural size,** read from the `File` before the upload: `createImageBitmap(file)` (its width
  and height, then `close()`); an SVG through an `Image` on a `blob:` address of the file
  (`naturalWidth`, `naturalHeight`), 320 × 200 where it gives none. The box keeps the proportion,
  its longer side `min(480, natural)`, at least 48. *As E.1 built it:* every picture's size is read through an `Image`
  on a `blob:` address (revoked at once), whose size is known from the file's head without decoding
  its pixels, four files at a time (`media/natural.ts`); thirty photos of 4,000 × 3,000 showed their
  first placeholder after 20–23 ms against 61–70 ms with `createImageBitmap` for all at once, and
  were all put after 522–552 ms against 541–569 ms (three runs each on `make dev`).
* **Resizing** a picture by a corner keeps its proportion; Shift frees it.
* **While it uploads,** a placeholder that is not in the live document stands at the box: the file's
  name, a `ProgressBar` from `onProgress` (`apps/webapp/src/lib/data/media.svelte.ts:44-45`) and
  *Cancel* (the `signal`). On success the object is put in one step (`placeMedia` first, as
  `CANVAS:845-847`). On failure the placeholder shows the reason (`renderProblem`) with *Try again*
  and *Remove*; nothing else of the board waits for it.
* The hint "Dropping a file" (`CANVAS:2025-2030`) is now true; it stays a one-time hint.

### 8.4 A PDF as its pages

* **Read** from the `File` itself (no download): `openPdf(await file.arrayBuffer())`
  (`apps/webapp/src/lib/files/pdf.ts:25`), which is the reader the file viewer uses.
* **Limit:** 50 pages. A longer PDF shows, in the small menu, "This file has 120 pages; the first
  50 can be put as pages" and offers *As its card* and *The first 50 pages*; nothing is cut
  without that sentence (W-8).
* **Each page,** one after the other: `drawPage(document, n, canvas, 1200)` on one reused canvas
  (`pdf.ts:42`, at a device ratio of 1 for this use, so a page is 1,200 pixels wide), then
  `canvas.toBlob('image/jpeg', 0.85)`, a `File` named `<name> – <n>.jpg`, uploaded as `ATTACHMENT`
  and placed; `page.cleanup()` after each, `document.destroy()` at the end. One page is drawn while
  at most two uploads run.
* **Layout:** one FRAME per page, in a row from the drop point, gap 40; the frame is the picture's
  box plus 24 on every side and is named with `app.whiteboards.pdf_page` ("Page 3"); the IMAGE
  stands in it. Everything is put in **one step** once every page is uploaded.
* **Cancelling:** the progress placeholder's *Cancel* aborts drawing and uploads; nothing is put.
  Uploads that finished stay unreferenced until the reconciliation takes them, as an abandoned
  upload does today (`media.svelte.ts:13-17`).

**As E.1 built it: the order of an act.** A placement (`POST /whiteboards/{id}/media`) is kept as
long as the board and counts against its files, and there is no call that takes one back. Every
act of files, a PDF's pages, plain-text notes and the emoji therefore runs in one order
(`media/uploads.svelte.ts`, `media/run.ts`): (a) before anything is staged, the act is refused in
the board's own words (`whiteboards.too_many_elements`, `whiteboards.media_full`, the number as the
reader writes numbers) where its objects do not fit the objects left - a PDF's pages are two
objects each, asked after the small menu's choice and before the first page is drawn - or its files
do not fit `max_board_files` less the board's `file_count`; the acts under way hold their room, so
two acts cannot both take it; (b) the files are uploaded; (c) they are placed one after the other
only once the whole act is up and still fits, the cancel read before each; (d) the act is put. A
page or file that fails stops its act with its own reason; the uploads still running are aborted
and awaited. A placing that fails keeps what is up: *Try again* places the file, or the pages not
yet placed, under a placeholder at the same place, and uploads nothing again (`media/run.ts`,
`Placing`). A refusal no try can pass - `whiteboards.media_full`, `whiteboards.media_not_found`,
`media.usage_mismatch`, and the upload's own final refusals - offers *Remove* alone. Leaving the board aborts every upload of it, and a file up whose act is cancelled or
refused is not placed. What the client cannot close, and stays possible:

* A cancel pressed while a placing request is on its way leaves that one file placed (its request
  is not taken back); no further file of the act is placed.
* A tab closed, the connection lost or the board left between the first placing and the put of
  the act leaves the files placed so far counted in `file_count` with no object drawing them.
* A put the live document refuses after the placings (another writer filled the board in the
  meantime), or a save the server refuses afterwards, leaves the act's files placed and not drawn.
  The refusal is said, and the view stays where it was.
* A picture or file pasted from another board is placed (`placeCarried`) without the client
  counting it, since a placing answers alike whether the board held the file before or not. The
  room asked before the next upload can then be larger than the server's: that act's placing is
  refused with `whiteboards.media_full`, which its placeholder says with *Remove* alone.

In each case the files hold the board's file slots for as long as the board lives. Closing them
needs the server: a placing taken back (`DELETE` of a placement no object names), or the placings
of one act sent in the put's own save. That is the owner's decision; nothing of it is built.

### 8.5 A file's card

As today (`CANVAS:1622-1648`) with its first page (`firstPageOf`, `apps/webapp/src/lib/files/firstPage.ts`);
the export draws that first page too (L-2, §9.2).

### 8.6 The embed (`BoardView`) draws what the board draws

`WB/BoardView.svelte` keeps its connection and its words (`:40-61, 84-95`) and draws through
`stage/BoardSvg.svelte` with `isInteractive: false` and a fitted view: pictures, file cards with
their first page, every kind and every new member, heads at both ends, labels — the same
renderers as the board, so the embed can never draw less than the board (S-14). Pictures are
asked for with `media.resolve` as the board does (`CANVAS:874-876`).

### 8.7 An address pasted on the board

A pasted text that is only one Hubtask address — `hubtask:<kind>/<id>(#anchor)` (`parseAddress`,
`packages/editor/src/markdown.ts:60`) or this installation's own link to an entry, a page or a
board — becomes its card (the concept's §5.9; card kinds and members as `specification.md` §2 sets
them).

**What a card shows** is what `references:resolve` answers today, and nothing more: a page's card
its icon and title (`specification.md` §1.4); a board's card the board's glyph, its title and how
many objects it holds (`core/application/service/work/LinksWhiteboard.go:118-127`). A board's card
draws no picture of the board, and no frame's name: the resolver echoes the anchor and looks up no
frame (`core/application/service/work/Links.go:974-980`). No contract change is made for it.

**As H built it.** `cards.ts` holds the pure part: what a pasted text becomes (`cardOfPaste`, an
anchor kept for a board only; since J4, web addresses alone become web links by `webLinksOfPaste`), each kind's size (an entry 260 × 112, a page 260 × 52, a board
260 × 76), where a card leads, which connector joins two entry cards, the path a start entry's role
is read along and a card's title in its lines (`titleLines`). The board resolves every card by its
own kind, a hundred references a request (`links.ts`, `inChunks`), those in the opening view first
(`visibleFirst`, once the stage took its opening view); a change of the cards asks only for those
not asked yet (`AskedReferences`), and one that left and comes back is asked again. What was
resolved stays known across the requests and across *Back to now*, so a card never reads as
unavailable while it is asked again. A card has three states (`cardState`): resolved and visible
to the reader (its title), resolved and out of reach ("Not available to you"), not resolved yet
(its kind's glyph and quiet bars where its words will stand; "—" in the list and the words view).
A refused request is said by one message with *Try again*, which closes once its cards resolve or
the board is left; its cards stay without words, and an answer that arrives after the board was
left changes nothing. A read that fails on the network is answered from the device's copy, which
names what it does not hold as out of reach. A title is asked again only for an entry ticked on
the board: no event of the live changes reaches the board's cards (`references:resolve` is a read
nobody watches), so a title changed elsewhere shows when the board is opened again. A card's title
is measured with the board's one measurer, again once when the fonts arrive, broken between words
and a word wider than a line between graphemes, and cut with an ellipsis at the lines its kind
holds - an entry's two, a page's and a board's one -; the whole title is the card's `<title>`. A page's card draws its
icon (the page's own character where it has one) and title, a board's its glyph, title and count,
each with an open mark at its top end that leads to the page or to the board on its frame (since
J4, under a finger - a coarse pointer or a phone width - the mark is a link only where it stands at
least 24 px on the screen; smaller, a tap there chooses the card, and a double click or tap on any
card opens it, D-37); neither has a tick. A press on a card's key or open mark starts no gesture: the board's pointer capture
took the click, so the key opened nothing for a writer. Enter on a card's link that holds the
focus follows that link, never the card the board has chosen. *Insert* › *Seite oder Whiteboard*
opens a `Dialog` S: a radio of the kind, then the hub's pages (they come whole), each with its icon
and, as its hint, the page it stands under, narrowed by a search over their titles; or the hub's
boards (a page at a time) without the board itself, and for a board its frames, *Whole board*
first. *Einträge platzieren* is the board's own dialog: search answers, a checkbox each, the ticked
kept while the words change, each row with the entry's tile, key and status as search names them
and *Auf dem Board* where a card of it already stands (it may still be put); a failed search says
why with *Noch einmal versuchen*; its primary names the count; the cards land as one act's grid
(§8.1). Who is offered *Make it a dependency* is §11.6's note.

**As E.1 built it.** `media/place.ts` holds the pure placing: the kind of a file, a picture's box,
the grid of one act and a PDF's row. The grid is centred on the point, each box centred in its cell
(columns as wide as their widest box, rows as tall as their tallest). `media/uploads.svelte.ts`
holds the uploads, their placeholders and the PDF's queue; `chrome/MediaLayer.svelte` draws the
placeholders under the islands, as the objects are, at least 240 px wide so the name and *Cancel*
fit far out, with an indeterminate bar until the transport tells a share, and the PDF's small
menu; `chrome/DropOutline.svelte` draws the drop target over the islands. Decided in the build:

* **One act, one step.** The files of one drop, paste or choice are put together once each of
  their uploads has ended, so one undo takes the act back; a failed or cancelled upload holds
  nothing back, and a file tried again is put alone. §8.3's "the object is put in one step" stands
  for each object; a slow file keeps the act's finished placeholders standing, all sent, until it
  ends, and *Cancel* on one of them leaves that file out.
* **The whole frame takes the drop.** The board's frame takes `dragover` and `drop`, islands and
  pane included, so a file let go on the dock lands on the board instead of opening in the tab; a
  reader's drop is taken and puts nothing.
* **Nothing else is read again.** The uploads name no resource stale (`UploadOptions.invalidates`);
  the engine otherwise reads every watched resource again twice per file, and a PDF's pages were
  answered 429.
* **A PDF's row** starts at the top left of the slot the PDF had in its act's grid; a PDF that
  cannot be read is put as its card without asking.
* **Plain text** past the board's room or the words' bound puts nothing and says so, as a table's
  paste does (W-8).
* **"/" › *Whiteboard*** opens the dialog §12.5 names (`pages/BoardEmbedDialog.svelte`, size S): a
  radio list of the hub's boards, then a second of the chosen board's frames, *Whole board* first
  and chosen. The boards come a page at a time, *More boards* reading the next (`LoadMore`). The
  frames are read from the chosen board's saved objects (`GET /whiteboards/{id}`): no lighter read
  names a board's frames - `references:resolve` echoes an anchor and looks none up. Tab passes once
  out of the dialog after its last control and the next Tab is back on its first, as in every
  `Dialog` (the board's template dialog does the same): the native modal (`showModal`) lets the
  focus leave the document there, and nothing of the page behind it takes the focus.

---

## 9. Import and export on the screen

### 9.1 The import dialog

`chrome/ImportDialog.svelte`, a `Dialog` of size L, opened from *Insert* › *Import…*, from the
board-making sheet (§12.1) and from the home.

| State | Shows | Events → next |
|---|---|---|
| `source` | tiles (`ChoiceCards` with pictures, §11.1) for a file and for each tool people leave; a tool without an open format shows the honest way (which export to take there, what arrives) | choose a tile → `file`; Cancel → closed |
| `file` | `UploadField` (`variant="target"`), the kinds it reads | a file → `converting`; pictures or a PDF → closed, handed to the board's placing (below) |
| `converting` | the upload's `ProgressBar`, then *Reading…* | done → `preview`; refused → `failed` |
| `preview` | the objects drawn small (`BoardSvg`, `isInteractive: false`), their number by kind, the report's three groups with counts and sentences, a choice where the kind asks one (*a table*, *one note per row* or *one note per cell*; *this board or a new one*) | *Put on the board* or *Make the board* → `done`; Back → `file` |
| `failed` | the reason (`renderProblem`), *Choose another file* | → `file` |
| `done` | closes; the board opens or stays, fitted to what came in; the report stays in the import pane until closed | — |

The upload and the conversion are called as `specification.md` §4 sets them; the client sends the
file's bytes once and gets objects and a report back. A file that holds more than a board holds is
not cut: the preview says the number and offers no *Put*.

**Pictures and a PDF are not converted by the server.** The dialog recognises them by their type
as §8.2 does and hands the `File`s to the board's own placing: pictures as §8.2 and §8.3 put them,
a PDF through §8.4's small menu (*As its card* / *As its pages*). On *New whiteboard* the board is
made empty first and the files are then placed on it. `convertWhiteboardFile` is not called for
them; its answer for a picture or a PDF serves the doors without a screen.

**Putting on the open board** is one command: the objects get new identifiers (`paste`,
`PKG/clipboard.ts:82`), are centred on §8.1's point, their uploads are placed (`placeCarried`,
`apps/webapp/src/lib/data/whiteboards.ts:56-60`) before they are put, and they are put with
`addAll` in one step that *Undo* takes back.

**As F-3 built it.** `import/flow.ts` holds the states and what moves between them (`ImportFlow`,
unit-tested), `chrome/dialogs/ImportDialog.svelte` draws them beside the other dialogs,
`chrome/ImportReport.svelte` the report's three parts and `chrome/ImportPreview.svelte` the objects
drawn small; the pane's part is `chrome/panes/ImportPane.svelte`.

* **Where it opens.** *Insert* › *Import …* on a writer's board, at every width, and its palette row.
  The board-making sheet (§12.1) and the home are stage I's screens; they open this dialog when
  they are built. A reader's dock has no *Insert*.
* **The steps** are the design system's `StepBar` (*Source*, *File*, *Preview*, *Done*). The first
  step takes a file at once, or a tile and *Next*: `ChoiceCards` in two groups, the six files
  Hubtask reads (its own, Excalidraw, draw.io, tldraw, JSON Canvas, an outline, each with its
  endings and what arrives; `import/flow.ts`, `FORMAT_TILES`) and the three tools without an open
  file; `file` says the chosen tile's way above the `UploadField`. The reading draws the file in a
  framed row above the upload's bar; the preview's chips say the kind recognised and the counts by
  kind (`import/kinds.ts`) above the choices; values ask *a table*, *one note per row* or *one note
  per cell* as a `Radio`. The preview's primary is *Bring in N objects*, and for a new board *Make
  the whiteboard* (the table above: *Put on the board*, *Make the board*; `build-plan.md` §10).
  Below `medium` the dialog is the whole screen without a foot, so the
  step's way back (*Back*, *Cancel*, *Choose another file*) stands in its body, with "Nothing is
  made until you bring it in" in the preview, and the primary is short (*Bring in*, *Make board*,
  *Try again*, *As notes*), so that the bar's title keeps one line in German too. *Back* in `file`
  returns to the sources; the reading's row has ✕, which cancels as *Cancel* does; the amount sent
  is the bar's live value (the `ProgressBar`'s polite `valueLabel`; it sets no `aria-valuetext`,
  `build-plan.md` §11); the reading's start, a re-read's too, and the preview's arrival are said
  by the page's announcer, and the reading's words stand beside its bar as plain text, no second
  live region.
  The file is uploaded without a claimed type, but for an SVG, which is passed through as a picture
  and stored as what it claims. The file is uploaded once as an `IMPORT` upload and converted
  without `whiteboard_id`: the room of this board is judged on the screen (objects and files against
  the capabilities' `limits`), and the pictures a file carried are placed by `placeCarried` before
  the objects are put. A CSV or TSV is read again from the same upload when *One note per row* or
  *One note per cell* is chosen; values past a table's bounds
  (`whiteboards.convert_table_too_large`) are refused with *Read as one note per row*, which reads
  the same upload again, and a re-read the server refuses keeps the preview it would have replaced
  and says the refusal there; a re-read cancelled (*Cancel*, ✕) lets the upload and that preview go,
  as any cancelled reading does, and returns to the file. A file the scanner still holds is said so
  before it is converted; a failed read of its state is said as the failure it is. The counts are
  said in scene import's order of kinds (`reportOf`), and a report row's `sources` stand after its
  sentence in the subtle tone.
* **Bringing in** puts the objects with new identifiers where things land, stepping aside as an act
  does, as one undo step (`putAll` between two `stopCapturing`), opens the pane, fits the view to
  them at most at their own size, in the room the pane leaves: above a phone's sheet, and beside a
  pane, never under it nor under the import's toast; on a tablet a large import is then small
  enough that its words are drawn as bars until one zooms in; never under the title islands; the
  margin around it is at most a quarter of the room's smaller side (`store/reveal.ts`, `fitShown`; a board's opening fit beside a pane it opens with is the same),
  and says it in a toast with *Undo*, and the pictures it could not place in a second, but on a
  phone, where the sheet says both. The board's count of files rises with each picture placed, as
  the server counts it, before the objects are put (`bringIn`). *A new whiteboard* makes a board of
  the objects in this board's hub, named by the file's title or its name, places its pictures and
  opens it with the report in its pane and, at its first opening, the same toast, whose *Undo* there
  is *Take back*: its action carries the pane's word (*Zurücknehmen*), since it takes the import off,
  which the board's undo afterwards brings back; Ctrl+Z does not press it.
* **The pane** keeps the report until its own pane is closed: another pane opened over it gives way
  to it again when it closes. A new board's report waits for it in the tab's session storage under
  the account that brought the file in (`import/imported.ts`), shown to that account only and
  removed at sign-out; a file brought onto an open board is kept there too, replacing the one
  before, so a page load shows the latest. At a page load the board may stand before the account is
  read: the account last signed in on this device (`platform.lastAccount()`) stands for it. Its
  *Take back* (German *Zurücknehmen*, apart from *Undo*) takes the import's objects still on the
  board off as one step, which the board's undo brings back; with none of them left it is
  unavailable and the pane says so, and the put's toast leaves once the import is taken back or
  undone.
* **A file past what a board holds** (`whiteboards.convert_too_many_elements`) is said as the
  scene's refusal: the dialog's title "This file is too large for a whiteboard", the number it
  makes and the number a board holds, and the hint to split it; *Choose another file* and *Close*.
* **Words.** Every report code and every kind has its sentence in both languages; a code this
  build does not know is counted in a sentence of its own, never dropped. A refusal's counts are
  written as the reader's locale writes numbers (`problem.ts`, `IN_COUNTS`);
  `whiteboards.convert_too_large` names no number, since its `maximum` is bytes for one bound and a
  count for another (`build-plan.md` §11).

### 9.2 Pictures in every export (#1921)

`export/pictures.ts`:

```ts
export async function pictureBytes(elements: readonly Element[], options?: { withFiles?: boolean }): Promise<Pictures>;
```

For each picture and each file card with a first page: `media.downloadUrl(id, Date.now())`, then
`engine.receive({ url, timeoutMs: transferTimeoutFor(size) })`, then `FileReader.readAsDataURL`
— the bytes in their own encoding (a JPEG stays a JPEG). Four at a time. Any failure puts the id in
`unread`. The export then draws each unread picture as its place and name **and** says so in the
export pane, and in a toast where the pane was closed meanwhile (the open pane already says it, and
a toast would cover its foot): "2 pictures could not be included: photo.jpg, plan.png"
(`app.whiteboards.export_pictures_unread`), with the reason where it may be the storage's
("the storage did not release them, or the connection failed").

**L-2, as acceptance:** an export holds the pictures, the first page of a PDF's card, the makers'
names at the foot of the notes, the marker in the colour the screen draws (the label's `fg`, at the
marker's opacity), frames drawn as the screen draws them (fill and line, not dashed), cards as
the board draws them, without their open mark, the tick's empty box and their press areas, and the
objects in the screen's order (§3.3), pins, votes and handles left out.

### 9.3 Options

The export pane offers: *What* — the whole board, the chosen frame, the selection, every frame;
*Scale* — 1, 2, 4; *Background* — light, dark, none. Dark draws with `values.dark`
(`apps/webapp/AGENTS.md`: values for what a custom property cannot reach), none leaves out the
paper (a PNG then has a transparent background; a PDF, which holds a JPEG, is white). The choices
are kept on the device (`localStorage`, `hubtask.board.export`). A package and the notes hold no
picture: for them the scale and the background are offered with that reason and choose nothing.

### 9.4 PDF with a page per frame

`pdfOfPages(pages, title)` extends `PKG/pdf.ts`: a `/Pages` with `n` kids; per page a page object,
an image XObject (DCTDecode, the JPEG passed through) and its content stream; the cross-reference
table grows to `3 + 3n` objects; the title stays UTF-16BE (`pdf.ts:62-67`). *Every frame* makes one
page per frame in slide order (§10.3), each the frame's picture at the chosen scale; otherwise one
page as today.

### 9.5 SVG, notes as values, the native package

* **SVG** carries the board it was drawn from: the native document of the drawn part in a
  `<metadata>` element, as `specification.md` §2 sets it, so an import reads it back.
* **Notes as values** (`notesCsv`): a rendering of the native export, like the pictures, made on
  the screen from the document `exportWhiteboard` answers, so its facts are those every door reads
  (`specification.md` §4.5). RFC 4180, UTF-8 with a byte-order mark (a spreadsheet then reads the
  umlauts), three columns: words (plain, the Markdown's marks removed), colour (its word in the
  reader's language), frame (the first frame holding it, `boardInWords`'s rule,
  `apps/webapp/src/lib/data/whiteboards.ts:91-112`). No author: the saved scene stores none
  (`PKG/scene.ts:80-85`). A field that starts with `=`, `+`, `-`, `@`, a tab or a carriage return
  gets an apostrophe before it, the usual guard against formula injection: a spreadsheet shows the
  words and computes nothing. A field that is only a signed number (`-5`, `+3,5`, `-1.200,50`) keeps
  its sign bare: it computes nothing. A reader other than a spreadsheet sees the apostrophe as part
  of the words.
* **The native package** (`zipStore`): a zip written by hand — local file headers, the central
  directory and its end record, **stored** (no compression; pictures are compressed already), CRC-32
  by the table method, UTF-8 names (general purpose flag bit 11), no ZIP64: a package past 4 GiB is
  refused with a sentence. Its layout (the document's name, the pictures' folder and names) is as
  `specification.md` §2 sets it. The document comes from the server's export; the pictures' bytes
  from §9.2.

### 9.6 Copy as picture

`navigator.clipboard.write([new ClipboardItem({ 'image/png': pngPromise })])` inside the person's
press (the promise form keeps the press's activation while the PNG is drawn). Where the API is
missing or refuses, a toast says it could not copy and offers *Save as PNG*. Copying keeps no
choice: the format the device kept stays.

**As E.2 built it.** `export/exports.ts` makes every file, `export/choice.svelte.ts` holds the
pane's choice for its body (`chrome/panes/ExportPane.svelte`) and its foot (`CanvasPane`'s `foot`),
`export/pictures.ts` reads the bytes and `export/faces.ts` holds the faces.

* **The bytes** are read by `pictureBytes(elements, { withFiles })`, which answers the pictures'
  `data:` addresses, each PDF card's first page (`FirstPage` keeps its `Blob` beside its `blob:`
  address), the files' `Blob`s for the package, the uploads it could not read and whether the
  storage may have refused: a read that reached no answer while the device is online. A page cannot
  tell that refusal from a network that failed on the way, and the sentence names both. A picture's
  type is its upload's `content_type` where the record has one, not the type the storage answered.
  A PDF card's first page that the screen would draw (up to `PREVIEWED_PDF`) and the export cannot
  read is in `pagesUnread`, and so is a file card whose record cannot be read; `firstPageOf` keeps a
  failure for the screen, which does not ask again, and the export asks again (`isRetry`). The
  message names a picture as drawn as its place and name, and such a file as read without its
  first page, its card standing. With `withFiles` (the package) the first pages are not read: the
  package draws none.
* **The faces** are the board family's Latin and Latin Extended faces, upright and italic, written
  into a module the export loads on its first use (about 215 KB); the italic ones go into a picture
  only where a run is italic. Words of another script fall back to a face the opener has, so every
  run is drawn to its measured width (`textLength`): a bold run in such a face still ends where its
  next word starts. Where the module cannot be loaded - a page that went offline before its first
  export - the picture is saved without the faces and the pane says so
  (`app.whiteboards.export_faces_left`).
* **The options.** One `Exporting` (`export/choice.svelte.ts`) holds the choice as long as the pane
  is open. Whether an export runs and what the latest one could not carry are the board's: a pane
  closed during an export and opened again before it ends is busy with it and says what it could not
  carry (no toast then, the pane being open).
  *What* starts at the chosen frame, the selection of several or the board, and follows the choice
  on the board; a part picked in the pane holds until the board's choice changes. A part is offered
  only where there is one, its reason written in the list's option. *Every frame* is the frames and
  what they hold, as one picture for PNG, SVG and the clipboard, a page each for PDF, and narrowed to
  those objects for the package and the notes. The format, the scale and the background are kept
  (`hubtask.board.export`) by an export, not by a copy, and stand while the board's choice changes.
  While an export runs, its button is busy (the design system's busy `Button`: the spinner, its
  label kept, *Exporting …* read) and *Copy as picture* waits with its reason; a second press starts
  nothing. *Save as PNG* in the toast of a refused copy runs as the pane's export does, busy
  meanwhile, and keeps no choice. A PDF on no background is white; on dark, the dark paper. The formats are `ChoiceCards`
  of `size="sm"`, rows as the scene draws them.
* **How large a picture can be drawn.** A PNG, a PDF's page and the clipboard's picture are drawn on
  a canvas; Chromium's holds a side of at most 65,535 pixels and 16,384 × 16,384 pixels in all
  (measured on Chromium 159 headless, the only engine installed here; Firefox and WebKit were not
  measured). `export/size.ts` checks every picture's size before anything is read or drawn; past
  it, a sentence names the largest smaller scale that fits, or else a frame or the chosen objects for
  the board and every frame and fewer objects for a frame or a selection, and, for an export, the
  SVG, which is not drawn on a canvas and is saved at any scale; a copy is offered no SVG. With the
  check taken out, Chromium past its bound draws nothing and `toBlob` answers no file, so the export
  says it could not make the picture and saves nothing; whether Firefox and WebKit refuse alike or
  answer an empty picture is not known.
* **The SVG's board** is the drawn part of the live document's saved scene (`model.scene()`), not
  a second call to `exportWhiteboard`: the picture and the board it carries are one state, offline
  too. A PDF card's first page carries no `data-hubtask-id`: that names an IMAGE, whose bytes an
  import takes (`specification.md` §2.9). Every text and attribute leaves out what XML 1.0 does not
  allow (control characters, U+FFFE, U+FFFF, a lone surrogate), so the picture stays a document.
* **The package** writes `hubtask-board.json` stored, like the files (`specification.md` §2.9 asks
  DEFLATE for it; `archive/zip` reads either). A file whose bytes could not be read is named in the message and left out of `files`,
  so an import draws its place.
* **The package and the notes ask the server**, so a writer's drawing not yet saved is saved first,
  through the board's own save (`store.save()`, bounded by the engine's request deadline): a refused
  save leaves the board's save state, its note and its reason as any failed save does, and counts
  as one. Nothing is exported then, and the sentence carries the save's reason
  (`app.whiteboards.export_unsaved`). A reader, a board not live and a board with nothing unsaved
  ask no save.
* **The notes as values** are the STICKY objects of the native export in reading order, their
  words as the board reads them (`plainOf` with the chips' names), the colour's word and the first
  frame that holds them in reading order on the whole document the server answered, so a chosen
  note keeps its frame (`notesOf`). `notesCsv` takes the head row in the reader's language.
* A note's link is drawn as the screen draws it - underlined in the link's colour - and is no link
  in the SVG or the PDF; the notes as values carry its words, not its address. §9.2 and §9.5 ask
  for neither.
* The export pane is not offered on a phone, as before (scene export).

---

## 10. Sessions

### 10.1 The pane and the bar

*Session* in the top right opens the session pane: timer, vote, private mode, *Bring everyone to
me*. It is drawn for whoever may write the board; a reader has no *Session* (§11.6). What runs stands in the `SessionBar` at the top centre for everyone (W-5), level with the
islands where it clears them (`WB/islands.ts:9-12`, kept).

### 10.2 Votes shown at the end, and private mode

**Votes shown at the end** (`voting.shownAtEnd`):

| While the vote | Each client draws |
|---|---|
| runs, shown at the end | on each object, only **my** votes' count; in the bar "12 people voted · 2 of 5 left" |
| runs, shown live (switched off at the start) | every object's count, as today (`CANVAS:1713-1718`) |
| has ended | every object's count and the results list (as today) |

**Giving a vote**, with every pointer and by key. Today a writer votes on the chosen object with
the session sheet's *Vote* and *Take back* (`CANVAS:2132-2137`), and with V (`CANVAS:697`). While a
vote runs:

| Way | Act |
|---|---|
| tap or click an object | chooses it, as at any time |
| the chosen object's bar | starts with *Vote* (＋, `vote.give`) and, where the person has votes on it, *Take back* (−, `vote.take`); *Vote* carries the reason "no votes left" when none are left |
| + / − on the chosen object | the same two acts (§11.4) |
| the object's vote mark | shows the person's own count while the votes are shown at the end, everyone's count otherwise |

Whoever may write the board votes, as today; a reader sees the session bar and the results.

The votes are in the live document every participant holds; the pane says so in one sentence.

**Private mode** (`private.on`):

* **What is covered:** every STICKY, SHAPE and TEXT put while private mode is on gets `covered`
  (live only, §3.1) in the same transaction that puts it. A covered object's words are drawn only on
  the device whose account is its maker (`by`); everyone else sees the object, its colour and size,
  with its words drawn as bars (§4.7) and the mark `eye-off`. The list view, *Find on the board*, the
  embed and every export of a person who is not the maker cover them too. On the maker's own
  screen, a covered object's foot says *Covered for others* with the mark `eye-off` (D-25).
* **Who:** whoever may write the board switches it on and off; the people who may only read see it
  covered like everyone else, and are told when it starts as a writer is.
* **Reveal:** one command removes `covered` from every object and deletes `private`, in one
  transaction everyone sees at once.
* **New joiners** see covered objects covered; their own new notes are covered while it is on.
* **The honest sentence** in the pane, and behind the session bar's info mark *What covering
  means* for everyone on the board, readers included: "The words are in the whiteboard's document on
  every participant's device and in its saved copy. Covering is a courtesy of the screen, not a
  secret." (`app.whiteboards.private_honest`)

### 10.3 Presenting

* **Order:** frames by `slide`, then the frames without one in reading order
  (`WB/list.ts:20-30`). The frames pane writes `slide` when a row is dragged, when *Move up* or
  *Move down* in a row's ⋯ is chosen, and when Alt+↑ or Alt+↓ is pressed on the focused row, the
  sidebar's keys (`docs/design/design-system.md:1914`). Inside the pane Alt with the arrows
  resizes nothing, so the keys mean one thing there (WCAG 2.5.7).
* **Full screen:** `stage.requestFullscreen()`; where it is missing or refused (a phone's browser
  without element full screen), the chrome is hidden in the page and the board fills the window.
  Leaving full screen by the browser (`fullscreenchange`) ends presenting.
* **Keys:** → , Space, Page Down next; ←, Page Up previous; Home, End; Escape ends. A counter "3 / 12"
  stands at the foot, with previous and next as buttons.
* **Each frame** is fitted with the glide of the `reorder` motion role, none under reduced motion;
  `presenting.frame` is sent in awareness.
* **The others** see the presenter first in the island of who is here, ringed in their colour with
  the presentation glyph, and "presents" with *Follow* in its list; each device says "{name}
  presents." once (D-21).
* **A follow begun while somebody presents** ends when the presentation ends, and says "{name}
  stopped presenting, so you no longer follow."; one begun otherwise goes on. A follow of a person
  who left ends with "{name} left the whiteboard, so you no longer follow." While this device's own
  connection is away the follow is held and nothing is said (UC-CNV-05 check 3).

### 10.4 Bring everyone to me

The act sets `summon: { seq: seq + 1 }` in the caller's awareness. Every other client that sees a
writer's `summon.seq` rise starts following that writer (today's following, `WB/peers.ts:39-46`)
and says "You follow Ada" with *Stop*. A participant leaves by moving their board or pressing *Stop*
(today's rule, `CANVAS:449, 629`). A reader can be brought; only a writer brings: the relay's stamp
of `writes` decides who is one (§3.7).

### 10.5 The trail

While presenting, the presenter's pointer positions of the last 600 ms (at most 24) go out as
`trail`; every client draws them as a solid line from old to new, thin where old and wide where
new, in the presenter's colour (`peerColour`); under reduced motion it is the last point only.

**As J3 built it.** The line runs from 2 screen pixels (`--sp-025`) at the oldest segment to 6
(`--sp-050` + `--sp-025`) at the newest, with round ends; the point's radius is 6
(`stage/render/Trail.svelte`, `trail.ts`). It was faded by age before D-26 (`build-plan.md` §10).

### 10.6 The timer's sound

At the end of a running timer, every client that has not muted it plays three short tones through
WebAudio: one `AudioContext`, made or resumed on the person's first press on the board (the
browsers' rule on sound without a gesture), an `OscillatorNode` at a fixed pitch with a gain
envelope; no sound file. Its lengths come from a token (§16, O-5). *Mute* in the session pane is
kept on the device (`localStorage`, `hubtask.board.timer-sound`).

**As J3 built it.** The tones are put on the `AudioContext`'s clock when the timer starts or
changes, and again at most once a minute while the board is seen, so that a hidden tab rings on
time (D-23, `TimerSound.schedule` in `store/sound.ts`); a pause, a minute more, a stop and muting
take them back. Where that clock does not run (no press yet, a phone's interrupted sound), the end
plays them when the page next sees it (`playUnlessScheduled`).

**As G built it.** The pane is `chrome/panes/SessionPane.svelte`, the bar the design system's
`SessionBar` drawn by `chrome/SessionStrip.svelte`; the vote's state, private mode and the sound
are `store/sessionstate.svelte.ts`, presenting `store/presenting.svelte.ts` with its keys and glide
in `store/present.ts`, *Bring everyone to me* and the trail `store/presence.svelte.ts` with
`peers.ts`. "12 people voted" counts against the writers here, this person among them, never
fewer than have voted (`eligibleVoters`). While a vote runs its *show at the end* and *anonymous*
stand in the pane as switches that cannot change, with the reason. A covered object's words open
in no field but its maker's; the list view and the embed's words say "Covered" in their place; the picture exports draw them as the screen does, a bar per line (§4.7) and `eye-off` with "Covered" at the foot, without the maker's name
(`toSvg`'s `covered`, `packages/whiteboard/src/svg.ts`; D-24). On the board a duplicate or an Alt-drag copy by someone else keeps the words,
covered for the same people and made by the same person; the clipboard, the package, an SVG's carried
board and the CSV leave another person's covered objects out and say so once, in a toast of the
information tone, a copy's sentence asking to copy again after *Reveal*, an export's to export
again; *Task from it* leaves a covered note out and its dialog says how many in a line; the maker's
own covered objects go along with their words. A covered note's bar offers no bold, italic, list or alignment to whom it is covered. The
saved scene carries each covered object's maker (`covered_by`), so whatever draws it before the
live document covers it too, and a board seeded from it keeps its covers and private mode. Whether
a writer seeds is decided by the server's hand-out, not by what this device holds: where the
server handed out nothing (`LiveDocument.handedEmpty`), the saved scene, its covers and private
mode are seeded beside what this device holds before the answer - only changes kept unsent from
an earlier visit, since a writer changes nothing before it (§3.3) - which stay on top with their
own cover (`Board.seed`, `besideOwn`); where it handed out anything, nothing is seeded. A
version brought back while private mode is on is covered as its scene says (`covered_by`), an
object it names without one uncovered; with private mode off it brings back no cover. *Reveal* is
nobody's to undo, and a cover counts only while private mode is on; starting private mode takes
off any cover an undo brought back since, and nobody undoes that either. Until the person's account is known every covered object is
covered, the person's own too. What the person puts meanwhile is made by the account last signed
in on the device, so the saved scene names its maker at once; on a device that knows none, it is
put without a maker and named the person's own once the account answers, in a change nobody's
undo tracks (`Board.claim`). A page that is left - reloaded, closed, navigated away - removes its
awareness state as a clean leave does (§3.5), at `pagehide`, so the others neither list it nor count
it among the writers until the awareness timeout; a page back from the browser's cache sets it again. *Reveal* keeps no name, so the
toast says "Revealed. Every note shows its words." without one. It is never read from the document,
whose log handed out at opening replays every earlier *Reveal*. The person who reveals - by the
bar's *Reveal* or by switching the pane's switch off - is told by their act; the others through
that person's awareness, `reveal: { seq }` raised on the act, as *Bring everyone to me* is called
(§10.4): a device says it once it sees a writer's count rise, a device that opens the board later
notes the count it first sees and says nothing, and a count seen again after a gap says nothing
either (`peers.ts`, `revealer`); a device that opens the board hears from everyone present within
a round trip (§3.7), so a *Reveal* made right after its opening reaches it too - unless the relay
dropped an answer, as it can with more people opening at once than it holds messages for; that
device may then first hear the revealer with the *Reveal* already counted, and says nothing. Before the live document arrives
the bar and the pane show private mode as the saved scene says - a cover in it means private mode
is on: the bar's part without *Reveal*, the pane's switch on and unavailable with *Connecting…*
written under it. A vote and a timer are in the live document alone, so neither shows before it. The trail goes out with the cursor,
in one awareness message with the view, starts again at each frame and goes once more, emptied,
when the pointer has rested 600 ms, so no trail stays behind; another
client's trail is read only as at most 48 numbers in pairs. The sound's `AudioContext` is made or
resumed at any press or key inside the board's frame, its islands and pane included. Where the
session bar's one row is wider than the room it stands in - beside an open pane at a tablet's
width, or on a phone - its parts stand one under another; whether it stands level with the islands
is judged by the one row. On a phone it stands across the width under the frames pager and the
island of who is here, as it clears neither, and *You follow …* stands under it. The frames pager ends before that
island; where its room would cut the frame's name below `sp-600`, about the width the scene's
"Retro" takes, the pager draws the glyph and "1 of 4" alone and keeps the name as its accessible
name and title. A vote mark is drawn over every object, so a neighbour does not cover it; while its object is
chosen it stands above the top side and past the corner's grip, beyond the reach of a small box's
grip, where no grip, the turn or a quick handle stands. A reader whose board has no writer present
reads "0 voted" rather than "0 of 0". *Present*
stands in the top-right island for everyone, as an icon at the tablet's widths and not on a phone
(scene present: a phone follows, it does not present), in the palette, and as *Present from here*
in a frame's ⋯ and at the frames pane's foot; on a board without frames it is unavailable with
its reason. Presenting fits each frame with a margin of `sp-1000` and veils the rest of the board
in the canvas's colour (scene present). It starts with the focus on › wearing the keyboard's ring, whatever started it, and a pointer's
click on ‹ or › leaves it there, so the space bar steps forward; a focus moved by Tab stays where the person put it; while it runs no other key of
the board or the app acts; a frame added, removed or moved elsewhere leaves the frame shown in
view, the shown frame removed shows the next one in its place, and presenting ends with the last; at its end the board stands where it stood before. *You follow …* names the first name, and a
call leaves a field, a dialog or a menu its focus; *Stop* gives the focus back where it stood, else
to the board. The results are cleared in the pane; the bar names
a tie as the number of notes that share the most votes.

**As Z1 built it** (`build-plan.md` §10): a version that names covered objects brings them back
covered by their makers, and private mode is on again where a *Reveal* ended it, as a seed of the
same saved scene turns it on (`Board.replace`). The version's words may be ones their maker
changed or removed before the *Reveal*, which nobody else saw; whoever may write reveals them
again. Only *Reveal* ends private mode and takes a cover off: no undo or redo ends it, and a
board's history holds nothing of the session's map. A restore, an undo or a redo that puts an
object carrying a cover on the board while private mode is off switches it on in the same change,
so no device draws those words uncovered. The person who acted reads "Private mode is on: …" after
the act's own sentence, or alone after a switch by hand. Every other writer's device reads it in a
message of its own when private mode goes on there after the server's hand-out, whatever switched
it on (the switch, a restore, an undo or a redo; `SessionState.changed`, told by
`Facilitation.observe` whether the change was its own), and a "Revealed" message still standing
closes on every device. The hand-out at opening replays the board's log and says nothing. Its end
is the server's `102` (`LiveDocument.isHandedOut`), which every connection is sent, a reader's
too, so a reader is told as a writer is, and is shown private mode by the session bar at opening
and later. `restore` carries no more than §3.7 says. Nothing is said
where private mode was on. This changes what G built: a cover an undo brings back counts, where
G's note above says a cover counts only while private mode is on. Starting private mode by hand
still takes off a cover that counts for nothing: one on a note put, or brought back by an undo, a
redo or a restore, on a device that had not yet received another person's *Reveal*. That device
saw private mode on and switched nothing on, so after the merge the note carries a cover while
private mode is off, and its words show to everyone (`build-plan.md` §11).
The cost: after the undo of a restore that switched private mode on, private mode stays on until
someone presses *Reveal*; and such a note put offline, read by everyone since, is covered again
when an undo brings it back after a removal (`build-plan.md` §10, §11).

**As D-43 built it** (`decisions.md` D-43). A template saved from the board is one more way out
that leaves another person's covered objects out, beside the clipboard, the package, an SVG's
carried board and the CSV. The server does it (`Scene.Uncovered` in `CreateWhiteboardTemplate`),
so every door does; *Save as template* draws its picture without them (`leftOut`) and says in a
line how many are left out. The maker's own covered objects go along with their words, and no
cover is kept, so a board made from the template does not start in private mode.

---

## 11. Chrome and the design system

### 11.1 Components to add or extend

Each is its own design-system task with a story (`packages/design-system/AGENTS.md`), built
before the board uses it, in wave 7 (`docs/design/design-system.md` §4).

| Component | Props and slots | States, keys | Accessibility | Story | Removes (design.md §1.13) |
|---|---|---|---|---|---|
| `Dock` (new, on `FloatingBar` + `Toolbar`) | `label`; `groups: { id, label, tools: { id, label, icon, keys, isPressed, isHeld, detail } [] }[]`; `onpick(id, how: 'once' | 'hold' | 'keyboard')`; `end` snippet (*Insert*); `fan` snippet over a tool | one tab stop, arrows inside; a double click holds; the held dot | `role="toolbar"`, each tool `aria-pressed`, `aria-keyshortcuts`; the key is **not** in the name; its tooltip names the tool, what it does in a few words and its key; whether the letter is also drawn on the tool, and where, is the `dock` scene's | `Dock` with groups, held, a fan, compact | 1, 6, 8 (the pressed look is the mockups') |
| `CanvasIsland` (new) | `corner: 'top-start' | 'top-end' | 'bottom-start' | 'bottom-end' | 'top-center'`; `label`; children | — | `role="group"` with its label | four corners and the centre over a canvas | 3 (no `z-index` at a call site) |
| `SessionBar` (new, on `CanvasIsland` top-center) | `timer?`, `vote?` snippets; `isBelow` | — | `role="group"`, the clock `role="timer"` | running, paused, vote | — |
| `FloatingToolbar` (extend) | + `items` overflow: an `overflow` snippet drawn as ⋯ `Menu`; + `room?: HTMLElement` — the element whose box the bar must stay inside (its containing block) | hides while a gesture runs (`isHidden`), comes back with the `attach` role | Tab from the focused object enters it, Escape returns | above, flipped below, with overflow | 9 |
| `Tooltip` (extend) | + `keys?: readonly string[]`, drawn as `Kbd sm isOnFill` after the words | — | the keys also as the control's `aria-keyshortcuts` (the caller's) | a tool with its key | 6 |
| `MenuItem` (extend, `overlay.ts:67-80`) | + `shortcut?: readonly string[]`, drawn as `Kbd sm` at the item's end | — | `aria-keyshortcuts` on the item | a menu with keys | 6 |
| `ContextMenu` (new, shares `overlay.ts` with `Menu`) | `label`, `items`, `point: { x, y }` (viewport), `isOpen`, `onselect`, `onClose` | arrows, Home, End, type-ahead, Escape | `role="menu"` at a `rectAnchor` of a zero box at the point | at a point near each edge | — |
| `ChoiceCards` (extend, #1910) | + `picture?: Snippet<[value: string]>`, drawn in a picture region at the tile's top in `layout="grid"` | — | the picture is `aria-hidden`; the tile's name and summary carry it | a gallery of board templates | — (and `design-system.md:275-277, 491` lose the exception) |
| `SwatchGroup` (new) | `label`, `value`, `options: { value, label, token | 'paper' | 'none' }[]`, `onchange` | arrows walk and choose | a radio group; each swatch a **24 px** target (44 coarse) with the colour inside, chosen = ring plus tick glyph; named by its colour's word (`app.colour.*`) | ten labels, paper, none | 5, 10 (a `data-token` the stylesheet selects, no inline style) |
| `CanvasPane` (new) | `title`, `icon?` (the glyph before the heading), `closeLabel`, `isOpen`, `onClose`, children, `actions` | Escape closes, focus to the heading on open and back to the opener on close | `role="complementary"` with its heading; below `medium` it is a sheet from the foot with its grabber, which `CanvasPane` draws itself rather than through `Sheet`: `Sheet` is modal, and the board beside the pane stays live | each pane kind, phone | 4 |
| `HandleSet` (new, SVG) | `box` (screen px), `rotation`, `handles: ('corners' | 'sides' | 'rotate' | 'quick')[]`, events per handle | — | handles are pointer marks; their keyboard way is Alt+arrows and the object's menu (2.5.7) | a turned box | — |
| `ViewSwitcher` (use) | *Surface | List*, the task kinds | — | — | exists | 2 |
| `Kbd`, `Popover`, `Dialog`, `Sheet`, `UploadField`, `ProgressBar`, `Toolbar`, `HelpTip` | used as they are | | | | 11 (the map gets a focusable button and arrows), 12 (the saving state as glyph and word), 13 (the touch hint is a `CanvasIsland`) |

### 11.2 Where the selection bar stands (L-7)

* The bar is a `FloatingToolbar` anchored to the selection's screen box through `rectAnchor`
  (`packages/design-system/src/anchor.ts:559`), never by script pixels (today `CANVAS:1781-1785`).
* Its **room** is an element laid over the stage between the top islands' band and the dock's band
  (the islands' heights are tokens: `--density-control-md-min` plus `--sp-200`, as
  `CANVAS:2412, 2445` use them). Anchor positioning flips and shifts the bar inside that room, so it
  never covers an island or the dock. The object's menu and the small menu at a line's free end
  (`ContextMenu`) stay inside the same room: opened lower or further along than it holds, they
  move up and back, and one taller than the room scrolls inside it (`pointWithin`).
* The box it anchors to is the selection's box **with a chosen frame's name included**, so the bar
  never covers that name; for a selection taller than the room, the box is clipped to the room and
  the bar stands at the room's top.
* It hides while a gesture runs and while the field is open (today `CANVAS:1402-1404`), and comes
  back with the `attach` role.
* **One row:** the registry's items in order; below `expanded` width the items marked
  `isFolded: 'narrow'` move into ⋯; on a phone the bar stands at the foot above the dock
  (the build's *Properties*, `CANVAS:2074-2076`, kept).
* ***Task from it*** opens a `Dialog` of size S (G6: a dialog creates): the collection as a
  `Select`, the entry type as a `Select` when there are more than four, as `Radio` when four or
  fewer, the notes' count, *Make the task* / *Make 3 tasks*. With 22 entry types it is one select
  and fits every width (L-7).

### 11.3 The bar's contents, as data

`bars.ts` holds the concept's §6.3 as a registry of command ids; the bar draws what `applies`.

```ts
export const BARS: Record<BarKind, readonly (CommandId | '|' )[]> = {
  STICKY: ['colour', 'text.size', 'text.bold', 'text.italic', 'text.list', 'text.align', '|', 'comment', 'lock', 'task.make', 'more'],
  SHAPE: ['shape.outline', 'shape.fill', 'line.style', 'text.size', 'text.bold', 'text.italic', 'text.align', '|', 'comment', 'lock', 'task.make', 'more'],
  TEXT: ['text.size', 'text.bold', 'text.italic', 'text.list', 'text.align', 'colour', '|', 'comment', 'lock', 'more'],
  CONNECTOR: ['line.style', 'connector.route', 'connector.head.start', 'connector.head.end', 'connector.label', '|', 'comment', 'lock', 'more'],
  FRAME: ['colour', 'line.style', 'task.make', '|', 'comment', 'lock', 'more'],
  TABLE: ['table.head', 'text.size', 'table.row.add', 'table.col.add', '|', 'comment', 'lock', 'more'],
  IMAGE: ['picture.replace', 'picture.caption', '|', 'comment', 'lock', 'more'],
  FILE: ['file.open', 'file.caption', '|', 'comment', 'lock', 'more'],
  LINK: ['link.address', '|', 'comment', 'lock', 'more'],
  CARD: ['card.open', '|', 'comment', 'lock', 'more'],
  STROKE: ['colour', 'line.style', '|', 'comment', 'lock', 'more'],
  SEVERAL: ['several.count', 'colour', 'arrange.align', 'arrange.distribute', 'group', 'task.make', '|', 'comment', 'lock', 'more'],
  LOCKED: ['lock', '|', 'comment', 'more'],
  UNKNOWN: ['lock', 'more'],
};
/** While a vote runs, the bar of a single chosen object starts with these (§10.2). */
export const VOTING: readonly CommandId[] = ['vote.give', 'vote.take'];
```

* `line.style` opens the line's popover with what `specification.md` §2.3 carries for the kind: a
  shape's outline colour (`stroke_token`), width and style; a connector's colour (its one colour,
  `color_token`), width and style; a frame's and a pen stroke's width and style, and a marker
  stroke's width alone, their colour being the bar's `colour`. A marker has no line style: it is
  drawn solid on the screen and in every picture whatever `stroke_style` it carries, a new one
  stores none, and an import does not read one on a highlighter. Several chosen objects have the
  `SEVERAL` bar, which holds no `line.style`, so a choice of pens and markers styles neither. A line's dashes are ratios of the width it is drawn at, one function
  (`dashOf`, `packages/whiteboard/src/lines.ts`) for the screen and every picture: dotted is a
  round dot every three widths, dashed a dash of four widths with three between as seen, a
  stroke's round caps counted. So a gap stays open at every width and zoom.
* `task.make` on several objects is *n tasks from it*: it applies where notes or shapes with words
  are chosen, as today (`CANVAS:927-930, 1816-1821`).
* `LOCKED` replaces a kind's bar when every chosen object is locked; `lock` is then pressed and
  reads *Unlock*.
* `UNKNOWN` is the bar of an object from a newer Hubtask (§3.4); its ⋯ holds *Remove* only.
* `link.address` opens the web link's address in a popover that changes that one value (G6).

`more` opens the object's menu: every command of the object, the bar's included, each with its
key where §11.4 gives it one — the same list the right click, the long press and Shift+F10 open
(the concept's §6.2). The walk's order assertion (§15.4) reads the bar's `data-bar` values in this
order.

### 11.4 Keys of the board — the one table

This table is every key of the board, the existing ones, the changed ones and the new ones; no
other section, scene or test may name a key it does not hold. A key is in it only where the
concept names it or every leading board has it; every other act is reached by the bar, the
object's menu and the palette. The keys are registered in `apps/webapp/src/lib/shortcuts.ts` under
a new scope `board` with the places of the table's *Where* column as its groups (so *Help and
shortcuts* lists them under the headings the `keys` scene draws, UC-CNV-01 check 11) and handled by
`keymap.ts` on the focused canvas. The board takes the focus when it opens, unless a layer or a text
field outside it holds it, and when an act of *Insert* put something on it. A single character acts only where nothing is typed
(`shortcuts.ts:18-21`).

| Keys | Where | Act | Today |
|---|---|---|---|
| V H N R T L F P M E C | the board | the tools: select, hand, note, shape, text, line, frame, pen, marker, eraser, comment | kept (`WB/dock.ts:18-29`) |
| Space held | the board | the hand while held | kept |
| Escape | the board | ends a gesture where it stands, closes the field, the select tool | kept, extended |
| Tab / Shift+Tab | the board | walk the objects; past the ends, leave the board | kept |
| Enter | a chosen object | edit its words; open a card, a file or a web link; a table's first cell; a connector's label | extended |
| Delete, Backspace | chosen objects | remove what is not locked | changed (W-10) |
| Ctrl/⌘ A, C, X, V, D | the board | choose all, copy, cut, paste, duplicate | kept |
| Ctrl/⌘ Z; Ctrl/⌘ Shift+Z, Ctrl/⌘ Y | the board | undo; redo | kept |
| Ctrl/⌘ + (or =), Ctrl/⌘ −, Ctrl/⌘ 0 | the board | zoom in, zoom out, 100 % | new |
| Shift+1, Shift+2 | the board | fit the board, fit the chosen objects (`event.code` `Digit1`, `Digit2`) | new |
| arrows; Shift+arrows | the board | move the choice by 10, by 50; with nothing chosen, the board by 50 or 250 screen px | extended |
| Alt+arrows; Alt+Shift+arrows | chosen objects; a chosen table cell | resize by 10, by 50; on a chosen cell, its column's width by 8 (§7.4) | new |
| `]`, `[`; Shift+`]`, Shift+`[` | chosen objects | forward, backward; to the front, to the back (`event.code` `BracketRight`, `BracketLeft`) | new |
| Ctrl/⌘ G; Ctrl/⌘ Shift+G | chosen objects | group; ungroup | new |
| Ctrl/⌘ Shift+L | chosen objects | lock or unlock | new |
| + ; − | a chosen object while a vote runs | give a vote; take one back (§10.2) | new; V votes today (`CANVAS:697`) |
| Shift+F10, the context-menu key | a chosen object | the object's menu; for a reader, a menu of its *Open* rows only | new |
| Ctrl/⌘ F | the board | find on the board (§12.4) | new |
| Enter; Shift+Enter; Escape | the find field | next hit; previous hit; close | new |
| arrows; Shift+arrows; Tab, Shift+Tab; Enter; Delete, Backspace; Escape | a chosen table cell | next cell; a range; next and previous cell, Tab in the last cell adds a row; edit; clear the range; back to the table (§7.3) | new |
| Ctrl/⌘ B, I, Shift+S, Shift+8, Shift+7, K | the editing field | bold, italic, strike, bullets, numbers (TipTap's own keys, as in a page); link (§4.5) | new |
| Enter | the editing field | a new line | kept |
| Escape | the editing field | commit, back to the board with the object chosen | kept |
| Tab | the field of a note or a shape | commit and put a connected child (§5.6) | changed: today an unconnected neighbour (`CANVAS:1866-1871`) |
| Ctrl/⌘ Enter | the field of a note or a shape | commit and put a connected sibling | new |
| Tab | the field of a text | not bound: the browser moves the focus on and the blur commits (`CANVAS:1863`) | kept |
| Tab, Shift+Tab | the field of a table cell | commit and go to the next cell, the previous one | new |
| arrows | the map, focused | move the view | new |
| Alt+↑, Alt+↓ | a focused row of the frames pane | move the frame up, down (§10.3) | new |
| →, Space, Page Down; ←, Page Up; Home, End; Escape | presenting | next; previous; first, last; end (§10.3) | new |

**Acts without a key**, reached by the bar, the object's menu and the palette: *Tidy as tree*,
*Tidy in a grid*, *Align* and *Distribute*, every act of a table's rows and columns, the text
size steps, *Rotate by 90°*, *Add after*, *Connect to…*, *Task from it*, *Make it a dependency*,
*Present*, *Export*, *Import…* and every other entry of *Insert*. None of them is named by the
concept with a key, and none has a key that every leading board shares.

**Conflicts, resolved:**

| Key | Elsewhere | On the focused board |
|---|---|---|
| C | global *capture* (`shortcuts.ts:41`) | the comment tool: the board's keydown calls `preventDefault` (`CANVAS:700`) and the global listener then ignores the press (`shortcuts.ts:106`, `apps/webapp/src/lib/frame/keys.ts:37-50`). Kept; *Help and shortcuts* says "on a board, C is the comment tool" |
| Q, S, /, ? | capture, star, palette, help (`shortcuts.ts:39-42`) | stay global: the board binds none of them alone (Shift+S binds only in the field, with Ctrl/⌘) |
| Ctrl/⌘ K | the palette; `⌘K` acts even in a field (`shortcuts.ts:114-119`) | in the editing field it is the link: the field calls `preventDefault`, so the palette does not open (`shortcuts.ts:106`); everywhere else on the board it stays the palette |
| Ctrl [ | the sidebar (`shortcuts.ts:43`) | stays global: the order keys take no Ctrl |
| Alt ↑ / ↓ | a list's rank keys (`shortcuts.ts:47-48`) | on the board Alt with an arrow resizes; inside the frames pane, which is a list, Alt ↑ / ↓ moves the row, as a list's rank keys do. Nothing else on the board uses Alt with an arrow |
| + on a German keyboard | the `+` key is the key at `BracketRight`, the order key `]` | while a vote runs and an object is chosen, the key whose `event.key` is `+` votes; otherwise `BracketRight` orders. On a layout where both meet on one key, it votes during a vote and orders the rest of the time |
| Ctrl/⌘ + − 0, Ctrl/⌘ F, Ctrl/⌘ G, Ctrl/⌘ Shift+G, Alt+← | the browser's zoom, find, find next, find previous, back | taken by the board only while the canvas has focus (`preventDefault`); `whiteboardkeys` checks each in Chromium. The browser keeps the keys it does not let a page take: Ctrl/⌘ N, T, W and their Shift forms, and Ctrl+Tab; the board binds none of them |
| V during a vote | votes (`CANVAS:697`) | the select tool (S-13); the vote moves to + |

The walks run in Chromium (§15.2). In another browser a key the browser keeps for itself may win;
every act of the table is also in the bar, the object's menu or the palette.

**Keys the mockups must show** (the `keys` scene and every tooltip, menu row and hint that names a
key draws these and no other): V H N R T L F P M E C · Space held · Escape · Tab, Shift+Tab ·
Enter · Delete · Ctrl/⌘ A, C, X, V, D · Ctrl/⌘ Z, Ctrl/⌘ Shift+Z, Ctrl/⌘ Y · Ctrl/⌘ +, −, 0 ·
Shift+1, Shift+2 · arrows, Shift+arrows · Alt+arrows, Alt+Shift+arrows · `]`, `[`, Shift+`]`,
Shift+`[` · Ctrl/⌘ G, Ctrl/⌘ Shift+G · Ctrl/⌘ Shift+L · + and − during a vote · Shift+F10 ·
Ctrl/⌘ F, and in its field Enter, Shift+Enter, Escape · in the editing field Ctrl/⌘ B, I,
Shift+S, Shift+8, Shift+7, K, Enter, Escape, Tab (a note's or a shape's child), Ctrl/⌘ Enter (a
sibling) · in a table cell the arrows, Tab, Enter, Delete, Escape · Alt+↑, Alt+↓ in the frames
pane · presenting →, Space, ←, Home, End, Escape.

**The palette** (`apps/webapp/src/lib/palette/palette.svelte.ts:109`): the board calls
`palette.provide('whiteboard', source)` while it is open. `rows(words)` answers the commands of
`commands.ts` that apply now — the tools, *Insert*'s items, the board's menu, the view's acts, and
the selection's acts when something is chosen — whose label holds the words. `SourcedRow` gains
`keys?: readonly string[]` so the palette draws each row's key (today it has `id`, `label`, `run`
only, `palette.svelte.ts:20-25`).

### 11.5 The surface's other parts

* **The dock** (§6.1 of the concept): move · create · draw · conversation · *Insert*. The shape tool
  opens a `Popover` of outlines **drawn as outlines** in two groups (L-8), as a radio group.
* **The dock on a phone** holds today's four tools — select, note, text, comment
  (`WB/dock.ts:32`) — and ＋, which opens *Insert*'s items and the tools the phone's dock leaves
  out.
* **The pane** on the right is one `CanvasPane` at a time: comments, history, frames, session,
  *Pointing here*, export, the import report.
* **The first minute** (§6.4 of the concept): the empty board's three hints are the dock's keys,
  "drop a picture or a file" and "double click for a note"; the walk asserts their keys
  (§15.4).
* **The object's menu** is a `ContextMenu` at the pointer (right click, long press) or at the
  object's top end corner (Shift+F10).
* **Drawn distances and gesture thresholds** (rule 15): what the screen draws at a distance takes
  the space tokens — 8 px `sp-100`, 12 px `sp-150`, 16 px `sp-200`, 24 px `sp-300`
  (`packages/design-system/tokens/tokens.json`, `primitive.space`), read as their custom
  properties. A gesture's thresholds — a move of 4 px, a hold of 300 ms, a long press of 500 ms, a
  trail of 600 ms, a send every 50 ms, a hit reach of 8 or 22 px — are interaction constants in
  `tools/*.ts`, as `docs/design/design-system.md:1905-1916` writes the sidebar's 4 px and 600 ms;
  they are not drawn.

### 11.6 Who sees which control

The screen draws a control only where the person may use it (P-05). The three roles a check names:

| Control | A reader of the hub | A writer of the hub | Whoever may shape the workspace | Read from |
|---|---|---|---|---|
| The dock's tools that make or change, *Insert*, the selection bar | absent; the select and hand tools stay. The comment tool is absent too: adding a comment needs WRITE_ITEMS (`core/application/service/whiteboard/Comments.go:222`); a reader reads the comments in their pane | shown | shown | the board's `writable` (`api/openapi.yaml:44879-44881`; `CANVAS:108`) |
| *Session* (the session pane; the mockups draw it *Moderieren*) | absent; the session bar at the top centre shows what runs | shown | shown | `writable` |
| *Vote*, *Take back*, + and − | absent | shown while a vote runs | shown while a vote runs | `writable` (as today, `CANVAS:2132`) |
| *Save as template* in the board's menu | absent | absent unless also below | shown | `workspace_permissions` holds `STRUCTURE` (`api/openapi.yaml:43693-43711`), read with `holdsHere('STRUCTURE')` (`apps/webapp/src/lib/data/capability.svelte.ts:104-105`), as the template gallery does (`apps/webapp/src/lib/settings/TemplatesGallery.svelte:56`) |
| *Manage templates* (the link to the module's page) and *Remove* there | absent | absent | shown | the same |
| *Import…* | absent | shown | shown | `writable` of the board; on *New whiteboard*, the hubs the person may write (§12.1) |
| *Make it a dependency* | absent | shown where the person may write the start card's entry and the end card is available | the same | no entry answer carries a writable flag (`WorkItem`, `api/openapi.yaml:40031`; `ReferenceTarget`, `api/openapi.yaml:33861-33899`). The client reads the person's role along the start entry's path — its collection from the card's `collection_id` — with `people.roleOf` (`apps/webapp/src/lib/data/people.svelte.ts:112`) and `holds(role, 'WRITE_ITEMS')` (`capability.svelte.ts:100-101`), as `TemplateDialog.svelte:60` reads STRUCTURE on a hub. While the role is unknown the act is not shown. The server asks WRITE_ITEMS at the source and READ at the target (`core/application/service/work/Links.go:261, 272`); a refusal is shown in words. No module is needed (§1.3) |

**As H built it.** The start entry's hub is not in its resolve answer (`ReferenceTarget.hub_id` is
a page's, a board's, an object's); the client takes it from the entry's collection
(`cards.entryPath`) and reads the role with `people.roleOf` along hub and collection, so the
viewer of a private hub is not offered the act whatever the workspace grants. Where the app's
lists do not hold that collection (its hub's level not read yet, a hub of more than 200
collections, an entry shared alone), the board reads the collection itself while such a connector
is chosen. A menu opened while the role is read - the object's menu and the selection bar's ⋯ -
draws the act's row disabled in its place, saying it checks whether the person may change the
start entry; where a read the role needs failed, the row says it could not be checked, and each
opening of a menu asks that read again. Once the role is known the row is the act, or, in the
opening that drew it, stays disabled with "You may not change TAMA-31."; the next opening leaves
it out (build-plan §10). The command palette lists the act only once it can act. While a version
is looked at no act of this table that changes the board is offered (build-plan, row H). A refusal
of the link is said in words.

---

## 12. Screens outside the board

### 12.1 One way to make a board (L-3, L-4)

* *Create*, the whiteboards' home, *Contents* and ＋ on a page open the **same sheet**:
  `chrome/NewBoard.svelte` — a `Dialog` (a `Sheet` below `medium`) with the templates as
  `ChoiceCards` with pictures (the workspace's first, then the shipped ones), *Leave empty* and
  *Import…*. It replaces today's three: the begin dialog (`CANVAS:1898-1910`), the contents dialog
  (`apps/webapp/src/views/ContentsView.svelte:180-200`, kept only for a board under a page) and the
  home's tiles (which open the sheet with that template chosen).
* **The hub:** the one the person stands in; where they stand in none (global *Create*), the sheet
  asks for the hub first (a `Select` of the hubs where the module is on and they may write), so
  *Create* offers a whiteboard everywhere (`apps/webapp/src/lib/create/kinds.ts:53` today offers it
  in a hub only).
* **The name:** a template's name (`app.whiteboards.start_*`); an empty board "Whiteboard,
  28 November" (`app.whiteboards.default_name` with the day in the person's language). The board
  opens with its title's field open in the top-left island and its words selected, ready to be
  typed over.
* **A template's words** are taken with `t` in the putter's language when it is put (as today,
  `CANVAS:910`); the walk of §15.4 holds that a German interface puts German words (L-4).

**As stage I built it** (`build-plan.md` §10): below `medium` the sheet is the `Dialog` drawn full
screen, its primary in the bar, not a `Sheet`. On a phone the sheet offers every template; the
board itself offers none.

### 12.2 With the module off (L-9)

Nothing of whiteboards is drawn where the module is off at the place (P-17): the Create kind (as
today, `kinds.ts:53`), the home's row of templates, *Contents*' *New whiteboard*, its templates
(L-9 found them drawn), the page's "/" item and ＋. The source is the same as *Create*'s: the
modules on at the container (the `/containers/{id}/modules` read the walks stub,
`apps/webapp/e2e/whiteboardwork.test.mjs:74`).

### 12.3 The home, the templates tab, the administration

* **Home:** keeps *For you · All · Templates* (`apps/webapp/src/views/ProductHomeView.svelte`).
  *Templates* lists the workspace's own templates first, then the shipped fifteen, each a card with
  its drawing; a press opens §12.1's sheet with it chosen.
* **The administration's whiteboard page**, a route of its own beside the module pages of today
  (`apps/webapp/src/lib/routes.ts:144-150` names such pages, e.g. `/administration/time`):
  `/administration/whiteboards`, in a `SettingsLayout`, with four rows:

| Row | Data from |
|---|---|
| The switch | the modules' state and who locked it, as `/administration/modules` reads it (`routes.ts:140`), in words, with a link to that page, where the switch is changed (P-06) |
| History | the retention rule `WHITEBOARD_HISTORY`, linked to `/administration/retention/<its section>` (`routes.ts:165-166`); where the workspace wrote none, "90 days", the default (`core/domain/model/lifecycle/Catalogue.go:423-425`) |
| Templates | the workspace's templates, as `specification.md` §4.4 sets their operations: name, who made it, when; *Remove*, which asks first in a confirmation that names the template (P-04, the concept's D-11) |
| Limits | the manifest's `limits` (`api/openapi.yaml:43615-43617`, open keys) under the keys `specification.md` §2.6 names, as sentences: 5,000 objects, 4 MiB of saved objects, 500 files a board; and `max_upload_bytes`, the installation's own (64 MiB by default, `infrastructure/environment/EnvConfig.go:164`). The page draws the values the manifest answers, never written-in numbers |

**As stage I built it** (`build-plan.md` §10): the *Templates* row offers *Rename* beside *Remove*,
for whoever may shape the workspace.

### 12.4 Find on the board, and search

* **Find on the board** (Ctrl/⌘ F, or its button in the bottom-right view island): the field opens
  in a `CanvasIsland` at the top centre, below the band of the top islands (and under the
  session bar when one runs), with "3 of 12",
  previous, next, close. It searches, as the person types, the words on the objects — every
  object's `text` with the Markdown's marks removed (a caption, a connector's label and a frame's
  name are such a `text`) and every table cell — case and accents folded (`localeCompare` base
  sensitivity). It does not search comments, card titles or file names, which are not words on
  the board, and never the covered words of others (§10.2). These are the words `specification.md`
  §3.2 gathers for search. The hits are in reading order (`WB/list.ts:20-30`); Enter steps, the
  board fits each hit and marks it; the count is announced.
* **Search** (S-22): a hit for a board's words draws today's row with its snippet
  (`apps/webapp/src/lib/search/HitRow.svelte:69-79`); its link names the object
  (`/whiteboards/<id>#<element>`), and the board opens on it: today the address opens a frame only
  (`CANVAS:256-259`); it opens any object, fitted and chosen.

**As stage I built it** (`build-plan.md` §10): the hit's link is the board's; a click hands the
first word the passage marks to the board in the tab's `sessionStorage`, and the board opens find on the board with
it, showing and ringing the first object that holds it. An address naming any object opens the
board on it, fitted, and chosen unless it is a frame. On a board already open, a change of the
object alone that the browser announces as `hashchange` does the same: one typed in the address bar,
or back and forward between such addresses. A link inside the app to the same board and another
object moves nothing, since the router compares addresses without their fragment (`router.ts`).

### 12.5 *Who can see this*, and a board in a page (L-10)

* **Who can see this** in the board's menu opens a `Dialog` of size S: one sentence — the board is
  read by everyone who may read its hub, and written by everyone who may write it — and a link to the
  hub's settings (`/hubs/<id>/settings`, `routes.ts:330`), the section listing its people. Which
  section that is was not determined; the builder links the one the hub's settings name for people.
  **As stage I built it** (`build-plan.md` §10): the link is `/hubs/<id>/settings/people`, drawn
  only for whoever holds STRUCTURE in the hub; a board under a page also says that a restriction of
  the page above it does not narrow who reads it.
* **"/" in a page** offers *Whiteboard* in the Hubtask group (`apps/webapp/src/lib/pages/PageEditor.svelte:527-535`):
  a dialog lists the hub's boards (and, after choosing one, its frames, *Whole board* first) and
  inserts the block with `insertReference(editor, { kind: 'whiteboard', id, anchor }, true)`
  (`packages/editor/src/editor.ts:571`).
* **A pasted address on a line of its own** — this installation's `/whiteboards/<id>(#frame)` or
  `hubtask:whiteboard/<id>(#frame)` — pasted into an empty paragraph becomes the same block; pasted
  inside words it stays a link. The rule lives in the page editor's paste handling.

---

## 13. Accessibility (WCAG 2.2 AA)

| Criterion | How the board meets it | Proven by |
|---|---|---|
| 2.1.1 Keyboard | every act is a command with a key or an entry of the object's menu (§11.3–§11.4); objects walked by Tab; the selection box's equivalent is Ctrl/⌘ A and *Add to the choice…*; drawing by hand is the criterion's exception | `keymap.test.ts` (every command reachable); walk `whiteboardkeys` |
| 2.4.3 Focus order | Tab walks objects in drawing order (kept); past the last object the focus goes to the chosen object's bar, for a reader to the next island; links drawn on the board are reached from their object (Enter, the object's menu), not by Tab; a dialog returns focus to its opener; one that put something on the board returns it to the board with that chosen (WAI-ARIA APG modal dialog, the work-flow exception); the field returns focus to the board with the object chosen | walk `whiteboardkeys` |
| 2.4.7 Focus visible | the canvas's ring (`CANVAS:2600`); the chosen object's outline is drawn in `accent.primary` 2 px with an offset (a text's box too, L-11), distinct from the focus ring | walk measures the outline on a chosen text |
| 2.4.11 Focus not obscured | when focus or choice moves to an object under an island, the bar, the pane or the dock, the view moves so its world box lies inside the room (§11.2) | walk: Tab to an object under the dock, its box lies inside the room |
| 2.5.7 Dragging | move: arrows; resize: Alt+arrows; rotate: *Rotate by 90°* in the menu; connect: *Connect to…*; order: keys; column width: Alt+←/→ on a chosen cell; the frames' order: *Move up*, *Move down* and Alt+↑/↓ in the frames pane; pan: arrows, map; a frame's content: carried by keys too | `keymap.test.ts`; walk |
| 2.5.8 Target size | swatches, handles and tools at 24 px, 44 px on a coarse pointer (`layout.target`); the pins' 44 px hit (`CANVAS:1764`, kept); a card's open mark and an entry card's key are drawn in board units, and at every zoom the chosen card's bar *Open* (44 px on a coarse pointer) and Enter are the equivalent control (2.5.8, *Equivalent*); a double click or tap opens a card as it opens a file; under a finger (a coarse pointer or a phone) a card's open mark is drawn without its link where it stands under 24 px, as taps beside it were taken for it | design-system layout walks for `SwatchGroup`, `Dock`; walk at 820 px with touch |
| 1.4.3 Contrast | chrome from the design system's measured pairs (`packages/design-system/test/contrast.test.js`); words on a note are `text.primary` on the label's `bg` — a pair the contrast test gains for each of the ten labels in both modes | `contrast.test.js` with the new pairs |
| 1.4.11 Non-text contrast | the chosen outline and the handles ≥ 3:1 against `bg.canvas` and every label `bg`; handles two-tone (`bg.raised` fill, `accent.primary` edge, as `.dot-handle`, `CANVAS:2635`) | `contrast.test.js` gains `accent.primary` against each label `bg` |
| 1.4.13 Content on hover or focus | tooltips are the design system's (dismissed by Escape, hoverable) | design-system bubble walks |
| 4.1.2 Name, role, value | canvas `role="application"` with its role description (kept), a short name (title and count) and the keys as its description; the dock a toolbar; swatches radios; the bar a toolbar named by its object; pane a complementary region | walk reads roles and names |
| 4.1.3 Status messages | the announcer (`apps/webapp/src/lib/announce.svelte.ts`) says choices, moves by key, votes, the saving state's change, find's count, what a paste or an import could not carry | `announcer` assertions in the walk |

**The list view gains:** tables as tables (§7.6), connectors as "A → B: label" rows under the frame
of their start, rotation and lock said in each row's meta, covered words said as "covered".

---

## 14. Locales

* **Namespace:** the board's words are `app.whiteboards.*` in `locales/en.json` and
  `locales/de.json` (362 such keys today); the help list's lines are `app.shortcuts.board_*`
  beside the global ones (`shortcuts.ts:31`); server codes stay `whiteboards.*` (set by
  `specification.md`).
* **Naming:** a prefix per area, then the thing: `app.whiteboards.text_size_l`,
  `app.whiteboards.connector_head_diamond`, `app.whiteboards.table_row_insert_above`,
  `app.whiteboards.import_report_left_out`, `app.whiteboards.export_pictures_unread`,
  `app.whiteboards.private_honest`, `app.whiteboards.present_counter`,
  `app.whiteboards.find_count`, `app.whiteboards.outline_<shape>`; a text behind an ⓘ is its
  visible text's code with `_more` (`docs/design/design-system.md:394`).
* **Both locales** in the same commit; `make locales` holds completeness.
* **Voice** (`docs/design/voice-and-tone.md`, summed up in `research/design.md` §1.3): sentence case;
  buttons are the verb, one or two words, no full stop; second person, present tense, German *du*;
  no exclamation marks, no "please"; an error says fault, consequence, fix in at most two short
  sentences; counts through the plural rules (the walk saw "1 people voted", `research/walk.md`
  rough edge 20, so `app.whiteboards.voters` gets its plural forms).
* **No sentence in a component:** every string through `t(code, params)`; design-system components
  take resolved text.

---

## 15. Tests

### 15.1 Unit tests (`node --test`)

| File | Name (abridged) | Asserts |
|---|---|---|
| `packages/whiteboard/test/sceneindex.test.ts` | keeps drawing order incrementally | after random moves, adds, removals and `z` changes, `ordered` equals a full sort; frames first |
| `…/spatial.test.ts` | finds what a point and a box hit | equals a linear scan for 5,000 random boxes; a large frame in the list; a press under 4 ms (measured, judged by the best of three) |
| `…/scene.test.ts` (extended) | keeps members it does not know | a key set by a newer client survives `read`, `update`, `elements`, `replace`, `seed` and a copy and paste; an unknown kind is projected with all its keys (stage F2) |
| | refuses a locked object | `update` (but `locked`), `remove`, order, group leave it; a locked connector's end becomes free |
| | one step per command | `addAll`, align, carry: one undo restores all; `hold`/`release` make a slow drag one step |
| `…/table.test.ts` | two cells at once | two docs editing two cells, synced, keep both |
| | reads a spreadsheet | TSV with quotes; an HTML table grid with colspan (the grid only; parsing is the web app's) |
| `…/text.test.ts` | wraps by measuring | with a fixed-width measurer: lines, list indents, chips, alignment; a long word breaks between graphemes; nothing dropped |
| | grows, never cuts | `height` covers every line |
| | #1919 | corner factor 2 doubles `text_size`; a side drag keeps it |
| | a corner drag stores a whole size within the bounds | from 14, every factor of a drag gives an integer `text_size`; a factor that would pass 144 or fall under 12 stops at 144 and 12, and the box stops with it; no fraction is ever written |
| | one level of list, the board's marks only | a pasted list of three levels becomes one level in order; a code span, `__` and `_` draw their words plain; a typed `_` and `` ` `` are written escaped |
| `…/route.test.ts` | every case of §6.2 | the segment lists of the table; today's ELBOW unchanged for automatic sides |
| `…/rotation.test.ts` | hits and boxes turned objects | a point in a turned corner; `worldBox`; resize keeps the opposite corner |
| `…/arrange.test.ts`, `…/tree.test.ts` | align, distribute, equal gaps; tidy as tree | deterministic layouts in three directions; a cycle and a node reached twice placed once |
| `…/saver.test.ts` | one saver | lowest among the writers of the highest `writes`; a newer writer first; `writes` a whole number from 2; a reader never; one writer; the saver leaves; a saver failing twice stops announcing |
| | the pause grows with the size | `pauseFor` is 1,200 up to 1 MiB, 10,000 at 4 MiB and evenly between; the longest wait is 10 s at every size |
| `apps/webapp/src/lib/whiteboards/store/size.test.ts` | the size is a sum kept up to date | after random adds, changes and removals the sum equals `JSON.stringify` of the whole scene's length; a change re-measures only its object |
| `…/facilitation.test.ts` (extended) | shown at the end; private | counts hidden from others while open; reveal clears every `covered` in one transaction |
| `…/tools.test.ts` (extended) | PDF pages, zip, CSV | a two-page PDF's xref offsets; a zip that `unzip -t` reads (bytes compared with a fixture); CSV quoting and the BOM |
| `…/geometry.test.ts` (extended) | SVG export | the same lines as the layout; pictures as `data:`; markers per kind and colour; frames not dashed; makers drawn |
| `apps/webapp/src/lib/whiteboards/tools/*.test.ts` | every row of §2.5's tables and §5.3's table | events in, state and effects out |
| `…/keymap.test.ts` | every command has a key or a menu entry; no key bound twice in a scope; the conflicts of §11.4; no key outside §11.4's table | |
| `…/bars.test.ts` | each kind's bar in §11.3's order | |
| `…/store/commands.test.ts` | commands against a `Y.Doc` | refusals with their codes; placement by §8.1; collision rule |
| `apps/webapp/src/lib/shortcuts.test.ts` (extended) | the board scope | listed; C on the board not taken by capture |

The web app has no component harness (§1.1, S-20) and none is added (A-11). A component's
behaviour is held by the pure module beside it and by the walks; a design-system component by its
story and the workbench walks (`apps/webapp/e2e/workbench-*.test.mjs`).

### 15.2 Walks (`apps/webapp/e2e`, Chromium)

| Suite (new unless named) | Walks |
|---|---|
| `whiteboardtext.test.mjs` | #1919 by the size control and by the corner; a corner drag's saved `text_size` is an integer within 12–144; the field's lines equal the drawing's at 50 % and 200 % zoom and at 30° (`getBoundingClientRect` of the field's lines against the SVG's `<text>` lines); bold by Ctrl+B; a note grows; Tab in a text's field leaves it with the words kept |
| `whiteboardchoose.test.mjs` | selection box (whole, touching with Ctrl); locked: Delete, cut, drag, size refused, the mark *Locked* drawn, the locked bar; a frame carries its content; a frame drawn by dragging keeps its size and lies under its notes; the frames pane reorders by *Move up* and by Alt+↓ |
| `whiteboardconnect.test.mjs` | handles on a chosen object: click puts a connected copy, drag to empty opens the menu; *Connect to…* from ⋯ joins two objects (L-8); re-attach an end; label edited; heads changed |
| `whiteboardtable.test.mjs` | a table put, cells typed, Tab to the next, a row added, a spreadsheet pasted as a table, one note per row and one note per cell, Escape pastes nothing, the list view's `<table>` |
| `whiteboardmedia.test.mjs` | three pictures dropped (a `DataTransfer` built in the page) land in a grid at the drop point in proportion; a pasted picture; a two-page PDF as pages; an upload refused shows its reason |
| `whiteboardexport.test.mjs` | SVG download holds `<image href="data:image/`; an unreadable picture (its download answered 403) is named in the toast; a PDF of every frame has as many pages as frames; the CSV's three columns: words, colour, frame |
| `whiteboardsession.test.mjs` | votes shown at the end (two clients through the faked socket); a vote given and taken back by the bar's *Vote* and *Take back* and by + and −; private mode covers and reveals; presenting with keys; *Bring everyone to me*; a reader sees no *Session* |
| `whiteboardkeys.test.mjs` | every key of §11.4 does its act, each family adding its own; *Help and shortcuts* lists them; no key outside the table; 2.4.11 on Tab |
| `whiteboardtouch.test.mjs` | pinch zoom and two-finger pan through CDP touch; `pointercancel` ends a move; a long press on an object opens the menu; a long press on the empty board starts the selection box |
| `whiteboardnew.test.mjs` | one sheet from Create, home, Contents; the default name; German words in a German interface; module off: nothing offered |
| `pagewhiteboard.test.mjs` | "/" › *Whiteboard* inserts the live board; a pasted address on its own line becomes it; inside words it stays a link |
| `whiteboardimport.test.mjs` | the dialog's four steps with a draw.io file: preview, counts, the report's groups, *Make the board*; a file too large refused with its number; pictures and a PDF handed to the board's placing without a conversion request |
| `whiteboardcards.test.mjs` | a page and a board as a card (title and count, no frame name); an address pasted; several entries at once; "a connector between two entry cards makes a dependency and undoes it" (`specification.md` §10.1); a comment rewritten; a version looked at |
| `whiteboardfind.test.mjs` | Ctrl+F and the view island's button open the field at the top centre; cells, labels, frame names and captions found, comments not; the board fits each hit; search finds a board by its words and opens it on the object |

Each walk asserts the request that left (the scene's PATCH, the upload) and what the screen shows
(e2e `AGENTS.md`, "No write asserted once"), finds controls by role and name, and waits for what a
person sees.

### 15.3 The performance walk

`whiteboardframes.test.mjs` is extended, still run by `test:performance` only
(`apps/webapp/package.json:22`):

* **The board:** 5,000 objects — 2,000 notes with 20 to 40 words of which a third carry bold and a
  list, 1,000 shapes over the twenty outlines with words, 500 texts at four sizes, 300 turned
  objects, 50 tables of 5 × 8 cells, 100 frames, 150 pictures (one 200 KB picture answered for all),
  900 connectors over the three routes with labels. As a writer, with the socket faked.
* **Thresholds:** opens with its objects drawn in under 3 seconds; pan and zoom at 100 % and
  zoomed out: median frame ≤ 20 ms and the 95th percentile ≤ 100.5 ms (today's, `:113-114`);
  **dragging 50 chosen objects** across the board with the same thresholds; a press finds its
  object in under 4 ms (measured in the page round `hitAt`, best of three); one save of the full
  board is one request.
* **The pan** is done with the space bar held, since a mouse drag on the empty board draws a
  selection box (W-11).

### 15.4 Tests that change, and why

| Test | Change | Reason |
|---|---|---|
| `whiteboardwork` "a chosen note carries the bar above it in its order" (`:100-131`) | the asserted order becomes §11.3's note bar (`colour, text.size, text.bold, …, task.make, more`); *Task from it* opens a dialog, not `[data-board-make]` | the bar's contents change on purpose (concept §6.3, L-7) |
| `whiteboardwork` "a board just made opens with its templates as a sheet" (`:286-301`) | the first-use keys become the three hints of §11.5; the sheet's cards are radios (`ChoiceCards`) | §6.4, #1910 |
| `whiteboardtemplate` (`:52-55`) | `aria-pressed` on buttons becomes `aria-checked` on radios; extended by the workspace's templates: *Save as template* with its words kept, the module's page lists them, *Remove* asks and names the template, a member who may not shape the workspace sees neither | #1910: the gallery is a choice; UC-CNV-12 |
| `whiteboardscreen` "an empty hub starts a board from a template in one press" (`:145-166`) | a press on a template opens §12.1's sheet with it chosen; *Make the board* makes it | one way to make a board (L-3) |
| `whiteboardframes` (`:91-94`) | pans with the space bar held | W-11 changes what a drag on the empty board does |
| `whiteboardpeers` (`:94-99`) | the reader moves the board with the wheel instead of a drag | W-11; the assertion (following ends when the reader moves) is unchanged |
| `whiteboardwork` "the dock answers its keys" (`:172-174`) | unchanged; the accessible names lose " (N)" (the key moves to the tooltip and stays in `aria-keyshortcuts`) | §11.1 `Dock` |
| `WB/keys.test.ts:34` (`sizeOf`), `WB/dock.test.ts` (`shortcutOf`, `coverOf` if unused) | removed with the helpers | the helpers are unused (`research/client-inventory.md` §6 item 15); removed in their own commit |

No other test is weakened.

---

## 16. Open points

**The concept, corrected or completed** (each now stands in the concept):

| # | Point | Where it stands |
|---|---|---|
| C-1 | Tab and Enter on a chosen note make the tree; outside the field Tab walks the objects (WCAG 2.1.1) and Enter edits | inside the field: Tab a child, Ctrl/⌘ Enter a sibling; in a text's field Tab leaves (§5.6; the concept's §5.6) |
| C-2 | §11.1 A-1 names 60 frames a second; the walk holds 50 | "50 frames a second or more", the concept's §11.1 and §11.2 |
| C-3 | L-10 says a page offers no way to embed; a page does draw an embedded board (§1.2) | the way in is what is missing (`specification.md` C-S4) |
| C-4 | `]` and `[` with Ctrl collide with the sidebar's Ctrl [ | plain and with Shift only (§11.4) |
| C-5 | V votes; S-13 says V should choose select | votes by + and − and the bar's *Vote* (§10.2, §11.4) |

**Decided here, where the concept left it open:** cells as a nested map (§3.2); text a plain
string (§3.1); the saver by awareness, its pause growing with the scene and its longest wait
10 seconds (§3.5); the scene's size as a sum per object (§3.5); frames as a layer under the rest
(§3.3); a dragged frame carries what is wholly in it at the start (§5.5); the in-place editor is
TipTap from `@hubtask/editor` without collaboration (§4.5); the font embedded in the SVG (§4.6);
markers per kind and colour (§6.3); a PDF's 50-page limit (§8.4); no component harness (§15.1);
*Task from it* as a dialog (§11.2); one table of keys (§11.4); who sees which control (§11.6).

**Settled with `specification.md`:**

| # | Point | Settled |
|---|---|---|
| O-1 | An open client of today saves scenes without the new members (§1.4) | the server refuses such a save while the board holds anything of version 2 (`specification.md` §2.10, the concept's D-10) |
| O-3 | The awareness bound | 16 KiB, enforced (§1.3); the client keeps 2 KiB per state (§3.7) |
| O-4 | The wire values of `fill`, `stroke_*`, heads, the twenty `shape` values, `cells`, `col_widths`, the card targets and the package's layout | `specification.md` §2's; this file names none of them beyond the members |

**Still open:**

| # | Point |
|---|---|
| O-2 | A picture's bytes on a bucket without Hubtask's CORS rule cannot be read by the page (§1.4). A server route that passes them through the page's origin would make every export whole; that is a contract change and the owner's (`specification.md` §12.4) |
| O-5 | The timer's tones need lengths; rule 15 puts every duration in `tokens.json`. A token `sound.tone` (and its gap) is added there with `make tokens`, in stage G |
| O-6 | The section of a hub's settings that lists its people (§12.5) was not determined; the builder links the one the hub's settings name for people |

**No new third-party dependency** is needed (A-11): pdf.js, TipTap, Yjs and `emojibase-data` are
already the web app's; zip, CSV, PDF and the router are written here.

## 17. Feedback round 1: pen and marker, the background, Focus

The client's part of the concept round (`README.md` §18, D-44 to D-61). Read at `38aba5cb6`;
`WB`, `PKG` and `CANVAS` as at the head of this file, `DS` is `packages/design-system/src/`. The
premises are KP-1 to KP-24 and the choices KC-1 to KC-34 in `build-plan.md`, "Feedback round 1 —
the concept round". The scenes are `pens`, `penbar`, `background` and `focus`. Widths: 1440 is the
expanded layout, the tablet (820) the medium, 390 the compact. No new third-party dependency;
every colour, width, radius, duration and see-through is a token (rule 15).

### 17.1 Pen and marker (K1)

**The tokens.** `tokens.json` gains a primitive group `opacity` (`$type: number`):
`opacity.marker` 0.4 (the marker's see-through, D-45), `opacity.pattern` 0.6 (the dots' look of
today, §17.2) and `opacity.erasing` 0.3 (a stroke the eraser holds). `make tokens` writes them
to `tokens.css` and `tokens.ts`; the CSS names are the ones the build writes for the group. The
literals they replace go: `stroke-opacity: 0.4` (`WB/stage/BoardSvg.svelte:183`), the string
`stroke-opacity="0.4"` (`PKG/svg.ts:409`; the export's options carry the resolved value as
`markerOpacity`, from `tokens.ts`'s `opacityValues`, as they carry `widths`, so `PKG` imports
nothing of the design system) and `opacity: 0.6`
(`BoardSvg.svelte:162`). `design-system.md` names the group in its token section.

**The pen's memory** (D-47). `apps/webapp/src/lib/device.svelte.ts` gains `pens` and
`setPen(pen, options)`, read by `apps/webapp/src/lib/pens.ts` (a plain module, so that node's test
runner loads it), kept under `hubtask.board.pens` as `{ "PEN": { "color": …, "width": …,
"style": … }, "HIGHLIGHTER": { "color": …, "width": … } }`. `color` is `ink` or a label token,
`width` `THIN`, `MEDIUM` or `THICK`, `style` `SOLID`, `DASHED` or `DOTTED`. A value the device
cannot read falls back per member to the defaults: the pen ink, medium, solid; the marker amber,
medium. The marker's member has no style (D-61). Storage that throws keeps the defaults for the
tab, as `device` does for the theme.

**A new stroke** takes its pen's options: `strokesOf` (`PKG/draw.ts:59-80`) gains
`options: { color?: string; width?: StrokeWidth; style?: StrokeStyle }` and writes the stroke's
`color_token`, `stroke_width` and `stroke_style` only where they differ from the stroke's default
(`MEMBER_DEFAULTS`): ink stores no `color_token`, as today, medium no width, solid no style; a
marker writes no style. The literal `'amber'` at `WB/stage/Stage.svelte:257` goes. An existing
stroke is changed in the bar as today.

**The dock** (a change of `DS/Dock.svelte`, named for the owner as D-10 names such changes).
`DockTool` gains `tone?: { colour: string; isSeeThrough?: boolean }`: a dot of `--sp-100` at the
button's top inline-end corner, in `colour`, at `opacity.marker` when `isSeeThrough`, ringed in
`border.default`. The pen and the marker carry `hasFan: true` (the corner mark that says a tool has
options) and their `detail` names colour and width in words: `app.whiteboards.tool_detail_pen`,
`tool_detail_marker`. The eraser carries neither. Under forced colours the dot keeps its colour
(`forced-color-adjust: none`) inside a `CanvasText` ring; the words say it too.

**The options panel**, `WB/chrome/PenOptions.svelte` (new). Opened by a second press of the chosen
pen (D-44): `onpick` of a tool already chosen, its key again (`keymap.ts`: P while the pen is
chosen, M while the marker is), or Enter on its pressed button. Closed when a stroke starts, by
Esc (the focus returns to the dock button), by a press elsewhere and by choosing another tool.

* The design system's `Popover`, hung from the dock button by `at` (`[data-tool]`,
  `DS/Dock.svelte:90`), above the dock, without `isAnchored`: at 1440 and on a tablet it stands
  at the button; at 390 the same `Popover` is a `Sheet` (`DS/Popover.svelte:36-41`), titled with
  the pen's name. (`isAnchored` keeps a popover at its trigger on every width, so it never
  becomes a sheet.)
* Content, top to bottom: the head, the pen's name and its summary (`app.whiteboards.pen_summary`
  "{colour} · {width} · {style}", `marker_summary` "{colour} · {width}"); *Colour*, a
  `SwatchGroup` of ink and the ten label colours; *Width* and, for the pen only, *Style*, the
  segments the bar's *Line* popover draws (`WB/chrome/SelectionBar.svelte:329-338`), moved into
  `WB/chrome/LineChoice.svelte` so that both use one part. A choice is kept at once
  (`device.setPen`); the panel stays open until it is closed.
* `SwatchGroup` gains `look?: 'fill' | 'line' | 'marker'` (default `fill`, today's): `line` fills a
  swatch with the label's deep tone (`--label-<x>-fg`, the colour a stroke is drawn in,
  `Stage.svelte:659-662`) and ink with `text.primary`; `marker` the same at `opacity.marker`. The
  tick stays readable on each: `text.inverse` on a deep tone. The swatches grow on a coarse
  pointer as today (`DS/SwatchGroup.svelte:101-104`).
* Keyboard: however it is opened, the focus moves to the first swatch, ink, the `Popover`'s own
  rule (its first button takes the focus, whichever colour is chosen); opened by a press on the
  dock, without the keyboard's ring (`Popover`'s `isOpenedByPress`). Tab moves group to group, the arrows walk inside one (one Tab
  stop each, as `SwatchGroup` does and `SegmentedControl` does for width and style); Esc closes
  and gives the focus back to the dock button.
* Screen reader: the panel is `role="group"` named "Options of the pen" (`pen_options_label`,
  `marker_options_label`); each part is a labelled radio group as today. The dock button's
  description is its `detail`.

**The phone** (390). `phoneDock(writable)` (`WB/dock.ts:33`) takes the chosen tool: while the pen,
the marker or the eraser is chosen it stands after select, so its colour shows and a second press
opens its sheet. Choosing another tool takes it out again. The pens stay under *Insert* as today.

**The line in progress** (`WB/stage/render/Overlays.svelte:93`) is drawn by the stroke's own
renderer: a provisional element built from the captured points and the pen's options, through
`strokePath` (`PKG/draw.ts:91-105`), with its colour (`inkOf`), width (`strokeWidthOf`), dashes
(`dashOf`) and, for the marker, `opacity.marker`. The stored line is thinned besides (1.5 units);
the two differ by at most that tolerance.

**Capture.** `moveTo` (`Stage.svelte:324`) reads `event.getCoalescedEvents()` where the browser
offers it, while a line or the eraser runs, and hands the router every point: `PointerInfo`
(`WB/tools/types.ts`) gains `between`, the board points gathered into the move before `at`.
`PKG/capture.ts` (new) smooths while drawing: each point after the first is the mean of the last
three raw points; the last raw point is added when the press ends, so the line ends where the
pointer did. No frame throttling is added.

**Shift** (the pen's tooltip says it). While Shift is held, a pen's or marker's stroke is the
straight line from its first point to the pointer, its angle rounded to a step of 15°
(`PKG/capture.ts`, `straightTo(start, at)`). Let go of Shift mid-stroke, the stroke goes on
freehand from the line's end. While Shift holds it straight, the level its angle counts from is
drawn from the first point, as long as the line, a dashed hairline in `accent.primary` (scene
`pens`, panel 8).

**The eraser.**

* Its ring: a circle of `ERASER_REACH` (8 screen px, `WB/tools/draw.ts:11`) round the pointer in
  `Overlays.svelte`, stroked in `border.strong`, drawn while the eraser is chosen and the pointer
  is over the board (also before a press). Forced colours: `Highlight`.
* Its reach counts the stroke's own drawn width: `radius + strokeWidthOf(e) / 2` instead of
  `penWidth(e.pen) / 2` (`PKG/draw.ts:110`).
* A stroke it touches is held, drawn at `opacity.erasing`, and nothing is removed until the press
  ends; then every held stroke goes in one `model.remove` between two `stopCapturing` calls, one
  undo step. A press that ends with nothing held does nothing. A `pointercancel` lets every held
  stroke go back.
* The board says once a press, politely, "{count} drawings erased" (`app.whiteboards.erased`,
  through `announcer`, `apps/webapp/src/lib/announce.svelte.ts`).
* What it takes stays as today: unlocked strokes in view.

**Pen devices** (`WB/tools/router.ts`).

* A pen's eraser end (`pointerType === 'pen'` and `buttons & 32`) starts an eraser gesture whatever
  tool is chosen, for a writer. A reader's pen does nothing new. `PointerInfo` has no member for
  the held buttons today; it gains `buttons`, the event's `buttons`, set in `pointerOf`
  (`Stage.svelte:150`).
* Palm rejection: while a pen is down, a touch's `pointerdown` is not taken into `touches` and
  starts no gesture (`router.ts:47-77`); its move, its end and its cancel are ignored too, since
  the router hands any pointer's move to the running gesture. The router keeps the pen's pointer
  as `pen` in its state. A touch already down when the pen lands is the palm too: the pen's press
  drops it from `touches`, so its lift and cancel touch neither the pen's stroke nor a later
  pinch. Fingers count again once the pen is up or taken back.
* A pen draws under select and the hand as today, with its pen's options.

**Reduced motion, forced colours, offline, a reader.** Nothing of K1 moves; the panel opens as the
design system's `Popover` does. Forced colours as above. The pen's options are the device's and
work offline. A reader's dock has no pens, so none of K1 shows to a reader.

### 17.2 The background and snap (K2)

**The live document** (KC-1). The board's live document gains the map `board` with one key,
`background` (`DOTS`, `LINES` or `NONE`). `PKG/background.ts` (new) reads it (`backgroundIn`),
writes it (`setBackground`) and observes it (`observeBackground`). The undo manager tracks the
objects' map alone (`PKG/scene.ts:964`), so a change of background is no undo step. Two changes
made at once on two devices end as one of them, the same on every device; which one is the live
document's rule, not the later one.

* **What the board draws.** `drawnBackground(live, read)`: the map's value where it holds one,
  else the read's `background`, else `DOTS` (a read of an older server). The first draw, before
  the live document arrives, is the read's.
* **Saving.** The existing saver saves it (`WB/store/BoardStore.svelte.ts`, `keep`). Its key is
  the scene's key with the background the board draws (`saveKey`, `WB/scene.ts`), so a change of
  background alone is unsaved; the store observes the map, and a change of it schedules the save
  as a change of an object does. The save's body (`sceneChange`, `apps/webapp/src/lib/data/whiteboards.ts`)
  carries `background` beside the objects when the map holds one, and none otherwise. Nothing else
  changes in the saver: no request, timer or failure count of its own.
* **Live and offline.** Others see a change as soon as their live document has it. Offline the
  writer's change stays in the live document and is merged and saved when the connection is back,
  as every change of the board.
* **Accepted, and so written.** During a rolling update an older server instance refuses a save
  that names the member (`usecase.field_unknown`); the saver counts it as any failed save and
  schedules nothing of its own: the next save comes with the next change, a change of who is on
  the board, a reconnection, *Try again* or leaving the board, and the objects' save waits along
  until then. A background set through the API or the MCP door holds only on a board whose live
  document never had one chosen: the live document is kept on the server, so once anyone chose a
  background in the app its map keeps it, the board draws the map's value before the read's, and
  the next writer's save sends the map's value back.

**The canvas** (`WB/stage/BoardSvg.svelte:98-103`, `.dot` and `.grid` at 161-163).

* `DOTS`: today's pattern, a dot of 1 screen pixel radius every 20 units in `border.default` at
  `opacity.pattern`. `LINES`: a square grid of the same step, lines of `bw.hairline` (one screen
  pixel, `vector-effect: non-scaling-stroke`) in `border.subtle`. `NONE`: no pattern.
* Density (D-52's "thins out"): `patternStep(zoom, GRID)` (`PKG/background.ts`, new) answers 20 where
  `20 × zoom ≥ 10` screen pixels, and 100 (every fifth) below. Snapping keeps the 20-unit step.
* Under `prefers-contrast: more` the dots draw at full opacity and the lines in `border.default`.
  Under `forced-colors: active` no pattern is drawn.
* While presenting the pattern is not drawn. No picture draws it: `PKG/svg.ts` has no pattern
  today and gains none (UC-CNV-03 check 14). The embed in a page (`BoardView.svelte`) draws the
  board's background, read from its read-only live document's map, else from its read; the import
  preview draws none; thumbnails stay as they are.
* The pattern no longer changes with snap. `BoardSvg`'s prop `isGridOn` goes; it gains
  `background` (`DOTS`, `LINES` or `NONE`). Its three callers pass it: `Stage.svelte` the store's
  `background` (`NONE` while presenting), `BoardView.svelte` the embed's, `ImportPreview.svelte`
  `NONE`.

**Snap to the grid** (D-54). `store.isGridOn` (`BoardStore.svelte.ts:238`) becomes
`store.isSnapOn`, read from `device.boardSnap` (`hubtask.board.snap`, `true` or `false`, default
false, read by `snapOf` in `apps/webapp/src/lib/pens.ts`) and written by `device.setBoardSnap`. What snaps is today's: placing (`store/placing.ts:24`),
moving (`tools/select.ts:153-158`) and sizing (`select.ts:329-330`), at `GRID` = 20.

**The board menu** (`WB/chrome/TitleIsland.svelte:76-118`). *Show the grid* goes. For whoever may
write the board, where it stood, after a separator:

1. the heading *Background* (`groupHeading`) with three items of `kind: 'radio'`: *Dots*,
   *Lines*, *None*, the board's ticked (`checked`);
2. *Snap to the grid*, `kind: 'checkbox'`, `description` "For you, on this device", `shortcut`
   Ctrl ' and ⌘ '.

`MenuItem` has no submenu and no switch (`DS/overlay.ts:67-98`), so the scene's *Background*
stands as a group in the menu. A reader sees neither item; a reader's menu loses *Show the grid*
and nothing else. While a version is looked at, *Background* is disabled with the reason the other
writer rows give. At 390 the menu is the phone's sheet with the same items and no key shown.

**The key.** Ctrl or ⌘ with ' toggles snap (`keymap.ts`, `{ id: 'snap' }`), for a writer, with
Shift ignored, since some keyboards need Shift for the apostrophe. It says "Snap to the grid on."
or "… off." through `announcer`. `BOARD_SHORTCUTS` gains `board('snap', 'board', ['⌘ \'', 'Ctrl
\''], ['Meta+\'', 'Control+\''])`, so *Help and shortcuts* lists it.

**Offline, reader, motion.** Snap is the device's and works offline. A reader has no snap: a
reader places nothing. Nothing of K2 moves.

### 17.3 Focus (K3)

**One full-screen helper**, `apps/webapp/src/lib/fullscreen.ts` (new), plain functions over a
document a test hands in: `enterFullScreen(element)` answers whether the browser took it
(`document.fullscreenEnabled` and `requestFullscreen()` resolving), `leaveFullScreen()` leaves the
element on top, and `onFullScreenGone(gone)` is called when the browser leaves full screen
entirely. Presenting moves onto it and keeps asking for the board's element; Focus keeps whether
it took full screen itself (`isFullScreen`).

**The frame.** `apps/webapp/src/lib/frame/page.svelte.ts` gains `hideFrame(): () => void` and
`isFrameHidden`, as `takeScreen` is built (lines 164-181). While it holds, `AppFrame.svelte` draws
neither the app bar, the sidebar or its rail, the phone's bar nor the bottom bar; the toasts and
the live region stay. From `expanded` up the command palette lives in the app bar, so while the
frame is hidden the palette opens as its dialog, as it does below `expanded`. Nothing animates: layout is never animated
(`design-system.md`, motion rule 6), in any motion setting.

**Focus**, `WB/store/focus.svelte.ts` (new), one per open board: `isOn`, `enter()`, `leave()`,
`toggle()`.

* `enter()` holds `page.hideFrame()` and asks `enterFullScreen(document.documentElement)` where
  the browser allows it (D-57). The page's root, not the board's element: the toasts and the live
  region are outside the board's element and not in the top layer (KP-17).
* Full screen going away while Focus asked for it (the browser's Esc) ends Focus. Where the browser
  refused or offers no full screen (most phones), Focus hides the frame alone and Esc keeps its
  board meaning.
* It ends when the board's view is destroyed (another board, another screen) and on reload (D-59).
  `leave()` and the destroying of the board's view both release `hideFrame` and, where Focus took
  full screen, call `leaveFullScreen()`: a navigation inside the app (the back arrow, the
  palette, a link) does not end the browser's full screen by itself, nothing in the router or the
  frame exits it, so the board's view must. The walk asserts `document.fullscreenElement === null`
  after leaving the board.
* Presenting started in Focus asks full screen for the board as today; when presenting ends and
  the browser has left full screen entirely, Focus ends with it only where Focus itself held full
  screen. A Focus whose full screen the browser refused stays: it hid the frame alone and loses
  nothing when full screen goes. A person's Esc while presenting from a Focus that holds full
  screen reaches the browser, not the page: it leaves full screen entirely, so presenting and Focus
  end together. Esc ends presenting alone, and Focus stays, only where full screen was refused.
* The keyboard focus stays where it was. If it was in something that goes (the board menu), it
  goes to the board's surface (`store.parts.surface`, as D-38 gives it the focus).
* It says "Focus on. Press {key} or Leave focus to return." (`app.whiteboards.focus_on`, the key
  drawn `⌘ .` on every platform, as the web build reads no platform) and "Focus off." (`focus_off`), politely, through `announcer`.

**Ways in and out.**

* *The button.* The last item of the top-right island (`WB/chrome/PeopleIsland.svelte`), after a
  seam: an `IconButton` with the glyph `maximize-2`, named *Focus*, its tooltip
  `app.whiteboards.focus_detail` "Hides the app around the whiteboard." with the key. In Focus it
  is pressed (`aria-pressed="true"`) and keeps its name *Focus*, as a toggle does; its glyph is
  `minimize-2` and its tooltip says *Leave focus*, with `focus_leave_detail` "Esc also leaves the
  browser's full screen." where full screen was taken. The title island's back arrow is then the
  one control named *Leave focus*. At 1440 and on a tablet alike; for a reader too.
* *The menu.* The board menu's *Focus* / *Leave focus* with its key, after *Snap to the grid* (for
  a reader after *Who can see this*).
* *The key.* Ctrl or ⌘ with . (`keymap.ts`, `isFocusKey`; free on the board and in the app,
  KP-19), read on the board's element rather than by the canvas's `keyAct`, so it acts from an
  island's button, a field and the canvas alike; presenting keeps its keys. `BOARD_SHORTCUTS` gains `board('focus', 'board', ['⌘ .', 'Ctrl .'], ['Meta+.',
  'Control+.'])`.
* *The title island's back arrow*, in Focus, leaves Focus first; its tooltip says *Leave focus*.
* Never F11, the browser's.

**The glyph.** `minimize-2` is added to `DECLARED` in `packages/design-system/build/icons.js`,
and `make icons` writes it from `lucide-static`, which the design system already reads; the
committed `icons/base.ts` changes with it (`icons.test.js` holds it). `maximize-2` is declared.

**The phone** (390, D-60). The board menu's sheet holds *Focus*. In Focus the phone's bar goes; a
`CanvasIsland` at the top start, `WB/chrome/FocusIsland.svelte` (new, drawn by the title island
with the board menu's items), holds *Leave focus* (`minimize-2`, a thumb target), the board's title
and the board menu's ⋯; the frames' pager, a top-start island too, stands under it. Full screen is asked
where the phone's browser offers it.

**Reader, offline, presenting.** Focus is a view: a reader has it, it works offline, and it is
offered while a version is looked at. Presenting keeps its own rules (UC-CNV-05 check 8).

### 17.4 Locales

Every key in `locales/en.json` and `locales/de.json`, the app's two locales.

| Key | English | German |
|---|---|---|
| `app.whiteboards.tool_detail_pen` | {colour}, {width}. Shift draws a straight line. Press again for colour and width. | {colour}, {width}. Mit Umschalt eine gerade Linie. Noch einmal drücken für Farbe und Breite. |
| `app.whiteboards.tool_detail_marker` | {colour}, {width}. Press again for colour and width. | {colour}, {width}. Noch einmal drücken für Farbe und Breite. |
| `app.whiteboards.pen_options_label` | Options of the pen | Optionen des Stifts |
| `app.whiteboards.marker_options_label` | Options of the marker | Optionen des Markers |
| `app.whiteboards.pen_summary` | {colour} · {width} · {style} | {colour} · {width} · {style} |
| `app.whiteboards.marker_summary` | {colour} · {width} | {colour} · {width} |
| `app.whiteboards.erased` | {count, plural, one {# drawing erased} other {# drawings erased}} | {count, plural, one {# Zeichnung wegradiert} other {# Zeichnungen wegradiert}} |
| `app.whiteboards.background` | Background | Hintergrund |
| `app.whiteboards.background_dots` | Dots | Punkte |
| `app.whiteboards.background_lines` | Lines | Linien |
| `app.whiteboards.background_none` | None | Keiner |
| `app.whiteboards.snap` | Snap to the grid | Am Raster ausrichten |
| `app.whiteboards.snap_detail` | For you, on this device | Für dich, auf diesem Gerät |
| `app.whiteboards.snap_on` | Snap to the grid on. | Am Raster ausrichten an. |
| `app.whiteboards.snap_off` | Snap to the grid off. | Am Raster ausrichten aus. |
| `app.whiteboards.focus` | Focus | Fokus |
| `app.whiteboards.focus_leave` | Leave focus | Fokus verlassen |
| `app.whiteboards.focus_detail` | Hides the app around the whiteboard. | Blendet die App um das Whiteboard aus. |
| `app.whiteboards.focus_leave_detail` | Esc also leaves the browser's full screen. | Esc beendet auch den Vollbildmodus des Browsers. |
| `app.whiteboards.focus_on` | Focus on. Press {key} or Leave focus to return. | Fokus an. Mit {key} oder „Fokus verlassen“ zurück. |
| `app.whiteboards.focus_off` | Focus off. | Fokus aus. |
| `app.shortcuts.board_snap` | Snap to the grid | Am Raster ausrichten |
| `app.shortcuts.board_focus` | Focus: hide the app around the whiteboard | Fokus: die App um das Whiteboard ausblenden |
| `whiteboards.background_invalid` | A whiteboard's background is dots, lines or none. | Der Hintergrund eines Whiteboards ist Punkte, Linien oder keiner. |

`app.whiteboards.grid_on` and `grid_off` go once *Show the grid* is gone. `make locales` holds the
two files complete.

### 17.5 What a reader, a writer and each width see

| | Writer at 1440 | Tablet (820) | Phone (390) | Reader |
|---|---|---|---|---|
| Pen options | panel at the dock | the same, thumb-sized swatches | the chosen pen in the dock, its sheet | no pens |
| Background | board menu, group | board menu | board menu's sheet | the pattern, no item |
| Snap | board menu, Ctrl or ⌘ ' | board menu, the key with a keyboard | board menu's sheet | no item |
| Focus | top-right island, menu, Ctrl or ⌘ . | island, menu, key | menu; in Focus the focus island | as a writer |

### 17.6 Tests and walks

Each new check is proven by the test that names it; the use cases cite them by check.

| Test | Kind | Asserts |
|---|---|---|
| `packages/whiteboard/test/capture.test.ts` (new) | unit | the mean of three; the last raw point kept at the end; `straightTo` rounds 29° to 30° and 7° to 0°, keeps the length (check 30) |
| `packages/whiteboard/test/tools.test.ts` (extended) | unit | the eraser of radius 4 units reaches a thick marker stroke (32 units wide) 18 units from its line and not a thin one (8 units wide), which today's reach of half the pen's base width (4 + 8) would not (check 31); `strokesOf` stores the options given, ink without `color_token` |
| `packages/whiteboard/test/background.test.ts` (new) | unit | `setBackground` and `backgroundIn` round-trip through the map `board` and are no undo step; `drawnBackground` answers the map's value, else the read's, else `DOTS`; `patternStep` answers 20 at 50 % and 100 % and 100 at 25 % (check 32) |
| `apps/webapp/src/lib/whiteboards/scene.test.ts` (extended) | unit | `saveKey` differs for a change of background alone (check 32) |
| `apps/webapp/src/lib/data/whiteboards.test.ts` (extended) | unit | `sceneChange` carries `background` when given and none otherwise (check 32) |
| `packages/whiteboard/test/svg-background.test.ts` (new) | unit | an export of a `LINES` board holds no pattern (UC-CNV-03 check 14) |
| `apps/webapp/src/lib/pens.test.ts` (new, K1a) | unit | the pens' memory read back; a broken value falls back per member (check 28) |
| `apps/webapp/src/lib/pens.test.ts` (extended, K2) | unit | snap kept, off by default (`snapOf`, check 33) |
| `apps/webapp/src/lib/whiteboards/tools/router.test.ts` (extended) | unit | a move's `between` points are each taken and smoothed; Shift draws two points at 30° and letting it go goes on freehand (check 30); a pen's eraser end (`buttons: 32`) erases under the note tool and any other; a touch while a pen is down starts, moves and ends nothing; held strokes go in one command at the end with the count said, none on cancel (check 31) |
| `apps/webapp/src/lib/whiteboards/keymap.test.ts` (extended) | unit | Ctrl and ⌘ with ' toggle snap with Shift or without, for a writer only; with . toggle Focus (checks 33, 34) |
| `apps/webapp/src/lib/whiteboards/dock.test.ts` (extended) | unit | the pens' tone and detail; the phone's dock holds the chosen pen after select |
| `apps/webapp/src/lib/fullscreen.test.ts` (new) | unit | enter answers false where full screen is not enabled; a `fullscreenchange` to none is seen |
| `apps/webapp/e2e/whiteboardpens.test.mjs` (new) | walk, 1440 and 390 | P twice opens the panel; blue and thick chosen by keys; a drawn stroke reads back `blue` and `THICK`; after a reload the panel shows them (check 28); mid-stroke the draft's stroke, width and opacity equal the stored stroke's (check 29); Shift draws two points at 30° (check 30); the ring shows, a press across two strokes leaves both faint, removes both at the end, one undo brings both back, "2 drawings erased" is said; a pen with buttons 32 erases with the note tool chosen (check 31); at 390 the sheet opens from the dock |
| `apps/webapp/e2e/whiteboardbackground.test.mjs` (new) | walk, two people | a writer chooses *Lines*; the other person's open board draws lines without a reload; a reader's menu holds neither item and the board draws lines; a reload keeps it; *None* leaves both boards bare and makes no undo step (check 32); Ctrl ' turns snap on and says so, a note moved lands on the 20-unit step, a reload keeps snap on (check 33); while presenting no pattern is drawn. *Help and shortcuts* lists the key in `whiteboardkeys` |
| `apps/webapp/e2e/whiteboardexport.test.mjs` (extended) | walk | the SVG and PNG of a `LINES` board draw no pattern (UC-CNV-03 check 14) |
| `apps/webapp/e2e/whiteboardfocus.test.mjs` (new) | walk, 1440 and 390 | the button, the menu and Ctrl . each enter: the app bar and the sidebar are gone, the dock and the four islands stay, `document.fullscreenElement` is the page's root; a toast shows in Focus; the button, the key and the end of full screen each leave; a reload and opening another screen end it, with `document.fullscreenElement` null afterwards; *Help and shortcuts* lists the key; at 390 the top bar is gone and the focus island holds *Leave focus*, the title and ⋯ (check 34) |
| `apps/webapp/e2e/whiteboardkeys.test.mjs` (extended) | walk | the two new rows in the board's part of *Help and shortcuts* |

The walks run at 1440 light and dark and at 390 where the table says so, by the keyboard where a
check says so (`apps/webapp/e2e/AGENTS.md`). A walk that needs full screen runs in Chromium, where
the Fullscreen API answers in a headless browser; where it does not, the walk asserts the frame
and says so in its title.

## 18. Feedback round 2: pictures in either light, the board's colour

The client's part of feedback round 2 (`README.md` §19, D-62 to D-82). Read at `84fa0e14f`; `WB`,
`PKG`, `CANVAS` and `DS` as in §17. The premises are FP-1 to FP-22 and the choices FC-1 to FC-24
in `build-plan.md`, "Feedback round 2". The scenes are `colour` and `plate`. No new third-party
dependency; every colour, radius and width is a token (rule 15). Package A (§18.1) is built
before package B (§18.2); §18.1 names where B changes what A built.

### 18.1 The plate (package A)

**The token.** `tokens.json` gains the semantic token `board.picture-plate`: light
`{primitive.color.neutral.875}` (#242B3E), dark `{primitive.color.neutral.100}` (#E9ECF4); CSS
`--board-picture-plate`. `make tokens` writes it to `tokens.css` and to `values` in `tokens.ts`;
`LabelTokens.go` holds the label tokens alone and does not change. In
`packages/design-system/test/contrast.test.js` it gets a role of its own, `picture-plate`: no text
is measured on it, and it is measured at 3 : 1 or more (`NON_TEXT`) against `bg.canvas` of its mode
and, from B1, against every `board.paper.*` of its mode (measured 11.90 or more). The same step
declares the pairs of D-80: `text.primary` and each label colour's `fg` at 4.5 : 1 or more on
`bg.canvas` in both modes (measured 6.54 or more in light, 13.10 or more in dark).

**The rule** (pure, `WB/media/plate.ts`, new).

* `sampleOf(pixels: ArrayLike<number>): Sample | undefined` reads a picture's RGBA pixels into
  `{ luminance, isSeeThrough }`. `luminance` is the average WCAG luminance of what the picture
  paints, each pixel weighted by its opacity: `paintedLuminance(pixels)`, taken out of
  `contrastOf` in `apps/webapp/src/lib/workspace/branding.ts`, which then calls it and keeps its
  behaviour. `isSeeThrough` is true where any pixel's opacity is under 255. A picture that paints
  nothing answers `undefined`.
* `needsPlate(sample, baseHex): boolean` is true where the picture is see-through and the ratio of
  its luminance to the base's stands under 3 (`HARD_BELOW` in `branding.ts`, exported as the one
  floor for a graphic, WCAG 1.4.11).
* `platesOf(sample, bases: { light: string; dark: string })` answers `{ light, dark }`, whether
  the picture needs a plate on each base.

**The reading** (`WB/media/plates.svelte.ts`, new, one instance for the page, as `media` is).

* `plates.sampleOf(mediaId)` answers the sample, reactive, `undefined` until it is read. The read
  starts when the picture first draws (FC-25); every later ask, on any board of the page, answers
  the same sample. An
  upload's bytes never change (only office files are edited, `core/application/service/media/Wopi.go`),
  so the sample stays for the page's life.
* Only a picture whose upload is a PNG, a GIF, a WebP or an SVG is read (its record's
  `content_type`); a JPEG has no see-through area and is never read.
* The read starts only after the picture has drawn (`coverLoaded(id, 'loaded')` calls
  `plates.drawn(id)` on the stage, the embed and the import preview), and only while the board's
  pictures are quiet - none holding a place to load, no pause holding them back
  (`media.whenPicturesIdle`, FC-29) - so it never delays a picture; at most `AT_ONCE` (4,
  exported from `WB/export/pictures.ts`) start at once, and since a refusal one starts per quiet
  turn and takes the pause's turn as a picture drawn through the read does
  (`PictureQueue.readsBeside`, `readBeside`). The board's last picture may have drawn that way, and
  nothing else ends the care that began with the refusal. A read beside the pictures holds no
  place: pictures asked while reads beside run are not counted against the four, and after a
  refusal a read that outlasts the pause can overlap the next picture's download.
* The bytes come as `export/pictures.ts` reads them: `media.downloadUrl(id, now)`, then
  `engine.receive({ url, timeoutMs: transferTimeoutFor(size) })`. The pixels come from
  `pixelsOf(blob)` (`apps/webapp/src/lib/workspace/pixels.ts`), which draws the bytes into a canvas
  of at most 64 pixels on its long side. `pixelsOf` gains one path: where `createImageBitmap`
  refuses the bytes, as Chromium does for an SVG, it draws them through an image element loaded from
  an object address of the same bytes, as `export/exports.ts` (`canvasOf`) draws an export. Bytes
  of the page's own reading never taint the canvas.
* An animated GIF or WebP is judged by its first frame, which is what the canvas is given. A large
  picture costs its download and one decode into the small canvas.
* A read that fails — no answer, the storage refusing to let the page read it (§10.2's case), the
  workspace's download budget refusing for the moment (D-01), bytes the browser cannot decode —
  leaves the picture without a plate, as it is drawn today, and is not tried again on that page.
  Nothing is said: the picture itself is shown.
* What it costs: one more download of each PNG, GIF, WebP and SVG picture a page draws, once per
  page. With local storage the download address is the content door, which answers
  `Cache-Control: private, no-store` (`presentation/rest/MediaController.go:172`), so the browser's
  cache does not serve it, and the read counts against the workspace's download budget of D-01 as
  the picture's own download does. With object storage the signed link goes to the bucket
  (`core/application/service/media/ReadMedia.go`, the download target), and the read counts
  against no budget of this server.

**Why the device reads the pixels** (FC-2). The stage draws a picture as `<image href>` from its
signed download address, which may be on the storage's own origin (`presentation/webui/Handler.go`,
`PolicyFor`); such an element's pixels cannot be read back, and an image fetched again in CORS mode
would be a second download as well. The export already reads every picture's bytes through the
engine, the one way the app fetches, and can read them wherever an export can include the
picture. The options not taken: the client that places a picture computing a tone and storing it
on the element (a new member on every IMAGE, a scene version, and nothing for pictures already on
boards or brought in by an import), and the server computing it when the upload is confirmed (a
member of the media record, a migration in another context, and no SVG, which the server cannot
draw). Either would be a contract addition; neither is needed while the export's way works.

**Drawing it** (`WB/stage/render/Picture.svelte`).

* `RenderContext` (`WB/stage/render/context.ts`) gains `plate?(mediaId: string): { light: boolean;
  dark: boolean } | undefined`. The stage, the embed and the import preview give it, each by
  `platesOf(plates.sampleOf(id), bases)` against what it stands on, the bases' values read from
  `values.light` and `values.dark` of `@hubtask/design-system` (a measurement, which a custom
  property cannot reach): the stage `bg.canvas`, the embed `bg.surface-sunken` (`BoardView.svelte`,
  `.view`), the import preview `bg.canvas`. The bases come from one seam, `plateBases(place)` in
  `WB/media/plate.ts`; package B feeds it the board's colour (`plateBases(place, colour)`), so a
  coloured board's plate on the stage, in the embed and in an export measures against the colour's
  tone of each light, and *Default* keeps the bases above (§18.2).
* While the picture is drawn (`href`), a `<rect class="plate">` of the element's box (`e.x`,
  `e.y`, `e.width`, `e.height`) stands before the `<image>`, inside the same turned group, filled
  `var(--board-picture-plate)` with the corner `rx: var(--r-sm)`, `aria-hidden`, taking no pointer.
  It carries `data-in-light` and `data-in-dark` as `plate` answers. Its CSS shows it only in the light
  it is for — `:global(:root[data-theme='dark']) .plate:not([data-in-dark])` and
  `:global(:root:not([data-theme='dark'])) .plate:not([data-in-light])` are not displayed — the way
  `WorkspaceMark.svelte:102-103` follows the theme. The component never reads the theme
  (`apps/webapp/AGENTS.md`), and a change of the appearance needs no new reading.
* The place of a picture still loading, and a broken picture, have no plate.
* A plate appears once its sample is read, without a transition.
* Under forced colours the plate keeps its token colour (`forced-color-adjust: none` on it), and
  the picture keeps its own colours as the browser leaves them; the rule is the same as without
  forced colours (D-73). Under more contrast nothing changes.
* Presenting draws the same stage: each follower sees the plates of their own light.

**Exports** (D-77, D-81; `WB/export/exports.ts`, `PKG/svg.ts`).

* `svgOf` answers, in `media(id)`, a `plate: { fill, radius }` for a picture that needs one on the
  export's background: on *Light* against `pictureColours('light').paper`, on *Dark* against
  `pictureColours('dark').paper`, its fill `board.picture-plate` of that theme and its radius
  `tokenLength('--r-sm')`, as the tick's radius is read. On *None* (`isPaperless`) no picture gets a
  plate.
* The sample is the page's (`plates.sampleOf`) where it was read; otherwise `pictureBytes` reads
  it from the blob it already holds (`sampleOf(await pixelsOf(blob))`, its option `isSampled`
  naming the page's, FC-26), so an export reads no byte twice.
* `PKG/svg.ts`'s `IMAGE` case draws `<rect x y width height rx fill>` before the `<image>` where
  `shown.plate` is given. `PKG` imports nothing of the design system: the colour and the radius
  come in, as the colours and the tick do (KC-37).
* A PNG, a PDF and *Copy as picture* draw the SVG, so they carry the plate too. A PDF on *None*
  lays the light paper under its pages as today (`canvasOf(svg, true)`), without a plate.

**States.** Full: each see-through picture that would vanish stands on its plate, in the light it
is for. Empty: a board without pictures draws nothing of it. Loading: a picture's place, then the
picture, then, once read, its plate. Refused: a picture whose bytes the page may not read back
(another origin without the operator's rule) is drawn without a plate; an export names it as
today. Offline: nothing is read; a picture drawn already keeps the plate it had.

### 18.2 The board's colour (package B)

**The tokens** (D-63). `tokens.json` gains four primitive steps, `amber.1000` #19140A,
`sky.1000` #0B1724, `mint.1000` #0B1914 and `violet.1000` #161122, and the semantic group `board`
gains `paper` with `amber`, `blue`, `green` and `violet`: light `{primitive.color.amber.100}`,
`{primitive.color.sky.100}`, `{primitive.color.mint.100}`, `{primitive.color.violet.100}`; dark
the four new steps. CSS `--board-paper-amber`, `--board-paper-blue`, `--board-paper-green`,
`--board-paper-violet`. In `contrast.test.js` each has the role `surface`, so every text, border and
accent is measured on it as on `bg.canvas`; the pairs of D-80 and the plate's floor extend to each
(measured: ink 15.20 or more, pens 6.52 or more in light and 12.19 or more in dark, the plate 11.90
or more). The same test holds the words on a note against the fill they stand on (N-37):
`text.primary` at 4.5 : 1 or more on each label colour's `bg`, in both modes (a plain note's fill,
`bg.raised`, is a surface and measured already).

**`SwatchGroup`** (`DS/SwatchGroup.svelte`) gains `look: 'board'` and the swatch colour `canvas`
(`bg.canvas`). Under `board` the four label tokens draw `--board-paper-<colour>` (the label `blue`
draws `--board-paper-blue`), `canvas` draws `--bg-canvas`, and the tick is `text.primary`. The
design system's stories and `swatchgroup.test.js` cover it; `design-system.md` names the look. A
design-system component change (`packages/design-system/AGENTS.md`), named to the owner as D-10
names the concept's others.

**The live document** (D-66). `PKG/background.ts` gains `BackgroundColor` (`'DEFAULT' | 'AMBER' |
'BLUE' | 'GREEN' | 'VIOLET'`), `BACKGROUND_COLORS`, `isBackgroundColor`,
`backgroundColorIn(doc)`, `setBackgroundColor(doc, value)` and
`drawnBackgroundColor(live, read)`: the map's value, else the read's `background_color`, else
`DEFAULT`. The key is `background_color` in the map `board`, beside `background`;
`observeBackground` already observes the whole map. A change is no undo step, as the background's.

**Saving.** The saver's key (`saveKey`, `WB/scene.ts`) holds the colour the board draws beside the
background, so a change of the colour alone is unsaved. `sceneChange`
(`apps/webapp/src/lib/data/whiteboards.ts:23`) carries `background_color` when the map holds one,
and none otherwise. Nothing else of the saver changes. What §17.2 accepts for the background holds
for the colour: an older server refuses one save that names it, and a colour set through the API
holds only on a board whose live document never had one chosen.

**The store.** `BoardStore` gains `backgroundColor` (the drawn colour) and
`chooseBackgroundColor(value)`, built as `chooseBackground` (`WB/store/BoardStore.svelte.ts:256`):
nothing for a reader, `refuseConnecting()` while the live document connects, else the map is set.

**The stage** (`CANVAS`, `WB/stage/Stage.svelte`).

* `.stage` (`CANVAS:442`) carries `data-board-colour` with the drawn colour, and its background
  is the colour's token: `.stage[data-board-colour='AMBER'] { background: var(--board-paper-amber) }`
  and likewise for the other three; `DEFAULT` keeps `var(--bg-canvas)`.
* The board's `<svg>` (`Stage.svelte:779`) carries the same attribute, and on it the colour sets
  `--bg-canvas` to the colour's token, so the frame's field (`BoardSvg.svelte:190`), a connector's
  label pill (`render/Connector.svelte:62`) and the veil round a presented frame
  (`BoardSvg.svelte:278`) take it. The islands, the panes and the dialogs inside `.stage` keep
  `bg.canvas`: the frames pane's pictures (`FramesPane.svelte:187`) and the import preview
  (`ImportPreview.svelte:92`) read it and do not take the colour (D-72).
* Under `forced-colors: active` none of the colour's rules apply: the stage takes the system's
  colours (D-73). Under `prefers-contrast: more` the colour stays.
* Presenting keeps the colour; the pattern goes as today (D-72).
* The plate's base on the stage becomes the colour's token in each light (§18.1).

**The embed** (`WB/BoardView.svelte`). The colour is read from its read-only live document's map,
else from its read, as the background is (`BoardView.svelte:58-68`). `.view` carries
`data-board-colour`; a colour other than `DEFAULT` sets its background and its SVG's `--bg-canvas`
to the colour's token; `DEFAULT` keeps `bg.surface-sunken`. The plate's base follows.

**Unchanged** (D-72): the import preview, thumbnails (`BoardThumbnail.svelte`), the minimap and the
frames pane.

**The board menu** (`WB/chrome/TitleIsland.svelte:81-136`). The group *Background* with its three
radio rows goes. For whoever may write the board, where it stood, after a separator: one row,
*Background …* (`app.whiteboards.background_more`), its `description` the board's colour and
pattern (`app.whiteboards.background_summary`, "Amber · Lines"). It opens the panel and closes the
menu. *Snap to the grid* stays after it. A reader's menu has no row. While a version is looked at
the row is disabled with `app.whiteboards.looking_menu_reason`, as the other writer rows are. At
390 the row stands in the phone's sheet, without a key.

**The panel** (`WB/chrome/BackgroundOptions.svelte`, new), built as `PenOptions.svelte`.

* The design system's `Popover`, labelled *Background*, hung at the title island's ⋯ button,
  `placement` block-end and start; at compact width the `Popover` is its `Sheet` with the title
  *Background*. The panel and the sheet carry no value line: the board's colour and pattern are the
  menu row's value, and inside the panel the ticked swatch and the pressed segment say them (N-26).
  The menu row carries no icon, as the snap row after it.
* *Colour*: a `SwatchGroup` labelled *Colour* (`app.whiteboards.colour`), `look="board"`, the
  five in the order *Default*, *Amber*, *Blue*, *Green*, *Violet*, each named by its word
  (`app.whiteboards.colour_default`, `app.colour.amber`, `app.colour.blue`, `app.colour.green`,
  `app.colour.violet`).
* *Pattern*: a `SegmentedControl` labelled *Pattern* (`app.whiteboards.pattern`) with *Dots*,
  *Lines* and *None*, the existing words.
* A choice applies at once, for everyone; there is no button to apply. The row's value in the menu
  follows.
* Keyboard (D-70): opening moves the focus to the first swatch, *Default*, as the pen's panel does
  (KC-39); Tab moves from the swatches (one stop, arrows, Home and End) to the pattern (one stop,
  arrows); Esc closes the panel and the focus returns to the ⋯ button. Nothing is announced beyond
  each control's state.
* The panel closes on Esc, on a press outside, and when the person leaves the board. It stays open
  while another person changes the colour, showing their choice.

**Exports** (D-71). `pictureColours(theme, colour)` (`apps/webapp/src/lib/data/whiteboards.ts`)
gains the colour: its `paper` is the colour's token of that theme for the four, `bg.surface` for
`DEFAULT`; a connector's label pill and the plate's base follow `paper`. A frame's field in an
export takes the board's colour as on the stage: `canvas` (the frame's field, `PKG/svg.ts`) is the
colour's token of that theme for the four, `bg.canvas` for `DEFAULT`. `svgOf` passes the board's
drawn colour on *Light* and *Dark*; a *Default* board's export is drawn as before the round. *None*
stays as it is (D-81): transparent, its frame's field the light `bg.canvas`; no export draws the
pattern.

**States.**

| State | What the person sees |
|---|---|
| Full | The board in its colour; the row's value names it; the panel ticks it |
| Empty | A new board, from a template or from a file: *Default* and *Dots* |
| Refused: a reader | The board in its colour, no row in the menu |
| Refused: a version looked at | The row disabled, its reason "Back to now to change the whiteboard." |
| Refused: still connecting | A choice is not taken, and the board says it is still connecting (`refuseConnecting`, as for the pattern) |
| Refused: an older server during an update | The title island's failed save with *Try again*, as any save |
| Offline | The choice shows at once, the title island counts it unsent, and it is saved when the connection is back |

### 18.3 Locales

Every key in `locales/en.json` and `locales/de.json`.

| Key | English | German |
|---|---|---|
| `app.whiteboards.background_more` | Background … | Hintergrund … |
| `app.whiteboards.background_summary` | {colour} · {pattern} | {colour} · {pattern} |
| `app.whiteboards.pattern` | Pattern | Muster |
| `app.whiteboards.colour_default` | Default | Standard |
| `whiteboards.background_color_invalid` | A whiteboard's colour is default, amber, blue, green or violet. | Die Farbe eines Whiteboards ist Standard, Bernstein, Blau, Grün oder Violett. |

`app.whiteboards.background`, `app.whiteboards.colour`, `app.colour.*` and the three pattern words
exist and are reused. The plate has no words. `make locales` holds the two files complete.

### 18.4 What a reader, a writer and each width see

| | Writer at 1440 | Tablet (820) | Phone (390) | Reader |
|---|---|---|---|---|
| The plate | where a picture would vanish in their light | the same | the same | the same |
| *Background …* | menu row, panel at ⋯ | menu row, panel | the sheet's row, the panel as a sheet | no row |
| The colour | the stage, presenting, the embed, exports | the same | the same | the same, no choice |

### 18.5 Tests and walks

| Test | Kind | Asserts |
|---|---|---|
| `packages/design-system/test/contrast.test.js` (extended, A1 and B1) | unit | `board.picture-plate` at 3 : 1 or more on `bg.canvas` and each `board.paper.*`; `text.primary` and the ten `label.*.fg` at 4.5 : 1 or more on each base, both modes; each `board.paper.*` measured as a surface; `text.primary` at 4.5 : 1 or more on each `label.*.bg`, the words on a note (D-80, N-37) |
| `apps/webapp/src/lib/whiteboards/media/plate.test.ts` (new, A2) | unit, table | dark line art (#1F1F1F on transparency) needs a plate on the dark canvas and none on the light; light line art (#F5F5F5) the reverse; an opaque dark picture needs none on the dark canvas; a half see-through pixel makes a picture see-through; nothing painted answers no sample (UC-CNV-08 check 9) |
| `apps/webapp/src/lib/workspace/branding.test.ts` (unchanged) | unit | `contrastOf` answers as before once `paintedLuminance` is taken out |
| `packages/whiteboard/test/svg-plate.test.ts` (new, A3) | unit | `toSvg` draws a picture's plate as a rect of its box, its radius and fill, before its `<image>` and inside its turn; none without `plate` (UC-CNV-03 check 15) |
| `apps/webapp/e2e/whiteboardplate.test.mjs` (new, A4) | walk, two contexts, light and dark, 1440 | a board with dark line art, light line art (PNG, see-through) and a photo, their bytes answered at the download address: in light only the light art stands on a plate, its fill the light plate value; in dark only the dark art, its fill the dark value; the photo on none in both; a picture whose bytes answer 404 to the read is drawn without a plate; under emulated forced colours the plate is drawn; twelve see-through pictures are each read once more for their plates and never more than four downloads run at once (UC-CNV-08 check 9). The same board's ink stroke, blue pen stroke and a note's words hold 4.5 : 1 or more against the computed canvas in each context (UC-CNV-01 check 35) |
| `apps/webapp/e2e/whiteboardexport.test.mjs` (extended, A4 and B5) | walk | the SVG on *Dark* draws a rect of the dark plate's fill before the dark art's `<image>` and none before the light art or the photo; on *Light* the reverse; on *None* none (UC-CNV-03 check 15). An *Amber* board's SVG on *Light* is filled `amber.100`'s value, on *Dark* `amber.1000`'s, its frame's field the same, on *None* not at all; a *Default* board's on *Light* and *Dark* is filled `bg.surface`'s value; no export draws a pattern (UC-CNV-03 check 14) |
| `apps/webapp/e2e/pagewhiteboard.test.mjs` (extended, A4 and B5) | walk | the embed in dark draws the dark art's plate (A); an *Amber* board's embed draws its colour (B) |
| `packages/whiteboard/test/background.test.ts` (extended, B3) | unit | `setBackgroundColor` and `backgroundColorIn` round-trip through the map `board` and are no undo step; `drawnBackgroundColor` answers the map's, else the read's, else `DEFAULT` (UC-CNV-01 check 36) |
| `apps/webapp/src/lib/whiteboards/scene.test.ts` (extended, B3) | unit | `saveKey` differs for a change of the colour alone (check 36) |
| `apps/webapp/src/lib/data/whiteboards.test.ts` (extended, B3 and B4) | unit | `sceneChange` carries `background_color` when given and none otherwise; `pictureColours('dark', 'AMBER').paper` and `.canvas` are `amber.1000`'s value, and `'DEFAULT'` keeps `bg.surface` and `bg.canvas` (UC-CNV-03 check 14) |
| `packages/design-system/test/swatchgroup.test.js` (extended, B1) | unit | `look="board"` draws each colour's paper token and `canvas` as `bg.canvas` |
| `apps/webapp/e2e/whiteboardcolour.test.mjs` (new, B5) | walk, two people, 1440 and 390 | a writer opens ⋯, *Background …*, chooses *Amber* by the arrow keys; the save's body carries `background_color: "AMBER"` and the stage is `amber.100`'s value; the other person's open board, in dark, turns `amber.1000`'s value without a reload; Esc returns the focus to ⋯; *Lines* chosen in the panel draws lines; a reload keeps both; a reader's menu has no row and the board is amber; while a version is looked at the row is disabled with its reason; offline the choice shows and is saved when the connection is back; presenting keeps the colour; under emulated forced colours the stage has no colour; at 390 the panel is a sheet (UC-CNV-01 check 36) |
| `apps/webapp/e2e/whiteboardbackground.test.mjs` (changed on purpose, B5) | walk | the pattern is chosen in the panel instead of the menu's radio rows; what it asserts of check 32 is unchanged |

Every walk's answer for a board gains `background_color: 'DEFAULT'` in B5, as each gained
`background` in K2 (KP-43): the suites and `kompassstub.mjs` that answer a board. The walks run at
1440 light and dark, at 390 where the table says so, and by the keyboard where a check says so
(`apps/webapp/e2e/AGENTS.md`).
