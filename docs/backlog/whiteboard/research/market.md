# Online whiteboards: competitor teardown (as of 28 November 2026)

Research note for the whiteboard improvement. Every claim carries its source. "Not verified" means
the claim was looked for and not found in a source; it does not mean the feature is absent.

## 0. Method and its limits

- Sources were fetched on 2026-11-28. Official help centres, docs, changelogs and engineering blogs
  first; community forums and reviews only where nothing official was found, and marked as such.
- **help.miro.com, help.clickup.com and canva.com return HTTP 403 to automated fetches.** For these
  three, statements rest on search-engine excerpts of the official pages (the URL cited is the
  official page the excerpt came from) plus pages on miro.com / clickup.com that could be fetched.
  Treat these as one step less certain than a direct read. Exact current UI wording could not be
  checked.
- Apple's Freeform user guide returned 404 at the guessed URL; Freeform statements rest on the App
  Store listing and press.
- Nothing was tested hands-on. Interaction details (toolbar order, handle behaviour) are as the
  vendor documents them.
- Summaries are in my words; no long quotes.

Products: Miro, Confluence whiteboards, FigJam, Mural, Lucidspark (+Lucidchart), Microsoft
Whiteboard, Canva Whiteboards, tldraw, Excalidraw (+Excalidraw+), draw.io, Apple Freeform, ClickUp
Whiteboards, Notion, AFFiNE, Nextcloud Whiteboard.

---

## 1. Miro (the reference)

### 1.1 Objects

