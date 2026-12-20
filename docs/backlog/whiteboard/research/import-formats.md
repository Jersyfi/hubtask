# 07 — Bringing boards in: import formats and routes (research dossier, 2026-11-28)

Scope: how boards and diagrams get *into* a whiteboard from files and from the most-used tools.
Target model today: sticky, shape (rectangle, rounded, ellipse, diamond, parallelogram, triangle),
text, frame, connector attached to objects, freehand stroke, web-link card, image, file card, group.

How to read this: every statement about a format or vendor carries a source URL. "Not verified"
marks what I could not confirm from a primary or official source in this session. Help-centre
pages of Miro (help.miro.com) answered HTTP 403 to direct fetches; Miro facts below come from
search-engine extracts of those pages and from developers.miro.com, which did load. Nothing here
was tested against real files in this session.

"Std" = parseable with platform or standard-library means only: Go `encoding/json`,
`encoding/xml`, `archive/zip`, `compress/flate`, `encoding/base64`, `net/url`; browser `JSON`,
`DOMParser`, `DecompressionStream`. "Lib" = realistically needs a third-party library
(an owner decision under AGENTS.md).

---

## 0. The five findings that matter most

1. **The incumbents migrate each other through PDF, not through native files.** FigJam imports
   Miro, Mural and Lucid boards from *vector PDF* exports and rebuilds stickies, shapes, text and
   connectors from them ([Figma: Miro](https://help.figma.com/hc/en-us/articles/6227676527255),
   [Figma: Mural](https://help.figma.com/hc/en-us/articles/24196705785111),
   [Figma: Lucid](https://help.figma.com/hc/en-us/articles/24170628689047)). Confluence whiteboards
   and Lucidspark do the same for Miro and Mural
   ([Atlassian](https://support.atlassian.com/confluence-cloud/docs/import-to-whiteboards-from-miro-mural-and-figjam/),
   [Lucid: Mural](https://help.lucid.co/hc/en-us/articles/23326608846484)). Nobody publicly reads
   Miro's `.rtb` or FigJam's `.jam`.
2. **Miro offers no open file export of a board.** A user gets image/PDF, CSV of stickies/cards
   (text only, no coordinates, per community reports), and a proprietary `.rtb` backup that only
   Miro re-imports. Structured data comes only through the REST API v2 (a token the user
   authorises) or the Enterprise-only Board Export API, whose board content is SVG/PDF/HTML
   ([Miro Board Export](https://developers.miro.com/reference/board-export)).
3. **Four open, documented formats cover the open-source/diagram world with Std means:**
   Excalidraw JSON, tldraw `.tldr` JSON, draw.io XML (raw-deflate+base64 when compressed),
   JSON Canvas (MIT spec). Each maps well onto the target model.
4. **Text-to-diagram formats (Mermaid, PlantUML, DOT) and outline formats (OPML, Markdown, FreeMind,
   XMind) carry no coordinates** (DOT only after a Graphviz layout run). They need an auto-layout
   step: self-written for trees, a library (dagre, MIT) for general graphs.
5. **Fidelity is capped by the model, not the parser.** The cheapest large gains: connector labels,
   elbow/curved routing with waypoints, arrowheads at both ends, rotation, stroke dash and width,
   a wider shape catalogue, frame names, and basic text styling. Every incumbent importer
   documents losses (comments, RTL text, italics, bullets in stickies, rotation, tables).

---

## Part A — what each tool lets out, and what it lets in

### A.1 Miro

| Route out | What it is | Source |
|---|---|---|
| Export as image / PDF, incl. "Vector" PDF | Board area as PNG/JPG or PDF; the vector PDF is what FigJam and Confluence import | [Figma: Miro import steps](https://help.figma.com/hc/en-us/articles/6227676527255), [Atlassian](https://support.atlassian.com/confluence-cloud/docs/import-to-whiteboards-from-miro-mural-and-figjam/) |
| Export to spreadsheet (CSV) | Selected stickies/cards. Community reports: order not kept, tags not in own columns, no X/Y coordinates | [Guideflow tutorial](https://www.guideflow.com/tutorial/how-to-export-sticky-notes-from-a-miro-board), [order](https://community.miro.com/ask-the-community-45/export-to-csv-in-the-order-the-stickies-are-on-the-board-7321), [coordinates](https://community.miro.com/developer-platform-and-apis-57/export-x-y-coordinates-to-table-csv-9335) — community, not official |
| Board backup `.rtb` | Board → Export → Download board backup; restore via Create new → Import → Import backup (search extract of [help.miro.com/…/360017572774](https://help.miro.com/hc/articles/360017572774)). Format undocumented. Third parties say it is a zip with `board.json`, `canvas.json`, `meta.json`, `resources.json` ([filext](https://filext.com/file-extension/RTB)); a community post mentions encryption on newer exports ([community](https://community.miro.com/ask-the-community-45/editing-canvas-json-in-backup-rtb-6868)). Lucid's moderator: proprietary, Miro-only ([Lucid community](https://community.lucid.co/product-questions-3/how-to-restore-a-miro-board-backup-file-rtb-and-import-into-lucid-11065)). Upload limit 200 MB per a community reply — not verified officially |
| REST API v2 | `GET /v2/boards/{id}/items`, paginated by cursor; type filter values `app_card, card, data_table_format, document, embed, frame, image, shape, sticky_note, text, doc_format` ([Get items](https://developers.miro.com/reference/get-items)). Connectors separately: `GET /v2/boards/{id}/connectors` ([connectors](https://developers.miro.com/reference/connectors)) | see right |
| Board Export API (eDiscovery) | Enterprise only; a ZIP per board with board content as SVG, PDF or HTML plus JSON for comments, collaborators, metadata; 1 job at a time (Enterprise) or 5 (Enterprise Guard); links valid 15 minutes ([search extract of Miro docs](https://developers.miro.com/reference/board-export), [help 17774560667794](https://help.miro.com/hc/articles/17774560667794)) | — |

What the REST API yields for an importer (from developers.miro.com):
- Connector: `shape` = `straight | elbowed | curved` (default curved); `startStrokeCap`/`endStrokeCap`
  with 16 values (`none, stealth, rounded_stealth, arrow, filled_triangle, triangle, filled_diamond,
  diamond, filled_oval, oval, erd_one, erd_many, erd_one_or_many, erd_only_one, erd_zero_or_many,
  erd_zero_or_one`); `strokeStyle` normal/dashed/dotted; `strokeWidth` 1–24; `captions[]` with
  `content`, `position` 0..1, `textAlignVertical`; endpoints via `snapTo` (top/left/bottom/right/auto)
  or relative `position` x,y 0..1 ([connector](https://developers.miro.com/docs/connector_connector-1)).
- Sticky note: text `content`, shape square/rectangle, fill colour; cards/stickies carry up to 8 tags
  ([search extract of the reference](https://developers.miro.com/reference/get-items)).
- **Not available (Web SDK "unsupported"): document, emoji, kanban, mockup, stroke (pen), table,
  table text, user story map** — only position/size readable
  ([unsupported](https://developers.miro.com/docs/unsupported_unsupported-1)). Whether the REST
  items endpoint returns these at all: not verified. Mind maps: not verified.
- Miro's ToS forbid reverse engineering and decompiling the Service
  ([ToS](https://miro.com/legal/terms-of-service/), clause per
  [ConductAtlas record](https://conductatlas.com/platform/miro/miro-terms-of-service/provision/CA-P-047969/prohibition-on-scraping-reverse-engineering-or-decompiling/)).

What Miro lets in: Lucidchart, Visio and draw.io diagrams (to a new board only, one-way editing);
Lucidspark as PDF and VSDX; FigJam as static image/PDF; Jamboard directly (Full licence); Mural via a
PDF guide (search extracts of [Importing content](https://help.miro.com/hc/en-us/articles/18656338276626-Importing-content-to-Miro),
[draw.io](https://help.miro.com/hc/articles/11842913643538), [FigJam](https://help.miro.com/hc/articles/9549726138386),
[Jamboard](https://help.miro.com/hc/articles/13562329667090),
[Mural guide](https://help.miro.com/hc/en-us/articles/22856050009362-Mural-to-Miro-import-guide-PDF)).
Upload: PDF and (in at least the Japanese help locale) ppt/pptx/odp; PDFs become page images with
"extract pages"; 30 MB advised for PDFs ([supported formats](https://help.miro.com/hc/articles/360017731613),
[uploading](https://help.miro.com/hc/articles/360017731013) — search extracts).
Paste from spreadsheet: choose sticky notes or table; one Google Sheets cell pastes as text;
reported limit "5000 cells or 6000 characters"
([marketplace](https://miro.com/marketplace/google-sheets), [community](https://community.miro.com/ask-the-community-45/some-spreadsheet-cells-pasting-as-text-rather-than-sticky-notes-8642)).
Photo of stickies: "Stickies Capture" needs Miro AI, English text only, unrecognised notes stay
images ([help 360017572074](https://help.miro.com/hc/articles/360017572074), [blog](https://miro.com/blog/introducing-stickies-capture/)).

### A.2 Mural

- Out: PNG or PDF via Download/Export, link by email ([Mural learning](https://learning.mural.co/lessons/export-murals));
  vector PDF is what Lucid asks for ([Lucid](https://help.lucid.co/hc/en-us/articles/23326608846484));
  CSV of sticky notes and an "HTML and data files zipped" download are shown in third-party
  tutorials ([CSV](https://www.guideflow.com/tutorial/how-to-download-file-as-csv-spreadsheet-in-mural),
  [HTML zip](https://www.guideflow.com/tutorial/how-to-download-file-as-html-and-data-files-zipped-in-mural)) — not verified in Mural's own docs.
  No bulk export ([Figma](https://help.figma.com/hc/en-us/articles/24196705785111)).
- **Public API is structured and rich:** `GET …/murals/{id}/widgets` returns widget types `area,
  arrow, comment, file, icon, image, shape, sticky note, text` with x, y, width, height, rotation,
  stackingOrder, text/htmlText, style, `parentId` (containing area), arrows with `startRefId`,
  `endRefId` and `points[]`; **drawings are not included** ([getMuralWidgets](https://developers.mural.co/public/reference/getmuralwidgets)).
  Export endpoint produces PDF ([exportMural](https://developers.mural.co/public/reference/exportmural)).
  Enterprise export: PDF plus JSON metadata, up to 1,000 murals per export ([enterprise](https://developers.mural.co/enterprise/docs/export-endpoint)).

### A.3 Lucid (Lucidchart, Lucidspark)

- Out: PDF, PNG, JPEG, SVG; CSV of shape data; JSON; BPMN 2.0; Visio VSDX/VDX for Lucidchart on
  paid plans ([Lucid export](https://help.lucid.co/hc/en-us/articles/16324571257492-Export-or-print-a-Lucid-document)).
  Conflict: Miro's bulk-import table lists Lucidspark as delivering PDF and VSDX; Lucid's article (as
  summarised) lists Visio only for Lucidchart — not verified which is current. The CSV omits
  position, size, colour per Lucid staff ([community](https://community.lucid.co/product-questions-3/export-data-from-lucidchart-7011)).
  SVG export renders text as paths ([community](https://community.lucid.co/product-questions-3/can-i-export-diagrams-to-an-editable-svg-format-12727)).
  What the "JSON" export contains for Lucidchart/Lucidspark: not verified (the help wording reads like
  Lucidscale infrastructure data).
- "Lucid Standard Import" (`.lucid` = zip with `document.json`, optional `data/`, `images/`; pages with
  shapes, lines, groups, layers) is an **import** format *into* Lucid, not an export
  ([developer.lucid.co](https://developer.lucid.co/standard-import), [lines](https://developer.lucid.co/docs/lines-si)).
  Useful only as a reference model.
- In: Visio `.vsdx/.vsd/.vdx`, Gliffy `.gxml/.gliffy`, draw.io `.xml` (compressed or not) and `.vsdx`,
  OmniGraffle `.graffle` (flat), BPMN 2.0 `.bpmn`; no PDF-to-editable-diagram in Lucidchart
  ([Lucidchart import](https://help.lucid.co/hc/en-us/articles/16389149809428)). Lucidspark imports
  Miro/Mural from vector PDF, 400 MB max ([Lucid community FAQ](https://community.lucid.co/product-questions-3/frequently-asked-questions-about-importing-from-miro-to-lucidspark-6260)).

### A.4 FigJam / Figma

- Native `.jam`/`.fig`: proprietary binary; no public spec found — not verified beyond that.
- Out: PNG, JPG, PDF; stickies and tables as CSV ([Figma import/export](https://help.figma.com/hc/en-us/articles/1500007927941)).
- REST API: `GET /v1/files/:key` node tree documents FigJam nodes `STICKY, SHAPE_WITH_TEXT, CONNECTOR,
  SECTION, WASHI_TAPE, TABLE`; CONNECTOR has `connectorStart`, `connectorEnd`, `connectorLineType`,
  text via `characters`; SHAPE_WITH_TEXT has `shapeType` ([REST node types](https://developers.figma.com/docs/rest-api/file-node-types)).
  Needs a personal access token or OAuth.
- In: PNG/JPG/GIF/TIFF/WEBP, CSV as tables, PDF, mp4/mov/webm; Miro/Mural/Lucid/Jamboard importers
  ([Figma import/export](https://help.figma.com/hc/en-us/articles/1500007927941)). "Generate sticky notes from table data" exists
  ([forum, launched](https://forum.figma.com/suggest-a-feature-11/launched-generate-sticky-notes-from-table-data-24653)).
  No native photo-to-sticky found ([forum](https://forum.figma.com/ask-the-community-7/capture-sticky-note-that-convert-to-figjam-29555)).

### A.5 Confluence whiteboards

- Out: PDF, PNG, JPG; no CSV, SVG or API mentioned ([export](https://support.atlassian.com/confluence-cloud/docs/export-your-whiteboard/)).
- In: Miro and Mural via PDF, FigJam via PNG/JPG/PDF; limit 20,000 elements and 100 MB
  ([import](https://support.atlassian.com/confluence-cloud/docs/import-to-whiteboards-from-miro-mural-and-figjam/));
  bulk import of Miro boards (needs a paid Miro licence for high-quality PDF) and Mural boards (zip,
  <100 murals advised) ([Miro bulk](https://support.atlassian.com/confluence-cloud/docs/import-multiple-miro-boards-to-confluence/),
  [Mural bulk](https://support.atlassian.com/confluence-cloud/docs/import-multiple-mural-boards-into-confluence/)).

### A.6 Microsoft Whiteboard

- Out: image only — PNG (Windows/iOS), SVG (web); no editable local file for personal accounts
  ([export](https://support.microsoft.com/en-us/whiteboard/export-a-whiteboard), [GDPR page](https://learn.microsoft.com/microsoft-365/whiteboard/gdpr-requests),
  [Tech Community](https://techcommunity.microsoft.com/discussions/windows11/windows11-are-there-local-save-alternatives-for-microsoft-whiteboard/4544476)).
- Commercial boards live as `.whiteboard` files in OneDrive ([find in OneDrive](https://support.microsoft.com/en-us/whiteboard/find-and-share-whiteboards-in-onedrive));
  the format is undocumented — not verified. Azure-stored boards had to move by 2026-09-25, exportable
  until 2026-10-16 ([migration](https://support.microsoft.com/en-us/whiteboard/migration-of-whiteboards-from-azure-to-onedrive)).
  An SVG export would be the best route for us (vector, see SVG below).

### A.7 Google Jamboard (ended)

- Editing stopped in late 2024; access ended after 2024-12-31. Users could save as PDF or PNG (PNG =
  one frame); Google converted remaining Jams to PDF in Drive in 2025 ([Google](https://support.google.com/jamboard/answer/14084927),
  [Admin](https://support.google.com/a/users/answer/13342662)). No Takeout-specific route found.
  **Every surviving Jamboard is a PDF** → "PDF pages → images/frames" covers it.

### A.8 Canva Whiteboards, Apple Freeform, ClickUp Whiteboards

- Freeform: Export as PDF on iPhone, iPad, Mac; scenes exportable separately on Mac
  ([Mac guide](https://support.apple.com/guide/freeform/frfm201900c07/mac), [scenes](https://support.apple.com/guide/freeform/frfm7cc55b64/mac)).
- ClickUp: blog says PNG, SVG, JSON; feedback board says tasks are not in the export and PDF is
  "planned" ([feedback](https://feedback.clickup.com/feature-requests/p/whiteboards-ability-to-export-whiteboard-view-as-a-pdf-and-other-formats),
  [tasks missing](https://feedback.clickup.com/feature-requests/p/option-to-export-whiteboards-to-vector-image-or-pdf-with-task-support)).
  The JSON's schema: not verified.
- Canva: image/PDF; Connect API exports include PPTX and CSV ([Canva exports API](https://www.canva.dev/docs/connect/api-reference/exports/));
  whiteboard-specific structure: not verified.

### A.9 Excalidraw — open, Std

File `.excalidraw` (MIME `application/vnd.excalidraw+json`): `{type:"excalidraw", version:2, source,
elements[], appState{gridSize, viewBackgroundColor,…}, files{[fileId]:{mimeType,id,dataURL,created,
lastRetrieved}}}`. Clipboard: `type:"excalidraw/clipboard"` with `elements` and `files`
(MIME `application/vnd.excalidraw.clipboard+json`)
([JSON schema](https://plus.excalidraw.com/docs/sdk/codebase/json-schema),
[constants.ts](https://github.com/excalidraw/excalidraw/blob/master/packages/common/src/constants.ts)).
Image-embedded variants `excalidraw.png` and `excalidraw.svg` exist (same file). Library
`.excalidrawlib`: `type:"excalidrawlib"`, version 2, `libraryItems[]` each with `elements`
([constants.ts](https://github.com/excalidraw/excalidraw/blob/master/packages/common/src/constants.ts),
[sample library](https://libraries.excalidraw.com/libraries/xxxdeveloper/icons.excalidrawlib)).

Elements (current `master`, [types.ts](https://github.com/excalidraw/excalidraw/blob/master/packages/element/src/types.ts)):
`rectangle, diamond, ellipse, stickynote, text, line (polygon flag), arrow (elbowed flag), freedraw
(points, pressures), image (fileId, status, scale, crop), frame, magicframe (name), iframe,
embeddable, selection`. Common: `x, y, width, height, angle` (radians), `strokeColor,
backgroundColor, fillStyle (hachure|cross-hatch|solid|zigzag), strokeWidth, strokeStyle
(solid|dashed|dotted), roughness, opacity, roundness, groupIds (deepest first), frameId,
boundElements, index` (fractional-index string), `link, locked, isDeleted, customData`.
Bindings: `startBinding/endBinding = {elementId, fixedPoint:[0..1,0..1], mode: inside|orbit|skip}`;
text bound via `containerId`; arrow labels via `labelPosition`. Arrowheads: `arrow, bar, circle,
circle_outline, triangle, triangle_outline, diamond, diamond_outline`, six `cardinality_*`, legacy
`dot, crowfoot_*`. Text: `fontSize, fontFamily, lineHeight, textAlign, verticalAlign, text,
originalText, autoResize`.
Caveats: `stickynote` is new in `master` — released files mostly use rectangle+bound text (not
verified which release added it). Older files' binding shape (`focus`, `gap`) differs — the importer
must tolerate both; exact older fields not verified here. Excalidraw app uploads max 4 MiB per file
(`FILE_UPLOAD_MAX_BYTES`, [app_constants.ts](https://github.com/excalidraw/excalidraw/blob/master/excalidraw-app/app_constants.ts)).
Obsidian Excalidraw plugin `.excalidraw.md`: Markdown with frontmatter, a "Text Elements" section
and a `%%`-wrapped Drawing section holding JSON, optionally `compressed-json` (LZString
`compressToBase64`) ([plugin](https://github.com/zsviczian/obsidian-excalidraw-plugin/),
[1.9.25 release](https://newreleases.io/project/github/zsviczian/obsidian-excalidraw-plugin/release/1.9.25));
LZString decompression is ~100 lines to reimplement or a library (licence not verified).

### A.10 tldraw — open schema, Std

`.tldr` (MIME `application/vnd.tldraw+json`): `{tldrawFileFormatVersion: 1, schema: SerializedSchema,
records: []}`; files newer than the reader are rejected; records are migrated on load
([TldrawFile](https://tldraw.dev/reference/tldraw/TldrawFile), [file.ts map](https://unpkg.com/tldraw@4.5.6/dist-esm/lib/utils/tldr/file.mjs.map)).
Default shapes: `arrow, bookmark, draw, embed, frame, geo, group, highlight, image, line, note, text,
video`; binding `arrow`; assets `image, video, bookmark` ([tlschema index](https://cdn.jsdelivr.net/npm/@tldraw/tlschema@4.5.9/src/index.ts)).
Geo kinds: `cloud, rectangle, ellipse, triangle, diamond, pentagon, hexagon, octagon, star, rhombus,
rhombus-2, oval, trapezoid, arrow-right/left/up/down, x-box, check-box, heart`; arrow `kind` arc|elbow;
arrowheads `arrow, triangle, square, dot, pipe, diamond, inverted, bar, none`; arrow binding props
`terminal, normalizedAnchor, isExact, isPrecise, snap`; note/geo text is `richText` (a TipTap-style
`{type:"doc", content:[…]}`) (sources: [TLGeoShape.ts](https://cdn.jsdelivr.net/npm/@tldraw/tlschema@4.5.9/src/shapes/TLGeoShape.ts),
[TLArrowShape.ts](https://cdn.jsdelivr.net/npm/@tldraw/tlschema@4.5.9/src/shapes/TLArrowShape.ts),
[TLArrowBinding.ts](https://cdn.jsdelivr.net/npm/@tldraw/tlschema@4.5.9/src/bindings/TLArrowBinding.ts),
[TLRichText.ts](https://cdn.jsdelivr.net/npm/@tldraw/tlschema@4.5.9/src/misc/TLRichText.ts)).
Licence: `@tldraw/tlschema` package.json says MIT; the `tldraw` SDK is under its own licence
("SEE LICENSE IN LICENSE.md"), production needs a licence key ([licence key](https://tldraw.dev/sdk-features/license-key)).
**An importer needs neither package** — reading the JSON is Std. Risk: schema versions move; older
records (pre-richText `text` string props) need our own tolerant reading — which migrations to mirror:
not verified. tldraw pastes Excalidraw clipboard content (`putExcalidrawContent`,
[reference](https://tldraw.dev/reference/tldraw/putExcalidrawContent), since 2023
[release note](https://tldraw.substack.com/p/release-notes-march-31st-2023)).

### A.11 draw.io / diagrams.net — open, Std

`.drawio` is uncompressed XML by default; also `.png` and `.svg` with embedded diagram data, and
`.html` ([save formats](https://www.drawio.com/doc/faq/save-file-formats)). Structure
`mxfile > diagram > mxGraphModel > root`; `mxCell id="0"` root, `id="1" parent="0"` default layer,
further layers are cells with `parent="0"`; vertex `vertex="1"`, edge `edge="1"` with `source`/
`target`; `mxGeometry` x,y,width,height, children relative to container; waypoints `<Array
as="points">`; edge label in edge `value` or a child vertex with `edgeLabel` style; groups
`group;`, containers `swimlane`/`container=1`. Style string `key=value;…`: `shape=`
(rectangle, ellipse, rhombus, swimlane, image, cylinder, actor, `mxgraph.<lib>.<shape>` stencils),
`rounded=1`, `edgeStyle=orthogonalEdgeStyle|elbowEdgeStyle|…`, `curved=1`, `startArrow/endArrow`
(`none, classic, classicThin, block, open, oval, diamond, box, cross, dash, manyOptional`), `endFill`,
`dashed=1`, `fillColor`, `strokeColor`, `opacity` 0–100, `rotation` 0–360, `fontSize`, `html=1`
([style reference](https://www.drawio.com/docs/reference/diagram-generation/style-reference/)).
`<object>`/`UserObject` wrapper carries custom attributes and `tags`
([MCP XML reference](https://cdn.jsdelivr.net/npm/@drawio/mcp@1.5.0/src/xml-reference.md)).
Compressed `<diagram>` text: Base64 → raw inflate (no zlib header) → URL-decode
([draw.io AI FAQ via search](https://www.drawio.com/doc/faq/ai-drawio-generation), [gist](https://gist.github.com/GaryLee/2a30418128d8b1df8bda6dccb9b64ca6))
→ Go `compress/flate` or browser `DecompressionStream("deflate-raw")`.
Multiple `<diagram>` elements = pages: well known, not verified on an official page this session.
Labels with `html=1` are HTML fragments → must be sanitised to text. Where the diagram sits inside
`.drawio.png` (a PNG text chunk) and `.drawio.svg` (an attribute on `<svg>`): not verified.

### A.12 Microsoft Visio `.vsdx` — open spec, Std but large

OPC zip: `[Content_Types].xml`, `_rels/*.rels`, `visio/document.xml`, `visio/pages/pages.xml`,
`visio/pages/pageN.xml`, `visio/masters/masterN.xml`, themes
([MS intro](https://learn.microsoft.com/en-us/office/client-developer/visio/introduction-to-the-visio-file-formatvsdx),
[LoC](https://loc.gov/preservation/digital/formats/fdd/fdd000021.shtml),
[MS-VSDX](https://learn.microsoft.com/en-us/openspecs/sharepoint_protocols/ms-vsdx/947b485d-676a-480b-96e6-c0e4d1bf58f3),
[schema reference](https://learn.microsoft.com/en-us/office/client-developer/visio/visio-file-format-reference)).
Complexity: shapes inherit cells from masters and themes; geometry sections, formulas; connections in
a `Connects` element (details not fetched — not verified). draw.io itself warns of architectural
differences and drops embedded EMF images ([draw.io](https://www.drawio.com/docs/manual/import/vsd-import-differences/)).
Std-parseable, but a faithful importer is weeks of work; a "boxes, text, connectors, positions" subset
is realistic. Value: Visio is the exchange format Lucidchart exports and Miro/draw.io import.

### A.13 JSON Canvas `.canvas` — open (MIT), Std, trivial

`{nodes[], edges[]}`; nodes `text` (Markdown), `file` (path, `subpath`), `link` (url), `group` (label,
background, backgroundStyle) with integer x,y,width,height and `color` (hex or preset "1"–"6");
edges `fromNode, toNode, fromSide, toSide (top|right|bottom|left), fromEnd/toEnd (none|arrow),
color, label`; array order = z-order ([spec 1.0](https://jsoncanvas.org/spec/1.0/),
[MIT](https://github.com/obsidianmd/jsoncanvas)). `file` nodes point into the user's vault — the
referenced files are not in the `.canvas` itself.

### A.14 AFFiNE

Not researched in depth; its edgeless format and export: not verified.

### A.15 Structured diagram XML: BPMN 2.0 DI, GraphML/yEd — Std

- BPMN: process semantics plus `bpmndi:BPMNShape` (`dc:Bounds` x,y,w,h) and `BPMNEdge`
  (`di:waypoint` x,y) ([OMG spec](https://www.omg.org/spec/BPMN/2.0.1), [Red Hat table](https://access.redhat.com/documentation/en-us/jboss_enterprise_brms_platform/5/html/brms_business_process_management_guide/chap-BPMN_2.0_Notation)).
  Positions present; notation (event circles, gateways, pools) needs shape kinds we lack.
- GraphML (yEd): `y:ShapeNode` with `y:Geometry`, `y:Fill`, `y:Shape type`, `y:NodeLabel` in `data`
  keyed `yfiles.type="nodegraphics"` ([yEd Q&A](https://yed.yworks.com/support/qa/1663/generated-graphml-with-labels-and-layout),
  [schema 1.1](https://www.yworks.com/xml/schema/graphml/1.1/doc/http___www.yworks.com_xml_graphml/index.html)).
  Plain GraphML without yWorks extensions has no positions.

### A.16 Text-to-diagram: Mermaid, PlantUML, Graphviz DOT — need layout

- Mermaid: grammars partly Jison, partly Langium (`@mermaid-js/parser`) per diagram type
  ([PR 4450](https://github.com/mermaid-js/mermaid/pull/4450)); no coordinates in the source.
  Excalidraw's converter supports **flowcharts only**; other types become an image
  ([mermaid-to-excalidraw docs](https://docs.excalidraw.com/docs/@excalidraw/mermaid-to-excalidraw/api));
  draw.io inserts Mermaid ([import formats](https://www.drawio.com/docs/manual/import/import-formats/));
  tldraw has a Mermaid-paste example ([tldraw](https://tldraw.dev/examples/use-cases/mermaid-pasting)).
  A hand-written parser for the *flowchart* subset (nodes with `[ ] ( ) { } (( ))` shapes, `-->`,
  `---`, `-.->`, `==>`, `|label|`, `subgraph`) is feasible without Mermaid; layout needs dagre (MIT,
  [dagre](https://github.com/dagrejs/dagre)) or own layered layout. Sequence/mindmap: own work.
- PlantUML: layout done by its Java engine/Graphviz; no positions in source — a no-Java importer is
  not realistic beyond trivial cases (not verified further).
- DOT: `pos` attribute holds positions **only after** a layout run, in points
  ([Graphviz pos](https://graphviz.org/docs/attrs/pos/)); raw DOT needs a layout.

### A.17 Mind maps — Std, layout self-written

- FreeMind/Freeplane `.mm`: XML `map > node[TEXT, POSITION=left|right, COLOR…] > node…`,
  `arrowlink` (cross links), `richcontent TYPE=NOTE` (XHTML) ([FreeMind format](https://freemind.sourceforge.io/wiki/index.php/Fmt),
  [Freeplane](https://docs.freeplane.org/attic/old-mediawiki-content/Current_Freeplane_File_Format.html)).
  No coordinates — tree layout needed.
- XMind (Zen and later): zip with `content.json` = array of sheets with `rootTopic`, topics with
  `title`, `children.attached[]` (also `detached`, `callout`); XMind 8 used XML `content.xml`
  ([xmind-sdk](https://github.com/xmindltd/xmind-sdk-js), [Go types](https://pkg.go.dev/github.com/erda-project/erda/pkg/xmind)).
  The official format docs are outdated ([xmind-merge](https://github.com/CiscoSE/xmind-merge)).
- OPML: `outline` elements, `text` required in 2.0 ([LoC](https://loc.gov/preservation/digital/formats/fdd/fdd000554.shtml),
  [spec mirror](https://listparser.readthedocs.io/en/latest/specifications/opml-2.0.html)).
- Markdown outline (`-`/`*`/`1.` indentation, headings): Std.
- MindManager `.mmap`: zip with XML — not verified.

### A.18 Tables and text

- CSV/TSV, spreadsheet paste (HTML `<table>` + `text/plain` TSV on the clipboard): Std. Competitor
  behaviour: Miro asks "sticky notes or table" ([marketplace](https://miro.com/marketplace/google-sheets));
  FigJam imports CSV as tables and can generate stickies from table data (§A.4); draw.io maps CSV via a
  user-written mapping ([import formats](https://www.drawio.com/docs/manual/import/import-formats/)).
  RFC 4180 quoting is ~80 lines; Go has `encoding/csv`. Jira CSV = just CSV with known columns
  (Summary, Issue key, Status…) — column names not verified here.
- Plain text / Markdown list → one sticky per line or item: Std.

### A.19 Images, SVG, PDF, slides, documents, URLs, photos

- Raster PNG/JPEG/GIF/WebP: Std (browser decode; Go `image/*` has png, jpeg, gif; WebP only in
  `golang.org/x/image` — a dependency).
- **SVG** as picture: render via `<img>` (scripts and external loads do not run there); as editable
  vector: parse `rect/ellipse/circle/polygon/path/text/line` into shapes/strokes — feasible for simple
  SVGs (Microsoft Whiteboard web export, Excalidraw/tldraw exports), lossy for paths. Security below.
- **PDF**: pages → images needs a PDF renderer (pdf.js, Apache-2.0 [Debian copyright](https://metadata.ftp-master.debian.org/changelogs//main/p/pdf.js/pdf.js_2.6.347+dfsg-3_copyright)) or a
  server tool (poppler/mupdf: GPL/AGPL — licence not verified here). Std cannot render PDF.
  Vector-PDF reconstruction (FigJam-style) also needs a PDF parser plus vendor-specific heuristics.
- PowerPoint/Keynote/Google Slides: PPTX is OPC zip with DrawingML XML → text boxes and simple shapes
  are Std-readable; rendering slides to images is not. Keynote: not verified. Google Slides → PPTX/PDF.
- Word/Docs: DOCX text/headings → stickies or outline via zip+XML: Std; not researched further.
- URLs/bookmarks: link card; fetching preview metadata is an outbound call (GuardedClient).
- Photos of real stickies: needs vision/OCR (Miro requires its AI). No Std route; optional AI only.

---

## Part B — how the incumbents' importers work, and what they lose

| Importer | User steps | What survives | Documented losses |
|---|---|---|---|
| FigJam ← Miro | Miro: Export → Save as image → Vector → PDF. FigJam: Import → choose "Miro" → PDFs | sticky→sticky, text, shape, connection line→connector, pen→marker, hyperlinks; frame→**shape**; mind map→shapes+doodle+text; table→doodle+text; kanban→shapes+text; template, web capture, iframe, emoji, widgets→image | comments, RTL text; no bulk export; Miro admins can block export ([Figma](https://help.figma.com/hc/en-us/articles/6227676527255)); frames lose names ([forum](https://forum.figma.com/report-a-problem-6/miro-importer-converts-frames-into-shapes-instead-of-sections-57048)) |
| FigJam ← Mural | Mural: Download → PDF. FigJam: Import → "Mural" | sticky→shape-with-text, text, shape, image, connector, draw→lines; area→shapes+text; mind map→shapes+connectors+text; iframe→hyperlinked text | comments, voting, uploaded files, outline not supported; connectors with text → image+text; italics, RTL, bullets in stickies lost ([Figma](https://help.figma.com/hc/en-us/articles/24196705785111)) |
| FigJam ← Lucid | Lucid: export PDF (not "Export selection") | same pattern; line→connector; frames/containers→shapes+text | comments, voting, files, visual activity, quick tools; same text losses ([Figma](https://help.figma.com/hc/en-us/articles/24170628689047)) |
| FigJam ← Jamboard | PDF | frames as **images**, pages → sections ([Figma via search](https://help.figma.com/hc/en-us/articles/17028583915159)) | everything is a picture |
| Confluence ← Miro | Export as image → PDF (Vector) | stickies, text editable; frame→rectangle; tags→text in rectangles; Jira cards→smart links; tables, mind maps→lines+rectangles; draw, embeds, GIFs, stamps→images | comments, **connectors**, rotation, locks, talk tracks; colours to nearest; unsupported shapes→images ([Atlassian](https://support.atlassian.com/confluence-cloud/docs/import-to-whiteboards-from-miro-mural-and-figjam/)) |
| Confluence ← Mural | Download mural → PDF | stickies, text, tags; draw→lines | as above |
| Confluence ← FigJam | PNG/JPG/PDF | not stated | — |
| Lucidspark ← Miro/Mural | vector PDF → Board Import tool | "all supported content" | non-vector multi-page PDFs refused; 400 MB; split large boards; one report of a third of images missing ([Lucid FAQ](https://community.lucid.co/product-questions-3/frequently-asked-questions-about-importing-from-miro-to-lucidspark-6260)) |
| Lucidchart ← Visio/Gliffy/draw.io/OmniGraffle/BPMN | upload file | diagram objects | BPMN: styling and non-BPMN objects dropped; "if it doesn't open in its own app it won't import" ([Lucid](https://help.lucid.co/hc/en-us/articles/16389149809428)) |
| Miro ← Lucidchart/Visio/draw.io | upload to **new** board | editable diagram | one-way; complex/multi-tab files fail per community ([Miro via search](https://help.miro.com/hc/articles/11842913643538)) |
| Miro ← Jamboard | direct import, Full licence | one board per Jam | "styling differences" ([Miro](https://help.miro.com/hc/articles/13562329667090)) |
| Miro ← FigJam | export image/PDF | static picture | not editable ([Miro](https://help.miro.com/hc/articles/9549726138386)) |
| draw.io ← VSDX, Gliffy, Lucidchart | open/drag file | full diagram | EMF images dropped; .vdx/.vsx unsupported; Lucid route unclear ([draw.io](https://www.drawio.com/docs/manual/import/import-formats/), [differences](https://www.drawio.com/docs/manual/import/vsd-import-differences/)) |
| tldraw ← Excalidraw | paste | shapes converted to tldraw equivalents | not documented ([external content](https://tldraw.dev/sdk-features/external-content)) |
| Excalidraw ← Mermaid | paste/insert | flowcharts only | other diagram types → image |

Pattern: the vector-PDF importers recognise stickies and shapes by geometry and fill, which works
because each vendor's PDF has a stable drawing style; it needs one heuristic per source vendor and
silently degrades when the vendor changes its PDF writer. Connectors with labels are the common
failure point.

---

## Part C — mapping onto the target model

Legend: ✓ maps; ≈ maps with loss; ✗ cannot map today (needs model extension or is reported as left out).

### C.1 Excalidraw
| Source | Target | Note |
|---|---|---|
| rectangle (roundness null / set) | rectangle / rounded | ✓ |
| ellipse, diamond | ellipse, diamond | ✓ |
| stickynote (new) or rectangle+bound text | sticky / shape with text | ≈ heuristics for "sticky-like" not needed |
| text (free) | text | ≈ fontFamily (hand-drawn Virgil/Excalifont) lost |
| text with `containerId` | label of its container | ✓ if shapes carry text |
| text bound to arrow | connector label | ✗ today |
| arrow with bindings | connector | ✓ endpoints; ≈ `fixedPoint` anchor; ✗ elbowed/curved, ✗ arrowhead kinds |
| arrow/line unbound | free line | ✗ if connectors must attach both ends → stroke |
| line `polygon:true` | polygon shape | ✗ |
| freedraw | stroke | ✓ (pressures ≈) |
| image + files[dataURL] | image | ✓ after decoding and size checks |
| frame / magicframe | frame (name) | ✓ |
| groupIds (nested) | group | ≈ nesting depth |
| embeddable / iframe | web-link card | ≈ |
| `link` on any element | — | ✗ links on shapes |
| angle, opacity, strokeStyle, fillStyle hachure, roughness | — | ✗ |

### C.2 tldraw
| geo rectangle/ellipse/triangle/diamond/rhombus/trapezoid/oval | shape | ✓ / ≈ (rhombus→parallelogram ≈) |
| geo cloud, star, pentagon…heart, arrow-*, x-box, check-box | — | ✗ → rectangle + report |
| note | sticky | ✓ (richText → plain text ≈) |
| text, frame, group, draw, highlight, image, bookmark, embed, video | text, frame, group, stroke, stroke, image, link card, link card, file card | ✓/≈ |
| arrow + arrow bindings | connector | ✓; ✗ elbow kind, arrowheads, label (`text`) |
| line (multi-point) | — | ✗ → stroke |

### C.3 draw.io
| rectangle / `rounded=1` / ellipse / rhombus / `shape=parallelogram`, `triangle` | shapes | ✓ |
| `text` style cell | text | ✓ |
| swimlane / `container=1` | frame | ≈ (header) |
| `group` | group | ✓ |
| edge with source/target | connector | ✓; waypoints, `edgeStyle`, `curved`, arrows ✗ |
| edge value / edgeLabel child | connector label | ✗ today |
| `shape=image` | image | ≈ (URL images need fetch or are dropped) |
| stencils `mxgraph.*` (AWS, BPMN, UML…) | — | ✗ → rectangle with label, report |
| layers, pages | — | ✗ pages → one frame per page is a reasonable mapping |
| `rotation`, `opacity`, `dashed`, fonts | — | ✗ |
| HTML labels | text | ≈ markup stripped |

### C.4 JSON Canvas
text→sticky or text (✓); link→web-link card (✓); file→file card (≈; file not in package);
group→frame (✓, background image ✗); edge→connector (✓; label ✗; sides ≈ anchors; `fromEnd` arrow ✗).

### C.5 Miro (REST API / CSV / PDF)
| sticky_note, card | sticky | ✓ (tags ✗ unless the model has tags) |
| shape (many kinds) | shape | ≈ beyond 6 kinds |
| text, frame, image, embed, document | text, frame, image, link card, file card | ✓/≈ |
| connector + captions + shape + caps | connector | ✓ ends; ✗ captions, elbowed/curved, caps |
| app_card, data_table, table, kanban, mind map, stroke, emoji | — | ✗ (several not readable via API at all) |
| CSV row | sticky (grid placed) | ≈ text only |
| PDF/image | image per page/frame | ≈ static |

### C.6 Mural (API)
sticky note→sticky, text, shape, image, file→file card, area→frame (via `parentId`), arrow with
`startRefId/endRefId`→connector (points ✗), icon→image ≈, comment ✗, drawings ✗ (not in API),
rotation ✗.

### C.7 Lucid
Lucidchart via VSDX → see C.9; Lucidspark via PDF (image) or CSV of shape data (text only, no
geometry). Native structured route: none verified.

### C.8 FigJam (REST API)
STICKY→sticky, SHAPE_WITH_TEXT→shape (`shapeType` beyond 6 ✗), CONNECTOR→connector (line type ✗,
text ✗), SECTION→frame, TABLE ✗, WASHI_TAPE/stamps ✗, vector/marker→stroke ≈.

### C.9 Visio
shape with master "Rectangle/Process/Decision…"→shape ≈ by master name; text→label; 1-D connector
shapes with `Connects`→connector; containers→frame ≈; pages→frames; themes, gradients, custom
geometry ✗.

### C.10 Mermaid flowchart
`A[text]` rectangle, `A(text)` rounded, `A{text}` diamond, `A((text))` ellipse, `A[/text/]`
parallelogram ✓; others (hexagon, cylinder, subroutine) ✗→rectangle; `-->`/`---` connector ✓;
`|label|` ✗; `-.->` dotted ✗; `subgraph`→frame ✓; positions computed.

### C.11 Mind maps (FreeMind, XMind, OPML, Markdown)
node→sticky or rounded shape; parent-child→connector; notes→hidden ✗ (or text below); icons ✗;
cross links (arrowlink)→connector; layout computed.

### C.12 CSV / spreadsheet
row/cell→sticky in a grid (✓); header row→column frames (≈); as table ✗ (no table element).

### C.13 PDF, images, SVG
PDF page→image inside a frame per page (✓ with renderer); image→image ✓; SVG→image ✓ or →
shapes/strokes/text ≈.

### C.14 Model extensions that raise fidelity most (ranked by how many formats they unlock)
1. **Connector labels** (Excalidraw, tldraw, draw.io, JSON Canvas, Miro captions, BPMN, Mermaid) —
   the single most common loss; FigJam and Confluence both fail here.
2. **Connector routing: straight / elbow / curved + waypoints** (Excalidraw elbowed, tldraw elbow,
   draw.io edgeStyle, Miro shape, Mural points).
3. **Arrowheads at both ends** with a small set (none, arrow, triangle, dot, diamond, bar) and
   **unattached or half-attached lines**.
4. **Rotation** (Excalidraw angle, draw.io rotation, Mural rotation; Confluence imports drop it).
5. **Stroke style and width, fill on/off, opacity**.
6. **More shape kinds**: hexagon, star, cloud, cylinder, arrow-block, pentagon/octagon, heart — tldraw's
   geo list is a good target set.
7. **Text styling**: bold/italic, alignment, size, bullets (FigJam loses italics and bullets).
8. **Frame names and pages** (draw.io pages, Visio pages, PDF pages).
9. **Tables** (Miro, Mural, FigJam, Lucid all have them; every importer degrades them).
10. **Links on any element**, **tags** on stickies (Miro: up to 8).

---

## Part D — risks

### D.1 Untrusted file parsing
- **Zip bombs / archive abuse** (.xlsx-style OPC packages, .xmind, .tldr does not zip, .rtb, .vsdx,
  .lucid): check size after decompression, cap entries and ratio
  ([OWASP File Upload](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html)).
  In Go wrap each `zip.File.Open()` in `io.LimitReader` and do not trust declared sizes (engineering
  practice; the declared size field is attacker-written).
- **XML**: Go `encoding/xml` does not fetch external DTDs or resolve external entities; unknown
  entities fail in Strict mode; risk returns only if `Decoder.Entity` is filled from input
  ([go source](https://go.dev/src/encoding/xml/xml.go), [write-up](https://safeguard.sh/resources/blog/xxe-prevention-in-go-with-decoderdisallowdtd)).
  Reject any `<!DOCTYPE`/`<!ENTITY` up front for all our XML formats (none needs one). Browser
  `DOMParser` entity-expansion limits: not verified — prefer parsing XML server-side or rejecting
  DOCTYPE before parsing.
- **SVG**: scripts and external loads do not run when shown via `<img>`; `foreignObject` and event
  attributes are the bypass when inlined; sanitisers have failed on it; OWASP ASVS 5.2.7 requires
  sanitising or sandboxing ([PortSwigger](https://portswigger.net/research/scalable-vector-grief),
  [ASVS 5.2.7](https://owasp-aasvs4.readthedocs.io/en/latest/5.2.7.html)). Rule for us: show imported
  SVG only via `<img>`/blob URL or rasterise; never inline; serve stored SVGs with a restrictive CSP.
  A vector importer reads only whitelisted elements/attributes.
- **HTML inside data**: draw.io `html=1` labels, Mural `htmlText`, OPML text, FreeMind richcontent,
  tldraw richText → convert to plain text; never inject.
- **data: URLs** (Excalidraw `files`): decode, sniff magic bytes, allow-list MIME (Excalidraw itself
  sniffs PNG signature, [blob.ts](https://github.com/excalidraw/excalidraw/blob/master/packages/excalidraw/data/blob.ts)),
  cap bytes (Excalidraw: 4 MiB per file), re-encode raster images (OWASP); reject `image/svg+xml`
  data URLs or route them through the SVG rule.
- **Geometry**: clamp coordinates and sizes (NaN, Infinity, 1e308), cap element count (Confluence caps
  boards at 20,000 elements), cap freehand points, cap text length, cap nesting depth of groups.
- **Remote references**: draw.io `image=` URLs, JSON Canvas `file`, Mural `file`, link previews —
  never fetched implicitly at import; at most on explicit user action via GuardedClient (rule 6).
- **Privacy**: imported titles and notes are user content — not in logs (rule 10); error reports
  name element kinds and counts only.

### D.2 Size limits others set (for calibration)
Confluence 20,000 elements / 100 MB; Lucidspark PDF 400 MB; Lucid Standard Import 50 MB zip, 1.5 MB
`document.json`; Miro PDF upload 30 MB advised; Miro `.rtb` 200 MB (community); Miro paste 5,000
cells / 6,000 characters (community); Excalidraw 4 MiB per image (sources in §A/B).

### D.3 Licensing and terms
- `.rtb`, `.jam/.fig`, `.whiteboard`: undocumented. Miro's ToS forbid reverse engineering of the
  Service (§A.1). EU Software Directive art. 6 allows decompilation of *programs* for interoperability
  under conditions, and contract terms against it are void (art. 8)
  ([art. 6](https://www.legislation.gov.uk/eudr/2009/24/article/6)); whether analysing a *data file*
  someone exported is covered, and how a court would weigh ToS: not verified — legal advice needed.
  Practical stance: do not build on `.rtb`/`.jam`; they can change or be encrypted at any time
  (community reports encryption on `.rtb`).
- EU Data Act Chapter VI (switching between data processing services, SaaS included) applies since
  2025-09-12; providers must enable porting of exportable data; switching charges end by 2027-01-12
  ([Bundesnetzagentur](https://bundesnetzagentur.de/EN/Areas/Digitalisation/DataAct/background/3-provider/start.html),
  [DLA Piper](https://www.dlapiper.com/en-lu/insights/publications/2025/07/understanding-switching-termination-rights-under-the-data-act)).
  The exact format wording of Art. 23 et seq., and whether incumbents will open structured exports
  because of it: not verified. Worth watching: it may create new legal routes out of Miro et al.
- Open formats: JSON Canvas MIT; Excalidraw repo MIT (not re-verified this session); `@tldraw/tlschema`
  MIT, `tldraw` SDK proprietary-style licence — we use neither, only read JSON; draw.io/mxGraph
  Apache-2.0 (not verified this session); VSDX spec published by Microsoft under its Open
  Specifications (terms not verified).
- APIs (Miro, Mural, Figma): reading the user's own boards with a token the user grants is the
  intended use; each requires registering an app with the vendor and an outbound call. Developer-terms
  details: not verified.

### D.4 Without AI and without foreign services
Feasible fully offline, Std only: Excalidraw (+clipboard, +library), tldraw, draw.io (incl.
compressed), JSON Canvas, Obsidian Excalidraw (raw JSON; compressed needs LZString port), BPMN DI,
yEd GraphML, VSDX subset, FreeMind, XMind, OPML, Markdown/text, CSV/TSV/spreadsheet paste, raster
images, SVG as image, PPTX/DOCX text extraction.
Needs a library (owner decision): PDF rendering (pdf.js Apache-2.0), general graph layout for
Mermaid/DOT/GraphML-without-positions (dagre MIT), WebP decode in Go (`golang.org/x/image`).
Needs a foreign service (user-initiated, owner decision): Miro REST, Mural API, Figma REST, link
previews. Needs AI/vision: photo-to-stickies, handwriting, raster-diagram recognition.

---

## Part E — ranked recommendation

Usage evidence (all imperfect): Miro claims 100M+ users ([2025 recap](https://miro.com/blog/2025-recap/));
Lucid is reported to claim 100M+ users across Lucidchart+Lucidspark (vendor claim seen only in a
search summary; primary URL not verified);
UX Tools 2024 survey (2,220 designers, a design-heavy sample) gives FigJam 48.8% of whiteboarding
([UX Tools](https://www.uxtools.co/survey/digital-whiteboarding/overview)); Excalidraw ~135k GitHub
stars, tldraw ~50k ([ossinsight](https://ossinsight.io/compare/excalidraw/excalidraw/tldraw/tldraw));
draw.io star count not verified. No independent market-share study found.

### Must (high value, Std, days each)
1. **Plain text / Markdown list / CSV / TSV / spreadsheet paste → stickies (grid) or outline.** Works
   for *every* incumbent: Miro, Mural and FigJam all export stickies as CSV; zero risk; smallest effort.
2. **Images and PDF pages → images, one frame per page.** Covers Jamboard (all PDF now), Freeform
   (PDF only), Microsoft Whiteboard (PNG), Confluence, Canva, and the "picture of everything" fallback
   for Miro/Mural/Lucid/FigJam. Raster images are Std; PDF needs pdf.js (one owner decision that also
   unlocks Tier "later" item 1).
3. **Excalidraw** (`.excalidraw`, clipboard paste, `.excalidrawlib`). Largest open whiteboard community;
   rich, documented JSON; maps nearly 1:1.
4. **draw.io** (`.drawio`/`.xml`, compressed and not). Huge diagram base, and the bridge: draw.io
   already converts Gliffy, VSDX and Lucidchart, so "open in draw.io, save, import here" is a
   documented path for Visio/Lucid users.
5. **JSON Canvas**. Open MIT spec, trivial, Obsidian user base close to an offline-first product.

### Should (good value, more effort or one decision)
6. **tldraw `.tldr`** — Std, but schema drift needs tolerant reading; smaller user base than Excalidraw.
7. **Mind maps: OPML, Markdown headings, FreeMind/Freeplane, XMind** — one shared tree-layout routine.
8. **Mermaid flowchart** — own subset parser plus layered layout (own or dagre); high value for
   developer teams; other Mermaid types later.
9. **Miro REST API importer** (user pastes a board link, authorises; items + connectors with captions
   become native). Only structured route out of the market leader; needs an app registration, an
   outbound call and an owner decision; tables, pen strokes, kanban and similar are not readable.
10. **SVG as editable vector (subset)** — makes Microsoft Whiteboard web exports and Excalidraw/tldraw
    SVG exports editable.
11. **VSDX subset** (shapes by master, text, connectors, pages) — Visio and Lucidchart's exchange format.
12. **Model extensions C.14 items 1–5** — they raise every importer above at once and should come
    before or with items 3–6.

### Later (high effort, fragile, or needs AI/foreign services)
1. **Vector-PDF reconstruction for Miro/Mural/Lucid** (the FigJam/Confluence method): one heuristic
   per vendor, breaks when vendors change their PDF writer; but it is the route users already know.
2. **Mural API** and **Figma REST (FigJam)** importers — structured, but each another vendor app and
   a smaller share than Miro in enterprise (no independent numbers).
3. BPMN 2.0 DI, yEd GraphML, DOT (with positions), PlantUML (not realistic without its engine).
4. PPTX/Google Slides slides → frames (text boxes Std; slide images need a renderer).
5. Photo of stickies → stickies (OCR/vision; AI optional only; Miro limits itself to English).
6. Never: `.rtb`, `.jam`, `.fig`, `.whiteboard` parsing (undocumented, ToS, may be encrypted).

Honesty rule for every importer: produce an import report — counts per source kind of
imported / approximated / left out (e.g. "12 connector labels dropped, 3 tables imported as
pictures") — the incumbents document losses in help pages; we can show them per file.

### Open points this session could not verify
Miro help pages directly (403); REST behaviour for unsupported item types and mind maps; Lucidspark
VSDX export; Lucid JSON export contents; ClickUp JSON schema; Excalidraw legacy binding fields and the
release that added `stickynote`; where draw.io embeds data in PNG/SVG; VSDX `Connects` details;
browser `DOMParser` entity limits; AFFiNE; MindManager; Keynote; EU Data Act format wording; licence
texts of draw.io, Excalidraw, lz-string, PapaParse, elkjs.
