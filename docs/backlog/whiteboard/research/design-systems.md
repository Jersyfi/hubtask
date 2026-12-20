# 08 — Web research: whiteboard (infinite canvas) UI guidance

Fetched 2026-11-28. Every point below carries the URL that was actually fetched. Content was read
through a summarising fetch tool, so wording is paraphrased; numbers are as the page gave them.
"Search only" marks a fact seen in a search-result snippet, not on a fetched page. Section 6 lists
what could not be fetched or verified.

---

## 1. Adobe Spectrum 2

State of the sources: `s2.spectrum.adobe.com/page/*` now 301-redirects to `spectrum.adobe.com`,
which is the new "Spectrum Hub". Hub component pages are thin shells; the text lives in
`/fragments/components/<name>/{usage-guidelines,behaviors}`. The React Spectrum S2 docs are served
as Markdown at `react-spectrum.adobe.com/<Component>.md` (index: https://react-spectrum.adobe.com/llms.txt).
Hub fragments carry few numbers; the React docs carry prop defaults.

### 1.1 Action bar (contextual on selection)
- Appears when items with relevant actions are selected; stays until deselection or navigation
  away. Slides and fades in from the bottom of the page or section.
  https://spectrum.adobe.com/fragments/components/action-bar/behaviors
- Placement: bottom of the viewport, side and bottom margin `spacing-200` (12 px desktop); a safe
  zone of at least `spacing-400` (24 px desktop) between the item counter and the action group.
  (same URL)
- Overflow: icon-only action group in small sections, icon + label in large ones; what does not fit
  goes into an action menu at the end of the bar. Disabled actions stay visible (layout stability,
  signals later availability). (same URL)
- Dark theme: separate variant with a 1 px inner border. (same URL)
- Cannot be moved or dragged (no drag bar). Leave content underneath visible; it overlays content.
  Quick actions (hover actions on cards) are deprecated — use the action bar for single and bulk
  selection, because nested quick actions conflict with the card's own click and are hard to target
  by keyboard and on small screens.
  https://spectrum.adobe.com/fragments/components/action-bar/usage-guidelines
- React S2 API: `selectedItemCount` (number or `"all"`; hidden at 0), `onClearSelection` (clear
  button), `isEmphasized`, `scrollRef` (the scrollable element it sits above). Keyboard behaviour
  is not documented on the page. https://react-spectrum.adobe.com/ActionBar.md
- Relevance to a canvas: Spectrum anchors the bar to the viewport bottom, not next to the
  selection — the opposite of the "toolbar near selection" pattern of canvas tools (§4).

### 1.2 Action group / action button group
- Use for simple actions (1–2 words or icon-only); for taking actions or choosing, whereas a
  segmented control switches views. https://spectrum.adobe.com/fragments/components/action-group/usage-guidelines
- Props: `density` compact | regular (default); `isQuiet`; `orientation` horizontal (default) |
  vertical; `size` XS/S/M (default)/L/XL; `staticColor` auto/black/white for use over colour or
  images; `isJustified`. Overflow and keyboard are not on this page.
  https://react-spectrum.adobe.com/ActionButtonGroup.md

### 1.3 Popover
- Positioned relative to a trigger; default placement `bottom`; `offset` 8, `crossOffset` 0,
  `containerPadding` 12 (units not stated; px in practice); `shouldFlip` true; arrow shown by
  default (`hideArrow`); sizes S/M/L or fit-content. `isNonModal` exists but is discouraged except
  for combobox-like cases (screen-reader experience). https://react-spectrum.adobe.com/Popover.md
- On small screens a tray can replace a popover; use a tray when content is too large. Add a tip
  (arrow) when the trigger has no visible pressed state.
  https://spectrum.adobe.com/fragments/components/popover/usage-guidelines
- Closes on click/tap outside (including on the source) or when an option/action inside is taken;
  fades in with a subtle slide from its source.
  https://spectrum.adobe.com/fragments/components/popover/behaviors

### 1.4 Dialog vs popover vs tray
- Dialog kinds: `Dialog` (contextual info/tasks), `AlertDialog` (confirmation/destructive/error/
  information/warning; `autoFocusButton`), `FullscreenDialog` (`fullscreen` | `fullscreenTakeover`
  for complex workflows), `CustomDialog`. Sizes S/M/L/XL (no px). `isDismissible` swaps the button
  group for a close button; `isKeyboardDismissDisabled` turns off Escape. Focus is held until the
  entry animation ends. https://react-spectrum.adobe.com/Dialog.md
- The Dialog page does not describe a popover-to-tray fallback; only the popover usage fragment
  (above) mentions trays.

### 1.5 Menu and context menu
- `MenuTrigger trigger="contextMenu"` opens on right-click, touch long-press, or the OS/screen-reader
  shortcut, at the interaction point. Shortcuts shown with a `Keyboard` element in the item
  (e.g. ⌘C). Sections with headers (header-less sections need `aria-label`); per-section selection
  mode; submenus via `SubmenuTrigger`; item descriptions; `UnavailableMenuItemTrigger` shows a
  contextual-help popover explaining why an item is unavailable (e.g. "Permission required").
  Defaults: trigger press, direction bottom, align start, flip on. Sizes S/M/L/XL.
  https://react-spectrum.adobe.com/Menu.md
- Menu size matches the trigger's size (submenus too); sentence case; ellipsis only when the command
  needs more input (opens a dialog). https://spectrum.adobe.com/fragments/components/menu/usage-guidelines

### 1.6 Tooltip (incl. shortcuts)
- `delay` 1500 ms warm-up on hover; focus shows it instantly; once one is open, others open
  immediately until a cooldown passes. Default placement `top`, flips; `containerPadding` 12,
  `crossOffset` 0. Not shown on touch — the UI must work without them. Must sit on focusable
  elements; for disabled controls use ContextualHelp instead. https://react-spectrum.adobe.com/Tooltip.md
- Use to explain icons, especially icon-only buttons; never for crucial information; 1–2 short
  sentences; no actions or links. https://spectrum.adobe.com/fragments/components/tooltip/usage-guidelines
- Help-icon tooltips appear immediately; others use the global warm-up/cooldown; fade with a short
  slide. No ms values for animation on the page. https://spectrum.adobe.com/fragments/components/tooltip/behaviors
- Spectrum's pages fetched do not specify a shortcut slot in tooltips (contrast Atlassian, §2.5).

### 1.7 Colour swatch picker / colour area / colour wheel
- ColorSwatchPicker: one selection from swatches; `density` compact/regular (default)/spacious;
  `size` XS/S/M (default)/L; `rounding` none (default)/default/full; equal colours in different
  spaces count as duplicates. Keyboard and colour-name labelling are not on the page.
  https://react-spectrum.adobe.com/ColorSwatchPicker.md
- ColorArea / ColorWheel pages: not fetched (see §6). WCAG 2.5.7 names a colour wheel as an
  example: clicking a point or numeric inputs must also set the colour (§3.1).

### 1.8 Coach mark (onboarding)
- Next to its component, aligned like a popover; a coach indicator on the component marks the
  source. One width for all marks in a tour. Hover/focus-triggered marks only for supplementary
  discovery, never for task-critical info. Short distinct titles; body a few words to a few
  sentences. Buttons: single mark "OK"; tour "Next"… "Finish"; "Previous" subdued secondary;
  "Skip tour"/"Restart tour" only in a more-actions menu. A step may wait for a user action, but an
  exit must always exist; never ask users to confirm they did the action.
  https://spectrum.adobe.com/fragments/components/coach-mark/usage-guidelines
- Step counter next to the title by default; tour steps never truncate.
  https://spectrum.adobe.com/fragments/components/coach-mark/behaviors
- No CoachMark page in the React S2 index. https://react-spectrum.adobe.com/llms.txt

### 1.9 Empty state / illustrated message
- IllustratedMessage = illustration + heading + content + button group (e.g. secondary + accent);
  for empty states and error pages. No size/orientation guidance on the page.
  https://react-spectrum.adobe.com/IllustratedMessage.md

### 1.10 Drag and drop, selection
- Keyboard DnD: Enter starts drag mode, Tab cycles valid drop targets, Enter drops, Escape cancels;
  arrows pick a position inside a collection; screen-reader announcements at each step; works only
  inside the browser window (offer upload / copy-paste for outside). A focusable drag handle can
  start a drag for its parent item (avoids selection conflicts, aids discovery). Drop positions:
  root / on / before / after; valid targets get `data-drop-target`. Preview under the pointer with
  icon + label/description; count badge for multiple items. Touch screen-reader: double-tap to
  enter drag mode, swipe between targets, double-tap to drop. https://react-spectrum.adobe.com/dnd.md
- Selection: with nothing selected, click/Enter = action; Space or checkbox selects; once one item
  is selected, click toggles; touch long-press enters selection mode; Cmd+A selects all and is
  reported as `"all"` (bulk actions must cover unloaded items). https://react-spectrum.adobe.com/selection.md

### 1.11 Motion
- S2 motion is "still in development". Principles: purposeful, intuitive, seamless; motion must add
  meaning. Categories: directional (linear = progress; diagonal = context switch; clockwise =
  indeterminate loading), interaction (micro-feedback such as a pressed button scaling down),
  wayfinding (in development). Motion over large surfaces must honour reduced-motion settings.
  No durations or easings are published on the page. https://spectrum.adobe.com/page/motion
- Style macro: `transitionDuration`/`animationDuration` take free values; timing functions
  `default | linear | in | out | in-out`; no values listed. https://react-spectrum.adobe.com/style-macro.md

### 1.12 Elevation, density/scale, colour and dark mode
- Shadows: style macro accepts `boxShadow`/`filter` values `emphasized`, `elevated`, `dragged`,
  `none` (no shadow values given). Radius: none/sm/default/lg/xl/full/pill. Spacing tokens 0–96 px
  (0, 2, 4, 8, 12 …), converted to rem (`space(12)` = 0.75rem). `size()` applies the S2 scale
  factor, which "differs between touch and non-touch devices" (a `touch` condition = no hover,
  coarse pointer) — this is today's form of the old medium/large scale. Colour scheme via
  `lightDark()` / CSS `light-dark()`, `colorScheme` light|dark|"light dark", `forcedColors`
  condition. https://react-spectrum.adobe.com/style-macro.md
- Spectrum 2 vision: gray system with more contrast than S1; highlight colour reserved for
  high-action moments; navigation separated from content by depth and elevation; dark mode plus
  user-adjustable contrast/brightness; a density slider; rounded panels and toolbars; WCAG as
  baseline plus colour-vision-deficiency support. https://adobe.design/stories/design-for-scale/introducing-spectrum-2
- Colour system: light and dark themes; check contrast in every theme; build hierarchy with
  background layers (gray-75/100/200) so depth carries across themes; never colour alone (pair with
  label/icon); no custom colours and no colour functions (lighten) on tokens; yellow, orange,
  chartreuse, celery need black text; 15 hues × 16 steps (100–1600) generated with Leonardo; blue
  ramp spans 1.06:1 to 19.5:1. Page does not say whether it is S1 or S2.
  https://spectrum.adobe.com/page/color-system/
- `spectrum.adobe.com/page/platform-scale/` returned only the hub overview (no scale content).

### 1.13 Icons
- S2 icons: 20 px canvas (2020 DC set was 18 px), 1.5 px stroke, outlined (fills for e.g. favourite
  stars), mostly monochrome with colour only in badges; built on key shapes; avoid busy metaphors;
  use the platform's own standard icon where one exists (e.g. Share). Workflow-vs-UI icon split and
  per-scale sizes are not on the page. https://spectrum.adobe.com/page/iconography/

### 1.14 Side panel
- No Spectrum side-panel guidance was found among fetched pages.

---

## 2. Atlassian Design System

### 2.1 Pragmatic drag and drop — design guidelines
Source for all points: https://atlassian.design/components/pragmatic-drag-and-drop/design-guidelines
- Affordance, primary action: always-visible drag handle (`DragHandleVerticalIcon`, small),
  `cursor: grab` on hover, background change on hover (`elevation.surface` → `.hovered`).
- Affordance, secondary action: handle only on `:hover`/`:focus-within`, compact 16×16 px; grab
  cursor delayed 800 ms (CSS animation 0 s duration, 800 ms delay, `forwards`).
- Whole entity draggable by default; if it has other interactive parts, only the handle. Draggable
  entities cannot have text selected. A handle that is the only draggable part needs ≥ 24×24 px
  touch target. Implied draggables (cards, columns) need no handle. During drag the cursor is
  generally `default` (platform limits).
- Drag preview: offset `space.200` (16 px) x and `space.100` (8 px) y from the pointer; no rotation;
  cards: no offset (stays at the grab point); ≤ 3 pieces of info, ≤ 280×280 px; multiple items
  stacked with a count badge; source stays in place at `opacity: 0.4`.
- Drop indicator line: 2 px, `color.border.selected`, terminal dot 8 px diameter bleeding 4 px out
  to the left; line centred in the gap between stacked items; no line where there is no relative
  position (empty list).
- Drop target background: `color.background.droptarget.hovered` (eligible:
  `color.background.droptarget`), 350 ms `cubic-bezier(0.15, 1.0, 0.3, 1.0)`; only when several drop
  areas exist; only on valid targets; blocked/destructive states visibly distinct. Tree nesting:
  `color.background.information` + `border.width.selected` outline offset `space.075`,
  `radius.xsmall`; auto-expand after 500 ms; collapse dragged item's children.
- On drop: optimistic update, persist async; flash moved item `color.background.selected` 700 ms
  `cubic-bezier(0.25, 0.1, 0.25, 1.0)`; clear all feedback on drop or cancel; close popups attached
  to the dragged item when the drag starts.
- Accessibility: every drag outcome needs a keyboard/AT equivalent. If the item has a "more
  actions" menu, put move actions there; otherwise the drag handle itself becomes a menu button with
  move actions ("drag handle icon button"). Keyboard moves show the same destination feedback;
  focus stays identifiable. Trees: "Move" item opens a modal form covering all move options.

### 2.2 Popup / inline dialog
- Popup: brief content in an overlay, can host compact interactions such as a menu; small tasks →
  modal dialog instead; non-interactive hints → tooltip. Placement auto/top/right/left/bottom with
  `fallbackPlacements`, auto-repositions near edges. Escape and outside click dismiss, so no
  required fields inside. Do not make popups scroll; avoid nesting; `role` menu or dialog with an
  accessible name. No offset numbers. https://atlassian.design/components/popup/usage
- Inline dialog: small info + controls, opened by user action; one open at a time; flagged for
  future deprecation — use Popup. https://atlassian.design/components/inline-dialog/usage

### 2.3 Dropdown menu
- For 5–15 items that act or navigate; grouped with short uppercase non-selectable group titles;
  most-used item first; nesting ≤ 2 layers; traps focus while open, first item focused when opened
  by keyboard; icon-only "more" (three-dot) trigger; verbs for actions, nouns for links, no articles,
  one line per item, avoid truncation. https://atlassian.design/components/dropdown-menu/usage

### 2.4 Elevation
- Levels: sunken (backdrop for grouped content, e.g. board columns; only on default surface),
  default, raised (movable cards; one focal point per screen), overlay (modals, dialogs, dropdowns,
  **floating toolbars**, floating single-action buttons; may stack), overflow shadow (scrolled
  content). Raised/overlay surfaces always pair with their matching shadow token. Dragged UI moves
  to overlay while dragged, then returns. Hover/press either change surface colour or (default/raised
  only) step up a level — not both. Dark mode: shadows weaker, so higher elevations are lighter
  surfaces; check overlay contrast separately.
- Tokens: `elevation.surface[.sunken|.raised|.overlay][.hovered|.pressed]`,
  `elevation.shadow.raised|overlay|overflow`.
- Z-index: 100 none, 200 navigation, 300 inline dialog, 400 popup, 500 blanket, 510 modal,
  600 flag, 700 spotlight, 800 tooltip.
  https://atlassian.design/foundations/elevation

### 2.5 Tooltip (with keyboard shortcut)
- Optional shortcut part shown after the content; shortcuts shown only in tooltips are hidden from
  assistive tech, so list them elsewhere too (panel/dialog). Not on labelled buttons where it
  repeats the label, not on disabled or non-interactive elements, never for critical info, never
  truncate. https://atlassian.design/components/tooltip/usage
- Code defaults: `delay` 300 ms (show and hide), `position` bottom, `shortcut: string[]`, optional
  mouse-following positions (`mouse`, `mouse-x`, `mouse-y`). https://atlassian.design/components/tooltip/code

### 2.6 Spotlight / onboarding
- Old `@atlaskit/onboarding` is deprecated → `@atlaskit/spotlight`.
  https://atlassian.design/components/onboarding/usage
- New spotlight: teach a feature/workflow; sparingly (frequent need = simplify the product); not for
  upsell. Single step preferred; tour max 3 steps on one screen, step count, "Back" from step 2.
  Arrow points to the target on any side; keep within the viewport. Required "X" top-right;
  dismissal-only CTA labelled "Done". Headline ≤ 27 chars; body ≤ 75 chars; media 295×135 px;
  primary CTA ≤ 24 chars (single) / ≤ 15 (tour). Headline is the dialog's accessible name; first
  step: focus after target, dismiss first in tab order; later steps move focus into the spotlight
  and back to the target at the end. https://atlassian.design/components/spotlight/usage
- Deprecated page still useful: one spotlight at a time; few pulses, none if opened on page entry;
  spotlight clones wrapped elements — an `HTMLCanvasElement` must be cloned manually.
  https://atlassian.design/components/onboarding/usage

### 2.7 Empty state
- Types: completed/cleared (celebrate, motivate next task) vs blank slate (first use; visually
  distinct). Heading short, sentence case; body 1–2 sentences giving reason and next step; CTA 1–2
  words, imperative verb, matches heading, offer dismiss; illustration optional; show next steps,
  never a dead end; frequent messages shorter and less playful.
  https://atlassian.design/foundations/content/designing-messages/empty-state

### 2.8 Motion
- Principles: human, clarity, accessible, performant. Interactions 50–150 ms (list hover 50 ms);
  transitions 150–400 ms (dropdown enter 150 ms, modal enter 250 ms). Motion triggered dozens of
  times a day stays < 150 ms. Exits faster than entrances. Easings: ease-out bold
  `cubic-bezier(0, 0.4, 0, 1)` (panels, flags entering); ease-in-out bold `cubic-bezier(0.4, 0, 0, 1)`
  (scaling modals, repositioning); ease-in practical `cubic-bezier(0.6, 0, 0.8, 0.6)` (exits);
  ease-out practical `cubic-bezier(0.4, 1, 0.6, 1)` (popups, hover fades). Reduced motion: motion
  off, changes instant; no flashing, oscillation, or large sweeps; UI fully usable without motion.
  Motion tokens (`motion.popup.enter`…) are behind a feature flag. https://atlassian.design/foundations/motion

### 2.9 Spacing
- Base 8 px (`space.100`): 0, 2 (`025`), 4 (`050`), 6 (`075`), 8, 12 (`150`), 16 (`200`),
  20 (`250`), 24 (`300`), 32 (`400`), 40, 48, 64, 80 (`1000`); negatives −2…−32. 0–8 px for compact
  UI (icon–text gaps, icon buttons, trigger-to-menu gap); 12–24 px for less dense components;
  32–80 px for layout. Designed to support user-adjustable density later.
  https://atlassian.design/foundations/spacing

### 2.10 Iconography
- 16×16 px bounding box; sizes 16 px (default, medium) and 12 px (small: chevrons always 12 px,
  validation icons, tags/badges, secondary actions); 1.5 px stroke, rounded outer / sharp inner
  corners, square caps; colour via icon or text tokens; text labels support icons wherever
  possible; larger decorative use → icon tile. https://atlassian.design/foundations/iconography

### 2.11 Colour, dark mode, focus
- Tokens `color.{background|border|text|icon}.<role>.<emphasis>.<state>`; roles neutral, brand,
  information, success, warning, danger, discovery, accent (10 non-semantic accents: gray, red,
  green, blue, yellow, orange, teal, purple, magenta, lime), inverse, input. Light and dark themes;
  each token maps per theme with its own dark neutral ramp. Contrast: 4.5:1 text < 24 px; 3:1 for
  essential UI and text ≥ 24 px. `color.border.focused` reserved for focus. Selection uses
  `*.selected` tokens plus a second cue (check, border, shape); selected + focused keeps both.
  Icons have no hover tokens — use `color.background.neutral.subtle.hovered` behind them.
  https://atlassian.design/foundations/color
- Focus ring component is deprecated in favour of the Focusable primitive; the usage page gives no
  width/offset numbers. https://atlassian.design/components/focus-ring/usage

### 2.12 Accessibility (general)
- Keyboard navigation, large targets, semantic HTML; 4.5:1 / 3:1 contrast; no colour-only meaning;
  respect reduced motion; warn before high-impact changes; test with disabled people and several
  ATs. No target-size number given. https://atlassian.design/foundations/accessibility

---

## 3. WCAG 2.2 Understanding

### 3.1 2.5.7 Dragging Movements (AA)
- Every function that uses dragging must also work with a single pointer without dragging, unless
  dragging is essential. Separate from keyboard (2.1.1): a keyboard path alone does not satisfy it.
  Browser scrolling is exempt — but if content suppresses native scrolling or implements its own
  (as a canvas pan does), the criterion applies. Swipes/flicks cannot be the alternative (2.5.1).
- Canvas-relevant examples: map drag-to-pan → arrow buttons; rectangle selection → click one
  corner, then the opposite; connecting items → click source, then target, line drawn
  automatically; kanban → menu or arrow button moves a selected card; colour wheel → click a point
  or numeric inputs. Technique G219; failure F108.
  https://www.w3.org/WAI/WCAG22/Understanding/dragging-movements.html
- Application: pan buttons or a minimap click, click-to-place/move via menu or nudge controls,
  click-click connector creation, click-to-resize alternatives (e.g. size fields).

### 3.2 2.5.8 Target Size (Minimum) (AA)
- Targets ≥ 24×24 CSS px, or spaced so a 24 px circle centred on each undersized target does not
  intersect another target or circle. Exceptions: inline, user-agent, essential (e.g. densely packed
  map pins), equivalent control elsewhere. Six 20×20 icons with 4 px gaps pass; with no gaps fail;
  18 px menu rows fail. 44×44 (2.5.5 AAA) encouraged for important controls.
  https://www.w3.org/WAI/WCAG22/Understanding/target-size-minimum.html
- Application: toolbar buttons and resize handles' hit areas ≥ 24 px (hit area may exceed the
  drawn handle); canvas objects themselves may claim "essential" only where positions carry meaning.

