# 08 — Design: Hubtask's visual language and current market guidance for the whiteboard

Written 2026-11-28 against `4ef5b1b9a` (worktree `whiteboard-product-improvement-32a0c3`). No
repository file was changed. Repository facts carry `path:line` or a section. Web facts carry the
URL fetched; the web half was gathered by a research sub-agent and lies in full beside this file in
`08-web.md`, which also lists what could not be fetched. "Recommendation" marks my own reasoning;
everything else is read from a source.

---

# Part 1 — Hubtask's design language

## 1.1 Where the rules live (read order for a mockup author)

| Concern | Place |
|---|---|
| Tokens, components, the six rules, the shell, accessibility, icons, grammar G1–G8 | `docs/design/design-system.md` (§0–§13) |
| Words | `docs/design/voice-and-tone.md` |
| Product direction, principles UX-1…UX-16, per-product main screens (whiteboard §7.2) | `docs/architecture/user-experience.md` |
| Work-surface concept: WB-1…WB-8, whiteboard rules W-1…W-7, scenes `wboard`, `wsel`, `wsess`, `whome`, `wnew` | `docs/backlog/work-surface/README.md` §4, §6.7, §11; mockups in `mockups/` |
| What must not happen in the package | `packages/design-system/AGENTS.md` |
| The single source of every value | `packages/design-system/tokens/tokens.json` → generated `dist/tokens.css` |

Binding status: `user-experience.md` says the concept mockups "stay the binding look where this
document does not draw a picture of its own" (`docs/architecture/user-experience.md:18-20`); the
work-surface README says "Once released, the mockups are the binding look"
(`docs/backlog/work-surface/README.md:15-16`).

## 1.2 Principles that bind a whiteboard design

* **The six rules** (`design-system.md` §6, lines 820–862):
  1. Depth carries meaning. No shadow without movement or an overlay; `elevation.raised` for what
     moves and at most one focal card per screen; overlay shadow for dialogs, sheets, menus. The
     frame (app bar, nav column) is `bg.surface` above the content's `bg.canvas`, hairlines, no elevation.
  2. **Only overlays blur. Never more than one glass surface visible at a time.** `backdrop-filter`
     always needs an opaque fallback that does not shift layout.
  3. Colour never stands alone. A status is a tinted surface with text or an icon.
  4. Everything grows by 40 % (German, Finnish, Russian). No fixed widths outside exceptions.
  5. **Focus always visible: 2 px ring, 2 px offset, `--focus-ring`**; a text field turns its own
     border into the focus colour instead. Scroll containers keep a gutter no narrower than the ring.
  6. **Motion only in `opacity` and `transform`**, through `motion.<role>` tokens (`state`,
     `pending`, `attach`, `entrance`, `exit`, `emphasis`, `reorder`, `reveal`, `celebration`);
     `attach` = arriving against the pointer (a tooltip), `entrance` = away from it (a dialog).
     Honour `prefers-reduced-motion` **and** `[data-motion="reduced"]`.