- **Sticky notes.** Up to 8 tags per sticky; tags are findable through board search; a "dimensions"
  option makes stickies the same size precisely
  ([help 360017572054](https://help.miro.com/hc/articles/360017572054), via excerpt).
  **Bulk mode**: type several ideas, each line becomes its own sticky
  ([miro.com/online-sticky-notes](https://miro.com/online-sticky-notes/)). A community thread reports
  bulk mode is not available when "AI Canvas mode" is on; staff said it would return, no date
  ([community 26206](https://community.miro.com/ask-the-community-45/bulk-mode-for-stickes-not-working-26206)) — not verified as current.
  Users have long asked for a default sticky size and "match size" — no evidence it shipped
  ([community idea 233](https://community.miro.com/wish-list-32/set-default-sticky-note-size-233)).
- **Shapes and shape packs.** Basic shapes on all plans; specialised diagramming packs only on
  Business, Enterprise, Education ([help 4403634496402](https://help.miro.com/hc/articles/4403634496402)).
  The 2025 recap names a dedicated diagramming canvas with 3,000+ shapes, layers and synced sharing
  ([2025 recap](https://miro.com/blog/2025-recap/)). Divider widgets (horizontal/vertical) added
  April 2026 ([April 2026](https://miro.com/blog/whats-new-april-2026/)).
- **Connection lines.** Line type straight / orthogonal ("elbowed") / curved, arrowheads, thickness,
  colour from the context menu; Shift constrains to horizontal/vertical/diagonal; Cmd/Ctrl while
  drawing disables snapping; double-click or "+T" adds a label, several labels per line allowed;
  label font/alignment cannot be changed; arrowhead size follows line thickness
  ([help 360017730733](https://help.miro.com/hc/articles/360017730733), via excerpt). Community asks
  for rounded elbows and a default connector style — open requests
  ([idea 6116](https://community.miro.com/ideas/connection-lines-with-rounded-elbows-6116),
  [idea 23156](https://community.miro.com/ideas/stop-the-zigzags-let-us-choose-default-connector-style-23156)).
  In REST API v2, connectors are not treated as entities the way items are
  ([REST reference](https://developers.miro.com/docs/rest-api-reference-guide), via excerpt).
- **Frames** are the unit of presentation, export-by-part and navigation (see 1.2, 1.3, 1.6).
- **Cards** (Miro cards, tool key D) and **Jira cards** (see 1.4)
  ([miro.com/shortcuts](https://miro.com/shortcuts/)).
- **Tables, Timelines, Kanban, Tree view** — one dataset, several views: Table + Timeline
  (2025), Kanban added Nov 2025, tree view Feb 2026
  ([Nov 2025](https://miro.com/blog/whats-new-november-2025/),
  [Feb 2026](https://miro.com/blog/whats-new-february-2026/)). Group show/hide/reorder controls
  (Apr 2026) ([April 2026](https://miro.com/blog/whats-new-april-2026/)). Tables built with "a new
  rendering engine" for complex widgets; a synced view can be made by copy-paste and updates across
  boards ([how we built Tables & Timelines](https://miro.com/blog/how-we-built-tables-and-timelines/)).
- **Synced copies** of content across boards; **Flip cards**; **Slides** (incl. PowerPoint import);
  **Docs** on the canvas (Markdown import/export of Docs, April 2026); **Prototypes**; **code
  widget** ([2025 recap](https://miro.com/blog/2025-recap/),
  [April 2026](https://miro.com/blog/whats-new-april-2026/),
  [code block widget post](https://medium.com/miro-engineering/the-miro-code-block-widget-an-approach-backed-by-research-684ad5d2a1cd)).
- **Embeds**: Figma frames, Looker, Power BI ([2025 recap](https://miro.com/blog/2025-recap/)).
- **Pen / smart drawing**: smart drawing converts strokes into shapes, stickies and lines (one stroke
  = one object, works best at 100 % zoom; erase a smart object by scribbling over ≥ 50 %); up to
  three presets across pen/highlighter/smart drawing; handwriting-to-text not possible
  ([help 360017572014](https://help.miro.com/hc/articles/360017572014), via excerpt). **Lasso**
  tool for selecting drawn or any objects
  ([help 360017730573](https://help.miro.com/hc/articles/360017730573), via excerpt).
- Mind maps: exist (Mind Map mode connectors are always angular per community
  [post](https://community.miro.com/ideas/better-lines-connectors-in-miro-8328)); detailed mind-map
  behaviour not verified.

### 1.2 Canvas interaction

- **Single-key tools** ([miro.com/shortcuts](https://miro.com/shortcuts/)): V select, H hand, T text,
  N sticky, S shapes, R rectangle, O oval, L line, D card, P pen, E eraser, C comment, F frame,
  M minimap, G grid; **Cmd/Ctrl+K command palette**; Cmd/Ctrl+F search; Alt+1 zoom to fit, Alt+2
  zoom to selection, Cmd/Ctrl+0 100 %; Cmd/Ctrl+D or Alt-drag duplicate, **Alt+arrow duplicates
  horizontally/vertically**; Cmd/Ctrl+G / Shift+G group/ungroup; Cmd/Ctrl+Shift+L lock,
  Cmd/Ctrl+Shift+P "protected lock"; PgUp/PgDn front/back; **Tab / Shift+Tab next/previous object,
  Cmd/Ctrl+arrows move between objects, Cmd/Ctrl+Shift+↑/↓ move into/out of a container (frame)**;
  Enter edits the object.
- Shortcut list opens from "?" in canvas controls or F1; **single-key shortcuts can be switched off**
  for assistive technology; Tab moves between toolbars/panels, arrows within them
  ([help 360017731033](https://help.miro.com/hc/articles/360017731033),
  [keyboard navigation 11997028019858](https://help.miro.com/hc/articles/11997028019858-Keyboard-navigation-while-working-on-boards), via excerpt).
- **Toolbars**: four toolbars; the board bar holds the main menu (three dots); pointer toggles
  Select/Hand ([help 360017730553](https://help.miro.com/hc/articles/360017730553), via excerpt).
  Object context menu: Shift hides it while working (community-reported,
  [idea 15783](https://community.miro.com/ideas/hide-view-object-context-menu-15783)). The exact
  order of the context toolbar is **not verified**.
- **Quick create**: hovering the blue dot on a selected shape previews where a new shape+connector
  will go; click adds it; drag the dot to an existing object to connect; "Insert shape" button in
  the object toolbar picks the type
  ([help 4403634496402](https://help.miro.com/hc/articles/4403634496402), via excerpt). In the newer
  "Smart Diagramming" panel the dot becomes a triangle (community report,
  [6228](https://community.miro.com/ask-the-community-45/how-do-i-turn-off-quick-diagram-creation-6228)).
- **Auto layout**: only documented for org charts from CSV (help, via excerpt
  [14066677626770](https://help.miro.com/hc/articles/14066677626770)). General auto layout for flows:
  not verified.
- **Navigation**: minimap toggle in zoom submenu; Frames panel to jump between and reorder frames,
  with list view ([help 360017730553](https://help.miro.com/hc/articles/360017730553), via excerpt).
  A Layers panel exists but users complain it manages layers, not an ordered object list, and is
  hidden from viewers (community,
  [29595](https://community.miro.com/ask-the-community-45/fix-miro-layers-current-behavior-versus-required-layer-object-and-viewer-controls-29595)).
  No outline beyond frames (moderator answer,
  [6432](https://community.miro.com/ask-the-community-45/how-to-using-outline-to-navigate-quickly-to-specific-sections-6432)).

### 1.3 Collaboration and facilitation

- **Attention management**: follow a collaborator by clicking their avatar; "Bring to me" and
  "Bring everyone to me"; followers stay until they move, zoom or click. Available to invited editors
  and space/team members; unregistered view/comment visitors get none of these
  ([help 360013358479](https://help.miro.com/hc/articles/360013358479), via excerpt). Exposed in
  the Web SDK "attention" namespace
  ([websdk attention](https://developers.miro.com/docs/websdk-reference-attention)).
- **Timer** on the collaboration toolbar; **timer and voting not on Free**
  ([help 360017730933](https://help.miro.com/hc/articles/360017730933),
  [360012753200](https://help.miro.com/hc/articles/360012753200),
  [pricing](https://miro.com/pricing/)).
- **Private mode**: new and edited stickies hidden until ended; "make names anonymous" makes sticky
  authorship anonymous permanently; ending it notifies everyone and names who ended it
  ([help 9794413310482](https://help.miro.com/hc/articles/9794413310482), via excerpt). Only
  sticky content is hidden — dot votes placed on stickies are not (staff reply,
  [community idea 658](https://community.miro.com/ideas/658)).
- **Presentation mode**: frames are slides, ordered in the Frames panel, "Present" top-right; a new
  presentation mode rolled out March–April 2026
  ([help 34307373858450](https://help.miro.com/hc/articles/34307373858450), via excerpt).
  **Talktrack** (recorded walkthrough) starts from frame 1 of the presentation flow (staff reply,
  [community 25502](https://community.miro.com/ask-the-community-45/talktrack-always-start-presentations-on-frame-1-25502)).
- **Miro Engage** (add-on): ranking and scales activities with live results
  ([April 2026](https://miro.com/blog/whats-new-april-2026/)).
- **Catch-up**: AI summary of recent board changes and comment threads
  ([2025 recap](https://miro.com/blog/2025-recap/)).
- Visitors: public link without registration ([help 360017572194](https://help.miro.com/hc/articles/360017572194), via excerpt).

### 1.4 Work items (Jira and others)

- **Jira Cards app**: convert stickies and Miro cards into Jira cards, **up to 50 items at once**;
  tags and start date of Miro cards are not preserved, assignee must be set again; real-time two-way
  sync needs **webhooks configured per Jira instance**; only one instance active at a time; Jira
  cards not editable in desktop/mobile apps
  ([help 8588617184402](https://help.miro.com/hc/articles/8588617184402), via excerpt;
  [marketplace](https://miro.com/marketplace/jira/)). Older community thread confirms updates from
  Jira did not appear without a webhook
  ([1076](https://community.miro.com/ask-the-community-45/jira-cards-bi-directional-sync-updates-made-in-jira-don-t-reflect-in-miro-1076)).
- **Jira in Tables/Timelines**: import Jira issues into a Table, two-way sync; fields without the
  Jira logo live only in Miro; one Jira instance per Table/Timeline. Plan gating conflicts between
  sources (help: Business + Enterprise Accelerate; April 2026 post: Enterprise Advanced)
  ([help 33772179950482](https://help.miro.com/hc/en-us/articles/33772179950482-Jira-cards-in-Tables-and-Timelines-FAQ),
  [April 2026](https://miro.com/blog/whats-new-april-2026/)).
- Tables also import with two-way sync from **Asana, monday.com, ClickUp, Trello**
  ([April 2026](https://miro.com/blog/whats-new-april-2026/)). Goals & Roadmaps sync with Jira and
  Azure DevOps ([2025 recap](https://miro.com/blog/2025-recap/)).
- Dependency lines as Jira issue links: **not verified** for Miro.

### 1.5 Templates

- Custom templates at Personal, Team, Company level; on Business anyone may publish company
  templates by default; on Enterprise only if the company admin allows (Admin Console › Security ›
  Sharing); admins create, edit/delete shared templates, see usage insights, mark "featured"
  templates ([help 360019018899](https://help.miro.com/hc/articles/360019018899), via excerpt).
  **Custom Blueprints** = Space templates ([help 28400360101010](https://help.miro.com/hc/articles/28400360101010)).
  80+ templates ship with AI Sidekicks/Flows built in ([2025 recap](https://miro.com/blog/2025-recap/)).

### 1.6 Import and export

- **Import guides** for Mural, Lucidspark, Lucidchart, Jamboard, Visio, draw.io, FigJam
  ([help 18656338276626](https://help.miro.com/hc/en-us/articles/18656338276626-Import-content-from-other-tools-to-Miro), via excerpt).
  - draw.io: export the diagram as .vsdx, import into a *new* board; no sync back
    ([help 11842913643538](https://help.miro.com/hc/articles/11842913643538), via excerpt).
  - Bulk diagram import table: Lucidspark PDF/VSDX, Visio VSDX
    ([help 32654343447442](https://help.miro.com/hc/en-us/articles/32654343447442-Bulk-import-diagrams-to-Miro)).
  - Mural: export PDF (needs edit access in Mural), import via "Import from Mural"; the outermost
    Mural area usually becomes a frame, inner areas become plain shapes; for exact layout Miro itself
    recommends a static image ([help 22856050009362](https://help.miro.com/hc/en-us/articles/22856050009362-Mural-to-Miro-import-guide-PDF), via excerpt).
  - Lucidspark: PDF export; one-way ([help 9549014537490](https://help.miro.com/hc/articles/9549014537490)).
  - FigJam: export PNG/JPG/PDF, import into Miro ([help 9549726138386](https://help.miro.com/hc/articles/9549726138386)).
  - Markdown files → Miro Docs; PDF onto canvas as Flows input (April 2026); Office, Google Docs and
    Sheets import ([April 2026](https://miro.com/blog/whats-new-april-2026/),
    [2025 recap](https://miro.com/blog/2025-recap/)).
- **Export**: image (Small/Medium/Large/Vector, plan-dependent; vector as PDF or SVG), PDF, **CSV**
  (text, card description/URL, tags); CSV not on tablet/mobile; on failure, export frame by frame
  ([help 360017572754](https://help.miro.com/hc/en-us/articles/360017572754-Board-export),
  [360020567820](https://help.miro.com/hc/articles/360020567820)). Miro Docs → Markdown
  ([April 2026](https://miro.com/blog/whats-new-april-2026/)).

### 1.7 Administration

- Board roles: owner, co-owner, editor, commenter, viewer; roles from direct invitation or default
  sharing settings; owners/co-owners can stop editors from changing sharing or inviting (advanced
  sharing, paid plans) ([help 360017572194](https://help.miro.com/hc/articles/360017572194), via excerpt).
- Public link without registration; **password for public boards** plan-dependent
  ([help 360017571194](https://help.miro.com/hc/articles/360017571194), via excerpt). Link expiry:
  **not verified**. Content Explorer (beta) for admins to manage sharing across boards
  ([help 38423211606802](https://help.miro.com/hc/en-us/articles/38423211606802-Manage-board-sharing-and-permissions-in-Content-Explorer-Beta)).
- **Data residency**: EU for all plans (Ireland primary, Germany backup); US, AU (and per pricing
  page Japan) Enterprise only; some processing may occur outside the region
  ([help 23084283851026](https://help.miro.com/hc/articles/23084283851026),
  [miro.com/data-residency](https://miro.com/data-residency/), [pricing](https://miro.com/pricing/)).
- **Enterprise Guard** (add-on): automatic discovery and classification of sensitive content, legal
  hold, content logs, eDiscovery export; **AI interaction logs** with admin-set retention
  ([enterprise-guard](https://miro.com/products/enterprise-guard/),
  [AI interaction logs](https://developers.miro.com/reference/ai-interaction-logs)). Audit logs:
  Enterprise only ([pricing](https://miro.com/pricing/)).
- **Trash**: restore within 90 days by default, admins can set 30/60/180; owners see their own,
  content admins see all; Free plan has no trash UI; restored boards of removed users go to the
  admin ([help 13359286699666](https://help.miro.com/hc/articles/13359286699666),
  [360017572614](https://help.miro.com/hc/articles/360017572614)). Ownership transfer: documented
  only in community answers (not verified officially).
- **AI admin**: Admin Console › Miro AI › Capabilities — each capability for everyone / specific
  teams / no one; moderation strictness; "Intelligent Guardrails" block AI on content of certain
  classification levels; MCP can be switched off under Apps & integrations; turning AI off is
  Enterprise/Education only per community
  ([help 32486862599442](https://help.miro.com/hc/en-us/articles/32486862599442-Miro-AI-admin-controls),
  [30884038804114](https://help.miro.com/hc/en-us/articles/30884038804114-Block-Miro-AI-usage-with-Intelligent-Guardrails),
  [community 18953](https://community.miro.com/ask-the-community-45/unable-to-turn-off-miro-ai-in-free-subscription-18953)).
- **Limits**: community answers from Miro-affiliated helpers cite a hard cap of 100,000 objects,
  performance degrading from ~1,000 and a recommendation to stay under 5,000; a few large images
  hurt more than many stickies
  ([5153](https://community.miro.com/ask-the-community-45/is-there-actually-any-limit-in-miro-5153),
  [3110](https://community.miro.com/ask-the-community-45/recommended-number-of-widgets-for-optimal-board-performance-3110)).
  Official help only advises splitting boards ([help 360013588560](https://help.miro.com/hc/articles/360013588560)).
  Free plan: 3 editable boards ([pricing](https://miro.com/pricing/)).

### 1.8 AI (brief)

Sidekicks (agents on the canvas), Flows (multi-step AI workflows on the canvas), generation of docs,
stickies, diagrams, tables, prototypes from a selection; "canvas as the prompt"; sticky clustering by
keyword/sentiment; May 2026: full board generation from one prompt, external agents may read/write
the canvas; connectors to ChatGPT, Claude, Copilot
([miro.com/ai](https://miro.com/ai/),
[newsroom May 2026](https://miro.com/newsroom/miro-takes-aim-at-the-gap-between-ai-potential-and-organizational-reality),
[2025 recap](https://miro.com/blog/2025-recap/)).
**Official MCP server** (all plans; disabled by default on Enterprise until an admin enables it;
daily tool-call limits by plan) next to REST API v2
([miro-mcp](https://developers.miro.com/docs/miro-mcp),
[MCP vs REST](https://developers.miro.com/docs/mcp-server-vs-rest-api)).

### 1.9 Architecture (public)

- Text is drawn on HTML5 canvas with Miro's own renderer, vector output so zoom does not force
  re-rasterising ([Miro engineering, text on canvas](https://medium.com/miro-engineering/how-we-learned-to-draw-text-on-html5-canvas-9f5613e64f5)).
- Sync model / CRDT: **not verified** (no public Miro source found).

### 1.10 Pricing signals

Free: 3 editable boards, no private boards, no voting/timer, no guest role. Starter: unlimited
boards, private boards, voting/timer, custom templates. Business: Jira two-way sync, SAML SSO,
diagram shape packs. Enterprise: audit logs, SCIM, non-EU residency, Enterprise Guard add-on
([pricing](https://miro.com/pricing/)). Vendors treat **facilitation tools, private boards and
templates** as the first paid step, **work-tool two-way sync and SSO** as the second, **governance**
as the top.

---

## 2. Atlassian Confluence whiteboards

- **Objects**: stickies (text and emoji only, resizable), text, pen (3 sizes), lines (straight and
  "dynamic", acting as connectors), shapes (+ "More shapes" library), **sections**, stamps and
  stickers, images, links (pages, Jira, web), Jira work items
  ([create and edit](https://support.atlassian.com/confluence-cloud/docs/create-and-edit-confluence-whiteboards/)).
- **Toolbar**: Hand, Cursor, Sticky, Pen, Text, Line, Shape, Section, Stamps/stickers, Template,
  Image; top bar: comments, details panel, Loom record, vote, private mode, timer, hide others'
  cursors; Rovo chat; background (dotted grid default) in More actions (same source).
- **Facilitation**: timer, voting, private mode, hide cursors, presenter mode
  ([collaborate](https://support.atlassian.com/confluence-cloud/docs/collaborate-with-your-team-using-whiteboards/)).
  Follow/summon: not verified.
- **Jira — the strongest native work-item integration found**
  ([integrate](https://support.atlassian.com/confluence-cloud/docs/integrate-whiteboards-into-your-atlassian-workflow/)):
  - Import by pasting a link, or a dialog with search by Rovo prompt, plain text or **JQL**, across
    Jira, JSM, Jira Product Discovery.
  - Create a work item from any sticky or shape with text via the floating toolbar; required fields
    adapt to space and work type.
  - **Smart sections**: a section carries a configured "action" (site, space, chosen field values);
    every Jira item dragged into the section gets those field values in Jira in real time; "Clear
    action" stops future application but leaves applied changes; undo does not reverse the Jira
    change; deleting a section deletes its contents
    ([smart sections](https://support.atlassian.com/confluence-cloud/docs/take-bulk-jira-actions-with-smart-sections/)).
  - **Lines become issue links**: draw a line between two Jira items, choose "Link issues" and a link
    type (e.g. blocked by), reverse direction; the line gets a label; unlinking removes the Jira link;
    links removed in Jira disappear from the board; deleting the line does **not** remove the Jira
    link ([link Jira](https://support.atlassian.com/confluence-cloud/docs/link-jira-issues-from-your-whiteboard/)).
  - Embed a whole whiteboard as a Smart Link in Jira, Confluence, Trello.
- **Import** from Miro (vector PDF), Mural (PDF), FigJam (PNG/JPG/PDF) — file-based. Conversion:
  Miro frames → rectangles; drawings/embeds/GIFs/stamps → images; Miro Jira cards → Jira Smart
  Links; tables → lines+rectangles; tags → text in rectangles; mind maps → rectangles+connectors.
  Lost: comments, **connectors** (must be redrawn), rotation, locks, Talktrack; colours mapped to
  nearest; unsupported shapes → images. Max 20,000 elements, 100 MB; bulk importers for Miro
  Enterprise exports and Mural
  ([import](https://support.atlassian.com/confluence-cloud/docs/import-to-whiteboards-from-miro-mural-and-figjam/),
  [multiple Miro boards](https://support.atlassian.com/confluence-cloud/docs/import-multiple-miro-boards-to-confluence/)).
- **Export**: PDF, PNG, JPG; whole board or selected area
  ([export/import](https://support.atlassian.com/confluence-cloud/docs/export-or-import-your-whiteboard/)).
- **Limits**: 200 simultaneous collaborators, 20,000 elements per board
  ([limits](https://support.atlassian.com/confluence-cloud/docs/collaboration-limits-on-whiteboards/)).
- **Plans**: Free 3 active whiteboards per user, no board-level permissions, no smart sections /
  smart connectors; Standard 10, board permissions like other content; Premium/Enterprise unlimited,
  smart sections and smart connectors; boards over the limit become read-only
  ([plans](https://support.atlassian.com/confluence-cloud/docs/understand-confluence-whiteboards-plans-and-features/)).
- **AI (Rovo)**: generate related stickies, "Group related", summarise
  ([Rovo in whiteboards](https://support.atlassian.com/confluence-cloud/docs/atlassian-intelligence-in-confluence-whiteboards/)).
- **Architecture**: homegrown WebGL2 renderer ("Canvas"), persistent rAF game loop with Capture
  (input, state machines) → Update (Entity Component System) → Render phases; target 5K elements
  with 50 collaborators at ≥ 60 fps; software hit-testing; GPU instancing, partial buffer updates,
  visibility culling via a sparse 2048×2048 tile map; three text renderers tried; SVG fallback
  prototyped for no-GPU environments
  ([Rendering like butter](https://www.atlassian.com/blog/atlassian-engineering/rendering-like-butter-a-confluence-whiteboards-story),
  follow-up [GPU rendering shapes and connectors](https://www.atlassian.com/engineering/gpu-rendering-shapes-and-connectors-in-confluence-whiteboards) — not read).
- Not available in Atlassian Government environments (all sources above).

---

## 3. FigJam

- **UI** ([explore FigJam](https://help.figma.com/hc/en-us/articles/15300412458647)): bottom
  toolbar in four groups — Navigation (Hand, Move); Objects (marker, highlighter, washi tape,
  eraser, Sticky, Shape, Connections); Tools (Text, Sections, Tables, Stamps/Emotes, Comments,
  Actions/AI); **Inserts "+"** (templates, widgets, plugins, sticker packs, component libraries,
  timer, mind maps, face stamps, code blocks, media/links). Top right: spotlight, music, voting,
  templates, Share. Dot grid.
- **Stickies**: square or rectangular; height grows with text; drag side to widen, corner to scale;
  no rotation; text only; random colour per session, recolour many at once; **author name at the
  bottom by default**, toggle per sticky; **Cmd/Ctrl+Enter creates a blank sticky beside the
  selected one with the caret in it**; S places a sticky
  ([stickies](https://help.figma.com/hc/en-us/articles/1500004414322)). Anonymity is per sticky only;
  users ask for a file-level setting ([forum 8801](https://forum.figma.com/suggest-a-feature-11/bring-truly-anonymous-sticky-notes-to-figjam-8801)).
- **Connectors**: bent, curved, straight; X/Shift+L bent, L straight, tool stays active; endpoints
  snap to sides and follow objects; Cmd/Ctrl attaches to any point; endpoints may be free; manual
  path handles (no auto-routing documented); label text (bold/strikethrough only) draggable along
  path; arrowheads none/solid/line/triangle/diamond per end; solid/dashed, thin/thick; quick create
  adds connectors automatically; Mermaid or AI generate editable diagrams
  ([connectors](https://help.figma.com/hc/en-us/articles/1500004414542)).
- **Quick create**: hover the blue dot on a selected shape → pick a new shape+connector in that
  direction; Cmd/Ctrl+Return places a new shape next to the original
  ([quick create, mirror of Figma help](https://figma-signup.helpjuice.com/work-on-boards/build-faster-with-quick-create-in-figjam)).
- **Tidy up**: arrange stickies/shapes into a uniform grid, adjust spacing, reorder keeping spacing
  ([Work on boards section](https://help.figma.com/hc/en-us/sections/15329445881111-Work-on-boards)).
- **Sections**: labelled areas, move together, can be hidden, linkable; **tables** with CSV import;
  shape libraries (AWS, Azure, GCP) ([explore FigJam](https://help.figma.com/hc/en-us/articles/15300412458647)).
- **Facilitation**: **Spotlight** (others follow your view; presenter can show another
  collaborator's view while keeping the spotlight); **timer** anyone can start/pause/add/stop;
  **voting** with a prompt and a per-person vote count, choices hidden until the session ends;
  music; open sessions for visitors
  ([meetings section](https://help.figma.com/hc/en-us/sections/1500000700042),
  [timer](https://help.figma.com/hc/en-us/articles/4402269549591),
  [voting, mirror](https://figma-signup.helpjuice.com/en_US/run-meetings/run-voting-sessions-in-figjam)).
  **Stamps** (permanent, editors) vs **emotes** (temporary, viewers too); not customisable
  ([stamps](https://help.figma.com/hc/en-us/articles/1500004290981)). **Cursor chat** with "/", not
  logged; **high five** by holding H near a cursor; **audio** on paid plans, admins can disable
  ([audio](https://help.figma.com/hc/en-us/articles/1500004414622),
  [cursor chat, mirror](https://figma-signup.helpjuice.com/send-messages-with-cursor-chat)).
- **Jira widget**: select stickies → turn into issues (project + type chosen); import issues /
  projects; edit assignee, priority, status, type on the canvas; refresh button pulls latest from
  Jira; Jira is the source of truth; Jira Cloud only
  ([marketplace](https://marketplace.atlassian.com/apps/1228454),
  [Atlassian community post](https://community.atlassian.com/t5/App-Central/Make-meetings-more-actionable-with-Jira-and-FigJam/ba-p/1992779)).
  Asana and GitHub integrations exist; sync details **not verified**.
- **Import**: images, video, PDF, **CSV → tables**, Figma Design objects, boards from Miro, Mural,
  Lucid, Jamboard (PDF-based); Mural import keeps text editable and objects movable; Jamboard frames
  arrive as images, one section per page
  ([import/export](https://help.figma.com/hc/en-us/articles/1500007927941),
  [Mural import](https://help.figma.com/hc/en-us/articles/24196705785111),
  [Jamboard, mirror](https://figma-signup.helpjuice.com/import-and-export-1/migrate-google-jamboards-to-figjam)).
- **Export**: PNG/JPG (part or whole), PDF, **CSV of stickies and tables**, copy to Figma Design
  ([import/export](https://help.figma.com/hc/en-us/articles/1500007927941)).
- **AI**: sort stickies by topic, colour, author, stamp count or type into a new section; summarise
  ≥ 2 stickies into a new object; generate diagrams/templates; paid plans; OpenAI-powered
  ([AI tools](https://help.figma.com/hc/en-us/articles/16822138920343),
  [sort and summarise, mirror](https://figma-signup.helpjuice.com/organization-tools/sort-and-summarize-stickies-with-figjam-ai)).
  **Agents** (28 Apr 2026): MCP skill `figma-use-figjam` reads and writes boards, `get_figjam`
  pulls board content back into code, `generate_diagram` builds architecture/ERD diagrams from
  Markdown; free during beta, later paid
  ([FigJam is your coding agent's whiteboard](https://www.figma.com/blog/figjam-your-coding-agents-whiteboard/)).
- **Architecture** (Figma platform): server-authoritative, per-document server process, property-level
  last-writer-wins ("CRDT-inspired, not a CRDT"), client-generated IDs, fractional indexing for
  order, parent link + position stored as one property, offline edits reapplied on reconnect, undo
  that never overwrites others' later edits
  ([How Figma's multiplayer works, 2019](https://www.figma.com/blog/how-figmas-multiplayer-technology-works/)).
  Rendering now on WebGPU ([Figma rendering: WebGPU](https://www.figma.com/blog/figma-rendering-powered-by-webgpu/) — title only, not read).
- **Pricing**: AI credits per seat; other FigJam gating not readable from the pricing page
  ([pricing](https://www.figma.com/pricing/)).

---

## 4. Mural

- **Objects**: stickies, text, shapes/diagramming, icons (Noun Project), GIFs (GIPHY), images
  (Unsplash), comments; **areas** (outer area exports become Miro frames, per Miro's importer)
  ([features](https://mural.co/features)).
- **Facilitation** — Mural's historic strength: **summon** to the facilitator's position (facilitator
  right only), **laser pointer** trail, **timer** with audible end, **outline** (guided order of
  areas), **private mode** (facilitator cursors stay visible), **super lock** (only facilitators can
  move), **hide cursors**, **confetti**, visitor names toggle per workspace, **Quick Talk** voice,
  **content library** of reusable groups across murals, **copy formatting**; facilitator is a
  distinct permission next to view and edit
  ([features](https://mural.co/features),
  [8 features, Nov 2020](https://www.mural.co/blog/8-new-features-for-facilitation-superheroes),
  [Helsinki guide mirroring Mural docs](https://helpdesk.it.helsinki.fi/en/instructions/other-instructions/best-practices-remote-facilitation-tool-mural),
  [Mural learning](https://learning.mural.co/courses/basics-running-meetings)). Voting with
  stars/dots: third-party guide only.
- **Jira**: issues import as stickies showing status and priority; export one or many stickies to
  new Jira issues by right-click; two-way sync of summary, status, priority (Cloud and Data Center);
  Business/Enterprise ([June 2024 release](https://mural.co/blog/june-2024-latest-releases),
  [integrations/jira](https://mural.co/integrations/jira)). Sync frequency: not verified.
- **Export**: PNG, PDF, **ZIP of HTML + data**, CSV
  ([Mural learning: export](https://learning.mural.co/lessons/export-murals),
  [status incident Apr 2025](https://status.mural.co/incidents/qh7qpw8z2x37)). PDF export lets you
  choose all / selection / outline (per Confluence and FigJam migration notes — not verified on a
  Mural page).
- **Admin**: data residency for Enterprise at no extra cost, chosen when a workspace is created,
  visible per workspace to company admins; password and expiry on visitor links; audit logs, BYOK
  ([press release](https://www.mural.co/press-releases/introducing-data-residency),
  [enterprise](https://mural.co/enterprise), [security](https://mural.co/security)).
- **AI**: Mural AI, MCP and "Compose" linked from features page; details not verified.
- **Architecture**: moved from DOM to a custom canvas engine split into a Mural engine (app concepts
  → primitive ASTs) and a target-agnostic render engine (canvas in-app, PDF/SVG for export); +80 %
  frames ≥ 30 fps ([Performant paintings, Mar 2021](https://dev.to/mural/performant-paintings-building-a-canvas-render-engine-4506)).

---

## 5. Lucidspark (+ Lucidchart)

- **Facilitation**: collaborator colours (each person's cursor, stickies and drawings get a colour;
  legend panel; choose "My color"); show authors on stickies; **breakout boards** (up to 50, any
  editor creates, Enterprise); facilitator tools (laser, "Take the lead", broadcast announcements,
  timer, start voting, hide or lock objects); up to 20 live cursors; Visual Activities (rank on a
  slider/matrix, sort into categories, results by average/all/individual); assign comments as tasks
  ([features for collaboration, updated Nov 2026](https://lucid.co/blog/lucidspark-features-for-collaboration),
  [breakout boards](https://help.lucid.co/hc/en-us/articles/15155077580692)).
- **Voting** (Team/Enterprise): private voting option, countdown timer visible to all, end on timer
  ([voting](https://help.lucid.co/hc/en-us/articles/14995416237460)). **Private mode**: all can
  take part, only Enterprise can start ([private mode](https://help.lucid.co/hc/en-us/articles/26777352301460)).
  Timer on Team/Enterprise ([timer](https://help.lucid.co/hc/en-us/articles/14593927055508)).
- **Jira — the most explicit sync model found** ([Lucid Cards for Jira](https://help.lucid.co/hc/en-us/articles/14943046626964)):
  Enterprise; import by filters, JQL or AI; **Quick Import** of a JQL result into a Dynamic Table,
  Timeline or Frame, ≤ 200 issues per sync, optionally removing items that no longer match; create
  issues; right-click a sticky → Convert to card → Jira issue; paste Jira cards copied from Miro or
  Mural and re-link them; parent cards show child progress; **three sync modes: two-way (pausable),
  pull only, manual**; viewers see last-synced values; multiple Jira instances with a default.
- **Import**: Miro and Mural via vector PDF "Board Import" (PDF ≤ 400 MB), Mural CSV → stickies or
  cards, FigJam by copy-paste, CSV line → card/sticky, PNG/PDF as static image, Board Import API;
  Lucid warns to expect reworking 20–30 % of migrated content
  ([import files](https://help.lucid.co/hc/en-us/articles/15178812313492),
  [Miro import](https://help.lucid.co/hc/en-us/articles/23326706939412),
  [Mural import](https://help.lucid.co/hc/en-us/articles/23326608846484)).
- **Lucidchart** (diagram depth): Smart Containers group a dataset's values into containers;
  conditional formatting; data linking (Enterprise); imports from Visio (VSDX best), Gliffy,
  draw.io, OmniGraffle
  ([smart containers](https://help.lucid.co/hc/en-us/articles/14690463943572),
  [conditional formatting](https://help.lucid.co/hc/en-us/articles/16293796201108),
  [data linking](https://lucid.co/blog/make-your-diagrams-dynamic-with-data-linking),
  [Lucidchart import](https://help.lucid.co/hc/en-us/articles/16389149809428)).

---

## 6. Microsoft Whiteboard

- Ink-first: ink-to-shape for squares, rectangles, triangles, circles, hexagons, pentagons,
  parallelograms (switchable in Settings); ink beautification (2019); eight reactions; templates
  ([tips](https://support.microsoft.com/en-us/whiteboard/tips-and-tricks-for-microsoft-whiteboard),
  [reactions](https://support.microsoft.com/en-us/whiteboard/select-shapes-and-reactions-in-whiteboard),
  [2019 blog](https://techcommunity.microsoft.com/t5/Office-365-Blog/Whiteboard-in-Teams-meetings-integration-ink-grab-and-ink/ba-p/376979)).
- **Loop components** created on the board and pasted into Teams/Outlook stay live; Forms polls as
  Loop components; Follow; lock/unlock (unlock all at once); links and playable video; external
  collaboration in Teams meetings when admins allow
  ([Loop in Whiteboard](https://support.microsoft.com/en-us/loop/loop-components-in-whiteboard),
  [what's new](https://support.microsoft.com/whiteboard/what-s-new-in-microsoft-whiteboard)).
- **Export**: image, standard or high resolution (web: SVG, iOS: PNG)
  ([export](https://support.microsoft.com/en-us/whiteboard/export-a-whiteboard),
  [export/transfer/delete](https://support.microsoft.com/en-us/whiteboard/export-transfer-or-delete-a-whiteboard)).
- **Governance**: boards are files in OneDrive, so retention, quota, legal hold, DLP apply as for any
  OneDrive file; legacy Azure-stored boards lacked these and are being retired (2026 deadlines
  differ between pages)
  ([manage data](https://learn.microsoft.com/microsoft-365/whiteboard/manage-data-organizations),
  [migration](https://support.microsoft.com/en-us/whiteboard/migration-of-whiteboards-from-azure-to-onedrive)).
- Copilot in Whiteboard: not verified (Copilot features found are for "Ink Canvas", a separate app).

## 7. Canva Whiteboards (from search excerpts; canva.com refuses fetches)

- A presentation page can be **expanded into an infinite whiteboard** (launch Aug 2022); sticky notes
  with author; synced timer with 10-seconds-left and time-up alerts
  ([Computerworld 2022](https://www.computerworld.com/article/1612736/canva-launches-whiteboards-for-graphic-designers-predesign-process.html),
  [canva.com/online-whiteboard](https://www.canva.com/online-whiteboard/),
  [Canva help: Whiteboards](https://www.canva.com/help/whiteboards/)). Everything else not verified.

## 8. tldraw (SDK + tldraw.com)

- React infinite-canvas SDK: built-in draw, text, arrows (elbow arrows since v3.13), custom shapes and
  tools, record store + signals, undo/redo, alignment/distribution, dark mode, accessibility (WCAG
  2.2 AA claim in v4.0); v5.3 anchored comment threads; v5.5 smart typography in rich text
  ([tldraw.dev](https://tldraw.dev/), [releases](https://tldraw.dev/releases)).
- **Licence**: source-available, not OSI open source; production needs a licence key (trial 100
  days, commercial, or hobby with "made with tldraw" watermark); keys validated client-side, work
  offline ([licence](https://tldraw.dev/community/license)).
- **Sync**: server holds the authoritative document (`TLSocketRoom`), clients apply changes
  optimistically then push/pull/rebase "git-like"; one room per Durable Object on Cloudflare with
  SQLite storage, or any JS WebSocket backend; assets via your own `TLAssetStore`; client and server
  versions must match; auth and rate limits are yours
  ([sync](https://tldraw.dev/docs/sync),
  [TLSyncClient](https://tldraw.dev/reference/sync-core/TLSyncClient)).
- **Agent starter kit** (MIT): agent reads screenshots plus structured shape data, acts through typed
  actions, streams results onto the canvas; multi-provider
  ([agent kit](https://tldraw.dev/starter-kits/agent), [AI docs](https://tldraw.dev/docs/ai)).

## 9. Excalidraw (+ Excalidraw+)

- MIT; infinite canvas, minimap, rectangles/diamonds/ellipses/arrows/lines/free draw/text/sticky
  notes/frames/web embeds/laser/eraser; **arrow binding, labelled arrows, elbow arrows**; libraries;
  image crop; export PNG, SVG, clipboard, `.excalidraw` JSON; E2E-encrypted collaboration; browser
  autosave; **Mermaid paste → editable shapes**; text-to-diagram
  ([GitHub](https://github.com/excalidraw/excalidraw)).
- **Collaboration model**: server only relays encrypted messages; elements merged by id;
  `version` increments on each edit, higher wins; ties broken by random `versionNonce`; deletes are
  tombstones (`isDeleted`); multiplayer undo was unsolved in 2020 (stack cleared on remote update)
  ([P2P collaboration, 2020](https://plus.excalidraw.com/blog/building-excalidraw-p2p-collaboration-feature),
  [E2EE](https://plus.excalidraw.com/blog/end-to-end-encryption)).
- **Excalidraw+** ($6/user/month): unlimited scenes and folders, cloud saving, view/edit rights,
  read-only links and embeds, comments, presentations from frames, voice hangouts and screen share,
  teams, PDF/PPTX export of frames, 100 AI requests/day or own key, **MCP and REST API (beta)**,
  SOC 2 Type 2 ([pricing](https://plus.excalidraw.com/pricing), [plus](https://plus.excalidraw.com/)).

## 10. draw.io / diagrams.net

- **Sketch editor theme** = whiteboard: endless canvas, simple toolbar, hand-drawn style, sticky
  notes, double-click canvas opens a shape picker with search, libraries (software, network,
  flowchart, floor plan, electrical, threat modelling, racks), hover arrows to connect, freehand
  (saved as transparent images), Outline panel for big canvases; also the Confluence "Board" macro
  ([online whiteboard](https://www.drawio.com/docs/getting-started/online-whiteboard/),
  [Board macro](https://drawio.com/blog/drawio-board-macro)).
- **Bring-your-own-storage**: load and save go browser ↔ chosen storage directly; few server
  functions remain (e.g. PDF generation, Gliffy import); lockdown/governance config options
  ([policy updates](https://drawio.com/blog/policy-updates),
  [governance lockdown](https://drawio.com/blog/data-governance-lockdown)).
- **Import**: .drawio/.xml, Gliffy, .vsdx, .vsd/.vst (in browser), Lucidchart, PNG/SVG/JPEG; **Export**:
  PNG (with embedded diagram XML — drag back in to edit), SVG (with XML), JPEG, GIF, PDF, HTML,
  XML, VSDX ([import formats](https://www.drawio.com/docs/manual/import/import-formats/),
  [export](https://www.drawio.com/docs/manual/export/)). Mermaid/PlantUML/CSV: not verified here.

## 11. Apple Freeform

- Board holds photos, video, audio, documents, PDFs, links, stickies; start Messages/FaceTime with
  collaborators from a board ([App Store](https://apps.apple.com/app/freeform/id6443742539)).
  **Scenes** (saved views) announced for iOS 18 ([MacRumors](https://www.macrumors.com/2024/03/11/ios-18-macos-15-freeform-app-scenes/));
  several connection points per line in iOS 18 ([Gadget Hacks](https://ios.gadgethacks.com/how-to/freeform-ios-18-features/));
  iOS 26.4 Creator Studio adds a premium content hub, image generation, super resolution
  ([Gadget Hacks](https://apple.gadgethacks.com/news/ios-264-apple-creator-studio-update-freeform-features-explained/)).

## 12. ClickUp Whiteboards

- Convert a shape, sticky or text box into a **real ClickUp task** in one click (assignees, due
  dates); embed existing tasks and Docs and edit them in a sidebar; smart connectors and automatic
  layout for flowcharts; presentation mode frame by frame; AI (Brain) generates editable flowcharts;
  free plan with unquantified limits
  ([features](https://clickup.com/features/whiteboards),
  [help 17217215332887](https://help.clickup.com/hc/en-us/articles/17217215332887-Add-tasks-and-Docs-to-a-Whiteboard), via excerpt,
  [changelog](https://feedback.clickup.com/changelog/clickup-whiteboards-are-officially-live)).
- Bulk conversion of many selected objects: open feature requests; not verified as shipped
  ([feedback](https://feedback.clickup.com/feature-requests/p/convert-multiple-whiteboard-objects-to-tasks)).

## 13. Notion

No canvas/whiteboard feature found in the official release notes
([notion.com/releases](https://www.notion.com/releases)); third parties state Notion has no native
infinite canvas ([mockflow](https://mockflow.com/blog/notion-whiteboard)). Treat as "no".

## 14. AFFiNE (open source)

- One document in two modes: page and **edgeless** canvas; any doc block can move onto the canvas;
  stickies, shapes, connectors, mind maps (connectors between sub-nodes), frames as slides with
  presentation; frames insertable into pages
  ([README](https://github.com/toeverything/affine),
  [core concepts](https://docs.affine.pro/core-concepts/blocks-that-assemble-your-next-docs-tasks-kanban-or-whiteboard),
  [0.8.0](https://affine.pro/blog/affine-080-launch-week-day4),
  [Sep update](https://affine.pro/blog/whats-new-affine-sep),
  [0.10.0](https://affine.pro/blog/affine-0-10-0-launch-week-day-3-5-make-your-mind-flow-form-doc-to-slides)).
- Local-first on Yjs/CRDT (BlockSuite, y-octo, OctoBase); self-hostable (Docker Compose, Postgres,
  Redis); Community Edition MIT ([README](https://github.com/toeverything/affine),
  [docs](https://docs.affine.pro/)).

## 15. Nextcloud Whiteboard (open source)

- AGPL-3.0, built on a Nextcloud fork of Excalidraw; client-first (IndexedDB, "semi-offline") with a
  Node WebSocket collaboration server (JWT shared with Nextcloud); timers and votes as session data
  (memory or Redis, TTL 24 h default); board recording via headless Chromium + ffmpeg (can be
  disabled); presentation and screen follow; admin can hide public Excalidraw libraries, set image
  size limits; Prometheus metrics; v2.1.2 for Nextcloud 31–35
  ([README](https://github.com/nextcloud/whiteboard),
  [app store](https://apps.nextcloud.com/apps/whiteboard)).

---

## 16. Synthesis

### 16.a Feature matrix

Legend: **Y** documented in a cited source · **P** partial / add-on / plan-gated / via app · **N**
not found in the reviewed documentation of a product where it would appear (absence not proven) ·
**?** not verified either way. Columns: Miro, CNF (Confluence), FJ (FigJam), MUR (Mural), LS
(Lucidspark), MSW (MS Whiteboard), CAN (Canva), TLD (tldraw), EXC (Excalidraw/+), DIO (draw.io),
FRF (Freeform), CU (ClickUp), AFF (AFFiNE), NCW (Nextcloud).

| Capability | Miro | CNF | FJ | MUR | LS | MSW | CAN | TLD | EXC | DIO | FRF | CU | AFF | NCW |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Stickies show author | ? | ? | Y default | ? | Y option | ? | Y (review) | ? | ? | ? | ? | ? | ? | ? |
| Bulk sticky creation | Y lines | ? | N | ? | Y CSV | ? | ? | ? | ? | ? | ? | ? | ? | ? |
| "Next sticky" key | ? | ? | Y Cmd+Enter | ? | ? | ? | ? | ? | ? | ? | ? | ? | ? | ? |
| Sticky tags | Y (8) | ? | ? | ? | ? | ? | ? | ? | ? | ? | ? | ? | ? | ? |
| Straight/elbow/curved connectors | Y | P straight+dynamic | Y | ? | ? | ? | ? | Y elbow | Y elbow | Y | P multi-point | ? | ? | ? |
| Connector labels | Y several | ? | Y | ? | ? | ? | ? | ? | Y | Y | ? | ? | Y | ? |
| Quick-create from edge | Y blue dot | ? | Y blue dot | ? | ? | ? | ? | ? | ? | Y hover arrows | ? | ? | P | ? |
| Shape libraries | P paid packs | Y more shapes | Y cloud libs | P | ? | ? | ? | N | Y libraries | Y | P content hub | ? | ? | Y libraries |
| Ink → shape | Y smart drawing | ? | ? | ? | ? | Y | ? | ? | ? | ? | ? | ? | ? | ? |
| Lasso | Y | ? | ? | ? | ? | ? | ? | ? | ? | ? | ? | ? | ? | ? |
| Frames / sections | Y | Y sections | Y sections | Y areas | Y | ? | ? | Y frames | Y frames | ? | ? | Y | Y | ? |
| Tables | Y | ? | Y | ? | Y dynamic | ? | ? | ? | ? | ? | ? | ? | Y database | ? |
| Kanban/timeline views | Y | ? | ? | ? | Y timeline | ? | ? | N | N | ? | ? | Y (host app) | Y database views | N |
| Mind map | Y | ? (imports flatten) | Y | ? | ? | ? | ? | N | N | ? | ? | ? | Y | N |
| Code block | Y | ? | Y | ? | ? | ? | ? | ? | ? | ? | ? | ? | ? | ? |
| Embeds / link cards | Y | Y Smart Links | Y | ? | ? | Y links, video | ? | Y bookmarks | Y web embeds | ? | Y links | Y tasks, docs | Y | ? |
| Tidy up / auto layout | P org chart | ? | Y tidy up | ? | P AI sort | ? | ? | Y align/distribute | ? | ? | ? | Y auto layout | ? | ? |
| Command palette | Y Cmd+K | ? | Y Cmd+/ | ? | ? | ? | ? | ? | ? | ? | ? | ? | ? | ? |
| Keyboard object traversal | Y Tab | ? | ? | ? | ? | ? | ? | P a11y claim | ? | ? | ? | ? | ? | ? |
| Minimap | Y | ? | ? | ? | ? | ? | ? | ? | Y | P outline | ? | ? | P navigator | ? |
| Follow / bring everyone | Y | ? | Y spotlight | Y summon | Y take the lead | Y follow | ? | N | ? | N | ? | ? | ? | Y follow |
| Timer | P paid | Y | Y | Y | P paid | ? | Y | N | ? | ? | ? | ? | ? | Y |
| Voting | P paid | Y | Y | ? | P paid | P Forms poll | ? | N | ? | ? | ? | ? | ? | Y |
| Private mode | Y | Y | ? | Y | P Ent starts | ? | ? | N | N | ? | ? | ? | ? | ? |
| Facilitator role / super lock | ? | ? | ? | Y | Y | ? | ? | N | N | ? | ? | ? | ? | ? |
| Breakout boards | ? | ? | ? | ? | P Ent | ? | ? | N | N | ? | ? | ? | ? | ? |
| Present frames as slides | Y | Y presenter | ? | ? | ? | ? | ? | ? | P (+) | ? | ? | Y | Y | Y |
| Recorded walkthrough | Y Talktrack | P Loom | ? | ? | P Loom | ? | ? | N | N | ? | ? | ? | ? | Y recording |
| Comments / mentions | Y | Y | Y | Y | Y + tasks | ? | ? | Y v5.3 | P (+) | ? | ? | Y | ? | ? |
| Stamps / reactions | ? | Y | Y | ? | ? | Y (8) | ? | ? | ? | ? | ? | ? | ? | ? |
| Sticky → work item | P Jira app, ≤50 | Y Jira | P Jira widget | P Jira | P Jira (Ent) | N | ? | N | N | N | N | Y native task | ? | N |
| Two-way tracker sync | P webhooks | P live Jira items | P refresh | P | P 3 modes | N | ? | N | N | N | N | Y native | ? | N |
| Lines → dependencies | ? | Y issue links | ? | ? | ? | N | ? | N | N | N | N | ? | ? | N |
| Drop-zone bulk update | ? | P smart sections (Premium) | ? | ? | ? | N | ? | N | N | N | N | ? | ? | N |
| Live query import | P Tables | Y JQL | ? | ? | Y JQL ≤200 | N | ? | N | N | N | N | n/a | ? | N |
| Team/company templates | Y governed | Y | Y | Y | ? | Y | ? | N | ? | ? | ? | Y | ? | ? |
| Import competitor boards | Y many | Y Miro/Mural/FigJam (PDF) | Y Miro/Mural/Lucid/Jamboard | ? | Y Miro/Mural/FigJam | ? | ? | N | ? | Y Visio/Gliffy/Lucid | ? | ? | ? | ? |
| Export PNG/PDF/SVG | Y | P PNG/JPG/PDF | P PNG/JPG/PDF | P PNG/PDF | ? | P image | ? | ? | Y PNG/SVG (+PDF/PPTX) | Y +VSDX/HTML | ? | ? | ? | ? |
| Export data (CSV) | Y | N | Y stickies, tables | Y | ? | N | ? | ? | N | N | ? | ? | ? | ? |
| Open file format | N | N | N | P HTML zip | N | N | ? | P JSON store | Y .excalidraw | Y XML in PNG/SVG | ? | ? | ? | ? |
| Password / expiring link | P password | ? | ? | Y | ? | ? | ? | n/a | ? | n/a | ? | ? | ? | ? |
| Data residency choice | Y EU all plans | ? | ? | P Ent | ? | P via M365 | ? | self-host | self-host | own storage | ? | ? | self-host | self-host |
| Audit log | P Ent | ? | ? | Y | ? | P via M365 | ? | n/a | ? | n/a | ? | ? | P planned EE | ? |
| Trash with admin retention | Y 30–180 d | ? | ? | ? | ? | P via OneDrive | ? | n/a | ? | n/a | ? | ? | ? | ? |
| AI admin switches | Y per capability | ? | P audio switch only seen | ? | ? | ? | ? | n/a | ? | n/a | ? | ? | ? | n/a |
| Agent / MCP access | Y MCP + REST | P Rovo | Y MCP (beta) | ? | P import API | ? | ? | Y agent kit | P (+) beta | ? | ? | ? | ? | ? |
| Self-host | N | ? | N | N | N | N | N | Y (licence key) | Y MIT | Y | N | N | Y MIT | Y AGPL |
| Offline editing | ? | ? | P reapply on reconnect | ? | ? | ? | ? | ? | Y local autosave | P desktop app | ? | ? | Y local-first | P semi-offline |
| Published element limit | 100k (community only) | 20k, 200 people | ? | ? | ? | ? | ? | ? | ? | ? | ? | ? | ? | ? |

### 16.b Table stakes (≥ 3 products, documented)

1. **Infinite canvas with single-letter tool keys and space-drag pan** — Miro, FigJam, Excalidraw,
   tldraw, draw.io.
2. **Stickies as the primary object, with authorship visible** — authorship documented in FigJam
   (default on), Lucidspark (option) and Canva (review); resizable stickies in Confluence, Miro
   (dimensions), FigJam.
3. **Connectors that stay attached and offer straight / elbow / curved with labels and per-end
   arrowheads** — Miro, FigJam, Excalidraw (elbow + labels), tldraw (elbow), draw.io, AFFiNE.
4. **Quick-create a connected shape from a selected shape's edge** — Miro (blue dot), FigJam (blue
   dot + Cmd/Ctrl+Return), draw.io (hover arrows).
5. **Frames/sections as grouping and as slides** — Miro, Confluence (sections), FigJam (sections),
   Mural (areas), Lucid, ClickUp, AFFiNE, Excalidraw+.
6. **Facilitation kit: timer, voting, follow/summon, private mode** — Miro, Confluence, FigJam,
   Mural, Lucidspark (+ Nextcloud for timer/vote/follow). Private mode in Miro, Confluence, Mural,
   Lucidspark.
7. **Reactions/stamps distinct from comments** — Confluence (stamps vs stickers), FigJam (stamps vs
   emotes), MS Whiteboard (8 reactions).
8. **Sticky → tracker item with some sync** — Miro, Confluence, FigJam, Mural, Lucidspark, ClickUp.
9. **Import of competitor boards — almost always via PDF** — Confluence, FigJam, Lucidspark, Miro.
   Connectors, comments and rotation are typically lost (Confluence lists this explicitly).
10. **Export PNG + PDF (+ SVG for vector)**; **CSV of stickies** in Miro, FigJam, Mural.
11. **Mermaid / text-to-diagram producing editable shapes** — FigJam, Excalidraw, Miro (AI).
12. **MCP / agent access to boards** (2025–26) — Miro, FigJam, Excalidraw+, tldraw kit.
13. **Admin AI switches and AI usage logs** — Miro granular; FigJam audio switch; others not
    verified — table stakes for enterprise buyers per Miro's direction.

### 16.c Best in class per capability, and why it works

- **Turning stickies into tracked work: Confluence whiteboards.** Three distinct verbs, each mapped
  to a canvas gesture people already make: *select → create* (floating toolbar), *drag into a
  region → bulk field update* (smart sections — spatial grouping becomes a status/sprint/assignee
  change), *draw a line → issue link* (line label shows the link type; unlinking in Jira removes the
  label). The design keeps destructive Jira effects explicit: deleting a line does not delete the
  Jira link, and "clear action" does not roll back applied changes. Weakness: undo does not reverse
  a Jira change ([smart sections](https://support.atlassian.com/confluence-cloud/docs/take-bulk-jira-actions-with-smart-sections/),
  [link Jira](https://support.atlassian.com/confluence-cloud/docs/link-jira-issues-from-your-whiteboard/)).
- **Sync contract with an external tracker: Lucid.** The user picks two-way, pull-only or manual and
  can pause; viewers see "last synced" values; Quick Import keeps a frame bound to a JQL query with a
  cap (200) and an option to remove items that no longer match — a live query region rather than a
  one-time paste ([Lucid Cards for Jira](https://help.lucid.co/hc/en-us/articles/14943046626964)).
- **Native tasks on the board: ClickUp.** No bridge: the sticky becomes a task of the same product,
  edited in a side panel without leaving the board. Missing: bulk conversion
  ([ClickUp](https://clickup.com/features/whiteboards)).
- **Sticky flow: FigJam.** Cmd/Ctrl+Enter spawns the next sticky beside the selected one with the
  caret already in it — brainstorming without the mouse; author name printed on the sticky by
  default; "Tidy up" snaps a messy cluster into a grid with adjustable spacing
  ([stickies](https://help.figma.com/hc/en-us/articles/1500004414322)). Miro's bulk mode
  (one line → one sticky) is the complement for pasting lists.
- **Keyboard and accessibility: Miro.** Full single-key tool set, Cmd/Ctrl+K palette, Tab to walk
  objects, Cmd/Ctrl+arrows to move between neighbours, Cmd/Ctrl+Shift+↑/↓ to enter/leave a frame,
  Alt+arrow to duplicate in a direction, and a switch to disable single-key shortcuts for screen
  readers ([shortcuts](https://miro.com/shortcuts/),
  [help 360017731033](https://help.miro.com/hc/articles/360017731033)).
- **Connectors: FigJam for clarity, Miro for options.** FigJam: three kinds with dedicated keys,
  endpoints snap to sides, Cmd/Ctrl to pin anywhere, label slides along the path, tool stays armed
  until Esc ([connectors](https://help.figma.com/hc/en-us/articles/1500004414542)). Miro adds
  several labels per line and Shift-constrain (but no label styling).
- **Facilitation: Mural (depth) and FigJam (lightness).** Mural has a facilitator *role* with
  summon, super lock, outline (a guided order through areas), private mode that keeps facilitator
  cursors visible, laser, audible timer ([features](https://mural.co/features)). FigJam's voting
  hides each person's choices until the end and sets a per-person vote budget; spotlight lets the
  presenter switch whom everyone follows ([voting](https://figma-signup.helpjuice.com/en_US/run-meetings/run-voting-sessions-in-figjam)).
  Lucid's collaborator colours (per-person colour on cursor, stickies and ink, with a legend) make
  authorship visible at a glance without names.
- **Small groups: Lucidspark breakout boards** (up to 50 sub-boards, results move back to the main
  board) ([breakout](https://help.lucid.co/hc/en-us/articles/15155077580692)).
- **Data views on the canvas: Miro Tables** — one dataset, table/kanban/timeline/tree views, synced
  copies across boards, two-way sync with Jira/Asana/monday/ClickUp/Trello
  ([April 2026](https://miro.com/blog/whats-new-april-2026/)).
- **Import honesty: Confluence.** A published conversion table (what becomes what) and a list of what
  is lost; limits stated (20k elements, 100 MB)
  ([import](https://support.atlassian.com/confluence-cloud/docs/import-to-whiteboards-from-miro-mural-and-figjam/)).
- **Round-trippable export: draw.io.** PNG/SVG/PDF carry the diagram XML, so an exported image
  dragged back in is editable; bring-your-own-storage keeps files off draw.io servers
  ([online whiteboard](https://www.drawio.com/docs/getting-started/online-whiteboard/),
  [policy](https://drawio.com/blog/policy-updates)).
- **Governance: Miro** — admin-set trash retention (30–180 days), per-capability AI switches by team,
  classification-driven AI guardrails, AI interaction logs, EU residency on every plan
  ([sources in 1.7](#17-administration)). Microsoft's approach — a board is a file, so all existing
  retention/DLP applies — is the simplest model.
- **Rendering at scale: Confluence's WebGL ECS pipeline** (public numbers: 5K elements, 50
  collaborators, ≥ 60 fps target, tile-map culling)
  ([Rendering like butter](https://www.atlassian.com/blog/atlassian-engineering/rendering-like-butter-a-confluence-whiteboards-story)).
- **Sync model: Figma (server-authoritative, per-property LWW, fractional indexing, undo that never
  overwrites others)** and tldraw (optimistic + rebase) are the documented server-authority designs;
  Excalidraw (version + nonce + tombstones, encrypted relay) is the documented privacy-first one;
  AFFiNE (Yjs CRDT) the local-first one.
- **Privacy: Excalidraw** — key in the URL fragment, server relays ciphertext only
  ([E2EE](https://plus.excalidraw.com/blog/end-to-end-encryption)).

### 16.d Differentiators for a suite with boards in the page tree, stickies as real tasks, self-host, offline, privacy, API/agent parity

1. **"Sticky is already a task" without a bridge** (ClickUp's model) **plus Confluence's three
   gestures**: create from selection, *drop-zone sections that set fields* (status, assignee,
   collection, due) and *lines as dependencies*. No competitor combines native tasks with smart
   sections and lines-as-links; Confluence needs Jira, ClickUp lacks both gestures and bulk.
   Make undo cover the task effect (Confluence does not).
2. **Bulk conversion as a first-class action** (Miro caps at 50 via an app; ClickUp has none;
   Confluence converts one selection at a time per its docs). Show a preview list before creating.
3. **Live query regions** à la Lucid Quick Import, but over the suite's own tasks: a frame bound to
   a filter, with "remove items that no longer match". Native data means no instance/webhook setup
   (Miro's two-way sync needs webhooks per Jira instance).
4. **Boards as documents in the tree** (AFFiNE shows the appetite: page ↔ edgeless of one doc). A
   board embedded in a page, a page embedded in a board, and links resolving both ways, with the
   tree's permissions — Confluence's Free plan lacks board-level permissions; Microsoft inherits file
   governance. Inherit retention/trash from the tree, as Microsoft inherits OneDrive.
5. **Open, round-trippable formats**: export SVG/PNG/PDF *with* embedded board data (draw.io's
   trick), plus a documented JSON export; CSV of stickies (Miro, FigJam, Mural have it). Most SaaS
   boards have no open format.
6. **Importers that say what they lose** (Confluence's table) and that keep connectors — the common
   PDF path loses connectors and comments. Importing `.excalidraw`, draw.io XML/VSDX, CSV and Miro's
   REST data would beat PDF-based imports on fidelity (Miro REST API exposes items; connectors
   differ — verify before promising).
7. **Privacy-first facilitation**: private mode that also hides votes (Miro's does not), anonymity
   at board level (FigJam users ask for it), cursor chat not logged (FigJam), E2E option for
   sensitive boards (Excalidraw). Self-hosted means none of Miro's "processing may occur outside the
   region" caveat.
8. **Offline-capable board editing** documented by only AFFiNE (CRDT), Excalidraw (local) and
   Nextcloud ("semi-offline"); none of the SaaS leaders documents offline editing. Pair with
   Figma-style rules (client IDs, fractional order, undo that does not overwrite others).
9. **API/agent parity**: Miro and FigJam added MCP in 2025–26 but gate it (Enterprise admin enable,
   paid after beta, daily call limits). Every board action through the same API, scoped by the same
   permissions, with an audit trail and an admin switch per capability (Miro's model) — and AI
   strictly optional, which Miro's Free/Starter users cannot switch off.
10. **Keyboard-complete canvas** to Miro's level (Tab traversal, enter/leave frame, directional
    duplicate, disable single keys) — tldraw claims WCAG 2.2 AA in its SDK; few products document
    accessibility at all.
11. **Facilitator role** (Mural) instead of owner-only power: summon, super lock, outline order,
    timer/vote control — Miro users ask for a role between owner and editor
    ([idea 4047](https://community.miro.com/ideas/create-add-the-role-of-a-facilitator-rights-between-owner-and-editor-4047)).
12. **Stated limits**: publish an element limit and performance target (Confluence: 20k / 200
    people; Atlassian engineering: 5K at 60 fps). Miro's limits exist only in community answers.

### 16.e Open questions not settled by this research

- Exact contextual-toolbar order in Miro, FigJam and Confluence (needs hands-on screenshots).
- Whether Miro supports lines as Jira issue links; whether Miro public links can expire.
- Canva Whiteboards beyond timer/stickies/expand (site refuses automated fetch).
- Microsoft Whiteboard Copilot features and tenant admin switches.
- Mural voting and AI details; Lucidspark sticky tags/gather/sort official docs.
- draw.io Mermaid/PlantUML/CSV insertion (believed to exist; not verified in this pass).