### 3.3 2.4.11 Focus Not Obscured (Minimum) (AA)
- A focused component must not be entirely hidden by author content (partial is allowed).
  Non-persistent overlays (menus, tooltips) pass because they close on focus loss; persistent
  user-opened panels can fail unless the user can reveal focus without dismissing them (Escape,
  scroll). Movable panels such as toolbars around an editing canvas are tested only in their
  initial position. Technique C43 (`scroll-padding`); failure F110.
  https://www.w3.org/WAI/WCAG22/Understanding/focus-not-obscured-minimum.html
- Application: when keyboard focus moves to a canvas object under a floating toolbar/panel, pan the
  camera so it is visible (the canvas analogue of scroll-padding).

### 3.4 1.4.11 Non-text Contrast (AA)
- 3:1 against adjacent colours for visual cues that identify controls and their states (selected,
  focused) and for graphics needed to understand content; 2.999:1 fails. Not needed if text or a
  contrasting icon already identifies the control; disabled controls exempt; hover-only styling
  exempt if contrast is not lost. Thin lines render fainter — avoid. User-chosen colours and canvas
  shapes are not addressed directly. https://www.w3.org/WAI/WCAG22/Understanding/non-text-contrast.html
- Application: selection outline, resize handles, focus ring, connector/drop indicators ≥ 3:1
  against both canvas background and any object colour they touch (e.g. a two-tone outline).