* **The surface ladder** (`design-system.md:864-884`): Canvas `bg.canvas` (never a shadow) → Region
  `bg.surface` + `border.subtle` hairline + `r.lg`, no shadow → Raised `bg.raised` + `elevation.raised`
  (only what moves, e.g. a board's card) → Overlay `bg.raised` + overlay shadow (+ `bg.scrim` behind a
  dialog) for dialogs, sheets, menus, popovers. Sunken `bg.surface-sunken` = a backdrop inside level
  0/1 (a board's column), never on raised or overlay.
* **`FloatingBar` is the one floating surface** — `FloatingToolbar`, a board's islands and its
  selection bar — at `r-lg` on `bg-raised` (`design-system.md:775-776`).
* **Grammar G1–G8** (`design-system.md:2005-2020`): G2 *one control size* — every icon control in one
  region is the same square with the same hover shape; G3 text never breaks inside a word; G5 where
  feedback goes (refused act = toast with reason; done act = toast with *Undo*); **G6 one surface per
  job — a dialog creates or decides, a popover changes one value**, the panel shows one entry, a page
  holds settings; G7 a menu holds one object.
* **UX principles** (`user-experience.md:40-55`): UX-3 start from something that works; **UX-4
  disclose by need**; UX-5 always a next step; UX-6 lively, calm, through tokens; UX-7 never by colour
  alone; UX-10 the product colour identifies, it means nothing (whiteboards = amber label pair,
  never a status, button or chart series); UX-15 immediate and visible; UX-16 every device, the same
  functions.
* **Work-surface rules for boards** (`docs/backlog/work-surface/README.md:314-330`):
  W-1 the surface belongs to the content — islands in four corners + a dock at the foot, together
  **under 8 % of the surface** (measured in the browser by the first walk of
  `apps/webapp/e2e/whiteboardscreen.test.mjs`, which sums the boxes of the islands and the dock);
  W-2 one dock, grouped move · create · draw · conversation · insert, every tool shows its shortcut
  (V, H, N, R, T, L, F, P, M, E, C), shapes in a fan at the tool; W-3 tools spring back, double click
  holds, held space = hand, Esc leads back; W-4 a bar above the selection in a fixed order: colour,
  size, arrow, comment, lock, *task from it*, ⋯; W-5 moderation visible to all (session bar top centre,
  faces top right, follow frame); W-6 ideas become work; W-7 recognised by its picture (thumbnail).
  Bound out: no presentation mode, private mode, visitor links, reactions or shape libraries.
* The whiteboard's as-built description: `user-experience.md:876-927` (§7.2).

## 1.3 Words (voice and tone) — what a mockup's labels must obey

`docs/design/voice-and-tone.md`: sentence case everywhere (1.1); a full stop ends a sentence and
nothing else — buttons, menu items, chips, one-fragment tooltips take none (1.2); second person,
present tense; German informal *du* (1.4); "we" only where Hubtask owns a failure (1.5); **no
exclamation marks** (1.6); no reflex "please" (1.7); plain conventional nouns in navigation (1.8);
button = verb of what happens, verb + object where needed (2.1–2.2); working label = present
participle, width kept (2.4: *Creating…*); destructive button names what is destroyed (2.6); errors:
fault, consequence, fix (3.1); no blame by grammar (3.3); reader's vocabulary (3.4); empty states in
three kinds — **first use** (the only one with a call to action), **filtered**, **settled** (no act,
no celebration); a failure is not an empty state (§4); no empty state apologises (4.5); buttons one or
two words (5.1); errors ≤ two short sentences (5.2). AI proposals: "Suggested …", provenance one
collapsed line, *Apply*/*Dismiss*, never counted (§7). Components carry no sentences (§8). The
work-surface mockups draw the **German locale strings** inside the screens and English prose around
them (`docs/backlog/work-surface/mockups/index.html:6-8`).

Help text in five tiers (ADR-0115, `design-system.md:366-399`): **A Name** (visible) · **B Hint**
(visible, 1–2 lines, `aria-describedby`) · **C More about** (`HelpTip`, an ⓘ that opens a popover on
click/tap/Enter/Space, never hover, ≤ 3 sentences) · **D Reason** (the `_Reason` bubble at an
`aria-disabled` control: on hover after `dur-intent`, focus, click, tap) · **E Tooltip** (an icon
button's name, **a shortcut**, a cut title — never help, never the only place of anything). No help
text is cut with an ellipsis; a description stays visible; a scroll shade stays inside its surface's
corners. Bubble placement (`design-system.md:342-364`): a tooltip/reason above, below, line end,
line start; a help tip below first; as wide as words up to `layout.tooltip.max` (240 px); tip
`layout.tooltip.tip` (6 px) / `layout.tooltip.helptip` (7 px); one shows at a time; while one shows or
for `dur-intent` after, the next shows at once (warm-up/cool-down); scrolling closes it.

## 1.4 Accessibility the documents demand (WCAG 2.2 AA, `design-system.md` §10)

* Bar: WCAG 2.2 AA; EN 301 549 v4.1.1 is the standard named (`design-system.md:1109`, §10.1).
* 1.4.3/1.4.11: text 4.5:1, control boundary and focus ring 3:1 in both modes, measured by
  `packages/design-system/test/contrast.test.js` for every declared pair; **`border.default` and
  `border.strong` draw controls, `border.subtle` does not** (`design-system.md:73-76`).
* 2.4.7/2.4.11: 2 px ring, 2 px offset, never hidden by a sticky region.
* **2.5.7: every drag has a keyboard or button alternative** (row menu, card menu, toolbar —
  announced, focus kept). Board card: the card menu's *move to column* (`design-system.md:1886-1887`).
* **2.5.8: 24 × 24 CSS px minimum in every density**; `sm` in compact is still 24 px and the token
  test fails a step below it (`design-system.md:810-816`). `layout.target` 44 px on coarse pointer or
  phone (`design-system.md:787`). Only exception named: `Timeline` bar end handles (Equivalent clause).
* 2.3.3 reduced motion from the media query and the product's own switch.
* 1.1.1 every `Icon` named or decorative; 4.1.3 status messages through the frame's one live region.
* Pointer rules (`design-system.md:1891-1904`): `pointer: coarse` → `density.spacious` and 48 px
  controls; drag on movement for a fine pointer, after a **300 ms hold** for a coarse one; a still
  long press opens the entry menu; **nothing that appears only on hover may be the only way to a
  function**.
* A control that cannot be used now is `aria-disabled` and focusable, never natively disabled, with
  its reason as a bubble; there is **no `disabled` boolean**, only `disabledReason`
  (`design-system.md:302-341`).

## 1.5 Keyboard conventions and shortcut display

* One list of every shortcut: `apps/webapp/src/lib/shortcuts.ts:37-49` — palette `⌘K`/`Ctrl K`/`/`,
  help `?`, **capture `C` and `Q`**, star `S`, sidebar `Ctrl [`, ranking `Alt ↑/↓`, `Alt Shift ↑/↓`,
  selection `Ctrl/⌘ click`, `Shift click`, `Esc`. *Help and shortcuts* draws that list
  (`design-system.md:1421-1422`). A single-character shortcut never acts in a text field, a menu, a
  listbox or a grid (`design-system.md:1420`).
* Overlays: `Escape` closes one layer at a time; a `Menu` is operable by arrows, Home, End and
  type-ahead; `Dialog` traps focus and returns it; `Tabs`, `SideNav`, `Toolbar` carry a roving
  tabindex — one tab stop each (`design-system.md:288-296`, `:407-408`).
* Shortcut display: the `Kbd` component (`packages/design-system/src/Kbd.svelte` — mono `fs-075`,
  `border.default` hairline with a `bw-thick` bottom edge, `r-sm`, `bg-surface-sunken`; `sm` at
  `fs-050`; `data-on-fill` for use on a filled button). Tier E says the tooltip carries a shortcut,
  but **`Tooltip` takes only `text`** (`packages/design-system/src/Tooltip.svelte` props) and
  **`MenuItem` has no shortcut field** (`packages/design-system/src/overlay.ts:67-80`).
* The sidebar's drag keys: `Alt+↑/↓` order, `Alt+→/←` indent, `M` *Move to…*, `Esc` cancels; a drop
  is highlighted and a toast offers *Undo* for 8 s (`design-system.md:1906-1917`).

## 1.6 Which surface when (toolbars, menus, popovers, sheets, dialogs, panels)

| Need | Component and rule | Source |
|---|---|---|
| A choice of acts on one object | `Menu` (items: label, icon, description, `disabledReason`, `isDestructive`, `hasSeparatorBefore`); a menu holds one object (G7) | `overlay.ts:67-80`; `design-system.md:2019` |
| Change one value | `Popover` (G6) | `design-system.md:2018` |
| Create or decide | `Dialog` (`s`·`m`·`l` = 400/600/800 px; below `medium` an `m`/`l` goes full screen; `isAlert` = APG alert dialog, focus on the safe answer) | `design-system.md:585-588`, `:292-296` |
| A phone's choice list / a menu on a phone | `Sheet` (grabber, title, ≤ 85 % of screen, pull down/✕/Esc); a `Popover` or `Menu` becomes a sheet on a phone and keeps the popover rank | `design-system.md:581-585` |
| A side region on a page | `DetailPane` (from `large`, an `aside`, takes no focus, not a dialog), `Drawer` (overlay rank, `block-end` resizable) | `design-system.md:555-558`, `:432-435` |
| Bar of icon tools | `Toolbar` (roving tabindex, wraps) inside `FloatingBar` when floating | `Toolbar.svelte`, `FloatingBar.svelte` |
| Bar above a selection | `FloatingToolbar` (= `FloatingBar` with `margin-block: sp-100`), anchored by `rectAnchor` to a phantom box | `design-system.md:746-756` |
| Switch between views | `ViewSwitcher` = a radio group, not tabs | `design-system.md:479` |
| Confirmation of a done act | `Toast` with *Undo* where it can be undone (G5) | `design-system.md:2017` |
| First-use teaching | `Tour` + `CoachMark` on the real UI; a product's tour is three steps (where to create, find, configure) | `design-system.md:490`, §8 |
| Insert list for "/" or "+" | `InsertList` (listbox in groups, tile + one line each, arrows/Enter/letter/Esc) | `design-system.md:749-752` |

Layering scale (`tokens.json` `primitive.layer`, only source of a `z-index`): base 0 · raised 10 ·
sticky 100 · overlay 200 · dialog 300 · popover 400 · tooltip 500 · toast 600; what paints over what
and what `Escape` reaches are different lists (`src/layers.ts`, `design-system.md:886-888`, `:943-946`).
Overlays are positioned by CSS anchor positioning through `src/anchor.ts` alone; a surface with a
tip is placed by measurement (`placeWithTip`, ADR-0116); anchored overlays go into the top layer
(`design-system.md:890-904`). Scroll shades only where there is more (`scrollEdges`), **one
scrollbar** for every scrolling surface (`scrollbar.css`: thumb round, inset `sp-025`, faint
`border.default` at 45 % at rest, `border.strong` under the pointer, gutter kept;
`design-system.md:906-941`).

## 1.7 Empty states and first use

* `EmptyState` takes a required `kind` with no default — `unused`/`filtered`/`settled` — and refuses
  a call to action on the third; optional `secondary` row (templates) and one `footnote`
  (`design-system.md:437-441`). Look: centred column, `sp-150` gap, `sp-600 sp-300` padding, title
  `fs-200` medium, description `fs-100` secondary, `data-home` variant title `fs-600` bold
  (`EmptyState.svelte` style).
* Product first use: one sentence, primary create, *Start from a template* as two or three cards,
  guide link; for a reader who may not create, who can (`user-experience.md:647-665`).
* Board specifically: **a new board opens at once** with *How do you start?* as a sheet of the eight
  templates, *Leave it empty* and the first-use keys; a template chosen names the board
  (`user-experience.md:909-913`; scene `wnew`: hint "N Haftnotiz · Doppelklick Notiz an der Stelle ·
  Leertaste halten zum Verschieben" vanishing with the first object, `mockups/scenes.js` SW `wnew`).
* Onboarding (`design-system.md` §8): coach marks on the real interface, spotlight, glass overlay
  per rule 2, no exclamation marks, next/back/skip, keyboard, visible focus. `CoachMark` look: `r-lg`,
  `bg-raised`, `shadow-overlay`, `sp-200` padding, caption in display face `fs-200` semibold, body
  secondary, count `fs-075` subtle, max 36ch (`CoachMark.svelte`).

## 1.8 Iconography

* Lucide, cut to a declared subset behind one `Icon` (ADR-0041); **our own names, the source's
  beside them** (ADR-0114, `packages/design-system/build/icons.js`); icons are nodes, never `{@html}`;
  **`currentColor` only**; directional marks mirrored under `[dir='rtl']` (`design-system.md` §12).
* Sizes as built: `Icon` `md` = `fs-300` (18 px) at stroke 1.5, `sm` = `fs-100` (14 px) at stroke
  2.25 (in the 24-unit viewBox) (`packages/design-system/src/Icon.svelte` style). The document says
  "1.5 at 24 px, 2.25 at 16 px" (`design-system.md:1963`) — the drawn boxes are 18 and 14 px. Possible
  doc drift; I did not check whether a caller sizes icons to 24/16 elsewhere.
* The whiteboard group (`icons.js:224-245`): `eraser`, `frame`, `map`, `mouse-pointer-2`,
  `move-up-right`, `redo-2`, `rotate-ccw-clock`, `shapes`, `sticky-note`, `timer`, `type`, `undo-2`,
  `vote`, `highlighter`, `message-circle`, `align-start-vertical`, `group`, `layers`; a mark joins the
  list only when it names a concept the product repeats (`design-system.md:1968-1971`).
* Work-surface mockups draw icons as inline 24-unit SVG paths in a `P` table at 16 px with stroke
  1.6 (`mockups/mock.js:6-72`, `mock.css:9-11`) — near, not identical, to the product's 18/14 px.

## 1.9 Component catalogue (`packages/design-system/src`, 153 non-demo `.svelte` files; waves from `design-system.md` §4)

* **Wave 0** primitives: `Box`, `Stack`, `Inline`, `VisuallyHidden` — space as `data-` attributes, no
  inline style (CSP `style-src 'self'`).
* **Wave 1**: `Icon`; `Button` (tones primary/secondary/subtle/danger, sizes md/sm, `aria-pressed`
  toggle look, `isBusy`, lead icon); `IconButton` (same tones, square at the density's control
  height); `Input`, `CodeField`, `Textarea`, `Select`, `Checkbox`, `CheckboxGroup`, `MultiSelect`
  (inline ticks ≤ 5 options, field + checklist from 6), `Radio`, `ChoiceCards` (radio cards, grid
  gallery with tick), `Switch`; `Tooltip` (description, the reason's bubble); `HelpTip` (tier C);
  `Menu`; `Popover`; `Dialog`; `Toast`; `Banner`; `Avatar`, `AvatarGroup`; `Badge` (`emphasis`
  subtle/bold); `Spinner`; `ProgressBar` (native progress); `Kbd`.
* **Wave 2** structure: `Breadcrumb`, `Tabs`, `SideNav` (tree/rail), `Toolbar` (roving tabindex),
  `Table`, `ListRow`, `Skeleton`, `EmptyState`, `ErrorState`, `LoadMore` (the only pager), `Drawer`,
  `SearchField`, `ReadOnlyNotice`, `SaveBar`, `Disclosure`.
* **Wave 3** Hubtask's own: `TaskRow`, `WorkItemCard`, `BucketColumn`, `LabelChip` + `LabelPicker`
  (ten label pairs), `AssigneeControl`, `DueDateControl`, `RecurrenceEditor`, `ReminderEditor`,
  `CustomFieldRenderer`, `CapabilityGate`, `SourceChip`, `PlanSummary`, `CommentThread`,
  `UploadField`, `ActivityFeed`, `Timeline`, `ViewSwitcher` (radio group = **the segmented control**),
  `QueryBuilder`, `JumbleInboxItem`, `AutomationRuleCard`, `RunStatusBadge`, `RoleBadge`,
  `PermissionMatrix`, `OneTimeSecret`, `QrCode`, `SyncStatus` + `ConflictResolver`, `Celebration`,
  `Tour` + `CoachMark`, **`TemplateCard` + `TemplateGallery`** (mark or a small drawing of a board,
  name, one sentence, products as chips, *Preview* folded, the caller's act; `isCompact` in a
  dialog; a board's templates in a dialog use `TemplateCard` with `isChosen`, nothing lands until
  the dialog's own act — `design-system.md:491`), `AISuggestion`.
* **Wave 4** docs/website: `CodeBlock`, `ApiEndpointCard`, `ParameterTable`, `Callout` (built);
  `VersionSelector`, `PricingTable`, `FeatureGrid`, `LicenceNotice` (waiting).
* **Wave 5** shell: `AppBar`, `NavDrawer`, `BottomBar`, `ViewBar`, `PageHeader`, `DetailPane`, `Logo`,
  `ResizeHandle`, `NavItem`, `NavGroup`, `NavFlyout`, `NavLevel`, `ProductTile`, `MoveCheck`,
  `BrowseStack`, `Sheet`, `UnreadDot`.
* **Wave 6** compositions/pages: `Grid`, `Sheet`, `SectionNav`, `FilterBar`, `DataTable`, `BulkBar`,
  `ResourceGrid`, `ResourceCard`, `SettingsSection`, `SettingRow`, `BlockList`, `FormLayout`,
  `FormSection`, `RecordHead`, `DangerZone`, `SummaryCard`, `ListPage`, `RecordPage`,
  `SettingsLayout`, `EditorPage`, `OverviewPage`, `LogPage`, `CreatePage`, `WorkPage`, `DetailPage`,
  `StandalonePage`.
* **Wave 7** work surface: `StateLozenge`, `StatusButton`, `StateMark`, `ObjectHead`, `Property`,
  `PropertyRail`, `JumpMarks`, `StepBar`, `FoldingSection`, `ProductBand`, `Card`, `Widget`,
  `WidgetStrip`, `SummaryStrip`, `Composer`, `QueryLine`, `PriorityMark`, `DeadlineBar`,
  `DeadlineList`, `DensitySwitch`, `TrustLine`, `PageOutline`, **`FloatingBar`** (the one floating
  surface), **`FloatingToolbar`**, `BlockHandle`, `BoxPopover`, `InsertList`, `LiveBlock`.
* Concept names without a component: the work-surface README §5 lists `CanvasIsland`, `Dock`,
  `SessionBar`, `BoardThumbnail`, `SlashMenu`, `MarginComment` as blocks
  (`docs/backlog/work-surface/README.md:225`); none of the first three exists in
  `packages/design-system/src` (checked by listing); `BoardThumbnail` lives in the web app
  (`apps/webapp/src/lib/whiteboards/BoardThumbnail.svelte`).

## 1.10 The shell around a board

* App bar (`design-system.md` §11.2): `layout.appbar.height` 48 px, `bg.surface`, hairline, no shadow;
  start: rail toggle (☰ on medium); middle: home mark · the palette's field *Search or run a command*
  `⌘K` (320 px, opening to 560) with **＋ Capture (`Q`)** beside it; end: notice mark · connection
  mark · avatar. No page action in the bar. One control size.
* Navigation (`design-system.md` §11.3): `SideNav` 264 px (200–400), rail 56 px; rows 30 px, radius
  7 px, indent 12 px; *For you* top, workspace level, hub level (a hub's *Contents* tree holds pages
  and whiteboards), foot *Administration · Archive · Trash*.
* **The board takes the content region whole** (`page.fill`), no head above it
  (`user-experience.md:886-888`); on `compact` the bottom bar is hidden on a whiteboard
  (`design-system.md:1348`; `BoardCanvas.svelte:2332-2340`).
* One *Create* concept (work-surface §6.12): C-5 "C or Q opens *Erstellen* everywhere"; a whiteboard
  opens at once and empty, templates there (C-3).

## 1.11 How the newest concept mockups are built (so new ones look identical)

* **Files** (`docs/backlog/work-surface/mockups/`): `index.html` (presentation chrome and chapter
  sections; links `../../../../packages/design-system/dist/tokens.css` and `dist/fonts.css`, then
  `mock.css`, `mock2.css`, `mock3.css`; scripts `mock.js` … `mock7.js`, `mockz.js`, `scenes.js`).
  Opened through `python3 -m http.server` from the checkout root after `make tokens`
  (`index.html:3-9`). `html` carries `data-theme="light"`; each drawn screen's stage carries its own
  `data-theme` (dark toggle).
* **`mock.js`** defines `window.WB = { S, PROD, ic, … }`: an icon path table `P`, helpers returning
  HTML strings — `ic(name, cls)`, `tile(product)`, `htile(icon, labelColour)`, `key`, `loz` (state
  lozenge), `lab` (label chip), `av`/`avs` (avatars), `chip`, `btn(text, 'pri'|'ghost'|'link'|'ico')`,
  `pin(n)` and `note(n, html, style)` (the red numbered pins), the frame (`appbar()`, `desk(side,
  main)`, `tab(main)`, `phone(top, main, cur)`, `ptop`, `sideWS`, `sideHub`), product bands, widgets
  (`mock.js:73-145`).
* **`mock2.js`** holds pages and whiteboards: `deskFull`/`tabFull`/`phoneFull` (frame with `main`
  at padding 0, position relative), and the board kit — `retro()` (a demo canvas), `cursor`, `stk`
  (sticky), `frm` (frame), `tcard` (task card), `cvWrap(h, inner, offX, offY)`, `titleIsl()`,
  `rightIsl()`, `dock(on, {sw})`, `zoomIsl({map, col, bottom})`, `undoIsl`, `boardThumb(kind)`,
  exported as `window.WB.P2` (`mock2.js:183-277`).
* **A scene** is two things: (1) `S.<id> = () => ({ d, t, m })` — HTML strings per width (desktop,
  tablet, phone; other keys `p`, `e`, `w`, `o` exist), and (2) an entry `[id, title, where,
  [changes…]]` in one of the lists of `scenes.js` (`SW` for whiteboards, `scenes.js:237-268`). The
  renderer (`scenes.js:420-455`) builds an `article.scene#s-<id>` with the numbered change list, a
  width switch, and a scaled stage: `W = { d: 1440, t: 820, m: 390, … }`, scaled to the column by a
  `ResizeObserver` (`fit`). Rules shown as cards come from `RULES['rules-w']`. Pins can be hidden
  (`.nopins`).
* **Mockup CSS** (`mock.css`, `mock2.css`): `.mk` root (`font-ui`, `fs-100`, `lh-normal`, weight
  450, `bg-canvas`); `.ic` 16 px stroke 1.6 (`.s` 12, `.l` 20); `[data-p="<label>"]` sets
  `--tb`/`--tf` from the label pair (`mock.css:80-82`); `.btn` (`fs-090`, `r-md`, `pri` = accent +
  `shadow-glow`); `.seg` (sunken track, `r-md`; on = `bg-surface`, semibold); `.kbd` (mono `fs-050`,
  `r-xs`, `border.default`). Board: `.cv` canvas `bg-canvas` with a dot grid
  `radial-gradient(var(--border-default) 1px, transparent 1.2px)` at `sp-250` (20 px); `.isl` island
  `r-lg`, `bg-raised`, **`shadow-raised`**, `border.subtle`, `fs-090`, gap `sp-100`; `.isl .b` 6 px
  padding `r-sm`; **active tool `.b.on` = filled `accent-primary` with `text-inverse`**; `.b.soft` =
  `accent-primary-subtle` + `text-brand`; `.dock` bottom `sp-200`, centred; `.dock .b kbd` mono 8 px
  semibold at the button's bottom end; `.float` (selection bar) `shadow-overlay`; `.pop` popover;
  `.sheet2` `r-xl` `sp-300`; `.stk` sticky `r-xs`, `fs-090`, label bg; `.frm` frame 1.5 px
  `border.default`, `r-md`, surface at 55 %; `.hnd` 10 px handle ring; `.plus` 22 px circle
  (`mock2.css:46-138`).
* The mockups write px values and inline styles freely (docs are outside rule 15's lint); the
  README claims "it draws `packages/design-system/dist/tokens.css` only"
  (`docs/backlog/work-surface/README.md:13-14`), true for colours, not for lengths.
* `docs/backlog/page-system/mockups.html` follows the same pattern (links `dist/tokens.css` +
  `dist/fonts.css`, a presentation control bar, scenes as one module script at line 859).
  `docs/backlog/navigation/mockup.html` does **not**: it **loads IBM Plex from
  `fonts.googleapis.com`** (`mockup.html:3-4`) and **redefines colours as hex copies** in its own
  `:root` (`mockup.html:7-12`), contrary to "nothing loaded from a foreign domain"
  (`packages/design-system/AGENTS.md`) and to `user-experience.md:28-31` ("These draw the generated
  token sheet … and carry no colour … of their own"; that sentence names the four UX mockups, which
  do comply). Recommendation: draw new mockups the work-surface way.

## 1.12 The board's chrome today (`apps/webapp/src/lib/whiteboards/`)

* `dock.ts`: groups `move` (select V, hand H) · `create` (sticky N, shape R, text T, connector L,
  frame F) · `draw` (pen P, highlighter M, eraser E) · `conversation` (comment C); *insert* closes it as
  a menu; phone dock `select, STICKY, TEXT, COMMENT` (`dock.ts:17-31`). `afterUse` springs placing
  tools back unless held; hand, pens and eraser stay (`dock.ts:50-53`). `neighbourOf` places "+" a
  `gap = 20` beside (`dock.ts:56-60`).
* `islands.ts`: the session bar stands level with the top islands only where it clears the wider one
  by twice the inset on each side (`islands.ts:9-12`).
* `BoardCanvas.svelte` markup: islands and the selection bar are `FloatingBar`s (`:1780`, `:1919`,
  `:1939`, `:1986`, `:1995`, `:2032`, `:2102`); tools are `IconButton size="sm" tone="subtle"` with
  `aria-pressed`, `aria-keyshortcuts` and the key appended to the accessible name ("Note (N)")
  plus a visible `<kbd class="key">` (`:2045-2057`); *Insert* is a `Menu` whose trigger is a `Button
  sm secondary` "+ Einfügen" on desktop, `IconButton` on tablet/phone (`:2062-2070`); shapes are a fan
  radiogroup (`:2076-2082`); selection bar order: count · swatches (radiogroup) · size `Menu` · arrow ·
  comment · lock · align/arrange (several) · … · ⋯ `Menu` (`:1780-1826`).
* `BoardCanvas.svelte` styles (`:2331-2684`): stage `bg-surface-sunken`; islands at `sp-200` from
  each corner (`sp-100` on a phone); dock and fan restyled locally (`r-lg`, `bg-raised`,
  `shadow-overlay`, `sp-050` padding, `sp-025` gap); tool key `fs-050` `text-subtle` at the bottom end;
  held dot `sp-050` in `accent-primary`; "Fläche | Liste" `.modes` and the task-kind `.kinds` are
  local segmented controls; sheets are a local `.sheet` (`layout.pane.width` 400 px, `r-lg`,
  `shadow-overlay`) under the top-right island; minimap `layout.gallery.card` × `sp-1600`
  (224 × 128 px); swatches `sp-200` (16 px) circles with `sp-050` gaps, chosen = 2 px accent outline;
  selection = `accent-primary` stroke 3; handles `accent-primary`; frames `bg-canvas` at 60 % with
  `border-strong`; dots `border-default`; empty board text `fs-300` semibold centred.
* `BoardView.svelte` (the read-only picture used where a board is embedded): `bg-surface-sunken`
  figure with `r-md` hairline, SVG with `<details>` listing the words (`:98-174`).

## 1.13 Inconsistencies noticed between the board's chrome and the design system

Each is a reading of the code; none was run in a browser in this session.

1. **Dock and fan are not `FloatingBar`**: they copy its declarations locally
   (`BoardCanvas.svelte:2349-2360`) — the doc says `FloatingBar` is "the one floating surface"
   (`design-system.md:775-776`). The coarse-pointer `min-inline-size: layout.target` that
   `FloatingBar` gives its children (`FloatingBar.svelte`) therefore does not apply to the dock.
2. **Two local segmented controls** (`.modes` "Fläche | Liste", `.kinds`) with `all: unset`,
   `aria-pressed`/`aria-checked`, `bg-surface-sunken` track and `shadow-raised` on the chosen
   (`:2368-2381`, `:2515-2518`) instead of `ViewSwitcher` (radio group, `bg-recess` track with an
   inset `border.subtle`, chosen `bg-surface` + `border.subtle` + `shadow-raised` + semibold, 44 px on
   coarse pointer). Their focus rings have **no `outline-offset`** (rule 5 asks 2 px); the same for
   `.faces`, `.fan-shape`, `.kind`, `.choice` (`:2381`, `:2384`, `:2452`, `:2518`).
3. **`z-index: 1` and `z-index: 2` at call sites** (`.selbar` `:2494`, `.sheet` `:2557`) — "No
   `z-index` at a call site" (`packages/design-system/AGENTS.md`, `design-system.md:886-888`).
4. **The side sheets are a local `.sheet`**, not `Drawer`/`DetailPane`/`Popover`; their scroll does not
   use `scrollEdges` (no shade) as far as the style shows; on a phone it becomes a bottom panel with
   `r-xl` corners but no grabber (`:2541-2593`), whereas every `Sheet` "has its grabber"
   (`design-system.md:582`).
5. **Colour swatches are 16 px circles 4 px apart** (`:2678-2680`): centres 20 px apart, so a 24 px
   circle around each intersects its neighbour — below SC 2.5.8's floor unless an equivalent exists
   (the size/colour is otherwise only reachable through this bar). The mockup draws them the same
   (16 px, `mock2.js:203`). Recommendation: 24 px hit areas (swatch drawn smaller inside).
6. **Shortcut display**: tools show a bare 11 px letter (`fs-050`, `text-subtle`) without `Kbd`, and
   no `Tooltip` is used anywhere in `BoardCanvas.svelte` (0 matches); the key is put into the
   accessible name instead (`label="… (N)"`). Tier E says the shortcut belongs in the tooltip
   (`design-system.md:375`), but `Tooltip` has no shortcut slot and `MenuItem` none either.
7. **Global vs board keys**: `shortcuts.ts:39-40` binds `C`/`Q` (capture) and `S` (star) "everywhere";
   the dock binds `C` to comment. Whether the board swallows the global `C` I did not trace. The dock's
   keys are not in `shortcuts.ts`, so *Help and shortcuts* ("one list") does not list them.
8. **Active-tool look differs from the binding mockup**: mockup `.isl .b.on` = filled
   `accent-primary` + inverse (`mock2.css:105`); build = `IconButton[aria-pressed]` subtle tint +
   accent edge (`IconButton.svelte`). Islands in the mockup carry `shadow-raised`, the build's
   `FloatingBar` `shadow-overlay`. Canvas: mockup `bg-canvas` with a 20 px dot grid; build stage
   `bg-surface-sunken` with dots `border-default`. Which is right is the owner's call (mockups are
   binding per §1.1); worth naming.
9. **Literal pixels in script**: the selection bar's position uses `120`, `8` and `16`
   (`BoardCanvas.svelte:1781-1785`) and `neighbourOf` a `gap = 20` (`dock.ts:56`) — rule 15's open
   item "numbers in script".
10. **Inline style through Svelte `style:`** on swatches (`style:background={tokens.label[c].bg}`,
    `:1793`) and strokes in `BoardView.svelte:124`. Whether this passes the CSP depends on Svelte 5
    setting it through CSSOM rather than a `style` attribute; not verified here. A `data-token`
    attribute selected by a stylesheet, as `LabelChip` does, is the pattern the package uses.
11. **Minimap is a clickable `svg role="img"`** with `svelte-ignore a11y_click_events_have_key_events`
    (`:2087-2093`): pointer only; the zoom buttons and frames list are the keyboard route.
12. **`.status.live` in `text-success`** (`:2367`): rule 3 says status is a surface, not a text
    colour (`design-system.md:832-837`); a tick mark is drawn too per §7.2, so colour may not stand
    alone — not checked against `lint-status`.
13. **The touch hint is a pill** (`r-full`, `:2465-2481`) while every other floating thing is
    `r-lg`.

## 1.14 Ready-to-paste token sheet (verbatim copy of the generated `packages/design-system/dist/tokens.css`)

`dist/tokens.css` was generated 2026-11-28 15:46, after the last change to `tokens.json`
(2026-11-25, `4ef5b1b9a`); spot checks (`#e9ecf4`, `#4b3cf0`, `#543601`) match `tokens.json`. Inside
the repository a mockup should **link** the file (`<link rel="stylesheet"
href="../../../../packages/design-system/dist/tokens.css">` plus `dist/fonts.css`) rather than paste
it, as every compliant mockup does. Pasted copies are for a standalone page only. The semantic layer
exists only under `[data-theme]`, with no `:root` fallback by design — set `data-theme="light"` or
`"dark"` on `<html>` or a stage. Fonts: IBM Plex Sans (variable), Plex Sans Condensed 600/700, Plex
Mono 400/500, self-hosted from `dist/fonts.css` (OFL; `fonts/faces.json`); a standalone page that
cannot reach that file falls back to `system-ui` — never link Google Fonts.

```css
:root {
  --indigo-50: #f4f4ff;
  --indigo-100: #e3e1ff;
  --indigo-200: #cccbfe;
  --indigo-300: #b4b5ff;
  --indigo-400: #8b8cff;
  --indigo-500: #6968f8;
  --indigo-600: #4b3cf0;
  --indigo-700: #3b2bc4;
  --indigo-800: #2e2597;
  --indigo-900: #221f6d;
  --indigo-950: #24224f;
  --raspberry-50: #fff1f3;
  --raspberry-100: #ffe1e7;
  --raspberry-200: #ffbac8;
  --raspberry-300: #ff8fa6;
  --raspberry-400: #ff5c7a;
  --raspberry-500: #eb4164;
  --raspberry-600: #d6204e;
  --raspberry-700: #a3123a;
  --raspberry-800: #791631;
  --raspberry-900: #511525;
  --raspberry-950: #3a1220;
  --danger-50: #fef4f2;
  --danger-100: #ffe4df;
  --danger-200: #ffc2b5;
  --danger-300: #ff9c89;
  --danger-400: #fa6b52;
  --danger-500: #e54f36;
  --danger-600: #d02f14;
  --danger-700: #a8260f;
  --danger-800: #8d1d0a;
  --danger-900: #621b11;
  --danger-950: #3b1611;
  --mint-50: #ebfbf4;
  --mint-100: #d9f7ea;
  --mint-200: #a2efce;
  --mint-300: #5ee6b0;
  --mint-400: #34d399;
  --mint-500: #0e9f6e;
  --mint-600: #058c61;
  --mint-700: #007a55;
  --mint-800: #045f42;
  --mint-900: #0e3f2e;
  --mint-950: #0e2e24;
  --amber-50: #fff8e7;
  --amber-100: #fff1cc;
  --amber-200: #fedf9c;
  --amber-300: #ffcb66;
  --amber-400: #ffb938;
  --amber-500: #f2a100;
  --amber-600: #c88400;
  --amber-700: #a06800;
  --amber-800: #7a4e00;
  --amber-900: #49340e;
  --amber-950: #33250a;
  --sky-50: #eff8ff;
  --sky-100: #ddf0ff;
  --sky-200: #afdcfe;
  --sky-300: #7cc8ff;
  --sky-400: #4cb4ff;
  --sky-500: #0a84d6;
  --sky-600: #046fb5;
  --sky-700: #005a96;
  --sky-800: #044877;
  --sky-900: #073351;
  --sky-950: #0d2638;
  --violet-50: #f8f5fe;
  --violet-100: #f1e8ff;
  --violet-200: #dfcdfe;
  --violet-300: #cdb2ff;
  --violet-400: #b48cff;
  --violet-500: #9667e8;
  --violet-600: #7a3fd1;
  --violet-700: #5b23ae;
  --violet-800: #4b2689;
  --violet-900: #3c2566;
  --violet-950: #2a1c47;
  --n-0: #ffffff;
  --n-25: #f3f5fb;
  --n-50: #eef1f8;
  --n-100: #e9ecf4;
  --n-150: #e2e6ef;
  --n-200: #dde1eb;
  --n-300: #cdd3e1;
  --n-400: #c3cad9;
  --n-500: #a3acc0;
  --n-550: #858fa5;
  --n-600: #687287;
  --n-700: #5b6478;
  --n-725: #525b6f;
  --n-750: #384056;
  --n-800: #333b50;
  --n-825: #2d3549;
  --n-875: #242b3e;
  --n-900: #1a1f2e;
  --n-925: #121624;
  --n-950: #0a0d16;
  --n-1000: #05070d;
  --sp-100: 8px;
  --sp-150: 12px;
  --sp-200: 16px;
  --sp-250: 20px;
  --sp-300: 24px;
  --sp-400: 32px;
  --sp-500: 40px;
  --sp-600: 48px;
  --sp-800: 64px;
  --sp-1000: 80px;
  --sp-1600: 128px;
  --sp-025: 2px;
  --sp-050: 4px;
  --r-xs: 4px;
  --r-sm: 6px;
  --r-md: 8px;
  --r-lg: 12px;
  --r-xl: 16px;
  --r-2xl: 22px;
  --r-full: 9999px;
  --bw-hairline: 1px;
  --bw-thick: 1.5px;
  --bw-ring: 2px;
  --z-base: 0;
  --z-raised: 10;
  --z-sticky: 100;
  --z-overlay: 200;
  --z-dialog: 300;
  --z-popover: 400;
  --z-tooltip: 500;
  --z-toast: 600;
  --font-display: 'IBM Plex Sans Condensed', 'IBM Plex Sans', 'IBM Plex Sans Arabic', 'IBM Plex Sans Hebrew', 'IBM Plex Sans Devanagari', 'IBM Plex Sans Thai', 'IBM Plex Sans SC', 'Noto Sans Bengali', system-ui, sans-serif;
  --font-ui: 'IBM Plex Sans', 'IBM Plex Sans Arabic', 'IBM Plex Sans Hebrew', 'IBM Plex Sans Devanagari', 'IBM Plex Sans Thai', 'IBM Plex Sans SC', 'Noto Sans Bengali', 'Noto Sans', system-ui, sans-serif;
  --font-mono: 'IBM Plex Mono', 'IBM Plex Sans', 'IBM Plex Sans Arabic', 'IBM Plex Sans Hebrew', 'IBM Plex Sans Devanagari', 'IBM Plex Sans Thai', 'IBM Plex Sans SC', 'Noto Sans Bengali', ui-monospace, monospace;
  --fw-regular: 400;
  --fw-text: 450;
  --fw-medium: 500;
  --fw-semibold: 600;
  --fw-bold: 700;
  --fs-100: 14px;
  --fs-200: 16px;
  --fs-250: 17px;
  --fs-300: 18px;
  --fs-400: 21px;
  --fs-450: 24px;
  --fs-500: 26px;
  --fs-600: 32px;
  --fs-700: 42px;
  --fs-800: 56px;
  --fs-050: 11px;
  --fs-075: 12px;
  --fs-065: 10.5px;
  --fs-090: 13px;
  --lh-tight: 1.15;
  --lh-snug: 1.3;
  --lh-normal: 1.5;
  --lh-loose: 1.65;
  --dur-instant: 0ms;
  --dur-stagger: 30ms;
  --dur-fast: 120ms;
  --dur-base: 180ms;
  --dur-slow: 260ms;
  --dur-deliberate: 400ms;
  --dur-celebrate: 620ms;
  --dur-dwell: 6000ms;
  --dur-dwell-offering: 8000ms;
  --dur-settle: 150ms;
  --dur-intent: 300ms;
  --dur-name: 500ms;
  --dur-expand: 600ms;
  --dur-highlight: 1200ms;
  --ease-standard: cubic-bezier(0.2, 0, 0, 1);
  --ease-entrance: cubic-bezier(0.05, 0.7, 0.1, 1);
  --ease-exit: cubic-bezier(0.3, 0, 0.8, 0.15);
  --ease-spring: cubic-bezier(0.34, 1.56, 0.64, 1);
  --ease-linear: cubic-bezier(0, 0, 1, 1);
  --bp-compact: 0px;
  --bp-medium: 600px;
  --bp-expanded: 905px;
  --bp-large: 1240px;
  --bp-xlarge: 1600px;
  --motion-state-duration: var(--dur-fast);
  --motion-state-easing: var(--ease-standard);
  --motion-pending-duration: var(--dur-deliberate);
  --motion-pending-easing: var(--ease-linear);
  --motion-attach-duration: var(--dur-fast);
  --motion-attach-easing: var(--ease-entrance);
  --motion-entrance-duration: var(--dur-base);
  --motion-entrance-easing: var(--ease-entrance);
  --motion-exit-duration: var(--dur-fast);
  --motion-exit-easing: var(--ease-exit);
  --motion-emphasis-duration: var(--dur-base);
  --motion-emphasis-easing: var(--ease-spring);
  --motion-reorder-duration: var(--dur-slow);
  --motion-reorder-easing: var(--ease-standard);
  --motion-reveal-duration: var(--dur-base);
  --motion-reveal-easing: var(--ease-entrance);
  --motion-celebration-duration: var(--dur-celebrate);
  --motion-celebration-easing: var(--ease-spring);
  --motion-celebration-tier2-duration: 900ms;
  --motion-celebration-tier2-easing: var(--ease-standard);
  --motion-celebration-tier3-duration: 1400ms;
  --motion-celebration-tier3-easing: var(--ease-spring);
  --motion-celebration-area: 320px;
  --motion-celebration-travel: 48px;
  --motion-settle-duration: var(--dur-settle);
  --motion-settle-easing: var(--ease-standard);
  --motion-highlight-duration: var(--dur-highlight);
  --motion-highlight-easing: var(--ease-standard);
  --layout-appbar-height: var(--sp-600);
  --layout-bottombar-height: 56px;
  --layout-barsearch-width: 320px;
  --layout-barsearch-open: 560px;
  --layout-barsearch-side: 200px;
  --layout-sidenav-width: 264px;
  --layout-sidenav-rail: 56px;
  --layout-sidenav-min: 200px;
  --layout-sidenav-max: 400px;
  --layout-pane-width: 400px;
  --layout-panel-width: 640px;
  --layout-panel-min: 480px;
  --layout-content-max: 1440px;
  --layout-dialog-s: 400px;
  --layout-dialog-m: 600px;
  --layout-dialog-l: 800px;
  --layout-dialog-wide: var(--layout-dialog-m);
  --layout-field-xs: 96px;
  --layout-field-sm: 192px;
  --layout-field-md: 320px;
  --layout-field-lg: 480px;
  --layout-settings-nav: 224px;
  --layout-board-column: 280px;
  --layout-gallery-card: 224px;
  --layout-compare-side: 256px;
  --layout-list-title: 240px;
  --layout-viewbar-views: 240px;
  --layout-nav-row: 30px;
  --layout-nav-radius: 7px;
  --layout-nav-indent: 12px;
  --layout-nav-mark: 20px;
  --layout-nav-glyph: 16px;
  --layout-nav-tileglyph: 13px;
  --layout-nav-twist: 14px;
  --layout-nav-twistglyph: 12px;
  --layout-nav-action: 20px;
  --layout-nav-actionglyph: 14px;
  --layout-nav-bar: 3px;
  --layout-nav-scrollbar: 10px;
  --layout-nav-figure: 120px;
  --layout-nav-name: 56px;
  --layout-nav-filter: 30px;
  --layout-nav-touchrow: 44px;
  --layout-sheet-radius: 18px;
  --layout-sheet-grabber: 36px;
  --layout-sheet-grabberheight: 4px;
  --layout-tooltip-max: 240px;
  --layout-tooltip-tip: 6px;
  --layout-tooltip-helptip: 7px;
  --layout-rail: 320px;
  --layout-reading: 720px;
  --layout-target: 44px;
}

[data-theme="light"] {
  --bg-canvas: var(--n-100);
  --bg-surface: var(--n-0);
  --bg-raised: var(--n-0);
  --bg-surface-sunken: var(--n-150);
  --bg-recess: var(--n-200);
  --bg-surface-hover: var(--n-25);
  --bg-surface-pressed: var(--n-200);
  --bg-emphasis: var(--indigo-900);
  --bg-glass: rgba(255, 255, 255, 0.78);
  --bg-scrim: rgba(10, 13, 22, 0.36);
  --bg-scroll-shade-edge: rgba(10, 13, 22, 0.0864);
  --bg-scroll-shade-ease: rgba(10, 13, 22, 0.0288);
  --text-primary: var(--n-925);
  --text-secondary: var(--n-750);
  --text-subtle: var(--n-700);
  --text-inverse: var(--n-0);
  --text-brand: var(--indigo-700);
  --text-danger: var(--danger-800);
  --text-success: var(--mint-800);
  --text-warning: var(--amber-800);
  --border-subtle: var(--n-300);
  --border-default: var(--n-600);
  --border-strong: var(--n-725);
  --border-glass: rgba(255, 255, 255, 0.9);
  --accent-primary: var(--indigo-600);
  --accent-primary-hover: var(--indigo-700);
  --accent-primary-pressed: var(--indigo-800);
  --accent-primary-subtle: var(--indigo-100);
  --accent-signature: var(--raspberry-600);
  --accent-signature-subtle: var(--raspberry-100);
  --accent-star: var(--amber-700);
  --brand-outline: var(--indigo-600);
  --brand-plane: var(--raspberry-600);
  --brand-core: var(--amber-500);
  --brand-spark: var(--amber-500);
  --brand-tile: var(--indigo-600);
  --brand-tile-outline: var(--n-0);
  --ai-surface: var(--violet-50);
  --ai-surface-strong: var(--violet-100);
  --ai-border: var(--violet-600);
  --ai-text: var(--violet-700);
  --ai-accent: var(--violet-600);
  --status-info-surface: var(--sky-100);
  --status-info-border: var(--sky-600);
  --status-info-text: var(--sky-800);
  --status-info-accent: var(--sky-700);
  --status-success-surface: var(--mint-100);
  --status-success-border: var(--mint-600);
  --status-success-text: var(--mint-800);
  --status-success-accent: var(--mint-700);
  --status-warning-surface: var(--amber-100);
  --status-warning-border: var(--amber-700);
  --status-warning-text: var(--amber-800);
  --status-warning-accent: var(--amber-800);
  --status-danger-surface: var(--danger-100);
  --status-danger-border: var(--danger-600);
  --status-danger-text: var(--danger-800);
  --status-danger-accent: var(--danger-700);
  --status-neutral-surface: var(--n-150);
  --status-neutral-border: var(--n-600);
  --status-neutral-text: var(--n-750);
  --status-neutral-accent: var(--n-725);
  --focus-ring: var(--indigo-500);
  --shadow-flat: ;
  --shadow-raised: 0px 1px 2px 0px rgba(18,22,36,0.06), 0px 8px 24px -8px rgba(18,22,36,0.14);
  --shadow-bubble: 0px 1px 2px 0px rgba(18,22,36,0.06), 0px 8px 24px -8px rgba(18,22,36,0.14);
  --shadow-nested: inset 0px 1px 3px 0px rgba(13,29,53,0.07);
  --shadow-overlay: 0px 8px 16px 0px rgba(13,29,53,0.10), 0px 24px 48px 0px rgba(13,29,53,0.14);
  --shadow-glow: 0px 0px 0px 1px rgba(75,60,240,0.16), 0px 12px 32px -12px rgba(75,60,240,0.45);
  --rim-highlight: rgba(255, 255, 255, 0.85);
  --rim-primary: rgba(75, 60, 240, 0.28);
  --rim-signature: rgba(214, 32, 78, 0.22);
  --ambient-primary: rgba(75, 60, 240, 0.06);
  --ambient-signature: rgba(214, 32, 78, 0.05);
  --label-slate-bg: #dee3ee;
  --label-slate-fg: #475062;
  --label-blue-bg: #d1e5ff;
  --label-blue-fg: #0f4f95;
  --label-teal-bg: #b0f1f4;
  --label-teal-fg: #045b5f;
  --label-green-bg: #c4f0ce;
  --label-green-fg: #02602f;
  --label-lime-bg: #d6ecbe;
  --label-lime-fg: #3e5a01;
  --label-amber-bg: #fddeb3;
  --label-amber-fg: #6c4701;
  --label-orange-bg: #fedbc8;
  --label-orange-fg: #7f3800;
  --label-red-bg: #ffd9d4;
  --label-red-fg: #892a25;
  --label-magenta-bg: #fed5eb;
  --label-magenta-fg: #7e2b60;
  --label-violet-bg: #e7ddfe;
  --label-violet-fg: #5c3a8b;
  --product-plans-surface: var(--label-orange-bg);
  --product-plans-ink: var(--label-orange-fg);
  --product-pages-surface: var(--label-teal-bg);
  --product-pages-ink: var(--label-teal-fg);
  --product-whiteboards-surface: var(--label-amber-bg);
  --product-whiteboards-ink: var(--label-amber-fg);
  --product-desk-surface: var(--label-magenta-bg);
  --product-desk-ink: var(--label-magenta-fg);
  --product-assets-surface: var(--label-slate-bg);
  --product-assets-ink: var(--label-slate-fg);
  --product-time-surface: var(--label-lime-bg);
  --product-time-ink: var(--label-lime-fg);
  --product-goals-surface: var(--label-green-bg);
  --product-goals-ink: var(--label-green-fg);
  --product-agents-surface: var(--label-violet-bg);
  --product-agents-ink: var(--label-violet-fg);
  --chart-categorical-1: var(--indigo-500);
  --chart-categorical-2: var(--sky-600);
  --chart-categorical-3: var(--mint-700);
  --chart-categorical-4: var(--amber-700);
  --chart-categorical-5: var(--violet-600);
  --chart-categorical-6: var(--raspberry-600);
  --chart-categorical-7: var(--n-600);
  --stage-surface: var(--n-950);
  --stage-raised: var(--n-925);
  --stage-control: var(--n-875);
  --stage-border: var(--n-800);
  --stage-ink: var(--n-50);
  --stage-ink-subtle: var(--n-300);
}

[data-theme="dark"] {
  --bg-canvas: var(--n-950);
  --bg-surface: var(--n-900);
  --bg-raised: var(--n-875);
  --bg-surface-sunken: var(--n-1000);
  --bg-recess: var(--n-900);
  --bg-surface-hover: var(--n-825);
  --bg-surface-pressed: var(--n-800);
  --bg-emphasis: var(--indigo-200);
  --bg-glass: rgba(26, 31, 46, 0.72);
  --bg-scrim: rgba(5, 7, 13, 0.64);
  --bg-scroll-shade-edge: rgba(5, 7, 13, 0.4096);
  --bg-scroll-shade-ease: rgba(5, 7, 13, 0.128);
  --text-primary: var(--n-50);
  --text-secondary: var(--n-400);
  --text-subtle: var(--n-500);
  --text-inverse: var(--n-950);
  --text-brand: var(--indigo-300);
  --text-danger: var(--danger-300);
  --text-success: var(--mint-300);
  --text-warning: var(--amber-300);
  --border-subtle: var(--n-825);
  --border-default: var(--n-550);
  --border-strong: var(--n-500);
  --border-glass: rgba(255, 255, 255, 0.1);
  --accent-primary: var(--indigo-400);
  --accent-primary-hover: var(--indigo-300);
  --accent-primary-pressed: var(--indigo-200);
  --accent-primary-subtle: var(--indigo-950);
  --accent-signature: var(--raspberry-400);
  --accent-signature-subtle: var(--raspberry-950);
  --accent-star: var(--amber-400);
  --brand-outline: var(--indigo-400);
  --brand-plane: var(--raspberry-400);
  --brand-core: var(--amber-400);
  --brand-spark: var(--amber-400);
  --brand-tile: var(--indigo-600);
  --brand-tile-outline: var(--n-0);
  --ai-surface: var(--violet-950);
  --ai-surface-strong: var(--violet-900);
  --ai-border: var(--violet-400);
  --ai-text: var(--violet-300);
  --ai-accent: var(--violet-400);
  --status-info-surface: var(--sky-950);
  --status-info-border: var(--sky-400);
  --status-info-text: var(--sky-300);
  --status-info-accent: var(--sky-400);
  --status-success-surface: var(--mint-950);
  --status-success-border: var(--mint-400);
  --status-success-text: var(--mint-300);
  --status-success-accent: var(--mint-400);
  --status-warning-surface: var(--amber-950);
  --status-warning-border: var(--amber-400);
  --status-warning-text: var(--amber-300);
  --status-warning-accent: var(--amber-400);
  --status-danger-surface: var(--danger-950);
  --status-danger-border: var(--danger-400);
  --status-danger-text: var(--danger-300);
  --status-danger-accent: var(--danger-400);
  --status-neutral-surface: var(--n-825);
  --status-neutral-border: var(--n-550);
  --status-neutral-text: var(--n-400);
  --status-neutral-accent: var(--n-500);
  --focus-ring: var(--indigo-300);
  --shadow-flat: ;
  --shadow-raised: inset 0px 1px 0px 0px rgba(255,255,255,0.04), 0px 12px 28px -12px rgba(0,0,0,0.70);
  --shadow-bubble: 0px 0px 0px 1px rgba(255,255,255,0.06), inset 0px 1px 0px 0px rgba(255,255,255,0.04), 0px 12px 28px -12px rgba(0,0,0,0.70);
  --shadow-nested: inset 0px 1px 3px 0px rgba(0,0,0,0.45);
  --shadow-overlay: 0px 8px 20px 0px rgba(0,0,0,0.45), 0px 28px 64px 0px rgba(0,0,0,0.55);
  --shadow-glow: 0px 0px 0px 1px rgba(139,140,255,0.30), 0px 12px 36px -10px rgba(139,140,255,0.45);
  --rim-highlight: rgba(255, 255, 255, 0.14);
  --rim-primary: rgba(139, 140, 255, 0.4);
  --rim-signature: rgba(255, 92, 122, 0.3);
  --ambient-primary: rgba(75, 60, 240, 0.16);
  --ambient-signature: rgba(214, 32, 78, 0.1);
  --label-slate-bg: #383d47;
  --label-slate-fg: #d1d8e5;
  --label-blue-bg: #203e64;
  --label-blue-fg: #bedafe;
  --label-teal-bg: #00464a;
  --label-teal-fg: #96e8ec;
  --label-green-bg: #184829;
  --label-green-fg: #b0e7be;
  --label-lime-bg: #324415;
  --label-lime-fg: #c8e2aa;
  --label-amber-bg: #543601;
  --label-amber-fg: #f7d19c;
  --label-orange-bg: #5c3015;
  --label-orange-fg: #fecbaf;
  --label-red-bg: #5e2c27;
  --label-red-fg: #fec9c2;
  --label-magenta-bg: #582c46;
  --label-magenta-fg: #ffc3e4;
  --label-violet-bg: #43335e;
  --label-violet-fg: #decefe;
  --product-plans-surface: var(--label-orange-bg);
  --product-plans-ink: var(--label-orange-fg);
  --product-pages-surface: var(--label-teal-bg);
  --product-pages-ink: var(--label-teal-fg);
  --product-whiteboards-surface: var(--label-amber-bg);
  --product-whiteboards-ink: var(--label-amber-fg);
  --product-desk-surface: var(--label-magenta-bg);
  --product-desk-ink: var(--label-magenta-fg);
  --product-assets-surface: var(--label-slate-bg);
  --product-assets-ink: var(--label-slate-fg);
  --product-time-surface: var(--label-lime-bg);
  --product-time-ink: var(--label-lime-fg);
  --product-goals-surface: var(--label-green-bg);
  --product-goals-ink: var(--label-green-fg);
  --product-agents-surface: var(--label-violet-bg);
  --product-agents-ink: var(--label-violet-fg);
  --chart-categorical-1: var(--indigo-400);
  --chart-categorical-2: var(--sky-400);
  --chart-categorical-3: var(--mint-400);
  --chart-categorical-4: var(--amber-500);
  --chart-categorical-5: var(--violet-300);
  --chart-categorical-6: var(--raspberry-400);
  --chart-categorical-7: var(--n-500);
  --stage-surface: var(--n-950);
  --stage-raised: var(--n-925);
  --stage-control: var(--n-875);
  --stage-border: var(--n-800);
  --stage-ink: var(--n-50);
  --stage-ink-subtle: var(--n-300);
}

:root,
[data-density="comfortable"] {
  --density-control-md-block: var(--sp-100);
  --density-control-md-min: var(--sp-500);
  --density-control-sm-block: var(--sp-050);
  --density-control-sm-min: var(--sp-400);
  --density-row-block: var(--sp-100);
  --density-row-gap: var(--sp-100);
  --density-row-height: var(--sp-500);
}

[data-density="compact"] {
  --density-control-md-block: var(--sp-050);
  --density-control-md-min: var(--sp-400);
  --density-control-sm-block: var(--sp-025);
  --density-control-sm-min: var(--sp-300);
  --density-row-block: var(--sp-050);
  --density-row-gap: var(--sp-050);
  --density-row-height: var(--sp-400);
}

[data-density="spacious"] {
  --density-control-md-block: var(--sp-150);
  --density-control-md-min: var(--sp-600);
  --density-control-sm-block: var(--sp-100);
  --density-control-sm-min: var(--layout-target);
  --density-row-block: var(--sp-150);
  --density-row-gap: var(--sp-100);
  --density-row-height: var(--sp-600);
}
```

## 1.15 Base styles for mockups, derived from the component sources

Every declaration below is taken from the named component's `<style>` (`packages/design-system/src/`),
renamed to plain classes and states written as attributes, as the components do. Values are tokens
only. Where I simplified, the comment says so.

```css
/* ---- page base (apps/webapp/src/app.css:16-18; mock.css:4-5) ---- */
*, *::before, *::after { box-sizing: border-box; }
body { margin: 0; background: var(--bg-canvas); color: var(--text-primary);
  font-family: var(--font-ui); font-size: var(--fs-100); font-weight: var(--fw-text);
  line-height: var(--lh-normal); }
button, input, select, textarea { font: inherit; color: inherit; }
h1 { font-family: var(--font-display); font-size: var(--fs-600); font-weight: var(--fw-bold); line-height: var(--lh-tight); }
.title { font-size: var(--fs-200); font-weight: var(--fw-semibold); line-height: var(--lh-snug); } /* §3 `title` 16/600 */
.caption { font-size: var(--fs-075); }
.data { font-family: var(--font-mono); font-size: var(--fs-075); font-variant-numeric: tabular-nums; }
.label { font-size: var(--fs-075); font-weight: var(--fw-semibold); line-height: var(--lh-snug); color: var(--text-subtle); }

/* ---- focus, rule 5 ---- */
:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }

