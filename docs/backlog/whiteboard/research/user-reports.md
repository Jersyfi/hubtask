# 06 — What users say is wrong, painful or missing in online whiteboards (2025–2026)

Research date: 2026-11-28. Scope: Miro, Mural, Lucidspark, FigJam, Confluence whiteboards, Microsoft
Whiteboard, ClickUp whiteboards, Google Jamboard (ended), Excalidraw, tldraw, AFFiNE, Nextcloud
Whiteboard, draw.io, Obsidian Canvas.

## How this was gathered, and what could not be reached

- **Read directly:** Miro community threads (free-plan change, university complaint), the IdeaClouds
  workshop critique, Hacker News threads (36400321, 29109995, 47571376), GitHub issues (Excalidraw
  #1772, Nextcloud Whiteboard #926 and #1095), the Atlassian page "What Confluence whiteboards don't
  support", the Obsidian forum thread 76602.
- **Measured:** the most-upvoted open issues of five open-source repositories, through the GitHub
  search API on 2026-11-28 (thumbs-up counts below are exact at that time).
- **Through search-result summaries only (not read in full):** most Miro community idea and help
  threads, G2/Capterra review pages, the Figma forum, ClickUp feedback, Microsoft pages. The
  findings from these are marked "(via search)". A G2 theme count such as "949 reviews mention a
  steep learning curve" comes from G2's machine-made summary as relayed by search; treat it as
  directional.
- **Could not be fetched:** Reddit (all of reddit.com is blocked for this agent's user agent; no
  r/Miro, r/agile, r/scrum, r/selfhosted, r/ObsidianMD or r/Notion material is in this report);
  TrustRadius (HTTP 403); Atlassian Community thread bodies (pages return only the title, so
  Atlassian findings rest on search snippets and Atlassian's own support pages); the Miro wish list
  shows views and replies, not vote counts.
- **Evidence strength labels:** **[one post]**, **[several]** (a handful of independent posts),
  **[recurring]** (many threads across years or products), **[vendor-acknowledged]** (the vendor's own
  documentation, staff reply or changelog confirms the problem or the limit), **[measured]**.
- Quotes are a few words only; everything else is paraphrase. Suggestions are marked
  **Suggestion:** and are this agent's reasoning, not something a source said.

---

## 1. Pain points, ranked (most recurring first)

### 1.1 Lag and slowness on large boards and with many participants

- **What users report:** panning and zooming stutter once a board holds a few hundred to a few
  thousand objects; heavy images and embedded PDFs make it worse; with dozens of live
  participants some of them lag; iPad pen strokes trail behind the pen. Obsidian users report
  Canvas lag at about 140–200 nodes even on top-end hardware, and one tester found single-core CPU
  speed mattered more than GPU. ClickUp users report the whiteboard taking nearly all GPU/renderer
  capacity during a screen share. Microsoft Whiteboard reviewers name lag and a freezing undo.
- **Products:** Miro, Obsidian Canvas, ClickUp, Microsoft Whiteboard, Lucidspark (G2 "slow
  loading"), Excalidraw on iPad Safari (HN).
- **Evidence:** **[recurring] [vendor-acknowledged]** — Miro's help centre says boards slow down when
  large or with many collaborators and advises deleting heavy files and splitting boards; Miro
  community staff name 10,000+ elements as the zone where lag starts; an Obsidian moderator
  confirmed a panning bug with many nodes; ClickUp staff marked a performance thread completed and
  later said they had to pull some speed fixes back.
- **Sources:**
  - https://help.miro.com/hc/articles/360013588560 (via search)
  - https://community.miro.com/ask-the-community-45/boards-are-very-laggy-and-slow-on-desktop-app-and-web-app-12191 (via search)
  - https://community.miro.com/ask-the-community-45/performance-issues-when-collaborating-with-50-people-5897 (via search)
  - https://community.miro.com/developer-platform-and-apis-57/performance-issues-on-large-pages-tried-the-recommendations-20982 (via search)
  - https://forum.obsidian.md/t/canvas-is-laggy-with-larger-number-of-nodes/72042 (via search)
  - https://forum.obsidian.md/t/hope-the-official-team-can-optimize-canvas-performance-with-a-summary-of-multiple-test-contents-attached/88023 (via search)
  - https://feedback.clickup.com/feature-requests/p/whiteboards-speed-performance (via search)
  - https://feedback.clickup.com/feature-requests/p/whiteboard-fix-performance-anchoring-connections (via search)
  - https://www.capterra.com/p/203470/Microsoft-Whiteboard/reviews/ (via search)
  - https://github.com/jgraph/drawio/issues/5841 — heavy SVGs re-rasterised on every scroll/zoom frame (measured, open)
- **Suggestion:** set and publish a performance budget (objects, images, participants) and test it
  in CI on a seeded large board; render images at zoom-appropriate resolution (Obsidian users had to
  add a plugin for exactly this); cull off-screen objects; show the user when a board is near its
  comfortable size and offer to split it into linked boards instead of silently degrading.

### 1.2 Pricing changes, board caps and feature gating that arrive without warning

- **What users report:** Miro's free plan moved in September 2026 to three editable boards per
  team, with older boards locked; users say it was not announced, caught teachers at the start of a
  school year, and removed a workaround (letting old boards turn view-only). A university student
  reports a whole group's board turning uneditable because a fourth board was created in a shared
  free team, with no clear warning and no way to move the board without changing the submitted
  link. Confluence capped Standard (paying) plans at three active whiteboards in 2024; users called
  it crippling and said it derailed a migration from Miro; Atlassian later raised it to ten.
  Facilitators note timer, voting and private mode are absent from Miro's free plan, and saved
  voting sessions need a higher tier. Lucidspark's top con on Capterra is cost and a limited free
  plan. A Trustpilot summary attributes Miro's low score there to billing complaints.
- **Products:** Miro, Confluence whiteboards, Lucidspark, FigJam (free-plan limit).
- **Evidence:** **[recurring] [vendor-acknowledged]** — Miro staff confirmed the three-active-board
  rule in the thread; Atlassian published the limit change.
- **Sources:**
  - https://community.miro.com/ask-the-community-45/the-unexpected-change-of-the-miro-free-plan-29046 (read)
  - https://community.miro.com/ask-the-community-45/free-plan-won-t-let-me-create-a-4th-board-i-thought-boards-were-unlimited-28959 (via search)
  - https://community.miro.com/ideas/bring-back-the-lock-old-boards-as-view-only-approach-for-free-plan-users-29229 (via search)
  - https://community.miro.com/ask-the-community-45/complaint-about-miro-design-flaws-limitations-impacting-university-assignment-26643 (read)
  - https://community.atlassian.com/t5/Confluence-Whiteboards/Plan-Changes-Whiteboards-Crippled-for-Paying-Users/qaq-p/2604977 (via search; body not fetchable)
  - https://community.atlassian.com/forums/Confluence-articles/Confluence-Standard-plan-now-includes-10-active-whiteboards/ba-p/3161868 (via search)
  - https://community.miro.com/ask-the-community-45/timer-and-voting-features-for-free-plan-3988 (via search)
  - https://www.capterra.com/p/211643/LucidSpark/reviews/ (via search)
  - https://uk.trustpilot.com/review/miro.com (via search)
- **Suggestion:** a self-hosted product can make this a selling point: no per-board caps, no
  retroactive locks; if anything is ever limited, announce it ahead, never lock existing content
  read-only as a lever, and show the consequence ("this will lock board X for 6 people") before the
  action that triggers it.

### 1.3 Newcomers and occasional participants are overwhelmed ("where do I click")

- **What users report:** a steep learning curve is one of the most frequent Miro cons on G2 (G2's
  summary counts roughly 950 reviews for learning curve and roughly 860 for onboarding less
  tech-savvy people); external clients and first-time participants struggle in live sessions,
  mainly with signing in and navigating. Mural reviewers say older users find it hard to navigate,
  and a trainer complains that menus move so often that what they taught is now wrong. Lucidspark
  and FigJam reviewers say the number of features overwhelms first-timers. A vendor critique says
  facilitators spend hours preparing boards and participants juggle video plus a complex UI.
  Nextcloud's own brainstorm lists that the whiteboard is hard to find and a blank canvas feels
  like paper.
- **Products:** Miro, Mural, Lucidspark, FigJam, Nextcloud Whiteboard.
- **Evidence:** **[recurring]** across review sites; Nextcloud **[vendor-acknowledged]**.
- **Sources:**
  - https://g2.com/products/miro/reviews?page=4 and https://www.g2.com/products/miro/reviews_and_filters (via search)
  - https://capterra.com/p/171956/Mural/reviews/ (via search)
  - https://www.capterra.com/p/211643/LucidSpark/reviews/?page=2 (via search)
  - https://www.capterra.com/p/265222/FigJam/reviews/ (via search)
  - https://www.ideaclouds.net/resources/online-whiteboards-fail/ (read; vendor of a competing tool, unsourced percentages)
  - https://github.com/nextcloud/whiteboard/issues/1095 (read)
- **Suggestion:** a participant mode with a handful of tools (sticky, pen, vote, react) that a
  facilitator can set per board; keep menu positions stable across releases; open a shared link
  straight onto the frame the facilitator is on; start from a template picker, not a blank canvas.

### 1.4 Guest access, sign-in walls and permission confusion

- **What users report:** workshop participants opening a Miro link get asked to sign up; guests
  versus visitors behave differently by plan (edit rights for guests only on higher plans, visitors
  view-only on some plans); anonymous editors get generated names. Students cannot tell a team
  space from a personal one. Figma forum users ask for guest collaborators in FigJam. Concern that
  "anyone with the link" boards leak; Miro sells link-sharing restrictions and a sensitive-data
  scanner as Enterprise features. Miro's top idea list includes letting anonymous visitors edit
  their names (beta).
- **Products:** Miro, FigJam, (Trello as the documented precedent for leaked public boards).
- **Evidence:** **[recurring] [vendor-acknowledged]** — Miro help pages state the plan rules;
  Miro's own help says many boards hold highly sensitive data.
- **Sources:**
  - https://help.miro.com/hc/articles/360021415119-Collaboration-with-guests (via search)
  - https://community.miro.com/ask-the-community-45/boards-unable-to-be-shared-with-non-miro-users-without-being-prompted-for-log-in-13069 (via search)
  - https://community.miro.com/ask-the-community-45/visitors-vs-guests-7592 (via search)
  - https://forum.figma.com/suggest-a-feature-11/allow-for-guest-collaborators-13521 (via search)
  - https://community.miro.com/ask-the-community-45/security-with-sharing-anyone-with-link-notion-embed-related-18856 (via search)
  - https://help.miro.com/hc/articles/15699815402514 (via search)
  - https://krebsonsecurity.com/2018/06/further-down-the-trello-rabbit-hole (via search; Trello, not a whiteboard, but same link-sharing model)
- **Suggestion:** one clear guest path: a time-limited, revocable, per-board invite link that lets a
  person type a display name and contribute without an account; links expire by default; admins see
  every live public link in one list and can revoke them; the share dialog states plainly who can see
  what.

### 1.5 Export, print and backup are weak; content is locked in

- **What users report:** FigJam exports one huge PDF instead of a page per section, and copied PNGs
  are low resolution; Miro PDF exports blur embedded PDFs, only content inside frames exports, CSV
  carries only text, the native backup (.rtb) restores only into Miro, and some users' backups never
  finish; ClickUp users ask for high-resolution whiteboard export; AFFiNE frame-to-image export is a
  reported bug; Confluence whiteboards long had no PDF/image export; Nextcloud's export exists but is
  hard to find. Miro ideas still open: export PDF with comments, export frames to PowerPoint, export
  mind map as CSV hierarchy, API backup.
- **Products:** FigJam, Miro, ClickUp, AFFiNE, Confluence, Nextcloud Whiteboard.
- **Evidence:** **[recurring] [vendor-acknowledged]** — Miro's help documents the frame-only and
  format limits; Atlassian's PM listed PDF/PNG export and importers as planned.
- **Sources:**
  - https://forum.figma.com/t/creating-pdf-with-multiple-pages-out-of-figjam/60880 (via search)
  - https://forum.figma.com/t/export-figjam-to-pdf-other-formats/3248 (via search)
  - https://forum.figma.com/ask-the-community-7/when-i-export-my-image-is-tiny-and-lots-of-unused-board-space-is-exported-too-28086 (via search)
  - https://community.miro.com/ask-the-community-45/pdf-embedded-in-board-is-low-quality-when-exported-from-frame-4724 (via search)
  - https://help.miro.com/hc/en-us/articles/360020567820-Board-export-issues (via search)
  - https://community.miro.com/ask-the-community-45/i-cant-export-any-backups-24147 (via search)
  - https://community.miro.com/ideas/api-call-to-backup-export-board-2236 (via search)
  - https://feedback.clickup.com/feature-requests/p/high-resolution-export-for-whiteboards (via search)
  - https://github.com/toeverything/AFFiNE/issues/12128 (measured, +14)
  - https://community.atlassian.com/forums/Confluence-Whiteboards/Feedback-of-current-functions/td-p/2490842 (via search)
  - https://community.miro.com/ideas?sort=votes (read; list of open ideas)
  - https://forum.figma.com/suggest-a-feature-11/figma-s-pdf-export-needs-to-be-fixed-so-screenreaders-can-read-it-48420 (via search)
- **Suggestion:** an open, documented board format (JSON, versioned) that the user can download
  and re-import; frame/section-per-page PDF and per-frame PNG/SVG at chosen scale, cropped to content;
  comments optionally included; export reachable from the board menu, not hidden.

### 1.6 Accidental moves and deletions, weak undo and restore, lost work

- **What users report:** objects moved or deleted by someone else; Miro's restore is limited to
  the session plus 30 minutes or the last 1,000 deleted objects; a user who lost about 7,400 objects
  found the restore button did nothing; an older staff reply said full rollbacks are only done for
  Miro-side errors; board history exists but users still ask how to revert. Microsoft Whiteboard
  reviewers report undo freezing. Excalidraw users on HN report undo/redo misbehaving with arrows.
  Self-hosted Nextcloud Whiteboard has open bugs where edits from another device do not appear after
  a tab wakes from sleep, and where out-of-order saves can overwrite newer content.
- **Products:** Miro, Microsoft Whiteboard, Excalidraw, Nextcloud Whiteboard.
- **Evidence:** **[recurring] [vendor-acknowledged]** (Miro's help states the restore limits; the
  Nextcloud issues are open bugs in the vendor's tracker).
- **Sources:**
  - https://help.miro.com/hc/articles/360019838260 (via search)
  - https://community.miro.com/ask-the-community-45/restore-button-doesn-t-work-22857 (via search)
  - https://community.miro.com/ask-the-community-45/accidentally-deleted-all-content-versioning-1349 (via search)
  - https://community.miro.com/ask-the-community-45/diagram-content-lost-after-copying-to-new-page-previous-versions-altered-27797 (via search)
  - https://github.com/nextcloud/whiteboard/issues/926 (read) and https://github.com/nextcloud/whiteboard/issues/1411 (measured, open)
  - https://news.ycombinator.com/item?id=47571376 (read)
- **Suggestion:** unlimited, per-object history with "restore this object" and "show who moved
  this"; named versions; locking of background/template layers by default; and a sync protocol
  whose merge rules never let an older save overwrite a newer one (the Nextcloud bugs are the
  warning).

### 1.7 Text handling: shrinking sticky text, missing rich text, paste problems

- **What users report:** Miro shrinks sticky-note text once a note fills, so font sizes across a
  board look inconsistent; the size shown in the toolbar does not match; zoom level at creation
  changes the size; users ask to lock the size or to keep text as large as possible. FigJam forum
  has long threads asking for auto-sizing text in stickies and shapes. Excalidraw's second and third
  most-upvoted open issues are about highlighting words and colouring ranges in text (+185, +145);
  rich text/WYSIWYG (+38); HN commenters miss bold and italic and note text does not move with its
  shape. Zoom whiteboard users ask the same about sticky auto-size. Miro tables: pasting from Excel
  into an existing table stopped working and only creates a new table; copying a table out copies
  only its name (staff investigating, March 2025).
- **Products:** Miro, FigJam, Excalidraw, Zoom Whiteboard.
- **Evidence:** **[recurring] [measured]** for Excalidraw.
- **Sources:**
  - https://community.miro.com/ideas/locking-font-sticky-size-4905 (via search)
  - https://community.miro.com/ideas/lock-text-size-on-sticky-note-2463 (via search)
  - https://community.miro.com/ask-the-community-45/why-are-font-sizes-inconsistent-in-sticky-notes-781 (via search)
  - https://community.miro.com/ideas/keep-the-text-as-large-as-possible-13232 (via search)
  - https://forum.figma.com/suggest-a-feature-11/text-in-shapes-sticky-notes-should-auto-adjust-dynamically-24745 (via search)
  - https://github.com/excalidraw/excalidraw/issues/5138, /1126, /6678 (measured)
  - https://community.miro.com/ask-the-community-45/why-can-i-no-longer-copy-from-excel-and-paste-into-an-existing-miro-table-only-option-to-create-a-new-table-20420 (via search)
  - https://community.zoom.com/whiteboard-8/sticky-notes-auto-font-size-66609 (via search)
- **Suggestion:** a board-level default text size for stickies, a visible choice between "fixed
  size, note grows" and "fit text", and inline rich text (bold, italic, colour, links, lists) in
  every text-bearing object; paste from spreadsheets into existing tables cell-by-cell.

### 1.8 Connectors fight the user

- **What users report:** Miro connectors jump to different anchor points after moves, drift after a
  board is reopened, snap eagerly to outlines, get drawn accidentally between nearby objects, and
  break en masse ("hours of fixing"); users ask for auto-routing, line jumps, a default style and a
  way to switch automatic connectors off; staff acknowledged a bug with loose-ended connectors when
  frames change. Excalidraw users report arrows reattaching and resizing unexpectedly; Nextcloud's
  brainstorm wants lines that snap to and move with shapes; Confluence imports drop connectors;
  Figma forum reports connectors snapping back; draw.io users want orthogonal routing snapped to
  grid.
- **Products:** Miro, Excalidraw, FigJam, Nextcloud Whiteboard, Confluence (import), draw.io.
- **Evidence:** **[recurring] [vendor-acknowledged]** (Miro staff).
- **Sources:**
  - https://community.miro.com/ask-the-community-45/connection-lines-keep-moving-6075 (via search)
  - https://community.miro.com/ask-the-community-45/all-flow-lines-breaking-resulting-in-hours-of-fixing-2856 (via search)
  - https://community.miro.com/ideas/be-able-to-turn-off-the-automatic-connection-lines-6787 (via search)
  - https://community.miro.com/ideas/autorouting-of-connectors-9758 (via search)
  - https://community.miro.com/ideas/stop-the-zigzags-let-us-choose-default-connector-style-23156 (via search)
  - https://forum.figma.com/report-a-problem-6/connector-snaps-back-to-original-position-35388 (via search)
  - https://github.com/jgraph/drawio/issues/4826 (measured)
  - https://news.ycombinator.com/item?id=47571376 (read)
- **Suggestion:** connectors keep the anchor the user chose (never silently re-pick it), stay
  attached through moves, resizes and reloads, can be set to straight/elbow/curved as a remembered
  default, and are created only by a deliberate gesture.

### 1.9 Touch, pen and tablet input is unreliable

- **What users report:** on iPad, Miro pen strokes vanish on lift, freeze after a few strokes, lag,
  or the pencil stops working while it works in other apps; reports run from 2022 into August 2026,
  including new iPad Pro models; workarounds are restarting, reinstalling or using Safari. Confluence
  users report broken touch and missing pen support. Excalidraw has a touch-device meta issue (+42)
  and stylus-eraser support (+68); AFFiNE has "proper iPad pencil support" (+15); tldraw has a
  dialog that cannot be tapped with Apple Pencil. Microsoft Whiteboard Surface Hub users lost
  multi-touch inking and ink-to-text in a rewrite. ClickUp users call mobile whiteboards a big gap.
- **Products:** Miro, Confluence, Excalidraw, AFFiNE, tldraw, Microsoft Whiteboard, ClickUp.
- **Evidence:** **[recurring] [measured]**.
- **Sources:**
  - https://community.miro.com/ask-the-community-45/pen-doesn-t-write-pencil-loses-connection-stylus-25959 (via search)
  - https://community.miro.com/ask-the-community-45/apple-pencil-pro-issue-writing-disappears-immediately-after-lifting-pen-in-miro-20377 (via search)
  - https://community.miro.com/ask-the-community-45/bug-writing-on-new-ipad-both-apple-pencil-and-logi-pen-freeze-on-writing-with-pen-tool-28785 (via search)
  - https://github.com/excalidraw/excalidraw/issues/9705 and /5166 (measured)
  - https://github.com/toeverything/AFFiNE/issues/13782 (measured)
  - https://github.com/tldraw/tldraw/issues/9924 (measured)
  - https://techcommunity.microsoft.com/blog/surfaceitpro/unified-whiteboard-experience-coming-to-surface-hub/3145226/replies/3386219 (via search)
  - https://feedback.clickup.com/feature-requests/p/whiteboard-enhancements (via search)
- **Suggestion:** treat pen, touch and mouse as first-class pointer types with palm rejection,
  pressure and the stylus eraser button; keep a real-device test matrix (iPad + Pencil, Android
  tablet, Windows pen) in the release check.

### 1.10 Getting lost: navigation, findability, board sprawl, search

- **What users report:** in organisations with thousands of Miro boards, finding the right one is
  hard; searches cannot be saved; search inside board content was long Enterprise-only (Miro
  shipped dashboard content search for paid plans in January 2024); the API searches only names and
  descriptions, so no federated full-text search; "Archive projects & boards" is an open top idea;
  HN commenter says Miro becomes unwieldy with many projects and items. Excalidraw's maintainers say
  managing many drawings is among the most requested things; HN users resort to saving scene files
  by hand. Obsidian canvas links are not tracked as backlinks. tldraw has a request to navigate a
  page by internal object links. A vendor critique notes hundreds of templates make it hard to see
  the forest for the trees.
- **Products:** Miro, Excalidraw, Obsidian Canvas, tldraw.
- **Evidence:** **[recurring] [vendor-acknowledged]** (Miro changelog).
- **Sources:**
  - https://community.miro.com/ideas/enhanced-board-search-13468 (via search)
  - https://community.miro.com/product-news-31/introducing-advanced-dashboard-search-capabilities-15303 (via search)
  - https://community.miro.com/developer-platform-and-apis-57/include-miro-boards-of-an-organisation-in-federated-full-text-search-6112 (via search)
  - https://community.miro.com/ideas?sort=votes (read)
  - https://news.ycombinator.com/item?id=36400321 (read)
  - https://plus.excalidraw.com/blog/year-two (via search)
  - https://forum.obsidian.md/t/when-is-obsidian-canvas-ever-going-to-be-actually-finished/76602 (read)
  - https://github.com/tldraw/tldraw/issues/6159 (measured)
- **Suggestion:** boards live where the work lives (next to the task or page they belong to), so
  they are found through that context; full-text search across all board content in the
  product-wide search; a frame outline/minimap inside each board; archive and "stale for N months"
  signals; links to a frame or object that land exactly there.

### 1.11 Integrations with issue trackers break or sync one way

- **What users report:** Jira cards in Miro go stale; with OAuth 2.0 Miro polls about hourly and
  there is no manual sync; Jira-to-Miro updates fail while Miro-to-Jira works; reconnecting the app
  fixes it for a while; in February 2026 "Convert to Jira issue" disappeared for some and guests lost
  Jira cards. Microsoft Whiteboard reviewers cite weak Jira integration. Confluence users praise the
  Jira link but report problems.
- **Products:** Miro, Microsoft Whiteboard, Confluence.
- **Evidence:** **[recurring] [vendor-acknowledged]** (Miro support explained the hourly polling).
- **Sources:**
  - https://community.miro.com/ask-the-community-45/jira-cards-bi-directional-sync-updates-made-in-jira-don-t-reflect-in-miro-1076 (via search)
  - https://community.miro.com/ask-the-community-45/resolved-oauth-2-0-jira-cards-app-set-up-jira-cloud-change-not-syncing-to-miro-board-card-title-14969 (via search)
  - https://community.miro.com/developer-platform-and-apis-57/investigating-jira-integration-not-working-27533 (via search)
  - https://community.miro.com/ask-the-community-45/jira-integration-disabled-27715 (via search)
  - https://community.atlassian.com/t5/Jira-questions/Miro-and-Jira-Cloud-Integration-Workflow-Status-Failure/qaq-p/2927006 (via search)
- **Suggestion:** this is where a board beside its own tasks has a structural advantage: a card on
  the board *is* the task (same record, same permissions), not a synced copy, so there is nothing to
  drift, poll or duplicate. Turning a sticky into a task should be one action and reversible.

### 1.12 AI pushed on users; privacy, residency and training worries

- **What users report:** Miro forum threads ask to switch off all AI and call the AI prompts
  distracting ads that slow work; only Enterprise admins can disable many AI features; a Trustpilot
  reviewer says the AI bot ruined the tool. Miro's help pages are inconsistent about whose data
  improves its AI (free-plan interactions vs Enterprise opt-out default). EU residency excludes beta
  features, some third-party apps and some AI processing; the ECB's privacy statement for Miro says
  metadata, support data and AI features may be processed in the US.
- **Products:** Miro (mainly); Nextcloud's own brainstorm wants its AI entry point more visible —
  the opposite pressure.
- **Evidence:** **[several]** user posts; data-handling facts **[vendor-acknowledged]**.
- **Sources:**
  - https://community.miro.com/ideas/no-ai-27436 (via search)
  - https://community.miro.com/ask-the-community-45/switch-off-all-ai-features-27140 (via search)
  - https://help.miro.com/hc/articles/22874000865554 and https://help.miro.com/hc/en-us/articles/32486862599442-Miro-AI-admin-controls (via search)
  - https://help.miro.com/hc/articles/23084283851026 (via search)
  - https://www.ecb.europa.eu/services/data-protection/privacy-statements/html/ecb.privacy_statement_MIRO.en.html (via search)
- **Suggestion:** AI off by default or one switch for workspace and user; no AI prompts inside the
  canvas chrome; state in one place what leaves the server; on self-hosted installs nothing leaves
  unless the admin configures a provider.

### 1.13 Accessibility: screen readers, keyboard, contrast, dark mode

- **What users report:** Atlassian states Confluence whiteboards do not support screen readers or
  keyboard navigation. Miro claims screen-reader support, but UCL's statement records a read-only
  screen-reader mode and a WCAG 1.1.1 failure, Columbia's testing calls it not accessible by screen
  reader, and a user says boards offer no semantic structure. Dark mode is Miro's oldest open top
  idea (since June 2020, users describe it as an eye-strain and accessibility need; staff: no plans to
  share); users rely on Dark Reader, which inverts images and slows Miro. HN users say Excalidraw's
  handwriting font is hard for people with dyslexia and has no keyboard-only input; customizable
  keybindings are open in Excalidraw (+38) and tldraw. A CHI 2026 paper (Idea11y) shows blind users
  can traverse and author whiteboard content with suitable augmentation — a research prototype.
- **Products:** Confluence, Miro, Excalidraw, tldraw.
- **Evidence:** **[recurring] [vendor-acknowledged]** (Atlassian page read directly; Miro staff on
  dark mode).
- **Sources:**
  - https://support.atlassian.com/confluence-cloud/docs/what-confluence-whiteboards-dont-support (read)
  - https://www.ucl.ac.uk/accessibility/digital-accessibility-statements/miro-accessibility-statement (via search)
  - https://www.tc.columbia.edu/digitalfuturesinstitute/learning--technology/individual-tool-pages/miro/ (via search)
  - https://community.miro.com/ideas/accessibility-semantic-heading-levels-for-text-15520 (via search)
  - https://community.miro.com/ideas/dark-mode-night-mode-874 (via search) and https://community.miro.com/ideas/ui-dark-mode-28621 (via search)
  - https://news.ycombinator.com/item?id=29109995 (read)
  - https://github.com/excalidraw/excalidraw/issues/3852 (measured), https://github.com/tldraw/tldraw/issues/9060 (measured)
  - https://maitraye.github.io/files/papers/Ideally_CHI26.pdf (via search)
- **Suggestion:** a parallel structured view of the board (frames → objects as a navigable list),
  keyboard creation/move/connect, alt text, reduced motion, a real dark theme that keeps image colours,
  a legible default font with the sketchy font as an option.

### 1.14 Facilitation tools missing or gated

- **What users report:** Miro users begged for a private mode like Mural's for years (beta
  waitlist; full release not confirmed in sources); timer and voting not in Miro's free plan; saving
  several voting sessions needed Business; Confluence users moving from Miro miss moderator features
  for retros; Nextcloud wants a "reveal cover" element and follow-the-presenter in Talk; a vendor
  critique says visible votes let senior voices dominate and whiteboards enforce no phases.
- **Products:** Miro, Confluence, Nextcloud Whiteboard.
- **Evidence:** **[several]**, with Miro staff confirming private-mode work.
- **Sources:**
  - https://community.miro.com/ideas/private-mode-for-contributors-2716/index2.html (via search)
  - https://community.miro.com/ask-the-community-45/education-plan-voting-and-timer-features-15617 (via search)
  - https://community.atlassian.com/t5/Confluence-Whiteboards/Our-power-user-feedback-to-Confluence-Whiteboards-vs-Miro/qaq-p/2760058 (via search; body not fetchable)
  - https://github.com/nextcloud/whiteboard/issues/1095 (read)
  - https://www.ideaclouds.net/resources/online-whiteboards-fail/ (read; vendor)
- **Suggestion:** timer, anonymous voting with hidden results until close, private (hidden) writing
  phase, summon/follow, and lock-for-participants in the base product, all usable by guests.

### 1.15 Notification noise

- **What users report:** Miro sends activity and comment emails on by default; users must untick
  several settings (email, mobile, Slack) per board, project and team; some still get every comment
  after turning it off; owners and admins cannot silence emails for others (request posted November
  2025); invitations arrive as one email per board.
- **Products:** Miro.
- **Evidence:** **[recurring]** (many separate idea threads), staff explained the multiple settings.
- **Sources:**
  - https://community.miro.com/ask-the-community-45/too-many-notifications-9751 (via search)
  - https://community.miro.com/ideas/admin-right-to-stop-sending-miro-activity-emails-to-everyone-26832 (via search)
  - https://community.miro.com/ideas/turn-off-notifications-at-board-level-4960 (via search)
  - https://community.miro.com/ideas/summarise-board-invitations-in-a-single-notification-email-rather-than-spamming-users-with-an-email-per-board-5696 (via search)
- **Suggestion:** notify only on mentions, replies and assignments by default; batch the rest into a
  digest; one switch per board; admin defaults.

### 1.16 Offline use

- **What users report:** Miro's offline-mode idea has been open since 2020 and is among its two
  biggest; moderators say there is none because Miro is hosted; users point to Figma and Lucidchart;
  one says they would not recommend Miro for this reason. HN praises Excalidraw for working offline.
- **Products:** Miro.
- **Evidence:** **[recurring] [vendor-acknowledged]**.
- **Sources:**
  - https://community.miro.com/ideas/offline-mode-925 (via search)
  - https://community.miro.com/ideas/offline-access-26202 (via search)
  - https://news.ycombinator.com/item?id=29109995 (read)
- **Suggestion:** edit offline with local persistence and merge on reconnect; show clearly which
  changes are not yet synced.

### 1.17 Feature removal in rewrites, and product shutdowns

- **What users report:** Microsoft's 2021 Whiteboard rewrite brought latency and removed features;
  after backlash Microsoft reverted the Windows app. Surface Hub users list lost multi-touch inking,
  ink-to-text and ad-hoc invites. Standalone Whiteboard apps retire in autumn 2026 (dates differ
  between Microsoft notices: 16 Oct vs 30 Nov), and legacy boards not migrated to OneDrive are
  deleted. Jamboard ended on 31 Dec 2024 (section 4). Mural reviewers complain menus keep moving.
- **Products:** Microsoft Whiteboard, Jamboard, Mural.
- **Evidence:** **[vendor-acknowledged]** (Microsoft notices, press on the rollback).
- **Sources:**
  - https://www.windowscentral.com/following-fan-backlash-microsoft-will-roll-back-previous-version-whiteboard-windows (via search)
  - https://support.microsoft.com/en-us/whiteboard/retirement-standalone-microsoft-whiteboard-apps (via search)
  - https://mc.merill.net/message/MC1441775 (via search)
  - https://betanews.com/article/you-need-to-move-fast-because-microsoft-whiteboard-is-retiring-legacy-whiteboards/ (via search)
- **Suggestion:** never remove a capability in a redesign without an equivalent; ship redesigns
  behind a switch; content in an open format that survives the product.

### 1.18 Reliability and outages

- **What users report:** Miro boards failing to load from dashboards, images disappearing (Feb
  2025), mobile loading incidents tied to a release (Apr 2025), iOS incident (autumn 2025), "There's
  been a glitch" errors, a board inaccessible after an outage (May 2026).
- **Products:** Miro.
- **Evidence:** **[several] [vendor-acknowledged]** (status page entries).
- **Sources:**
  - https://status.miro.com/incidents/m1q8r0wjyy3g (via search)
  - https://isdown.app/status/miro-us/incidents/381047-board-loading-issues-on-the-mobile-app (via search)
  - https://community.miro.com/ask-the-community-45/critical-issue-specific-board-inaccessible-and-cannot-be-duplicated-after-server-instability-28177 (via search)
- **Suggestion:** local-first loading (a board opens from local cache even when the server is
  slow); self-hosting removes the shared-outage blast radius.

### 1.19 Presentation mode limits

- **What users report:** Miro presenter notes appearing on the projector; notes visible to all
  board members; hotkeys not working in presentation; audiences wandering off and needing a
  "return" button; legacy smooth transitions removed; grey background and frame titles in full
  screen; wish for frames within frames. Miro announced presentation-mode changes for spring 2026
  (not verified whether they fix these).
- **Products:** Miro.
- **Evidence:** **[several]**.
- **Sources:**
  - https://community.miro.com/ask-the-community-45/presentation-notes-visible-while-in-interactive-presentation-mode-25269 (via search)
  - https://community.miro.com/ideas/please-bring-back-legacy-smooth-transitions-panning-in-presentation-mode-28391 (via search)
  - https://community.miro.com/ideas/presenter-mode-two-monitors-4039 (via search)
  - https://help.miro.com/hc/articles/34307373858450-Presentation-mode (via search)
- **Suggestion:** frames as slides with private presenter notes in a second window, clean full
  screen, follow-the-presenter that participants can leave and rejoin.

### 1.20 Self-hosting is hard even for open-source tools

- **What users report:** Excalidraw's self-hosting umbrella issue (+54, open since 2020): backend
  URLs baked in at build time, collaboration and storage tied to Firebase and excalidraw.com, share
  links depend on the hosted service, no open storage server; HN users repeat that self-hosting the
  multiplayer version is difficult. Nextcloud Whiteboard: high CPU after an update (+6), no visible
  error when Redis fails, image size capped at Excalidraw's 4 MB, no Redis cluster support.
  Cloudron users ask for a self-hostable Miro alternative and find none that matches.
- **Products:** Excalidraw, Nextcloud Whiteboard.
- **Evidence:** **[measured] [vendor-acknowledged]** (open issues in their own trackers).
- **Sources:**
  - https://github.com/excalidraw/excalidraw/issues/1772 (read)
  - https://github.com/nextcloud/whiteboard/issues/1000, /1066, /1544, /1317 (measured)
  - https://news.ycombinator.com/item?id=47571376 (read)
  - https://forum.cloudron.io/topic/2988/miro-alternative/10 (via search)
- **Suggestion:** runtime configuration, collaboration and storage in the same deployable as the rest
  of the suite, operator-visible errors and health, no hidden dependency on a vendor-hosted service.

### 1.21 Tables, diagram completeness and missing building blocks

- **What users report:** a table template is Excalidraw's most-upvoted open issue (+260, since
  2022) and tldraw's second (+23); Confluence users asked for tables, and its importer flattens Miro
  tables into lines; Miro tables lack export and reliable paste, formulas only in beta. Other measured
  wishes: Excalidraw tabs/multiple pages (+88), grid background (+83), LaTeX (+75), layers (+30),
  embedding share links (+34); Confluence users miss rotation and grouping; FigJam users want better
  vector tools and more templates; Obsidian users want shapes and handwriting in Canvas.
- **Products:** Excalidraw, tldraw, Confluence, Miro, FigJam, Obsidian Canvas.
- **Evidence:** **[measured] [recurring]**.
- **Sources:**
  - https://github.com/excalidraw/excalidraw/issues/4847, /1543, /6773, /5265, /7725, /2706 (measured)
  - https://github.com/tldraw/tldraw/issues/1780 (measured)
  - https://community.atlassian.com:443/t5/Confluence-questions/Suggestion-Add-Table-Functionality-for-Confluence-Whiteboard/qaq-p/2493188 (via search)
  - https://jira.atlassian.com/browse/CONFCLOUD-84749 (via search)
  - https://community.atlassian.com/forums/Confluence-Whiteboards/Basic-shape-editing-features-missing/td-p/2680159 (via search)
  - https://community.miro.com/ask-the-community-45/use-basic-formulas-within-tables-2773 (via search)
- **Suggestion:** a native table object that pastes from and exports to CSV/spreadsheets; multiple
  pages or named frames per board; grid/dot backgrounds; rotation and grouping from day one.

### 1.22 Templates: too many, not good enough, hard to customise

- **What users report:** Confluence users built their own templates because many were missing and
  custom templates were not possible at first; Microsoft Whiteboard reviewers cite few templates;
  FigJam reviewers find template customisation limited; a vendor critique says hundreds of templates
  give layout without process; Nextcloud lists more templates as a top wish.
- **Evidence:** **[several]**.
- **Sources:** the Confluence power-user thread above (via search);
  https://www.capterra.com/p/203470/Microsoft-Whiteboard/reviews/ (via search);
  https://www.capterra.com/p/265222/FigJam/reviews/ (via search);
  https://www.ideaclouds.net/resources/online-whiteboards-fail/ (read);
  https://github.com/nextcloud/whiteboard/issues/1095 (read).
- **Suggestion:** a small curated set of templates that carry a method (phases, timers, voting
  preset), and organisation templates that admins can publish.

---

## 2. Wishes users repeat year after year

Ranked by how long and how widely they recur in the sources above.

1. **Dark mode** — Miro's most-viewed open idea since 2020, still open in mid-2026 (see 1.13).
2. **Offline mode** — Miro's second open idea since 2020; praised in Excalidraw (1.16).
3. **Tables** — Excalidraw's #1 open issue (+260), tldraw #2, Confluence and Miro threads (1.21).
4. **Better text**: fixed/consistent sticky font size, rich text, highlighting, colour ranges (1.7).
5. **Proper export**: per-frame multi-page PDF, high resolution, PowerPoint, comments, open backup (1.5).
6. **Reliable pen and touch** on iPad and tablets (1.9).
7. **Private mode, anonymous voting, timer for everyone** (1.14).
8. **Search across all boards' content, saved searches, archive** (1.10).
9. **Connectors that stay put; auto-routing** (1.8).
10. **Guest participation without an account, with a real name** (1.4; Miro idea "allow anonymous
    visitors to edit their names" in beta).
11. **Easy self-hosting with collaboration and storage** (Excalidraw +54; Cloudron) (1.20).
12. **Pages/tabs within a board** (Excalidraw +88; Jamboard users asked for multiple pages) (1.21, 4).
13. **Customisable keyboard shortcuts** (Excalidraw +38, tldraw open) (1.13).
14. **Admin control over notifications and AI** (1.12, 1.15).
15. **Import from other tools** (Miro idea "import mind maps from other apps"; Atlassian importer).

## 3. What users explicitly praise (do not break these; learn from them)

- **Excalidraw** (HN 29109995 and 47571376, read): opens straight into the canvas with no sign-up,
  tour or onboarding; free, open source, works offline; the hand-drawn look lowers the pressure to
  be perfect and signals "draft"; minimalist and fast; good keyboard shortcuts; selection behaviour
  some find better than Lucid or Figma; the scene embedded inside exported PNG/SVG so it can be
  re-opened and edited.
- **FigJam** (G2/Capterra via search): very easy for non-designers, trained in minutes; stamps,
  stickers and stickies with the author's name; fun; timer built in.
- **Mural** (vendor pages and Miro forum via search): facilitation features — private mode,
  anonymous voting, timer, summon, super lock, outline — which Miro users cited when asking for the
  same; G2 4.6.
- **Miro** (G2/HN via search/read): breadth and flexibility; guest permissions that, when configured,
  let everyone join; data survives staff turnover; integrations; huge community. G2 4.6 from more
  than 13,000 reviews.
- **Lucidspark** (Capterra via search): real-time collaboration; high ratings (about 4.7); pairs with
  Lucidchart. One HN team found its line rendering much worse than Miro.
- **Confluence whiteboards** (Atlassian community via search): the Jira link and living next to
  pages; one user called them already very good.
- **draw.io** (HN, alternativeto via search): preferred for polished, professional diagrams; runs
  locally.
- **Jamboard** (blogs via search): its simplicity; teachers loved it; it lacked features but was
  approachable.
- **Microsoft Whiteboard** (Gartner via search): Teams integration helps; the old inking app was
  liked enough that users forced a rollback of the rewrite.

**Suggestion (synthesis):** the things people praise are low friction to start (Excalidraw,
FigJam), method built in (Mural), and content that stays editable outside the tool (Excalidraw's
embedded scenes, draw.io files). These are cheap to keep and expensive to lose.

## 4. Lessons from migrations

### Google Jamboard end of life (31 December 2024)

- Google ended Jamboard on all platforms and deleted all data afterwards; it offered export as PDF
  or PNG (PNG holds only one frame), and later converted remaining Jams to PDFs in Drive. Exports are
  pictures, not editable boards. (https://support.google.com/jamboard/answer/14084927, via search)
- Google sent users to partners (FigJam, Lucidspark, Miro); partners warned that imported Jams may
  not be fully editable; users hit import errors in Miro, an authorisation error importing into Lucid,
  and failed exports. (https://community.miro.com/ask-the-community-45/resolved-jamboard-importing-errors-17821,
  https://support.google.com/jamboard/threads?hl=en, both via search)
- Teachers started a petition to keep it; bloggers praised its simplicity; it never attached cleanly
  to Google Classroom. (https://www.change.org/p/preserving-jamboards-a-plea-for-continued-support,
  https://alicekeeler.com/?p=38944, https://www.edutopia.org/article/replacements-for-google-jamboard/,
  via search)
- Universities ran their own migration guides (Cornell, Wisconsin, Portland State, Temple), a sign
  the vendor's path was not enough. (https://it.cornell.edu/news/google-jamboard-ending-late-2024,
  https://www.pdx.edu/technology/blog/migrating-your-content-google-jamboard-zoom-whiteboard, via search)
- **Suggestion:** an importer that rebuilds editable objects (stickies, ink, images, frames→pages)
  rather than pictures; and a simple mode that matches what Jamboard users valued.

### Miro to other tools

- Miro's backup restores only into Miro; visual exports lose structure; CSV carries only text; only
  framed content exports; Enterprise region moves lose all sharing; bulk export only for Enterprise.
  (https://help.miro.com/hc/articles/24778387087122, https://developers.miro.com/reference/board-export,
  via search)
- Confluence's Miro importer (single and bulk, the bulk one needs a paid Miro licence and export
  rights) drops connectors, locks, rotation and comments, maps colours to the nearest, turns unknown
  shapes into images, and flattens tables into lines.
  (https://support.atlassian.com/confluence-cloud/docs/import-to-whiteboards-from-miro-mural-and-figjam/,
  https://support.atlassian.com/confluence-cloud/docs/import-multiple-miro-boards-to-confluence/,
  https://jira.atlassian.com/browse/CONFCLOUD-84749, via search)
- An HN commenter's team moved from Miro to Lucidspark because they already paid for Lucid, and found
  it much worse; standardising on a bundled tool (Microsoft Whiteboard) was criticised as replacing a
  well-liked tool with a poor substitute. (https://news.ycombinator.com/item?id=36400321, read)
- **Suggestion:** an importer that keeps connectors (with their anchors), comments, locks, rotation
  and tables; a dry run that lists what will not survive before anything is moved.

### Confluence whiteboards adoption

- The three-board cap on paid Standard plans in 2024 stopped at least one company's move from Miro;
  Atlassian raised it to ten. Missing moderation features, custom templates, shape rotation/grouping,
  pen support, export and screen-reader/keyboard support slowed adoption; users asked for a public
  roadmap and one asked whether criticism was being ignored.
  (https://community.atlassian.com/t5/Confluence-questions/Is-Atlassians-selectively-ignoring-criticisms-of-Whiteboard/qaq-p/2699007,
  https://community.atlassian.com/forums/Confluence-Whiteboards/Converting-your-team-to-a-new-tool/td-p/2807141,
  via search; bodies not fetchable)
- **Lesson:** a whiteboard next to pages and tasks wins on integration, but people moving from a
  mature tool compare it feature by feature on facilitation, export and diagram basics first; a
  limit discovered mid-migration ends the migration.

### Microsoft Whiteboard (ongoing, 2026)

- Standalone apps retire in autumn 2026 and legacy (Azure-stored) boards are deleted unless moved to
  OneDrive; two Microsoft notices give different dates. Earlier, the 2021 rewrite was rolled back
  after users lost features. (https://support.microsoft.com/en-us/whiteboard/retirement-standalone-microsoft-whiteboard-apps,
  https://mc.merill.net/message/MC1441775, via search)
- **Lesson:** forced storage migrations with a deletion deadline and conflicting dates are exactly
  what makes users want content in their own hands.

---

## Gaps and caveats

- No Reddit material (blocked). Reddit would likely add facilitator and r/selfhosted voices; this
  report cannot confirm or deny what they say.
- Most Miro community and review-site findings were read through search summaries, not the full
  pages; vote counts on the Miro wish list were not visible (only views/replies).
- Atlassian Community bodies could not be read; Atlassian findings rely on snippets and Atlassian's
  own support pages.
- Mural community, Lucid community and Microsoft Feedback portal were not reached directly.
- G2 theme counts are G2's own machine summaries relayed by search; directional only.
- Some threads are old (2020–2023); where a vendor may have shipped a fix since (Miro dashboard
  search, Miro private mode, Confluence export), this is stated above.