### 3.5 2.1.1 Keyboard (A)
- All functionality by keyboard, no timing-dependent keystrokes. Path-dependent input (freehand
  drawing, watercolour) is exempt, but only that function; clicking, selecting, moving, sizing,
  straight lines, regular shapes and dragging-to-a-location need keyboard routes (cut/paste or form
  controls acceptable). Example: a drawing program lets users create, size, position and rotate
  objects by keyboard; connect-the-dots via arrow navigation + Space. MouseKeys does not count.
  https://www.w3.org/WAI/WCAG22/Understanding/keyboard.html

---

## 4. Canvas-tool UI trends 2024–2026

### 4.1 Figma UI3 (bottom toolbar, floating panels rolled back)
- UI3 (GA 2024-10-10, post 2024-10-01): goal keep designers in flow, work at the centre. Toolbars
  float at the bottom in all Figma products. Floating navigation/properties panels shipped in the
  open beta, then were reversed for GA: they cramped the canvas on small screens, weakened rulers,
  and slowed heavy users ("speed is a feature"). Panels are now fixed but resizable; floating stays
  only in Minimize UI, Slides grid view and FigJam (default). "Minimize UI" replaces "Hide UI" and
  keeps tools reachable. A minimalist label approach was dropped for accessibility — labels give
  full context. ~200 icons redrawn. Beta had an opt-out.
  https://www.figma.com/blog/our-approach-to-designing-ui3/