/* ---- Icon (Icon.svelte): md 18 px, sm 14 px, currentColor ---- */
.icon { display: inline-block; flex: none; vertical-align: -0.125em; inline-size: var(--fs-300); block-size: var(--fs-300);
  fill: none; stroke: currentColor; stroke-width: 1.5; stroke-linecap: round; stroke-linejoin: round; }
.icon.sm { inline-size: var(--fs-100); block-size: var(--fs-100); stroke-width: 2.25; }

/* ---- Button (Button.svelte) ---- */
.btn { display: inline-flex; align-items: center; justify-content: center; gap: var(--sp-100);
  border: var(--bw-hairline) solid transparent; border-radius: var(--r-md); font-weight: var(--fw-medium);
  cursor: pointer; padding: var(--density-control-md-block) var(--sp-200); min-height: var(--density-control-md-min);
  font-size: var(--fs-100);
  transition: transform var(--motion-state-duration) var(--motion-state-easing), opacity var(--motion-state-duration) var(--motion-state-easing); }
.btn.sm { padding: var(--density-control-sm-block) var(--sp-150); min-height: var(--density-control-sm-min); font-size: var(--fs-075); }
.btn.primary { background: var(--accent-primary); color: var(--text-inverse); }
.btn.primary:hover { background: var(--accent-primary-hover); }
.btn.primary:active { background: var(--accent-primary-pressed); }
.btn.primary.glow { box-shadow: var(--shadow-glow); } /* only the page's one primary (rule 1, decision #1624) */
.btn.secondary { background: var(--bg-surface); border-color: var(--border-default); color: var(--text-primary); }
.btn.subtle { background: transparent; color: var(--text-secondary); }
.btn.danger { background: var(--bg-surface); border-color: var(--border-default); color: var(--text-danger); }
.btn.secondary:hover, .btn.subtle:hover, .btn.danger:hover { background: var(--bg-surface-hover); }
.btn.subtle:hover { color: var(--text-primary); }
.btn.secondary:active, .btn.subtle:active, .btn.danger:active { background: var(--bg-surface-pressed); }
.btn:active { transform: scale(0.98); }
.btn[aria-pressed="true"] { border-color: var(--accent-primary); background: var(--accent-primary-subtle); color: var(--text-brand); }
.btn[aria-disabled="true"] { background: var(--bg-surface-sunken); border-color: var(--border-subtle); color: var(--text-subtle); cursor: not-allowed; }