- Search only (forum, not fetched): users still ask for a movable/top toolbar — bottom placement
  clashes with the macOS Dock and is far from the top half of the screen; a 2025 forum reply says
  floating panels will not return; a June 2025 thread reports an A/B test of a new FigJam toolbar.
  Search: "Figma UI3 floating panels feedback reverted fixed panels default" (forum.figma.com
  threads 23789, 88458, 41680).

### 4.2 tldraw
- Default layout: bottom toolbar (tools, tool options, tool lock); style panel top-right on desktop,
  in a toolbar popover on mobile; top-left menu panel (main menu, pages, quick actions);
  bottom-left navigation panel (zoom, minimap toggle); state-driven helper buttons such as "Back to
  content" when the camera is far from shapes; separate slots for rich-text, image and video
  contextual toolbars; 8 breakpoints (0–7). https://tldraw.dev/sdk-features/ui-components
- Context toolbar example (search only; example page 404 when fetched): renders above the selection,
  shown only in `select.idle` (hidden while moving, resizing, rotating, drawing), stops event
  propagation so clicking it does not deselect; another example lets keyboard users Tab from a
  selected shape into the toolbar, Escape returns focus to the canvas.
  Search: "tldraw blog 2025 contextual toolbar UI design".
- Hover areas (2026-04-07, Steve Ruiz): measured resize/rotate hit areas across tools — wide
  variation; Figma uses large edges and an arc-shaped rotate zone wrapping the corner; Excalidraw,
  Miro, Canva use a rotation knob; Miro's corners are smaller than its edges. No px values.
  https://tldraw.dev/blog/a-review-of-design-tool-hover-areas