/* ---- IconButton (IconButton.svelte): a square at the density's control height ---- */
.icon-btn { display: inline-flex; flex: none; align-items: center; justify-content: center;
  inline-size: var(--density-control-md-min); block-size: var(--density-control-md-min);
  border: var(--bw-hairline) solid transparent; border-radius: var(--r-md); background: transparent;
  color: var(--text-secondary); cursor: pointer;
  transition: transform var(--motion-state-duration) var(--motion-state-easing); }
.icon-btn.sm { inline-size: var(--density-control-sm-min); block-size: var(--density-control-sm-min); } /* 32 / 24 / 44 px */
.icon-btn:hover { background: var(--bg-surface-hover); color: var(--text-primary); }
.icon-btn:active { background: var(--bg-surface-pressed); transform: scale(0.94); }
.icon-btn[aria-pressed="true"] { border-color: var(--accent-primary); background: var(--accent-primary-subtle); color: var(--text-brand); }
.icon-btn[aria-disabled="true"] { background: var(--bg-surface-sunken); border-color: var(--border-subtle); color: var(--text-subtle); cursor: not-allowed; }

/* ---- FloatingBar (FloatingBar.svelte): islands, dock, selection bar ---- */
.floating-bar { display: flex; align-items: center; gap: var(--sp-025); padding: var(--sp-050);
  border: var(--bw-hairline) solid var(--border-subtle); border-radius: var(--r-lg);
  background: var(--bg-raised); color: var(--text-primary); box-shadow: var(--shadow-overlay); }