### 4.3 Excalidraw
- 2024: command palette added "to do stuff faster" and to discover unknown features; canvas text
  search for large boards; elbow arrows + flowchart shortcuts; system theme setting.
  https://plus.excalidraw.com/blog/excalidraw-in-2024
- Search only: palette opens with Cmd/Ctrl+/ (and Cmd/Ctrl+Shift+P outside Firefox) — changelog
  https://plus.excalidraw.com/changelog/3 (not fetched).

### 4.4 Miro
- The fetched "new Miro" post is from 2018-01-12, not 2024–2025: undo/redo moved to the top;
  collaboration bar bottom-left and navigation bar bottom-right, both collapsible; pin frequent
  tools, hide rare ones ("those who need a simple whiteboard will get a simple whiteboard").
  https://miro.com/blog/customizable-platform/
- Miro's help-centre pages on the 2024 simplified UI and its newer design language returned 403.
  Search only: simplified UI shipped with Intelligent Canvas (July 2024); a visual refresh in
  April 2025.

### 4.5 FigJam
- Floating panels by default; bottom toolbar (from the Figma UI3 post above). No dedicated FigJam
  redesign post found.

### 4.6 Apple Freeform
- Infinite canvas that grows with content, built-in navigation gestures, brushes, 700+ shapes,
  up to 100 collaborators, FaceTime, iCloud sync, PDF export (2022 launch).
  https://www.apple.com/newsroom/2022/12/apple-launches-freeform-a-powerful-new-app-designed-for-creative-collaboration/