@media (pointer: coarse), (width < 600px) { .floating-bar > * { min-inline-size: var(--layout-target); } }
.seam { align-self: stretch; inline-size: var(--bw-hairline); margin-inline: var(--sp-050); background: var(--border-subtle); } /* BoardCanvas.svelte:2382 */

/* ---- Menu (Menu.svelte) ---- */
.menu { min-width: var(--sp-1000); width: max-content; max-width: 40ch; max-height: 60vh; padding: var(--sp-050);
  border: var(--bw-hairline) solid var(--border-subtle); border-radius: var(--r-lg); background: var(--bg-raised);
  box-shadow: var(--shadow-overlay); font-weight: var(--fw-regular);
  animation: fade-in var(--motion-attach-duration) var(--motion-attach-easing) both; }
.menu-item { display: grid; grid-template-columns: auto 1fr auto; align-items: center; gap: var(--density-row-gap);
  padding: calc(var(--density-row-block) - var(--sp-025)) var(--sp-100); min-block-size: var(--density-control-sm-min);
  border: var(--bw-hairline) solid transparent; border-radius: var(--r-sm); background: transparent;
  color: var(--text-primary); font-size: var(--fs-090); text-align: start; cursor: pointer; }
.menu-item:hover { background: var(--bg-surface-hover); }
.menu-item .description { grid-column: 2; color: var(--text-secondary); font-size: var(--fs-075); }
.menu-item .mark { grid-column: 3; color: var(--text-subtle); } /* the ⓘ of a reason; a shortcut Kbd would sit here (recommendation) */
.menu-item[data-destructive="true"] { color: var(--text-danger); }
.menu-item[aria-disabled="true"] { color: var(--text-subtle); cursor: not-allowed; }
.menu-sep { margin: var(--sp-050) 0; border: none; border-top: var(--bw-hairline) solid var(--border-subtle); }
.menu-head-label { padding: calc(var(--sp-050) + var(--sp-025)) var(--sp-100) var(--sp-025); } /* group title */

/* ---- Popover (Popover.svelte) ---- */
.popover { max-width: 40ch; max-height: 80vh; margin: var(--sp-050); border: var(--bw-hairline) solid var(--border-subtle);
  border-radius: var(--r-lg); background: var(--bg-raised); box-shadow: var(--shadow-overlay);
  color: var(--text-primary); font-size: var(--fs-100); animation: fade-in var(--motion-attach-duration) var(--motion-attach-easing) both; }
.popover > .scroll { padding: var(--sp-200); overflow: auto; }
/* HelpTip variant: same surface with a 7 px tip (layout.tooltip.helptip) drawn as a rotated square in bg-raised with the hairline */

/* ---- Tooltip and reason bubble (_Reason.svelte): the inverse surface ---- */
.tooltip { inline-size: max-content; max-inline-size: min(var(--layout-tooltip-max), calc(100% - 2 * var(--sp-200)));
  padding: var(--sp-050) var(--sp-100); border: var(--bw-hairline) solid transparent; border-radius: var(--r-sm);
  background: var(--text-primary); color: var(--bg-surface); box-shadow: var(--shadow-bubble);
  font-size: var(--fs-075); font-weight: var(--fw-regular); line-height: var(--lh-snug);
  animation: fade-in var(--motion-attach-duration) var(--motion-attach-easing) both; }
.tooltip .tip { position: absolute; inline-size: calc(var(--layout-tooltip-tip) * 1.4142); block-size: calc(var(--layout-tooltip-tip) * 1.4142);
  background: inherit; rotate: 45deg; z-index: -1; }
/* Recommendation, not built: a shortcut after the words, as Kbd data-on-fill */
.tooltip .kbd { margin-inline-start: var(--sp-100); border-color: currentColor; background: transparent; color: inherit; opacity: 0.85; }

/* ---- Kbd (Kbd.svelte) ---- */
.kbd { display: inline-flex; align-items: center; justify-content: center; min-inline-size: var(--sp-300);
  padding: var(--sp-025) var(--sp-050); border: var(--bw-hairline) solid var(--border-default);
  border-block-end-width: var(--bw-thick); border-radius: var(--r-sm); background: var(--bg-surface-sunken);
  color: var(--text-primary); font-family: var(--font-mono); font-size: var(--fs-075); font-weight: var(--fw-medium);
  line-height: 1.3; white-space: nowrap; }
.kbd.sm { min-inline-size: var(--sp-250); padding: 0 var(--sp-050); font-size: var(--fs-050); }

/* ---- Label chip (LabelChip.svelte) — the ten label pairs ---- */
.chip { display: inline-flex; align-items: center; gap: var(--sp-050); padding: var(--sp-050) var(--sp-100);
  border-radius: var(--r-sm); font-size: var(--fs-050); font-weight: var(--fw-medium); line-height: 1;
  background: var(--label-bg); color: var(--label-fg); max-width: 24ch; }
[data-token="slate"]   { --label-bg: var(--label-slate-bg);   --label-fg: var(--label-slate-fg); }
[data-token="blue"]    { --label-bg: var(--label-blue-bg);    --label-fg: var(--label-blue-fg); }
[data-token="teal"]    { --label-bg: var(--label-teal-bg);    --label-fg: var(--label-teal-fg); }
[data-token="green"]   { --label-bg: var(--label-green-bg);   --label-fg: var(--label-green-fg); }
[data-token="lime"]    { --label-bg: var(--label-lime-bg);    --label-fg: var(--label-lime-fg); }
[data-token="amber"]   { --label-bg: var(--label-amber-bg);   --label-fg: var(--label-amber-fg); }
[data-token="orange"]  { --label-bg: var(--label-orange-bg);  --label-fg: var(--label-orange-fg); }
[data-token="red"]     { --label-bg: var(--label-red-bg);     --label-fg: var(--label-red-fg); }
[data-token="magenta"] { --label-bg: var(--label-magenta-bg); --label-fg: var(--label-magenta-fg); }
[data-token="violet"]  { --label-bg: var(--label-violet-bg);  --label-fg: var(--label-violet-fg); }

/* ---- Card (Card.svelte): region / item, no shadow ---- */
.card { position: relative; display: flex; flex-direction: column; min-inline-size: 0;
  border: var(--bw-hairline) solid var(--border-subtle); border-radius: var(--r-lg); background: var(--bg-surface); padding: var(--sp-150); }
.card.lg { padding: var(--sp-200); }
@media (hover: hover) { .card.pressable:hover { border-color: var(--border-default); background: var(--bg-surface-hover); cursor: pointer; } }

/* ---- Input (Input.svelte): the field's own border becomes the focus colour ---- */
.field { display: flex; align-items: center; gap: var(--sp-100); padding-inline: var(--sp-150); min-height: var(--density-control-md-min);
  border: var(--bw-hairline) solid var(--border-default); border-radius: var(--r-md); background: var(--bg-surface); color: var(--text-subtle); }
.field.sm { padding-inline: var(--sp-100); min-height: var(--density-control-sm-min); }
.field input { flex: 1; min-width: 0; border: 0; background: transparent; color: var(--text-primary); padding-block: var(--density-control-md-block); }
.field input:focus { outline: none; }
.field input::placeholder { color: var(--text-subtle); }
.field:has(input:focus-visible) { border-color: var(--focus-ring); box-shadow: inset 0 0 0 var(--bw-hairline) var(--focus-ring); }
.field[data-invalid] { border-color: var(--status-danger-border); border-width: var(--bw-thick); background: var(--status-danger-surface); }

/* ---- Segmented control = ViewSwitcher (ViewSwitcher.svelte), a radio group ---- */
.segmented { display: inline-flex; flex-wrap: wrap; align-items: center; gap: var(--sp-025); padding: var(--sp-025);
  border-radius: var(--r-md); background: var(--bg-recess); box-shadow: inset 0 0 0 var(--bw-hairline) var(--border-subtle); }
.segmented [role="radio"] { display: inline-flex; align-items: center; justify-content: center; gap: var(--sp-050);
  padding: var(--sp-050) var(--sp-150); border: var(--bw-hairline) solid transparent; border-radius: var(--r-sm);
  background: transparent; color: var(--text-secondary); font-size: var(--fs-075); font-weight: var(--fw-medium); white-space: nowrap; cursor: pointer; }
.segmented [role="radio"]:hover { background: var(--bg-surface-hover); color: var(--text-primary); }
.segmented [role="radio"][aria-checked="true"] { border-color: var(--border-subtle); background: var(--bg-surface);
  box-shadow: var(--shadow-raised); color: var(--text-primary); font-weight: var(--fw-semibold); }