- No 2025–2026 Freeform UI source found.

### 4.7 Apple Liquid Glass (2025) and the readability backlash
- 2025-06-09: translucent material that reflects/refracts surroundings, takes colour from content,
  adapts light/dark; controls form a functional layer above content, recede and morph; iOS 26 tab
  bars shrink on scroll; all Apple platforms.
  https://www.apple.com/newsroom/2025/06/apple-introduces-a-delightful-and-elegant-new-software-design/
- NN/g, Raluca Budiu, 2025-10-10, "Liquid Glass Is Cracked…": text over busy images and over other
  text is hard to read; floating translucent controls blend into or compete with content; motion
  for its own sake; cramped, smaller tap targets; controls that appear/hide/move break habits;
  overflow menus hide essential items. Implied remedies: no text on images/text, clear separation
  of floating controls, motion only when it communicates, adequate targets, stable positions.
  https://www.nngroup.com/articles/liquid-glass/
- iOS 26.1 added Settings › Display & Brightness › Liquid Glass: Clear (original) vs Tinted
  ("increases opacity and adds more contrast") after readability complaints.
  https://www.engadget.com/mobile/smartphones/how-to-adjust-the-liquid-glass-effect-in-ios-261-203634681.html

### 4.8 Command palettes
- One memorable shortcut (Cmd+K) bound app-wide; the same key closes and restores focus; the
  palette is the complete list of commands, decoupled from UI; case-insensitive fuzzy match with a
  score threshold; synonyms shown as "Title (alias)"; ranking by defaults and usage; hide only truly
  irrelevant commands, boost contextual ones; teach the shortcut so users graduate to it; icons per
  command. (Superhuman, Tim Boucher, 2021-10-12)
  https://blog.superhuman.com/how-to-build-a-remarkable-command-palette/