@media (pointer: coarse), (width < 600px) { .segmented [role="radio"] { min-block-size: var(--layout-target); min-inline-size: var(--layout-target); } }

/* ---- Toast (Toast.svelte) ---- */
.toast { display: flex; align-items: center; gap: var(--sp-150); max-width: 60ch; padding: var(--sp-150) var(--sp-200);
  border: var(--bw-hairline) solid var(--toast-border); border-radius: var(--r-md); background: var(--toast-surface);
  box-shadow: var(--shadow-overlay); font-size: var(--fs-100);
  animation: arrive var(--motion-entrance-duration) var(--motion-entrance-easing) both; }
.toast[data-tone="info"]    { --toast-surface: var(--status-info-surface);    --toast-border: var(--status-info-border); }
.toast[data-tone="success"] { --toast-surface: var(--status-success-surface); --toast-border: var(--status-success-border); }
.toast[data-tone="warning"] { --toast-surface: var(--status-warning-surface); --toast-border: var(--status-warning-border); }
.toast[data-tone="danger"]  { --toast-surface: var(--status-danger-surface);  --toast-border: var(--status-danger-border); }

/* ---- Dialog (Dialog.svelte) and Sheet (Sheet.svelte) ---- */
.dialog { border: var(--bw-hairline) solid var(--border-subtle); border-radius: var(--r-xl); background: var(--bg-raised);
  box-shadow: var(--shadow-overlay); width: min(60ch, 100% - var(--sp-400)); max-height: 85vh; }
.dialog.m { inline-size: min(var(--layout-dialog-m), 100% - var(--sp-600) * 2); }
.dialog .head { padding: var(--sp-300) var(--sp-300) var(--sp-150); }
.dialog .body { padding: var(--sp-100) var(--sp-300) var(--sp-200); display: flex; flex-direction: column; gap: var(--sp-250); }
.dialog .actions { display: flex; justify-content: flex-end; gap: var(--sp-150); padding: var(--sp-200) var(--sp-300); border-block-start: var(--bw-hairline) solid var(--border-subtle); }
.sheet { inline-size: 100%; max-block-size: 85%; border-start-start-radius: var(--layout-sheet-radius); border-start-end-radius: var(--layout-sheet-radius);
  background: var(--bg-raised); box-shadow: var(--shadow-overlay); }
.sheet .grip { inline-size: var(--layout-sheet-grabber); block-size: var(--layout-sheet-grabberheight); border-radius: var(--r-full); background: var(--border-strong); margin: var(--sp-050) auto var(--sp-100); }
.scrim { background: var(--bg-scrim); }

/* ---- Empty state (EmptyState.svelte) ---- */
.empty { display: flex; flex-direction: column; align-items: center; gap: var(--sp-150); padding: var(--sp-600) var(--sp-300); text-align: center; }
.empty .title { margin: 0; max-width: 48ch; font-size: var(--fs-200); font-weight: var(--fw-medium); }
.empty .description { margin: 0; max-width: 56ch; color: var(--text-secondary); }

/* ---- Coach mark (CoachMark.svelte) ---- */
.coach { max-width: min(36ch, calc(100vw - var(--sp-200) * 2)); display: flex; flex-direction: column; gap: var(--sp-100);
  padding: var(--sp-200); border: var(--bw-hairline) solid var(--border-subtle); border-radius: var(--r-lg);
  background: var(--bg-raised); box-shadow: var(--shadow-overlay); }
.coach .caption { font-family: var(--font-display); font-size: var(--fs-200); font-weight: var(--fw-semibold); line-height: var(--lh-tight); }

/* ---- motion: opacity/transform only, reduced motion honoured ---- */
@keyframes fade-in { from { opacity: 0; } to { opacity: 1; } }
@keyframes arrive { from { opacity: 0; transform: translateY(var(--sp-100)); } to { opacity: 1; transform: none; } }
@media (prefers-reduced-motion: reduce) { * { animation: none !important; transition-duration: var(--dur-instant) !important; } }
[data-motion="reduced"] * { animation: none !important; transition-duration: var(--dur-instant) !important; }
```

The menu and popover fade only in opacity on purpose: a `transform` keyframe left standing makes
the surface a containing block for every `position: fixed` descendant and clips a popover opened
from inside it (`Menu.svelte`, `Popover.svelte` style comments).

### Board kit for mockups (from the binding mockup `mock2.css:86-138` and the build, tokens only)

```css
.canvas { position: relative; overflow: hidden; background-color: var(--bg-canvas);
  background-image: radial-gradient(var(--border-default) 1px, transparent 1.2px); background-size: var(--sp-250) var(--sp-250); } /* mockup; the build uses bg-surface-sunken */
.island { position: absolute; } /* a .floating-bar; corners at var(--sp-200), var(--sp-100) below 600 px */
.island.top-start { inset-block-start: var(--sp-200); inset-inline-start: var(--sp-200); }
.island.top-end { inset-block-start: var(--sp-200); inset-inline-end: var(--sp-200); }
.island.bottom-start { inset-block-end: var(--sp-200); inset-inline-start: var(--sp-200); }
.island.bottom-end { inset-block-end: var(--sp-200); inset-inline-end: var(--sp-200); }
.dock { inset-block-end: var(--sp-200); inset-inline: 0; margin-inline: auto; inline-size: fit-content; max-inline-size: calc(100% - 2 * var(--sp-200)); }
.sticky { position: absolute; padding: var(--sp-150); border-radius: var(--r-xs); background: var(--tb); color: var(--text-primary);
  font-size: var(--fs-090); line-height: var(--lh-snug); } /* [data-p] sets --tb/--tf from a label pair; dark theme text var(--tf) */
.frame { position: absolute; border: var(--bw-thick) solid var(--border-default); border-radius: var(--r-md);
  background: color-mix(in srgb, var(--bg-surface) 55%, transparent); }
.selected { outline: var(--bw-ring) solid var(--accent-primary); outline-offset: var(--sp-025); }
.handle { inline-size: 10px; block-size: 10px; border-radius: var(--r-full); background: var(--bg-surface); border: var(--bw-ring) solid var(--accent-primary); } /* mockup's 10 px; hit area must reach 24 px */
.session-bar { inset-block-start: var(--sp-200); inset-inline: 0; margin-inline: auto; inline-size: fit-content; gap: var(--sp-100); padding-inline: var(--sp-150); }
.follow-frame { position: absolute; inset: 0; box-shadow: inset 0 0 0 var(--bw-ring) var(--follow); pointer-events: none; }
```

---

# Part 2 — Market guidance and how it translates (summary; full notes with every URL in `08-web.md`)

For each pattern: what the source prescribes (with URL), then a **Recommendation** in Hubtask's
tokens and components. Recommendations are mine and unbuilt.

## 2.1 Contextual toolbar on selection

* Spectrum 2 **Action bar**: appears on selection, stays until deselection, **bottom of the
  viewport**, margin 12 px, a 24 px safe zone, overflow into an action menu at its end, disabled
  actions stay visible; it cannot be moved; hover "quick actions" on cards are deprecated in its
  favour (https://spectrum.adobe.com/fragments/components/action-bar/behaviors,
  …/usage-guidelines). Canvas tools put the bar **near the selection**: tldraw shows it only while
  the selection is idle (hidden while moving, resizing, drawing), stops event propagation, Tab enters
  it, Escape returns to the canvas — the tldraw detail is from search snippets only
  (https://tldraw.dev/sdk-features/ui-components fetched; example page 404). Whimsical: object vs
  global controls, popups only past 4–5 options, a per-object-type bar, nested text bar entered with
  Enter (https://whimsical.com/blog/contextual-toolbars-deep-dive, 2018). Atlassian files floating
  toolbars under **overlay** elevation (https://atlassian.design/foundations/elevation).
* **Recommendation**: keep W-4's bar above the selection as a `FloatingToolbar` (overlay level,
  `shadow-overlay`, `r-lg`), anchored through `rectAnchor` rather than by script pixels; hide it while
  a drag/resize/draw is in progress and bring it back on idle with the `attach` role (120 ms,
  `ease-entrance`, opacity only); fixed order and stable width (disabled items keep their slot with
  a reason, the package's rule); the bar is a `Toolbar` (one tab stop, arrows inside), reachable by
  Tab from the focused object and left with Escape back to it; overflow into its ⋯ `Menu` past a
  width; on `compact` (< 600 px) dock it at the foot like Spectrum's action bar (the build already
  offers *Properties* in the phone dock, `BoardCanvas.svelte:2073-2075`).

## 2.2 Floating toolbars, action groups and overflow

* Spectrum action group: icon-only or 1–2 words, `density` compact/regular, quiet, vertical/
  horizontal, overflow not specified on the fetched page (https://react-spectrum.adobe.com/ActionButtonGroup.md).
  Figma UI3 kept the floating **bottom** toolbar but returned side panels to fixed and resizable
  because floating panels cramped the canvas and slowed heavy users
  (https://www.figma.com/blog/our-approach-to-designing-ui3/). tldraw's default: bottom toolbar,
  style panel top-right, menu top-left, zoom/minimap bottom-left (https://tldraw.dev/sdk-features/ui-components).
* **Recommendation**: Hubtask's islands + bottom dock already match the 2024–2026 consensus. Make the
  dock a real `FloatingBar` (inconsistency 1), groups separated by the `seam`, one control size per
  bar (G2: `IconButton sm` = 32 px comfortable, 44 px coarse). Overflow order for narrow widths is
  already defined (phone dock + ⋯); for tablet keep the five groups and fold *draw* into a fan like
  shapes before anything is dropped. Do not make side panels float over content on a desktop
  (Figma's lesson): the sheets should stand at the inline end, `layout.pane.width`, as a pane that the
  canvas does not shift under (the build already lays them over without moving the board).

## 2.3 Popovers and pickers (colour swatches, colour area)

* Spectrum popover: offset 8, container padding 12, flips, arrow when the trigger has no pressed
  state, a tray on small screens (https://react-spectrum.adobe.com/Popover.md,
  https://spectrum.adobe.com/fragments/components/popover/usage-guidelines). ColorSwatchPicker: one
  choice, density compact/regular/spacious, sizes XS–L, rounding none/default/full
  (https://react-spectrum.adobe.com/ColorSwatchPicker.md). WCAG 2.5.7 names a colour wheel: a click on a
  point or numeric fields must also set it (https://www.w3.org/WAI/WCAG22/Understanding/dragging-movements.html).
  Atlassian popups: no required fields inside, do not scroll, avoid nesting (https://atlassian.design/components/popup/usage).
* **Recommendation**: the board's colours are the ten label pairs only (work-surface §5, "No new
  colours"), so a swatch radiogroup is enough — no colour area or wheel. Draw swatches at a 24 px hit
  area (`sp-300`) with the colour disc inside, chosen = 2 px `accent-primary` ring with `sp-025` gap
  **plus** a tick glyph (rule 3), name each by its colour word (`app.colour.*` exists). In the bar show
  the five most used and a "more colours" popover with all ten (`Popover`, `sp-050` margin = the
  package's own offset; 4 px, not Spectrum's 8). Below `medium` the popover becomes the `Sheet`.

## 2.4 Menus and context menus

* Spectrum: `trigger="contextMenu"` opens on right-click, long press or the OS key at the point;
  shortcuts shown in items with a `Keyboard` element; sections, submenus, descriptions, an
  "unavailable" item opening contextual help (https://react-spectrum.adobe.com/Menu.md). Atlassian
  dropdown: 5–15 items, grouped with short uppercase titles, most used first, ≤ 2 levels, verbs for
  actions (https://atlassian.design/components/dropdown-menu/usage).
* **Recommendation**: a right-click / `Shift+F10` / long press on a canvas object opens the same
  `Menu` as the bar's ⋯ (one list, G7 one object), at the pointer through `rectAnchor`; items already
  carry `description` and `disabledReason` (Hubtask's equivalent of Spectrum's unavailable item).
  Add a `shortcut` to `MenuItem` drawn as `Kbd sm` in the mark column (a design-system task, not a
  side effect — `packages/design-system/AGENTS.md`). Group with `hasSeparatorBefore` and the
  head-label pattern; ≤ 2 levels.

## 2.5 Side panels / inspectors vs in-place controls

* Figma UI3: fixed resizable side panels beat floating ones for heavy use (blog above). Spectrum: no
  side-panel guidance found. Atlassian: popups for brief content, a modal for small tasks.
  NN/g progressive disclosure: few options first, advanced on request, two levels max
  (https://www.nngroup.com/articles/progressive-disclosure/).
* **Recommendation**: Hubtask's W-4 ("a bar … instead of a form") plus UX-4 already say in place
  first. Keep the inspector out: size, colour, arrow, lock in the bar; long or rare settings (a
  connector's label, a task's collection) in a popover from the bar (G6: a popover changes one
  value); comments/history/frames as the one sheet at a time, styled as a `DetailPane`-like pane on
  `bg-raised` with `shadow-overlay` (it is an overlay on the canvas), with `scrollEdges` shades.

## 2.6 Tooltips with shortcuts

* Spectrum: 1500 ms warm-up, focus instant, warm/cool-down, not shown on touch, never crucial
  (https://react-spectrum.adobe.com/Tooltip.md). Atlassian: optional `shortcut` part after the text,
  300 ms delay, and list shortcuts elsewhere too because tooltip-only shortcuts are hidden from AT
  (https://atlassian.design/components/tooltip/usage, …/code).
* Hubtask: `dur-intent` 300 ms, focus and tap at once, warm-up/cool-down, inverse bubble
  (`design-system.md:358-362`). **Recommendation**: give `Tooltip` an optional `keys` prop drawn as
  `Kbd sm data-on-fill` after the words ("Haftnotiz  N"); keep `aria-keyshortcuts` on the control
  (already there) and take the key out of the accessible name; replace the 11 px corner letters by
  the tooltip on desktop and keep the corner letter only as the first-use hint (W-2 says "every tool
  shows its shortcut" — a decision for the owner whether a corner letter stays). Add the dock's keys
  to `shortcuts.ts` with a `board` scope so *Help and shortcuts* lists them (Atlassian's "list it
  elsewhere too").

## 2.7 Drag and drop on the canvas (Atlassian Pragmatic drag and drop)

* Source (https://atlassian.design/components/pragmatic-drag-and-drop/design-guidelines): whole entity
  draggable, handle only when it has other interactive parts; handle ≥ 24 × 24 touch target; grab
  cursor on hover (delayed 800 ms for secondary handles); preview offset 16 × 8 px, no rotation, ≤ 280
  px, stacked with a count for several, source at 40 % opacity; drop line 2 px with an 8 px terminal
  dot; drop-target fade 350 ms; on drop optimistic, flash 700 ms; close popups at drag start; every
  outcome has a keyboard/AT equivalent through the item's more-menu or a handle that is a menu
  button. Spectrum keyboard DnD: Enter starts, Tab cycles targets, Enter drops, Escape cancels
  (https://react-spectrum.adobe.com/dnd.md).
* Hubtask today: the board card in lists tilts its drag copy (`design-system.md:1879-1880`) —
  Atlassian says no rotation; the sidebar highlights a settled drop and offers *Undo* for 8 s.
* **Recommendation for objects on the canvas**: moving is direct (no ghost — the object itself moves,
  with `elevation.raised` while carried, per rule 1 "shadow for what moves"); snapping guides as
  `accent-primary` 1 px dashed (built); dropping into a frame tints the frame with
  `accent-primary-subtle` and a 2 px `accent-primary` edge (≥ 3:1); refused targets draw nothing and
  say one sentence; after a drop a `motion.highlight` (1200 ms) flash on the object, and a toast
  *Undo* only for cross-container moves (frame change, task creation). Keyboard: arrows nudge by the
  grid step, Shift+arrows by a larger step, Alt+arrows resize, the object's ⋯ menu carries *Move to
  frame…*, *Bring to front* (`layers` icon exists), *Align* — SC 2.5.7 and 2.1.1 (§2.10 below).

## 2.8 Selection patterns

* Spectrum selection: click = action with nothing selected, Space/checkbox selects, long press enters
  selection on touch, Cmd+A = "all" (https://react-spectrum.adobe.com/selection.md). Atlassian:
  selected state = `*.selected` tokens plus a second cue (https://atlassian.design/foundations/color).
  WCAG 2.5.7: rectangle selection must also work as click-one-corner-then-the-other.
* **Recommendation**: selection outline 2 px `accent-primary` with `sp-025` offset (the focus ring's
  geometry, a different colour) plus handles, so selected ≠ focused but both ≥ 3:1 on `bg-canvas`
  and on every label `bg` (needs a contrast check against the ten label backgrounds — the
  `accent-primary`/`label-violet-bg` pair is the likely weak one; not measured here). Shift+click
  adds, `Ctrl/⌘ A` all, Esc clears (matches `shortcuts.ts` selection scope). A marquee by drag and by
  two clicks; Tab walks objects in reading order (frames first), the list mode (*Fläche | Liste*,
  W-1) stays the full non-visual route.

## 2.9 Empty state, onboarding, spotlight, coach marks

* Atlassian spotlight: sparingly, single step preferred, a tour ≤ 3 steps on one screen, headline
  ≤ 27 characters, body ≤ 75, "Done" to dismiss, focus rules
  (https://atlassian.design/components/spotlight/usage); empty states: blank slate vs completed, 1–2
  sentences, 1–2-word CTA, never a dead end (https://atlassian.design/foundations/content/designing-messages/empty-state).
  Spectrum coach mark: next to its component, one width for all marks in a tour, exit always
  available, "Skip tour" in a more menu (https://spectrum.adobe.com/fragments/components/coach-mark/usage-guidelines).
* Hubtask already: `Tour` + `CoachMark`; a product tour is three steps; a new board opens at once with
  the template sheet and a first-use key hint that vanishes with the first object.
  **Recommendation**: the board's product tour = three steps on the real chrome (dock: "Notiz mit N",
  selection bar: "Aufgabe daraus", top-right: "Moderieren"), each body under 75 characters; the
  empty board's hint uses `Kbd` and the `EmptyState` `unused` rhythm (title `fs-200` medium,
  description secondary) centred, `pointer-events: none` except its buttons (built).

## 2.10 Accessibility for a canvas (WCAG 2.2)

* 2.5.7 applies to canvas panning (the canvas implements its own scrolling): pan buttons or a
  minimap click, click-then-click rectangle selection and connectors, menu-based moves
  (https://www.w3.org/WAI/WCAG22/Understanding/dragging-movements.html). 2.5.8: 24 px, or spacing so a
  24 px circle does not intersect; six 20 px icons with 4 px gaps pass
  (https://www.w3.org/WAI/WCAG22/Understanding/target-size-minimum.html). 2.4.11: a focused component
  not entirely hidden; movable toolbars tested in their initial position
  (https://www.w3.org/WAI/WCAG22/Understanding/focus-not-obscured-minimum.html). 1.4.11: 3:1 for
  selection and focus cues (https://www.w3.org/WAI/WCAG22/Understanding/non-text-contrast.html).
  2.1.1: only freehand drawing is exempt; create, size, position, rotate by keyboard
  (https://www.w3.org/WAI/WCAG22/Understanding/keyboard.html).
* **Recommendation**: (a) pan by arrow keys on the focused canvas and by the minimap click — give the
  minimap keyboard focus with arrows (inconsistency 11); (b) connector by "click source, click target"
  in the connector tool (L) — the dock already has the tool; (c) when focus moves to an object under
  an island or the open sheet, pan the camera so the object is visible (the canvas analogue of
  `scroll-padding`, C43) — the islands' rectangles are known (`islands.ts`, `coverOf`); (d) swatches
  and handles at 24 px hit areas (inconsistency 5); (e) handles and selection ≥ 3:1 on every label
  colour (two-tone: `bg-surface` fill, `accent-primary` edge, as `.dot-handle` already draws).

## 2.11 Motion and durations

* Atlassian: interactions 50–150 ms, transitions 150–400 ms (dropdown 150, modal 250), exits faster
  than entrances, four easings (https://atlassian.design/foundations/motion). Spectrum 2: motion "in
  development", no values (https://spectrum.adobe.com/page/motion).
* Hubtask's tokens sit in the same band: `dur-fast` 120 (state, attach, exit), `dur-base` 180
  (entrance, emphasis, reveal), `dur-slow` 260 (reorder), `dur-deliberate` 400 (pending);
  `ease-entrance` `cubic-bezier(0.05, 0.7, 0.1, 1)`, `ease-exit` `cubic-bezier(0.3, 0, 0.8, 0.15)`.
  **Recommendation**: no new tokens; bar/popover in `attach`, sheet in `entrance` from its edge, a
  tool change in `state`, a note arriving from "+" in `entrance` (rise `sp-100`), camera moves
  (fit, follow, jump to a frame) as a `transform` in `reorder` and instant under reduced motion.

## 2.12 Elevation, density, colour and dark mode

* Atlassian: sunken / default / raised / overlay; floating toolbars are overlay; dark mode = lighter
  surfaces at higher elevations; hover changes colour **or** steps up, not both
  (https://atlassian.design/foundations/elevation). Spectrum 2: highlight colour only for high-action
  moments, depth separates navigation from content, touch scale factor
  (https://adobe.design/stories/design-for-scale/introducing-spectrum-2,
  https://react-spectrum.adobe.com/style-macro.md).
* Hubtask's ladder is the same model (canvas → region → raised → overlay; dark `bg.raised` = `n-875`
  a step lighter than `bg.surface` `n-900`). **Recommendation**: the canvas is level 0 (`bg-canvas`,
  dots `border-default`), objects on it are content (sticky = label pair, no shadow — mockup
  `shadow-flat`), what is being moved gets `shadow-raised`, all chrome is overlay (`FloatingBar`).
  Density: `pointer: coarse` already switches to spacious (44–48 px); no separate "large scale".

## 2.13 Glass and layered surfaces — trend and criticism

* Apple Liquid Glass (June 2025) puts translucent controls above content
  (https://www.apple.com/newsroom/2025/06/apple-introduces-a-delightful-and-elegant-new-software-design/);
  NN/g (2025-10-10) finds text over busy content hard to read, floating translucent controls blending
  in, motion for its own sake, smaller targets, moving/hiding controls
  (https://www.nngroup.com/articles/liquid-glass/); iOS 26.1 added a more opaque "Tinted" option
  (https://www.engadget.com/mobile/smartphones/how-to-adjust-the-liquid-glass-effect-in-ios-261-203634681.html).
* Hubtask rule 2 already answers it: only overlays blur, one glass surface at a time, an opaque
  fallback; `bg-glass` exists (light `rgba(255,255,255,0.78)`, dark `rgba(26,31,46,0.72)`).
  **Recommendation**: keep islands and dock **opaque** `bg-raised` — on a board five chrome surfaces
  are visible at once, so glass would break rule 2 and the NN/g findings; glass at most for the one
  coach-mark overlay (§8).

## 2.14 Command palette

* Superhuman: one key app-wide, the complete list of commands, fuzzy match, synonyms, teach the
  shortcut (https://blog.superhuman.com/how-to-build-a-remarkable-command-palette/). Excalidraw added
  a palette in 2024 (https://plus.excalidraw.com/blog/excalidraw-in-2024).
* Hubtask has one palette (`⌘K`, `/`), and pages hand it their head's actions through
  `palette.provide` (`design-system.md:1391-1426`). **Recommendation**: the board provides its tools,
  *Insert* items, the board menu and selection acts (with their keys) to the palette, so
  every board act is findable by words; note that `/` opens the palette app-wide, so the board must
  not take `/` for its own insert list.

## 2.15 Iconography

* Spectrum 2: 20 px grid, 1.5 px stroke, outlined (https://spectrum.adobe.com/page/iconography/);
  Atlassian: 16 px (12 small), 1.5 px stroke, labels beside icons where possible
  (https://atlassian.design/foundations/iconography); Figma UI3 dropped a label-less minimalism for
  accessibility (blog above).
* Hubtask: Lucide subset, `md` 18 px / `sm` 14 px, `currentColor`. **Recommendation**: the dock stays
  icon-only (space, W-1's 8 %), with names in tooltips; the islands' rare acts carry words
  (*Moderieren*, *Einfügen*), as built and drawn. A new glyph only through `build/icons.js`.

---

## Not verified in this session

* Nothing was rendered: no screenshot of the live board, no contrast measurement of new pairs
  (`accent-primary` against each label `bg`), no CSP run on Svelte `style:` directives.
* Whether the board handles the global `C`/`S` shortcuts before the dock's `C`.
* Whether `Icon` is sized to 24/16 px anywhere, which would make §12's sentence right.
* All of Part 2's gaps are listed in `08-web.md` §6 (Spectrum ColorArea/Wheel, motion values,
  side panels; Miro/FigJam/Freeform 2025–2026 sources; tldraw context-toolbar details from snippets).