### 4.9 Contextual toolbars near selection
- Whimsical (2018-04-12): object controls vs global controls (duplicate, comment, deselect);
  popups only when > 4–5 options; per-object-type toolbars (7 in Diagrams); nested text toolbar
  entered with Enter or "T", left with Escape; dividers separate categories; a small tick marks
  buttons with sub-menus. No placement/offset numbers.
  https://whimsical.com/blog/contextual-toolbars-deep-dive
- tldraw idle-only rule and Escape-back-to-canvas: §4.2. Atlassian files floating toolbars under
  overlay elevation: §2.4. Spectrum instead anchors its selection bar to the viewport bottom: §1.1.

### 4.10 Progressive disclosure
- Show the few most important options first; advanced ones on request behind a clearly labelled
  control; two levels is the practical maximum; staged disclosure (wizard) only for independent
  steps. (NN/g, Jakob Nielsen, 2006-12-03) https://www.nngroup.com/articles/progressive-disclosure/

---

## 5. Cross-source numbers at a glance

| Concern | Value | Source |
|---|---|---|
| Tooltip show delay | Spectrum 1500 ms (focus instant); Atlassian 300 ms | §1.6, §2.5 |
| Popover offset / viewport padding | 8 / 12 (Spectrum) | §1.3 |
| Selection bar margin / safe zone | 12 px / 24 px (Spectrum) | §1.1 |
| Hover/press motion | 50–150 ms (Atlassian) | §2.8 |
| Enter/exit transitions | 150–400 ms; dropdown 150, modal 250; exits faster | §2.8 |
| Drop-target fade | 350 ms `cubic-bezier(0.15,1,0.3,1)` | §2.1 |
| Post-drop flash | 700 ms `cubic-bezier(0.25,0.1,0.25,1)` | §2.1 |
| Delayed grab cursor | 800 ms | §2.1 |
| Drag preview offset / max | 16×8 px / 280×280 px; source at 40 % opacity | §2.1 |
| Drop line / terminal | 2 px / 8 px dot, 4 px bleed | §2.1 |
| Min target | 24×24 CSS px (WCAG AA); 44×44 AAA; Atlassian handle 24×24 | §3.2, §2.1 |
| Non-text contrast | 3:1 | §3.4, §2.11 |
| Icon grid | Spectrum 20 px/1.5 px stroke; Atlassian 16 px (+12 px)/1.5 px | §1.13, §2.10 |
| Spacing base | Atlassian 8 px; Spectrum tokens 2/4/8/12… | §2.9, §1.12 |
| Onboarding | Atlassian ≤ 3 steps, headline ≤ 27, body ≤ 75 chars | §2.6 |
| Menu length / nesting | 5–15 items, ≤ 2 levels (Atlassian) | §2.3 |

---

## 6. Not fetched, not found, or unverified

- Spectrum: ColorArea, ColorWheel, Picker, Toast, TreeView, ContextualHelp pages not fetched.
  No Spectrum page found for side panels, tray specifics, elevation/drop-shadow values, motion
  durations/easings, medium/large scale factors, or workflow-icon sizes.
  `spectrum.adobe.com/page/action-bar/` 404; `page/platform-scale/` had no scale content; the
  spectrum-design-data raw token JSON URL tried 404'd, so no S2 token values were read.
- Spectrum tooltips: no documented keyboard-shortcut slot found; Escape behaviour not on the page.
- Atlassian: Focusable primitive (focus ring width/offset) not fetched; iconography page does not
  describe the "new icon system" as such — only the 16/12 px rules above; tooltip placement/offset
  px not given; popup offset not given.
- Figma forum opinions, tldraw context-toolbar example details, Excalidraw shortcut, Miro 2024/2025
  UI changes: search snippets only (pages 404/403 or not fetched). Figma help "Navigating UI3"
  404'd.
- No 2025–2026 sources found for Apple Freeform UI or a FigJam redesign post.
- The NN/g Liquid Glass findings are qualitative; no measured data was read.
