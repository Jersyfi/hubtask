# Hubtask Design System — Specification

Code-first, no external design tool. The rules for the *words* a component shows live beside it:
[`voice-and-tone.md`](./voice-and-tone.md). What must not happen inside the package, and the
commands that check it, are in
[`packages/design-system/AGENTS.md`](../../packages/design-system/AGENTS.md).

---

## 0. The principle

There is exactly **one** place where a colour, a spacing value or a duration is defined:
`packages/design-system/tokens/tokens.json`. Everything else is generated from it — CSS,
TypeScript, and the list of permitted label tokens for the Go backend
([ADR-0029](../adr/ADR-0029-design-system-tokens.md)).

**No hex value, no pixel number and no millisecond figure appears anywhere in application code.**
A value that does not exist is added to `tokens.json` — or is not needed. `build/lint-no-literals.js`
enforces it: a colour anywhere under `apps/` and `packages/`, a length or a duration in application
code (`apps/` and `packages/design-system/src/`). A line that genuinely holds no design value carries
`design-system-lint-ignore` with its reason, on the line or the comment above it.

**The system goes the way of the leading work-management suite's design system** (the owner,
2026-11-07, [`docs/backlog/page-system/`](../backlog/page-system/README.md)): tokens → primitives →
components → prescribed page compositions. A screen is **assembled, not designed**: it picks one of
seven page kinds (wave 6, §4), fills its slots with the compositions of the same wave, and adds
nothing beside them.

---

## 1. The layers

```
tokens/tokens.json          W3C DTCG · the single source
        │
        │  Style Dictionary  (make tokens)
        ▼
dist/tokens.css             CSS custom properties: primitives on :root,
                            the semantic layer under [data-theme="light"|"dark"]
dist/tokens.ts              typed constants for JS/TS consumers
core/domain/model/shared/LabelTokens.go
                            the ten label token NAMES only, for backend validation —
                            generated into the core and committed; dist/ stays
                            wholly generated and ignored
infrastructure/boardfile/LabelHues.gen.go
                            each label token's hue in OKLCH degrees, for reading
                            a foreign file's colours; committed as the names are
        │
        ▼
src/                        Svelte components, wave by wave (§4)
```

**The Go artefact carries names only.** `Label` and `cover` store a `colorToken`, so the backend
validates a token against the permitted set and never holds a colour value. The file is generated
(`Code generated … DO NOT EDIT.`), committed so that `go build ./...` works without Node, and CI
fails when the generated and the committed version diverge.

**The semantic layer exists only under `[data-theme]`**, with no `:root` fallback: a document
without the attribute looks broken at once. Every document sets it; in the web app
`apps/webapp/src/lib/theme.ts` is the one module that does. **The theme is a property of the
device, not of the account** ([ADR-0043](../adr/ADR-0043-theme-per-device.md)): it follows
`prefers-color-scheme`, and a choice of System, Light or Dark is kept on that device (§11.10).

**The framework.** Every first-party client and the component layer are Svelte 5 with runes and
TypeScript ([ADR-0030](../adr/ADR-0030-svelte-frontend-framework.md)). The web app is a plain Vite
single-page application without SvelteKit, routed client-side over the History API; the website is
SvelteKit with `adapter-static`, fully prerendered. Component styles compile to external
stylesheets, so `style-src 'self'` holds without an exception.

**What the tokens guarantee.** `test/contrast.test.js` measures the WCAG 2.2 contrast of every pair
`tokens.json` declares, in both modes, on every `pnpm test`: text 4.5:1 (SC 1.4.3) against every
surface it may sit on — the canvas under each `ambient` gradient, the `accent.*-subtle` tints, the
`status.*` and `ai.*` surfaces included — and a control's boundary and the focus ring 3:1
(SC 1.4.11). Every semantic colour token carries a role there; an unclassified one fails the suite.
A translucent surface is measured over each opaque plane it can lie on — `bg.canvas`, `bg.surface`,
`bg.raised`, `bg.surface-sunken` — not over the canvas alone. At the call site: **`border.default`
and `border.strong` draw controls, `border.subtle` does not.**
A hairline that separates sections or edges a card is exempt; a border that is the only thing
saying "this is an input" is not.

**The planes and their steps.** `bg.canvas` is the page; `bg.surface` a card on it and the frame;
`bg.raised` what stands above a surface — a menu, a popover, a dialog, a drawer, the navigation's
flyout, a card on its column — equal to the surface in light, where white is the ceiling and
`elevation.raised` carries the depth, and a step lighter in dark; `bg.surface-sunken` a recess in a
card. The same test holds the steps between them, unrounded: a card on the page at least 1.18:1 in
both modes, what is raised at least 1.36:1 from the page in dark, and a hover, a press, a recess and
a neutral status surface at least 1.08:1 from every plane they are drawn on. Each floor carries the
value the tokens measure beside it in the test.

**The palette.** Primitive families by hue — `indigo` (primary), `raspberry` (the signature, and
nothing else: it carries no system meaning), `danger` (its own warmer red), `mint`, `amber`, `sky`,
`violet` (AI) and cool `neutral` — each a ramp derived in OKLCH through the values the owner chose,
written in hex (decision #1624). Status roles: info sky, success mint, warning amber, danger
`danger`, neutral the neutrals. The test keeps `status.danger.accent` and `accent.signature` apart
by OKLCH hue, and each coloured label's background at an OKLab distance from `bg.surface` and
`bg.raised` that reads as colour, never darker than `bg.raised` in dark; `slate` is the one neutral
label.

**Status is a surface, not a text colour.** `status.{info,success,warning,danger,neutral}` carries
`surface`, `border`, `text` and `accent` per mode, in the shape `ai.*` has. `text.danger`,
`text.success` and `text.warning` alias the matching `status.*.text`. The emphasised form is
`text.inverse` on `accent`. Which ramp step serves which role is the contrast test's verdict.

**Layout measures are tokens** (`layout.*`); the frame composes nothing out of space steps.

**The AI treatment.** `ai.*` carries `surface`, `surface-strong`, `border`, `text` and `accent` per
mode: surfaces at the neutrals' luminance differing by hue, the border carrying the boundary
(rule 3), no elevation (a proposal is a child of its entry, rule 1), and the `attach` motion role.
`AISuggestion` and the rule editor's marks of the AI family (automation.md §1.3) are their only
consumers. A proposal is drawn only where the manifest announces AI, and the editor offers no AI
block there - only a rule that already holds an AI step still shows it - so switching AI off leaves
no value behind.

---

## 2. Directory layout

The package's layout, generators and commands are described in its
[`README.md`](../../packages/design-system/README.md): `tokens/` the source, `build/` the generators
and gates, `dist/` generated and ignored, `workbench/`, `test/`, `src/`.

The **visual acceptance reference** is `workbench/fixtures/Foundations.stories.ts` — the token
scales read out of `dist/tokens.ts`, so a step added or removed in the source appears or disappears
there by itself.

**The workbench** ([ADR-0037](../adr/ADR-0037-component-workbench.md)) is a small Svelte
application in the package, not Storybook, and adds no supplier. It renders every story through an
axis matrix — theme (the stage always sets `data-theme`), direction, text (a pseudo-locale +40 %,
rule 4), motion, zoom (SC 1.4.4), the five widths, and a focus walk in tab order (rule 5); the
README's table says what each axis makes visible. It is built on the shell (§11): `AppBar` and
`NavDrawer` carry it. Its filter is an `<input type="search">` with no form, no submit and no
storage.

**A component without a story is a build failure.** `build/check-stories.js` runs in `pnpm test`:
every component in `src/` has a story, every story names axes that exist, and every component in
`src/` appears in one of §4's waves — so §4's wave headings, the `·` lists and the wave-3 table's
first column keep their shape. Story modules are CSF-shaped (`title`, `component`, named exports
with `args`) plus `status` and `axes`.

**The workbench never reaches a user.** It is not part of `pnpm build`, and nothing of it enters the
web app's bundle. `lint-no-literals` does not apply to its own chrome; colour is still banned there.

---

## 3. Typography

IBM Plex in three cuts, OFL 1.1, self-hosted. The script faces of the family — IBM Plex Sans
Arabic, Hebrew, Devanagari, Thai and SC (Simplified Chinese) — and, for Bengali, which IBM Plex
does not cover, Noto Sans Bengali (OFL 1.1) are shipped beside them, split by `unicode-range` so a
browser loads only what its text needs (decision #1625).

| Style | Family | Size / line height | Weight | Used for |
|---|---|---|---|---|
| `display.lg` | Plex Sans Condensed | 56 / `tight` (1.15) | 700 | Website hero |
| `display.md` | Plex Sans Condensed | 32 / `tight` (1.15) | 700 | Page and section titles |
| `heading` | Plex Sans | 21 / `tight` (1.15) | 600 | Section heading |
| `title` | Plex Sans | 16 / `snug` (1.30) | 600 | Card and dialog titles |
| `body` | Plex Sans | 14 / `normal` (1.50) | 450 | Interface, documentation body copy |
| `caption` | Plex Sans | 12 / `normal` (1.50) | 400 | Helper text, metadata |
| `data` | Plex Mono | 12 / `snug` (1.30) | 400 | IDs, timestamps, counters, `tabular-nums` |
| `code` | Plex Mono | 13 / `normal` (1.50) | 400 | Documentation, API examples |
| `label` | Plex Sans | 12 / `snug` (1.30) | 600 | Field names in a details column, group titles in a navigation — `text.subtle`, so the name reads as a name beside the value |

The line heights are the four `lineHeight` tokens in `tokens.json`; `loose` (1.65) is for long
prose on the website, such as the legal pages. Small capitals over a group, a column or a section
take their letter spacing from `letterSpacing.caps` (`--ls-caps`), in em so it follows the size.

Font files ship with the product (`THIRD-PARTY-LICENSES.md`), never from Google Fonts: a self-hosted
Hubtask contacts no foreign domain on load, which `font-src 'self'` enforces.

**Every script in its own face.** `packages/design-system/fonts/faces.json` lists what ships, and
`build/fonts.js` builds two stylesheets from it: `fonts.css`, the three cuts for Latin, Cyrillic and
Greek, which every client imports, and `fonts-scripts.css`, the script faces, which the web app
imports and the English-only website does not.

* **Each face keeps its family name and its script.** The three stacks in `tokens.json` name the
  script faces after the Latin cut, and each script face is cut down to its script's Unicode blocks:
  a character the faces share — an arrow, a Greek letter — never fetches a script face for a page in
  another script.
* **Weights.** The static script faces ship 400, 500, 600 and 700, the 400 file declared over
  400–450 so that body text keeps the regular cut; Noto Sans Bengali is variable. IBM Plex Sans SC
  ships two cuts, regular (declared 400–500) and semibold (600–700): a Han heading at 700 uses the
  nearest cut that ships. None has an italic.
* **Headings.** The condensed cut covers Latin only — no basic Cyrillic, no Greek, no other script.
  The display stack falls to IBM Plex Sans at the heading's weight glyph by glyph, and a document
  whose script is not Latin (`data-script` on the root, beside `lang` and `dir`) sets its headings
  in the interface stack entirely, so that a heading is not half condensed.
* **Which languages.** Every language of the `1.0` set and every catalogue the binary carries has a
  shipped face for its script; `infrastructure/i18n/ScriptFaces_test.go` and
  `packages/design-system/test/fonts.test.js` hold the lists together. A catalogue an operator adds
  through `HUBTASK_LOCALE_DIR` in a script no shipped face covers is set in the device's own fonts
  — still nothing from another server.
* **Installing them runs nothing.** IBM Plex Sans SC comes from IBM's own package, which depends on
  a telemetry package; the workspace removes that dependency and refuses the package's install
  script (`pnpm-workspace.yaml`), and the design system's test fails if either comes back.

**Alignment is `start`/`end` only, never `left`/`right`.** `build/lint-direction.js` refuses a
physical inline side — `padding-left`, a bare `left:`, `float: right`, a physical corner radius, a
signed `translateX` — in every `.svelte` and `.css` file under `apps/` and `packages/`;
`conventions.test.js` runs its selftest first. A line that has to name a side carries
`design-system-lint-ignore` with its reason. An icon that points the way the text runs — an arrow, a
chevron, the two flow marks — is in the mirrored set `build/icons.js` declares, and `Icon` flips it
under `[dir='rtl']`, so no call site knows the direction. Not `:dir(rtl)`: Chromium does not match
it on an element inserted after its ancestor's `dir` was set.

The scale is in `px`, not `rem`: the steps are a type scale, not multiples of a root size. WCAG 2.2
SC 1.4.4 is therefore met through page zoom, which the workbench's `zoom` axis emulates.

---

## 4. Component inventory

The order is a build order, derived from `docs/architecture/domain-model.md`. Every component named
in a wave is built unless its wave says otherwise.

### Wave 0 — the primitives everything else is made of (4)
`Box` · `Stack` · `Inline` · `VisuallyHidden`

Every component that lays anything out reaches the space scale through these four; `VisuallyHidden`
gives an icon-only control its name. They take spacing, direction and alignment as props and produce
**no visual style of their own** — no colour, border or shadow. The steps travel as `data-`
attributes selected by a stylesheet, never as an inline `style`:
[ADR-0028](../adr/ADR-0028-embedded-web-ui.md)'s `style-src 'self'` has no `'unsafe-inline'`, so a
`style="gap: …"` is refused — silently, in production only. Every component inherits that.

### Wave 1 — nothing works without these (33)
Icon · Button · IconButton · Input · CodeField · Textarea · Select · CreatableSelect · Checkbox · CheckboxGroup · MultiSelect · Radio · RadioItem · ChoiceCards · Switch ·
CheckMark · RadioMark · FilterChips · DoneMark · Swatch ·
Tooltip · HelpTip · Menu · Popover · Dialog · Toast · Banner · Avatar · AvatarGroup · Badge · Spinner ·
ProgressBar · Kbd

`Button` carries an icon before its label (`icon`) and, where the press unfolds or opens what it
controls, one after it (`iconEnd`): the chevron after *Options*. Both are decoration; the label says
what happens and `aria-expanded` says whether it is open.

**One picture per mark.** Every tick box in the product is `CheckMark` and every radio
`RadioMark`: a box or a ring and nothing else - no input, no name, no click. Each is `border-box`,
`md` as tall as a Switch's track (`layout.switch.height`), so a box, a radio and a switch stand
level in a row, and `sm` the space step under it; the tick, the bar of *partly*, the dot, the
spinner of *busy*, *invalid* and *unavailable* are drawn there once. Pointer and keyboard states are
the control's (§5): the control carries `data-check-host` - the input just before the picture, or a
row around it - and the picture answers its hover with the accent edge and its focus with its own
edge in the focus colour (rule 5). `Checkbox`, `Radio`, `RadioItem`, `MultiSelect`'s list and a
`Menu`'s checkable item draw them.

`Checkbox` is a native input over a `CheckMark`. `isControlAtEnd` puts the box at the end of the
first line, the label, its ⓘ and its hint at the start, as `Switch`'s does: a settings panel's
column of boxes and switches shares one edge.

`Radio` is one of a few answers, all visible, as a fieldset of native radios of one name. Its
legend asks the question; where a panel already asks it as a section heading, `labelledBy` names
the group by that heading and no legend is drawn, so the panel keeps one heading style; where the
place around it asks, `isLabelHidden` keeps the legend as the name and draws it nowhere. `more`
puts the question's *more about* behind an ⓘ beside it. `density="sm"` is a dense panel's or a
table cell's. Busy, the chosen answer's ring turns and no other can be chosen. An answer
of another kind than its neighbours (*Everything as a tree* below the levels) carries a symbol
before its label. The chosen answer reads in semibold, not only by its dot.

`RadioItem` is one radio of a group whose answers stand in a table's rows or a list's cards, where
no fieldset can hold them (a ladder's *In the columns*, a board's *means done*): every item takes
the group's `name` and binds its `group`, and the browser makes them one group with its arrows. Its
label may be hidden where the row names the answer; unavailable, it stays focusable and says why
in a bubble, as `Checkbox` does. As a `row` it is one line of a pick list - a search's hits, a folder's
files, a page's versions, the hubs a collection may move to: the whole row is the press, tinted on
hover and when chosen, and draws its own content while `label` stays its name. A list whose press
acts at once (sets a parent, writes a field) is a list of buttons, not a pick list.

`FilterChips` narrows what a page shows by chips: one of them (`radiogroup`, one stop, the arrows
move and choose, as `SegmentedControl`) or several (`isMultiple`: toggle buttons, each its own stop,
`aria-pressed`). One of them whose press acts at once - a post's template, which writes - is toggle
buttons as well (`isAction`): an arrow that chose would act on every step. A chip is a pill of the
scale's control height for its size, its own border the edge focus turns into the focus colour;
chosen, it carries a tick before its label as well as the accent's subtle surface (rule 3); a
template's emoji is a `mark` before the label, drawn and never heard; a count stands after the
label; unavailable, it is dashed and says why in a bubble. A row above a phone's results keeps one
line and scrolls sideways (`isOneLine`), with the product's thin scrollbar, so a mouse reaches its end
too. **Two to five short answers are a `SegmentedControl`; more,
a row that wraps or answers with counts are `FilterChips`; a list a person scrolls is a `Select` or
a `MultiSelect`.**

`DoneMark` says whether a step is done and is never pressed: a setup's first steps. It must not
look like a control, so it is round where a box is square, a dashed ring while it waits where a
radio's is solid, and done the success status with its tick where a ticked box is the accent.

`Swatch` is one option of a picker whose answers are pictures - a colour round, a symbol or a cover
square - a native radio over the tile, the picker's `name` and `group` on each. The chosen one
carries one ring, its own hairline edge in the accent, inside its box; *none* is dashed. Focus is
rule 5's ring outside the edge, because the edge is the chosen mark.

`CheckboxGroup` is the fieldset `Radio` is, for several answers: a question that needs at least one
is wrong as a group, so its error is said once under the group and every box is `aria-invalid`,
which is where a form moves focus (case 3 below). Its boxes are `MultiSelect`'s inline ticks, so the
two look and behave alike.

`Select` is one of many: the WAI-ARIA select-only combobox, not the platform's list, whose popup
follows none of the tokens and holds no filter. The closed field has `Input`'s shell (border, radius,
the control height of its `size`, its focus), the chosen label or the placeholder, which is not an
option, and a chevron. The open list is a listbox under the field, at least as wide as it, flipped
above where there is no room, drawn above a dialog; at a phone's width it is the bottom sheet, rows a
thumb's height. Focus stays on the field and `aria-activedescendant` names the row the keyboard is
on: the arrows, Home, End and the page keys move, typed letters find a label, Enter chooses, Tab
closes without choosing, and `Escape` closes the list first, so a second one reaches the dialog.
From eleven options a filter stands above the list and takes focus with the same keys; its words are
the application's, given once (`setListWords`). Groups are named by their heading; an option with a
`disabledReason` stays in the list and cannot be chosen. A choice reaches the caller as the `change`
and `input` events a native select fires, from a hidden input that carries the value and the `name`.
The open list is rows, so that a row of another kind can join it.

`CreatableSelect` is one of many or a new one named in place: the WAI-ARIA editable combobox with
list autocomplete, in place of a select beside an input and a button. The field is `Input`'s shell
with a chevron; typing narrows the list. When the trimmed text names no option, case folded, a last
row with a plus offers `Create "…"`, its words the caller's; a case-only match offers the existing
option and no create row. With no match the create row is the only row, so typing and Enter
creates; with matches the first is where the keyboard is. Enter in the open list chooses and never
submits the form; `Escape` closes the list, a second puts back what the field held, a third reaches
the dialog. A new name shows a *New* badge and is made by the caller with its form, so a cancelled
form leaves nothing. The caller's rule for a name stands under the field as the person types, and
the create row then cannot be chosen. Text typed and left without a choice - Tab, a press elsewhere,
the form's own button - takes the row the keyboard is on, the first match unless the arrows moved
it, as list autocomplete does: typed text becomes a new name only when no option matches it.
Cleared text left is the answer "none". A name the rule refuses stays typed beside its reason. An option with an empty value is the answer "none": the empty field
shows its label as the placeholder, so typing starts a name. A click in the text moves the caret and
keeps the list open; the chevron opens and closes it for a pointer. In both selects, a key that ends
an input method's composition chooses nothing.

`MultiSelect` is several of many, one option list in two presentations
([ADR-0110](../adr/ADR-0110-one-multi-select-two-presentations.md)). `inline` is visible ticks that
wrap, for up to five options; `field` is one closed button that says what is chosen and opens a
checklist, for six or more; `presentation="auto"` decides by the count, and a screen forces one
where the rules at the end of this paragraph say so. The closed field shows the chosen as
chips - a summary, not buttons, cut after two lines with the count of the rest - or the caller's
sentence ("All except Amount"), or its empty text. The open list is a multi-selectable listbox:
groups by their heading, a line under an option that describes it and is never part of its name,
and from eight options a filter, *All* and *None* (which act on what the filter shows) and a count.
It is as tall as its rows up to one height, `layout.rail`, in the popover and the sheet alike;
past it the filter stays at the top and *All*, *None* and the count at the foot, and only the
options scroll.
An option's tick is a `CheckMark`; the option is its host, so focus on an option turns the box's
edge into the focus colour and the row takes the hover's surface, as an inline tick's box does.
An option with a `disabledReason` cannot change: ticked it is locked on, drawn with a lock and
first among the chips; unticked it is refused; either way it stays focusable, an ⓘ at its end,
and its reason is a bubble beside it (case 2 below). The whole control locked still opens, read-only. At a phone's width the list is
the `Popover`'s bottom sheet, rows a thumb's height, with *Done*. `size="md"` draws the ticks as
`CheckboxGroup` does, `size="sm"` as a setting row's denser ones. **Which of the two a screen
uses:** a form's question with a few fixed answers whose fieldset and legend a reader should hear
stays `CheckboxGroup`; a setting or a list of answers whose length the data decides is
`MultiSelect`. The people an entry is assigned to keep `AssigneeControl`, and its labels
`LabelPicker`; choosing members or readers from a list of people is `MultiSelect`, by name, each
person's address as the line where the reader may read it. A choice inside a panel that is itself
a sheet on a phone is drawn inline: a field there would open a second sheet over it. No place
changes its look as data grows or by who opens it: a list that comes from data - people, groups,
roles, statuses, entry types, hubs, restricted fields, workflow steps - is always the field, also
for two options; a fixed catalogue follows `auto` by its full size, never by how many of it the
reader is offered. One press emits one
change; *All*, *None* and Ctrl+A emit one change with the whole list.

`ChoiceCards` is `Radio` for a choice whose answers each need a sentence: native radios of one name
inside their cards' labels — the whole card pressed, the arrow keys walking and choosing, a reader
hearing a named radio group — each card a title, one line and an optional mark; the chosen one
marked by its edge, its surface and the filled dot. A switch-off's *convert or pause* is its stack.
A start's template tiles are its grid: `layout="grid"` fills the width with tiles no narrower than
`layout.gallery.card`, one per row on a phone; `mark="tick"` puts an empty ring in the top end
corner that fills with the tick when chosen, and doubles the chosen edge inward; a tile carries a
square mark, a summary cut after two lines and its products as neutral pills, and the start from
nothing (`isBlank`) is dashed until it is chosen. A method template's tile adds its ladder as a
`LadderLine` and the views it ships as outlined pills; a version that waits for the next update is
said in an info message with its mark at the tile's foot (#s13). `groups` are families: each a fieldset with its
legend inside the one radio group, so the arrows walk and choose across them and Tab comes in on the
chosen tile; a value whose tile a filter leaves out stays chosen; a chosen tile keeps its brand edge
under the pointer, and a tile measures by its border. Where a heading above a search and a filter
already asks the question, `isLabelHidden` keeps the legend as the group's name and draws it
nowhere. **A gallery that is a choice is
`ChoiceCards`; a gallery whose card carries its own act** (*Take*, *Import*) **is `TemplateCard`.**
Where the choices are told apart by drawings - a board's templates - a tile of the grid draws its
`picture` at its top, as decoration beside its name and summary. `size="sm"` draws a stack as rows for
a pane beside a canvas, where the whole question stands at once: close together, no edge until a
row is chosen or pointed at, a small dot, the title in the body's small size and the line in the
caption's; chosen, a row is tinted with its edge and its dot filled.

`CodeField` is **one** native input drawn as its places — never one box per digit, which breaks
pasting and `Backspace` and makes a screen reader announce six fields. Six places or eight, the group
a prop. Every short code — a sign-in's second step, step-up, TOTP enrolment — is entered through it.

`ProgressBar` is the platform's `<progress>`, because `style-src 'self'` refuses a width in an
attribute; it has an indeterminate case for a job that answers `progress: null`.

`Icon` takes a name from one merged set (§12).

**`Switch` sits with `Checkbox` and `Select`.** Its track is `layout.switch.width` by
`layout.switch.height` — as tall as a checkbox's box, 1.8 times as long — and its knob
`layout.switch.knob`, standing as far from the track's outer edge on every side, off and on; the
knob alone travels, by `translate` (rule 6), not at all under reduced motion. Measured against four
switch sizes of current design systems — 26 × 14 with the checkbox's own height, 32 × 16 and
40 × 20 with a knob 4 px short of the track, 52 × 32 — it takes the checkbox's height and a
proportion between theirs. Under a thumb its target is `layout.target` tall and wide.

Three modules sit under the overlays: `anchor.ts` positions them (§6), `focus.ts` is the keyboard
arithmetic, and `overlay.ts` is what opening a layer means, written once so `Menu` and `Popover`
cannot disagree about what dismisses them. Focus is trapped in a `Dialog` and returned to the
trigger on close; a `Menu`'s item is an act or, with `kind`, a choice - `radio` one of its kind
(`menuitemradio`, a tick at the end of the chosen one), `checkbox` on or off (`menuitemcheckbox`, a
small `CheckMark` at the end, and the menu stays open after a press so a second is ticked at once),
each `aria-checked`; a locked choice keeps its ⓘ before its mark, and a phone's sheet draws the same; a `Menu` is operable with arrows, `Home`, `End` and type-ahead, and is as wide as
its longest item up to `layout.menu.max`, never wider than the window: a longer item or heading
wraps inside it, so a menu never scrolls sideways; `Escape` closes one
layer at a time, which is why `Dialog` refuses the platform's `cancel` and asks the register; a
`Dialog` with `isAlert` is the APG Alert Dialog — a consequence that interrupts on purpose,
announced as `alertdialog` and described by its body, the focus starting on the safe answer the
caller places first in the foot, never on the destructive primary, and a click beside it does not
close it (✕ and Escape do); a `Toast` is announced without taking focus.

**Status emphasis is a prop of `Badge`, not a tone**: `emphasis: 'subtle' | 'bold'`, subtle by
default (rule 3). `Banner`, `Callout` and `Toast` take the surface and the border of their tone;
their marks take the accent.

Two rules apply to every component after this wave. **There is no `disabled` boolean:** setting
`disabledReason` switches a control off, so a control cannot come apart from its reason. **`checked`
is a value, not a state:** §5's boolean rule covers the booleans we invent, not the platform's.

**A control that cannot be used now** explains itself without moving the page (UC-WRK-32). It is
`aria-disabled`, never natively disabled, so a keyboard reaches it; a guard in `reason.ts` refuses
what the native attribute used to - a click, `Enter`, `Space`, a form's implicit submission, an
edit - in the capture phase, before any handler of the caller's or of a row around it, and lets a
press start a drag as before. Its reason is a bubble at the control (`_Reason.svelte`), out of the
flow at every moment and always its `aria-describedby`: it shows on hover of the control (after
`dur-intent`) or of the bubble (it stays while the pointer is over either, WCAG 1.4.13), on focus,
and on a click or a tap, and goes on blur, `Escape`, a press elsewhere and a scroll of what the
control stands in. A composite says one reason for all of its parts,
from a mark at its heading. `test/conventions.test.js` fails a native `disabled` anywhere but on an
option and in `Radio` and `ChoiceCards`; `apps/webapp/e2e/workbench-layout.test.mjs` measures in three engines that
no reason moves a box. The eight cases, and the pattern each takes:

1. *The role forbids it* — not shown (P-05); where a page needs it for orientation, a gate with a
   lock and the reason as in 2 (`CapabilityGate` with `isInline`).
2. *Not possible right now* — focusable, `aria-disabled`, the reason a bubble at the control on
   hover, focus and tap; no space in the layout. A `Menu`'s item, a `Sheet`'s row and a
   `MultiSelect`'s option keep their one line with an ⓘ at the end, the reason the same bubble on
   hover, focus, a click and a tap, and `Escape` closes the bubble before the menu or the list.
3. *Something must be filled in* — the submit is never unavailable for it: pressing marks the
   missing fields and moves focus to the first. Every field marks itself one way: an `error` that
   is its description, on the control `aria-invalid` where the role takes it, and `data-invalid` on
   the field's root where it does not (a fieldset, an upload's button) — the two selectors a form
   looks for, in document order.
4. *Nothing changed* — no unavailable save: `SaveBar` appears with the first change, "2 changes ·
   Discard · Save".
5. *A whole area is read-only* — one `ReadOnlyNotice` at the top of the area; the content stays
   readable, its controls absent, its rows silent. A control that stays because it shows state — a
   completion box — shares the area's reason through `provideReasonGroup`: it is refused, it is
   described by the notice's sentence (`textId`), and it draws no bubble of its own.
6. *Set above (a lock, a default)* — `SourceChip` beside the name: value, source, whom to ask.
7. *Working* — progress inside the control (`isBusy` on `Button`, `IconButton`, `Checkbox`,
   `Switch`), its size kept; afterwards a short confirmation with *Undo*, the caller's `Toast`.
8. *Not in this plan or installation* — absent where it concerns nobody; otherwise one card or
   notice instead of the form, never a gated form.

**Where a bubble stands.** The reason bubble, `Tooltip` and `HelpTip` share one placement,
`placeWithTip` in `anchor.ts`, and each has a tip that points at what it describes. The reason
bubble and `Tooltip` are as wide as their words up to `layout.tooltip.max`; a help tip holds up to
three sentences and is as wide as its words up to 40 characters. Neither is wider than the window
less `sp-200` on each side, and both break only between words; a side too narrow for them is
therefore left, never squeezed into. The sides, in order: a reason in a menu right, left, below,
above (mirrored right to left), clear of the menu's edge; a reason at a field and a tooltip above,
below, the line's end, its start; a help tip below, above, the line's end, its start; a reason at a
sheet's row on a phone above the row, across the window less `sp-200` on each side, its tip on the
row's ⓘ. Across its side the surface lines up as its placement's `align` says, by default where
the anchor starts — a row's top, or its bottom at the window's foot — and is shifted into the
window, `sp-200` from its edge. The tip (`layout.tooltip.tip`, `layout.tooltip.helptip`) points at the middle of its element,
or `sp-300` past the start of one wider than the surface, after any flip or shift, and its outer
extent never enters a rounded corner. Where the element is so near the window's edge that the tip
could not reach it on the straight part of the edge, the surface comes nearer that edge, down to
`sp-100`; only past that does the tip stop at the end of its straight edge. The bubble is the
inverse surface with `r-sm`, `shadow.bubble` and a transparent hairline that forced colours draw;
the help tip the raised surface with its hairline, the tip drawn with it. A mouse resting on a
control for `dur-intent` shows its bubble, focus and a tap at once; one shows at a time, and while
one shows, or for `dur-intent` after it went, the next shows at once; scrolling what the control stands
in closes it, unless focus is on the control. A help tip whose ⓘ scrolls out of the window closes,
rather than standing at the edge pointing at nothing. `apps/webapp/e2e/bubbleplace.test.mjs` and
`workbench-bubble.test.mjs` walk it with classic scrollbars shown.

**Help text** comes in five tiers, and each text belongs to exactly one
([ADR-0115](../adr/ADR-0115-help-text-in-five-tiers.md)):

| Tier | What goes in | Drawn | On a phone | For a screen reader |
|---|---|---|---|---|
| A Name | what it is; for an act, the verb | visible | visible | the accessible name |
| B Hint | what is needed **now** to fill it in or decide: a format, a unit, a limit, a consequence; a field's or a setting's description | visible, one line where it can be, two at most | the same | `aria-describedby` |
| C More about | the why, the background, an example; three sentences at most | `HelpTip`: an ⓘ beside the label or the heading, a popover on a click | the same popover on a tap | a button named *More about ‹label›*, `aria-expanded`, `Escape` closes it and focus goes back |
| D Reason | why it cannot be done now, whom to ask | the `_Reason` bubble (case 2 above) | the bubble on a tap | focusable, `aria-disabled`, the reason its `aria-describedby`, read without the bubble |
| E Tooltip | an icon button's name, a shortcut, a cut title — never help, never the only place of anything | on hover and focus; a mouse's press of its control closes it | on a tap | a description |

**Which tier, in one sentence:** what is needed to do it right *now* is B; what explains *why* is
C; what says why it *cannot* be done now is D; and where the name already says it all, there is no
help text. A tooltip on a mark drawn in an SVG — a board's lock mark, a quick handle — shows under
the pointer, never on focus: such a mark is a pointer mark, no tab stop, and a press leaves the focus
where it was (the keyboard reaches what it stands for by a bar or a menu). Only a mark with a
`tabindex` is listened to for focus. The owner's three conditions (2026-11-24) hold for every tier:

1. **A description stays visible.** A field's or a setting's description — what it is, what it does
   — is never moved behind the ⓘ; only a hint's why, background and examples are.
2. **No help text is cut.** A hint, a description and a reason are never shortened with an
   ellipsis: they are shown whole and wrap, a menu item's description included.
3. **A scroll shade stays inside its surface's corners** (§6, the overlays).

`HelpTip` opens on a click, a tap, `Enter` or `Space` and never on a hover: touch has no hover, and
text that opens under a passing pointer covers what the reader aimed at. It stays a popover on a
phone, its words take focus so they are read at once, and it stands beside its label or heading,
never inside it, so its name does not join theirs. `Input`, `Select`, `Textarea`, `CodeField`,
`Checkbox`, `MultiSelect`, `SettingRow`, `SettingsSection`, `FormSection` and `PageHeader` take its
words as `more`. A page's or a section's introduction keeps what the page is and what happens
there visible, however long; only its why goes behind the ⓘ beside its heading - beside the page's
title, or at the end of the introduction's sentence where the app's bar carries the title. A text behind an ⓘ is the visible one's code with `_more` appended, in every
locale. `apps/webapp/build/hints.test.js` fails on a visible hint, help, introduction or description
over about 120 characters in English unless `build/hints.json` lists it with a one-word reason -
a description, what is needed now, a dialog's or an empty state's words - and that list only
shrinks. An empty state keeps its one or two
sentences — there they are the content — and `Callout` and `Banner` are status, not help.

### Wave 2 — structure (≈ 14)
Breadcrumb *(whole up to five crumbs, collapsed beyond five to `Hub / … / Parent / Current`;
the current crumb strong and dark)* ·
Tabs · SideNav · Toolbar · Table · ListRow · Skeleton · EmptyState · ErrorState ·
LoadMore *(cursor pagination — **no** page numbers, the API has none)* ·
Drawer · SearchField · ReadOnlyNotice · SaveBar · Disclosure

`structure.ts` holds the trail's collapsing and the tree's flattening as testable arithmetic.
`Tabs`, `SideNav` and `Toolbar` carry a roving `tabindex`: one tab stop each. `Drawer` is on the
`overlay` rank, so a dialog opened from inside one closes first. `Disclosure` folds what is
needed later on the same page ([`user-experience.md`](../architecture/user-experience.md) UX-4):
*Advanced* in a settings block, *Details for support* under a refusal; a button with
`aria-expanded`, a quiet line of what is inside, the content arriving in the `reveal` role and
absent while closed. `tone="row"` folds a field of a form on a phone to one bordered row the
column's width, as tall as `layout.target`, the chevron at its end (*Colour and symbol* on *Create
hub*, and in the *Create collection* dialog at every width); its `value` - what is chosen inside,
the place's mark there - stands before the chevron, so the choice is seen while the row is closed.

**`SideNav` is one component with two drawings; a second tree is never built.** A row is mark ·
label · twist: the mark at one inline position for every level, the indent on the label, the twist
at the trailing edge. Folded (`isRail`) it is a rail of one centred mark per row — no twist, label or
indent; the label is the accessible name and the tooltip — and a branch pressed there opens the same
tree as a flyout `Popover`, so nothing is unreachable. One tab stop, the arrows, `Home` and `End`; in
the rail the direction keys open and close the flyout.
A node the caller marks `isMovable` is ranked within its level — its siblings, and at the top level
its band — by `onreorder(id, to)`: with a mouse the row itself is the handle, a press that travels
drags and one that does not opens; on a touch screen a grip at the row's end carries it, because
there a moving finger scrolls. `Alt`+`↑`/`↓` on the focused row, `Shift` to the ends; the focus
stays with the node. The tree names the position; the caller writes it and announces it. No grip
in the rail. A collection's row is indented under its hub; a hub with nothing in it has no twist, and
a row's *⋯* overhangs the row's padding rather than making the row taller.

**`Drawer` at `block-end` keeps its head while its body scrolls.** The head stays on the drawer's
own surface, above the body, so nothing scrolled under it shows through its title. With `isResizable` a handle above
the head sizes it — by pointer, or by arrows, `Home` and `End` — between a third and nine tenths of
the screen; a drag let go below the floor closes it. `size` is bindable: where a size is remembered
is the caller's decision.

`EmptyState` takes a required `kind` with no default — the three causes of
[`voice-and-tone.md`](./voice-and-tone.md) §4 — and refuses a call to action on the third. Under the action it takes a `secondary` row (a product's
templates) and one quiet `footnote` (its guide, or who may create), both refused on the third too.
A failure
is not an empty state (§4.4 there): `ErrorState` is its own component.

**`LoadMore` is the only pager in this system.** A control the reader presses, never a load on
scroll; no page number; it announces what arrived. `Table` gains no second pager, and a client-side
pager over a list already in the browser is refused too: a long list is sorted, narrowed, or
continued through `LoadMore` where there is a cursor.

`Table` has a sticky head, sortable columns and an empty state that keeps the headings. The sort
cycle's **third** press returns the caller's order, because an order such as "this device first,
then newest" is a statement, not a column.

`SearchField` knows nothing about when a request is sent; debouncing and sending are the caller's.

**`ReadOnlyNotice` says once, at the top, why a whole area cannot be changed** — an archived
collection, a role that reads, a feature the plan does not carry — with the one action that changes
that, if there is one. Not a `Banner` (never dismissed) and not a `Callout` (about this area now);
the rows and fields under it say nothing about it.

### Wave 3 — Hubtask's own (≈ 20)

| Component | Why it follows from the model |
|---|---|
| `TaskRow` | `TASK`, `WORK_PACKAGE`, `ACTIVITY`: `type` gives the mark, `depth` the indent - one step a level to twelve and no deeper (`rowIndentOf`, L-3) -, `expansion` whether the row hides anything. A type the manifest reports and the icon set has no mark for still gets a row. Which levels of a subtree are open is the device's (§11.10). A row waiting to synchronise takes a `pendingLabel` and the `pending` motion role, in opacity alone. It completes by the round `StateMark` (wave 7), the same mark a board card and every level's row carry. A numbered tree hands each row its `outlineNumber` ("1.1.2"), drawn in a column of its own before the indent so the titles of a level line up. In a narrow tree a numbered row drops its indent, which the number says, and a title breaks a word too long for its line at a syllable (`hyphens`), by the title's language where the caller names it (`titleLang`, the content's: a German title in an English session breaks as German), else by the page's. Given the level's colour (`colorToken`, one of the ten label tokens, the caller's), the mark is the level's coloured tile on every row, the top included, holding the level's own symbol where the caller gives it (`icon`, scenes #s6 and #s6c) and the type's mark otherwise; without a colour, the grey mark below the top |
| `WorkItemCard` | Kanban, with `cover` as colour **or** image. A colour cover is a strip, not a filled card, because a label token's background was measured against its own foreground only. The card itself is what is dragged (§11.9). The entry's level is a tile before the title (`levelIcon`, `levelColorToken`, the caller's colour); a card without a tile may start with the entry's round mark before the title (`state`, a `StateMark`; scene #s10c), never both; the footer starts with the parent as a `ParentChip` on a line of its own, then under it the children done of all - a short bar and *2 of 3*, its track set in, the sunken surface, so it shows at none done in both themes, the success accent once all are done - and keeps the people at its end. An entry without children draws no count and no bar (`cardProgressOf` in `levels.ts`), where a group's head says *0 of 0* |
| `BucketColumn` | `wipLimit` and `isDoneBucket` are **announced, never enforced** — the server accepts a card past the limit and completes nothing in a done column; the board acts, the component writes nothing. Split across a board's lanes, the column is drawn in two parts (`part`): its head once above the lanes, and in each lane a cell of its cards without a head, named by the column and the lane; the board's grid gives both the width, every column an equal share. A head may draw its name as a state's lozenge (`title`), as a board grouped by status does; the region and a reader keep the name in words. With `doneTag` the done column says **in words** that it means done, a success badge in its head, folded or open, in place of the done mark: a list's own given columns hand it (scene #s10d), a workflow's columns and a board in lanes (scene #s5) do not |
| `LabelChip` + `LabelPicker` | Ten `colorToken` values, each a **pair** (`bg`, `fg`) measured together. The picker is handed one collection's labels; the tick, not the colour, says which are on the entry |
| `LevelChip` | A level named where an entry, a ladder or a view says which: the mark of its **shape** (a filled square for a task's, half filled for a work package's, a ring for an activity's; `shapeMark` in `levels.ts`) and the name, in a label pair the caller hands in, because a level carries no colour of its own; where the caller has the level's configured icon (`icon`, a template's ladder previewed before it is added), the icon stands in place of the shape's mark. A shape the client does not know gets the whole square. A level the place hides is drawn quiet with a dashed edge and the struck eye, and says so to a screen reader (`hiddenLabel`), never by colour alone |
| `ParentChip` | An entry's parent on a card, a row or the entry's field: the type's tile and the title, a link to it; a parent in **another place** is the same chip with its place after a rule and the link mark, one field for both; in a narrow field the place wraps onto a line of its own before either part loses a letter, and a title longer than the field loses its end. A parent the reader may not read is *Not available* - dashed, the struck eye, **no link and no id**, whatever the caller hands in (`parentLink` in `levels.ts`, UC-WRK-48) -, and an entry without one says *No parent* in the same quiet shape. A trashed parent keeps its chip with the title struck; one whose level the place hides is dashed; each is announced after the title |
| `GroupHead` | The head of a group whose key is a parent - a board's lane, a list's group: the twist, the parent's tile, its title as a link that opens it, its status as a round `StateLozenge` (`shape="round"`), and at the end how far it is - a bar with *n of m* (`progressOf` in `levels.ts`; the success accent once every child is done, the count saying it in words) - and what the group sums. *0 of 0* is an empty bar, not a done one. *Without <level>* and *Not available* are groups too, quiet and opening nothing. On a phone the status and the figures take a second line under the title |
| `OptionRow` | One option of a product: its name and one line, its `Switch` at the end. Where a level above holds the value, its lozenge (a `StateLozenge` with the lock) and the reason stand under the name as text, never as a bubble; the switch stays focusable and points at that sentence. An option the place may not use stays visible, greyed, with *Not allowed* and its reason. Each option is its own row, *Drafts* and *Verification* too |
| `ProductCard` | A product as a card, shared by *Settings → Products* and *Administration → Products*: the product's own `ProductTile`, unchanged and in the one colour the product wears everywhere - its sidebar row's label colour, through `product.<id>` where the product has one -, its name and one line, a lozenge at the head's end where the caller gives one. What switching it on brings along stands under the head as a lozenge (*Also adds Workflows*). The foot carries a note (*In use in 6 hubs*) and the caller's act at its end - a product's settings as a gear (`IconButton` with `href`, named *<Product> settings*) before *Options*; a long note wraps inside itself beside it, and the act alone, such as *Back to the standard set*, stands at the foot's start. The note and the act each stand a small control tall, so the area under the hairline is one height on every card, with an act or without. The card is never one button. A settings page puts its switch and options in the body |
| `LadderLine` | A ladder in one line, as a template's tile shows it (#s13): the levels top down as their `LevelChip`s joined by arrows, a level offering more than one type a pill with the types beside its chip, a word after a level - that it nests, with the repeat mark, or that it may be skipped - and a level beside the chain (a log kept apart from the phases) after a dot. It wraps between chips; the arrows are marks, and a reader hears the names in order |
| `LadderEditor` | A hub's or a collection's ladder, one to eight levels in order (`LADDER_MAX`, `canAddRung`): each rung's `LevelChip`, what may stand directly below it, whether it stands alone and under itself, and the one level in the columns - a radio among the work levels (`isBoardShape`), *Work levels only* in its place on any other. A level goes in above any rung - above or between - or below the last through the foot. A ninth is refused in words beside the button, the inserts and the button unavailable but focusable; any other refusal stands under the ladder as it came. Each rung is a group named by its level; where each answer comes from is the caller's `SourceChip`. On a phone a rung is a card, each answer on a line under its head |
| `AssigneeControl` | `assigneeId` **or** `members[]`, by capability, drawn as *Responsible* and *Also on it* (§11.8) |
| `DueDateControl` | `dueDateOnly` (all-day) vs. timed vs. differing `dueTimeZone`; it holds the start and the due together |
| `RecurrenceEditor` | RRULE, `ON_SCHEDULE` vs. `ON_COMPLETION`. It shows the rule; no client expands an RRULE |
| `ReminderEditor` | `REL:-PT1H` presets plus free entry, multiple channels |
| `CustomFieldRenderer` | The thirteen field kinds from `CustomFieldDefinition` |
| `CapabilityGate` | A control **with a reason** — `ErrCapabilityNotSupported` never becomes silent ignoring. A refusal the manifest predicts is a client defect; one it could not is rendered as a sentence. **An optional feature the installation does not serve is not rendered at all**; a served feature degraded now is gated with the reason `/meta/health` names. A control that never applies to this reader is absent, not gated |
| `SourceChip` | Where a value comes from, beside its name — *Set here*, *Default*, *Plan*, *Installation* — the order P-07 resolves; a lock a mark and a word. Pressed, a `Popover` with the value, its source and whom to ask. It knows no levels: the source and the lock are the application's answer |
| `PlanSummary` | A plan in words ([`user-experience.md`](../architecture/user-experience.md) §5.4): what an act would do — or did — one resolved sentence a change, each with its kind (*add*, *keep*, *change*, *remove*, *refuse*) as a mark beside it, never a colour alone; an empty plan is a sentence, and `reach` the one line under the list. A list, not a live region: the caller announces the plan once. It knows no plan and no key |
| `CommentThread` | Nested, with "removed" as its own state; a system note (a kept version) drawn as a quiet row with its heading, and an addressed comment marked and focused |
| `UploadField` | Moves no bytes: it hands the caller a `File` and renders the progress the caller reports. The native file input stays in the accessibility tree and the drop target is an addition, offered only where the pointer is fine - a finger drops nothing; the size limit is handed in and **announced**. Variant `button` draws the button alone, for a toolbar, and `icon` the paperclip alone with its words as the name, for a bar of icon buttons; no screen draws a native file input of its own (`apps/webapp/build/forms.test.js`) |
| `ActivityFeed` | `verb` is an i18n code the component **never sees** — every sentence arrives resolved. An ordered list with a real `<time datetime>`; a step with no change set is a shorter sentence |
| `Timeline` | A **schedule**: dated gridlines at the caller's `scale` (day · week · month · quarter · year), **today marked across every row** (with `todayMark`, its word on a line of the axis of its own, under the ticks' labels), a **span** where `start_at` and `due_at` exist and a **point** where only the due does; what it cannot place it **trays** beside the axis. The window opens where the work is. **A drag names columns, never dates.** A bar moves both ends, an end moves one, a trayed entry carried onto the axis asks for its first dates, and the span **redraws where it would land**. A bar one column wide has **no** end handles; a handle's target is the whole cell. The alternative to every drag is the row, which opens the date editor (§10, 2.5.7 and 2.5.8). One cell per column, a span *marks* its cells, because `style-src 'self'` refuses an inline `grid-column`. **A dependency is an arrow** from the end of the bar waited for to the start of the waiting one, measured off the two bars, dashed and tinted where the waiting entry starts too early, and said in words under the axis. **As a Gantt chart** (UC-PLN-02) a row is a milestone (a diamond), a summary (a thin, darker bar) or critical (tinted and **hatched in the surface's colour**, at 3:1 against a normal bar, and *critical* in the row's name through `criticalLabel`), may carry a **baseline** as a thin lane under its bar, is indented by its depth, and a dependency is **drawn by dragging** from the knob after a bar's end onto the waiting row; the keyboard path to the same link is the caller's table. The row under the pointer or the focus draws and says **its dependencies more strongly**, and its title is described by their words. With `resizeLabel` a **grip** between the titles and the axis sets the title column to one of four token steps, by the arrow keys or by carrying it. **A tree by level** (scene #s9): a row may carry its outline number, drawn in a column before the indent under `numberHead`, its level's symbol in the level's tile and a bold title; on the light look a bar is **filled in its level's colour**, its end marks drawn only under the pointer and in the surface's colour, a parent without dates of its own spans what is below as a **hatched, dashed band**, and a date alone is a **ring** in that colour, filled once done; only the Gantt bands a summary row across the chart. A row with parts draws a **twist** where the caller takes `onFold`, out of the tab order: the arrow key towards the reading direction on its title opens it, the one against folds it; a row may carry a **tag** after its title, and a row standing in another place (#s8's part) that **place's small tile** after its full title, its name said and shown on hover, never a chip cut to a few letters. A numbered tree opens with the **widest title step**, and the chart scrolls rather than cut a title to a few letters; a row's menu shows under the pointer, the focus or its own open menu, never because the row's parts are open. On a phone a numbered row keeps its number at its own width and drops the indent, which the number says |
| `ViewSwitcher` | A **radio group**, not a tab strip. List, board and timeline, with "show what is inside" a toggle within list; `LIST_COLLAPSED` and `LIST_EXPANDED` stay the stored values. A layout the manifest reports and the client cannot draw is shown **with the reason**. Switching keeps the selection (§11.9) |
| `SegmentedControl` | One of **two to five** answers, every one in sight: a radio group on a recessed track, the chosen answer raised by **one indicator that slides** on `transform` (it jumps under reduced motion). `size` takes the control height of the scale, so the track lines up with fields and buttons. `ViewSwitcher` and every screen's segmented choice draw with it; more than five answers are a `Select` |
| `QueryBuilder` | The query DSL made visible, knowing **no grammar** — fields, their comparisons and whether a comparison takes a value are handed in. Changing the field resets the comparison |
| `JumbleInboxItem` | `NEW` / `PROCESSED` / `DISMISSED`, optionally with an AI suggestion. Subject, body and sender **arrived from outside**: drawn as text, never markup or a live link, the sender labelled as what the transport claimed; `{@html}` is refused package-wide. `PROCESSED` links to the result; `DISMISSED` is a state, not a deletion |
| `AutomationRuleCard` | Name, trigger, action count, on/off, what it runs as, its health word, the check's first finding, its last run in one line, the consecutive failure count. No CEL and no action parameters — a card is not an editor |
| `RunStatusBadge` | **Seven** states: `SKIPPED` is a condition that did not match, not a failure; `THROTTLED` the rule protecting the workspace; `ABORTED_LOOP` the causation depth stopping a self-triggering rule. The dry run is the **variant**, not the status |
| `RoleBadge` | Six roles, inherited across four scopes; the badge says *where* the role was granted |
| `PermissionMatrix` | The role matrix as **this installation** enforces it, read from `/meta/capabilities`'s `roles`, never compiled in. Not a control; `item_access` beside the permission columns, not flattened into a tick |
| `OneTimeSecret` | A value shown for the only time — a minted token, a webhook signing secret, a TOTP secret with recovery codes, an inbound trigger or jumble intake address. Reveal, copy, an optional acknowledgement before dismissal. It renders no value it was not handed, writes to no storage and holds nothing once gone |
| `QrCode` | The TOTP provisioning URI beside the same secret written out ([ADR-0053](../adr/ADR-0053-totp-qr-code.md)). Our own encoder in `qr.ts`, no dependency: byte mode, level M, versions 1–13, held to the standard's vectors and a real decoder; past 13 it refuses by name and the screen shows the secret alone. One SVG path, **dark on light in both modes**; the payload never in the DOM as text |
| `SyncStatus` + `ConflictResolver` | `SyncStatus` is the connection mark (§11.6), fed by `engine.queue()` and the stream's state, with **no sentence of its own**. Pressed, it lists every waiting change as *what* and *where* and every refused one with its reason and a dismiss — never swallowed ([`offline-sync.md`](../architecture/offline-sync.md) §9). Losing the server is announced once through a `status` region; a moving count is not. `ConflictResolver` handles a `CONFLICT` on the notes: both versions as text — theirs in place, mine already a system comment it links to — and two ways out: keep theirs, or write mine again as an ordinary `PATCH`. **Never a merge, never an automatic retry** ([ADR-0021](../adr/ADR-0021-offline-sync.md)). It opens from the mark's list and from the entry's strip. A title or description somebody else changed while the reader was editing it online is no conflict record: the entry asks before it overwrites, with a `Dialog` in its alert mode (§11, the entry screen) |
| `Celebration` | §7's slot: `tier` 1–3, one asset per tier, no taller than `--motion-celebration-area`, moving no further than `--motion-celebration-travel`. **Never blocking**: `inert`, off the tree, unmounted by the caller on `onDone`, its one sentence a `status` region. Under reduced motion every tier is rule 6's colour change. Assets may change; tiers, tokens and triggers may not |
| `Tour` + `CoachMark` | §8's pattern: a spotlight on one element of the real interface, positioned by CSS (`spotlightTo` in `anchor.ts`), the overlay of rule 2 being the cut-out's shadow; the element stays interactive. `CoachMark` is a caption, one body line, the count, and *next*, *back*, *skip*; a non-modal `dialog` — focus moves to it, `Escape` skips, the tab order is its controls and the element. The steps are the client's (`apps/webapp/src/lib/tour.ts`) |
| `TemplateCard` + `TemplateGallery` | A template as a person chooses it ([`user-experience.md`](../architecture/user-experience.md) §5.2): mark, name, one sentence, the products it switches on as chips, a quiet note of where it stands (*In use*, *Update available*), *Preview* folded (`details`, what taking it creates, in words), the caller's act — never its key or version as the subtitle. Where the template draws something (a board), a small drawing of it stands in place of the mark; `isCompact` tightens it inside a dialog. The gallery is one family as a named list of cards that wraps to the width; the catalogue, the starter and a product's templates draw it. A gallery that is a choice - the starts on *Create hub*, a board's templates in a dialog - is `ChoiceCards` instead, a board's with its drawings as the tiles' `picture`, and nothing lands until the dialog's own act |
| `AISuggestion` | Separable through `ai.*` (§1), gone without residue when AI is off. One component for every kind: the heading names the kind as a proposal, the payload is the caller's slot in the product's editor for its shape, accept and dismiss are the caller's buttons, the provenance one collapsed line ([`voice-and-tone.md`](./voice-and-tone.md) §7). `pending` is the job running, `stale` the target moved. It arrives in the `attach` role, in opacity alone |

**The automation rule editor is the web client's own**, in `apps/webapp/src/lib/automation/`
([`automation.md`](../architecture/automation.md) §1.5). The design system contributes
`AutomationRuleCard`, `RunStatusBadge`, the `Drawer` sheet and the blocks' icons (§12), and no flow
component.

### Wave 4 — documentation and website
CodeBlock · ApiEndpointCard · ParameterTable · Callout · VersionSelector ·
PricingTable · FeatureGrid · LicenceNotice

The first four are built, for the API reference `hubtask.eu/developers/api/` renders from the
contract; the other four wait for the 1.0 site. `CodeBlock` has **no highlighter**, and the copy
control appears only when the caller passes `copyLabel`, so a page without JavaScript gets no dead
button. `Callout` is **not a `Banner`**: documentation, true whenever read, `role="note"`, never
dismissed; beside the four status tones it takes `neutral`, a note that reports no status (what a
change reaches, where a hub started from), on the neutral surface without a rule. `ParameterTable` is a **`Table` underneath**, with *required* as a word (rule 3) and a
deprecated field marked and kept.

### Wave 5 — the shell (17)
AppBar · NavDrawer · BottomBar · ViewBar · PageHeader · DetailPane · Logo · ResizeHandle · NavItem · NavGroup · NavFlyout · NavLevel · ProductTile · MoveCheck · BrowseStack · Sheet · UnreadDot

The five that hold every page up ([ADR-0061](../adr/ADR-0061-page-anatomy-and-the-shell.md)), and
the mark the bar carries; how the product uses them is §11.

* **`AppBar`** — on every width: the navigation toggle at the start, the mark and the wordmark or the page title,
  a slot for search in the middle, the controls at the end, and a slot for the page's folded menu.
  **No slot for a page action.** Sticky on `layer.sticky`, a `<header>` landmark, a hairline and no
  shadow; the title is a span, never a heading; the top safe-area inset goes into its padding.
* **`NavDrawer`** — `Drawer` holding `SideNav`; composition only.
* **`BottomBar`** — three to five destinations with a mark and a word, `aria-current`, the bottom
  safe-area inset in its padding; one may be an act (a button with its mark filled) and one an
  opener (*More*, a quiet button that opens a dialog). It switches routes, so it is not `Tabs`. It hides, by opacity,
  while an input has focus, so it does not ride the on-screen keyboard over the field.
* **`ViewBar`** — the views of one object (a product's home, a hub tool, a collection) as one bar
  under its head ([`user-experience.md`](../architecture/user-experience.md) §2.4, §5.1): a `nav` of links with `aria-current`, because each switches routes — not `Tabs`, for
  `BottomBar`'s reason. One tab stop, the arrows, Home and End between the links; the first link is
  fixed, the others are dragged into order where the reader holds `STRUCTURE`; ＋ adds a view, a
  square with a dashed edge, and with a caller's menu (`addMenu`) opens it in a `Popover` at itself,
  solid in the accent while open, on `compact` from the sheet's add row; choosing or `Escape` puts
  focus back on the ＋. Tools
  stand at its end. There is never a second bar. The tools never overlap the views: whole while
  both fit, as their marks - the words their name and tooltip - while the marks leave the views
  `layout.viewbar.views`, behind one ⋯ below that; the bar measures both drawings. A view is a
  control's height and a little more, so a bar with tools and one without stand alike. On
  `compact` it is a chip under the title opening a `Sheet` with the same links in the same order.
  An optional mark and count per link.
* **The sidebar's pieces** ([`backlog/navigation/README.md`](../backlog/navigation/README.md) §2,
  [ADR-0100](../adr/ADR-0100-a-hub-level-in-the-navigation-and-one-content-tree.md)) — **`NavItem`**
  (a row: twist, mark or `ProductTile` - or a mark the caller draws where it is data, such as the current
  workspace's symbol -, name, one badge, figure, and ⋯ and ＋ in the figure's cell on
  hover and focus; current with the brand bar and `aria-current`; the badge is named, and its
  `warning` tone - on its surface - is an extra while what it says is happening now), **`NavGroup`** (a section head that sticks,
  with ＋ and ⋯, *n more* and a filter past its bound; its head stands on the plane it is drawn on,
  `--nav-plane`, the raised panel of a flyout or a drawer), **`NavFlyout`** (*Recent*, the hub quick
  switch, which drops from the hub's head through `anchor`), **`NavLevel`** (the workspace or the hub level, sliding in), **`ProductTile`** (a
  product's mark on its label tile), **`MoveCheck`** (the pre-check's list of obstacles and
  warnings, each with its way out — a button, or a link where it is a place; `isFramed` draws it as
  a step's consequences in a dialog: one bordered group with hairlines, each line a heading over a
  quieter detail; a line may bring its own glyph); on `compact` **`BrowseStack`** (a stack per bottom-bar tab) and
  **`Sheet`** (a bottom sheet with a heading and *Close*). The content tree is a `role="tree"` with
  `aria-level` and `aria-expanded`.
* **`PageHeader`** — the breadcrumb (the parent only on `compact`), the title and an optional
  subtitle, **one** primary action, at most two secondary ones, a `Menu` for the rest, and an
  optional second row for a `ViewSwitcher` or `Tabs`. It cannot draw a fourth button. With
  `isTitleInBar` it keeps its `h1` and hands its title and folded menu to the bar. Its title row is
  as tall as its controls whether it holds any, so what follows the head keeps its place.
* **`DetailPane`** — the column beside the content from `large` up: a head with the type, a close
  and an "open as a page", and a slot. Below `large` it renders nothing and the caller navigates. An
  `aside` landmark with its own heading; it takes no focus and is not a dialog.
* **`ResizeHandle`** — the edge a person drags to widen or narrow a region: the navigation column
  and the entry panel. A `separator` with its value; the arrows move it, Home and End go to its
  bounds, a double-click puts the default back. It owns no width: the region does, and the device
  keeps it (§11.10).
* **`Logo`** — the Hubtask mark of §9, alone or with the wordmark, in four size steps of the space
  scale: `sm` draws the reduced form, every larger step the full one. `color` draws the `brand.*`
  tokens, `mono` the colour of the text around it. Not an `Icon` — an icon is `currentColor` only
  (§12). The wordmark is the caller's resolved text, lowered by the stylesheet and never
  translated; with it the text is the accessible name, without it `label` is.

### Wave 6 — compositions and pages
`Grid` · `Sheet` · `SectionNav` · `FilterBar` · `DataTable` · `BulkBar` · `ResourceGrid` ·
`ResourceCard` · `SettingsSection` · `SettingRow` · `BlockList` · `FormLayout` · `FormSection` ·
`RecordHead` · `DangerZone` · `SummaryCard` · `ListPage` · `RecordPage` · `SettingsLayout` ·
`EditorPage` · `OverviewPage` · `LogPage` · `CreatePage` · `WorkPage` · `DetailPage` · `StandalonePage`

The layer above waves 1–5 that the page system concept adds
([`docs/backlog/page-system/`](../backlog/page-system/README.md) §4–§7; its mockups are the look).
Every routed view renders exactly one page kind; the kinds take compositions in fixed slots.

* **L1 `Grid`** — columns per width (`{ compact: 1, medium: 2, … }`) as `data-` attributes, read at
  the five breakpoints.
* **L2 `Sheet`** — the bottom sheet of a phone: grabber, title, a body or a list of `items`,
  actions; as tall as what it holds and at most 85 % of the screen, beyond that the body
  scrolls under a fixed head; every sheet has its grabber; a pull down, ✕ or Escape closes it; the
  `overlay` rank of `layers.ts`, except the sheet a `Popover` or a `Menu` becomes on a phone, which
  keeps the `popover` rank (`layer`), so that Escape closes it before a dialog it was opened from
  (ADR-0110). **`Dialog`** gains `size` (`s` · `m` · `l`, `layout.dialog.*`):
  head and foot fixed, the body scrolls; below `medium` an `m` or `l` is full screen with ✕ at
  the start and the `primary` in its bar; `onDismiss` lets the caller ask *Discard changes?*.
  Without `size` a dialog keeps its earlier look.
* **L3 compositions** — `SectionNav` (a page's sections as links with their state; the page
  itself below `expanded`), `FilterBar` (search, chips, *Clear*, the count; *Filters (n)* and a
  `Sheet` on a phone), `DataTable` (a `Table` region: column priority 1–3 and `isHideable`, sort,
  the row as a link or a press, one quiet verb and a ⋯ menu, selection with `BulkBar`, rows
  grouped by day, the foot with the count, `LoadMore` and rows per page; list rows on a phone),
  `ResourceGrid` and `ResourceCard` (items flat on the canvas; a template's card draws its
  ladder under the sentence as a `LadderLine`, as the gallery's tile does), `SettingsSection` and `SettingRow`
  (one region of rows, the control at its `layout.field.*` width; the only section of a page keeps
  its heading for assistive technology alone, `isTitleHidden`, so the page's title is not said
  twice; a section of cards that carry their own hairline, `content="cards"`, sets them on the
  canvas with no frame around them), `BlockList` (one line per
  block, a block opens its dialog), `FormLayout` and `FormSection` (one column in a dialog, regions
  of `SettingRow`s on a page), `RecordHead`, `DangerZone` and `SummaryCard`.
* **L4 page kinds** — `ListPage`, `RecordPage`, `SettingsLayout`, `EditorPage`, `OverviewPage`,
  `LogPage`, `CreatePage`, each with `data-page-kind` on its root and a *Pages/* story with full,
  empty and refused content. The concept's *SettingsPage* is **`SettingsLayout`** here, a name kept
  from when the web app had a settings shell of that name; its `data-page-kind` is `settings`.
  `WorkPage` (`data-page-kind="work"`) is the work surface's frame (page-system §7.8): the head
  or a head of the screen's own, the object's `ViewBar` (the navigation concept §3), which chooses
  the view, a toolbar of that view's own acts - never a second strip (PS-2) - and one view; the
  work surfaces themselves stay as built (§11). Every kind keeps one rhythm, the navigation
  concept's mockup: the head `sp.150` above what follows it, every later part `sp.200` apart, and
  one title size, `PageHeader`'s. Below `medium` the screen's one main action floats above the
  bottom bar, labelled; where the bar carries *‹ the level above*, a settings page draws no way back
  of its own and an open section hands its *‹ Settings* to the bar. `browse` is the phone's Browse
  stack, the frame's navigation drawn as a page (page-system §7.10).
  `DetailPage` (`data-page-kind="detail"`) is one object read and edited in place, as the entry
  screen is built (§11.8): its head, then the main column and the details column - the main column
  first in the document, so reading and tab order go from the head into the content before the
  properties; the details under the head below `expanded`, beside the main column at the inline end
  and at the pane's width from `expanded` up, staying in place while it scrolls. Drawn in a work
  page's side panel (`isInPane`) it is one column and no page kind of its own, the details after
  the content.
  `StandalonePage` (`data-page-kind="standalone"`) is a page outside the app frame - nobody is
  signed in, or the visitor is no member, so there is no bar and nowhere to go: `card`, one centred
  card on the canvas with the two ambient washes and the operator's legal links under it (sign-in,
  setup, a reset, an invitation, an address to confirm, a consent, a provider's return, a rating,
  a public form, the device's workspaces), or `public`, the content at the window's full width
  under its title (a shared roadmap).

Their breakpoints are the window's, written as media queries from `primitive.breakpoint` — so a
story shows its widths when the window is narrowed, not the workbench's width axis. What sticks
while the page scrolls sticks under `--page-sticky-top`, the app bar's height unless the frame says
otherwise.

### Wave 7 — the work surface
`StateLozenge` · `StatusButton` · `StateMark` · `ObjectHead` · `Property` · `PropertyRail` · `JumpMarks` ·
`StepBar` · `FoldingSection` · `ProductBand` · `Card` · `Widget` · `WidgetStrip` · `SummaryStrip` · `Composer` · `QueryLine` · `PriorityMark` ·
`DeadlineBar` · `DeadlineList` · `DensitySwitch` · `TrustLine` · `PageOutline` · `FloatingBar` · `FloatingToolbar` ·
`BlockHandle` · `BoxPopover` · `InsertList` · `LiveBlock` · `Dock` · `CanvasIsland` · `CanvasPane` · `SessionBar` · `BarSeam` · `ContextMenu` ·
`SwatchGroup` · `HandleSet` · `DrawnIcon`

The shared blocks of the work-surface concept ([`docs/backlog/work-surface/`](../backlog/work-surface/README.md)
§5; its mockups are the look), built before any screen uses them so that one pattern looks the same
in every product (WB-1…WB-8). The page kinds, the dialog ladder and `DataTable` of wave 6 stay; the
work surface extends them rather than drawing its own. Every string is the caller's resolved text,
and every behaviour a test can hold lives in a module beside them: `lozenge.ts`, `steps.ts`,
`fold.ts`, `swipe.ts`, `density.ts`, `query.ts`.

* **`StateLozenge`** — one component for every vocabulary of states: the status categories, SLA,
  goal, health, agent, rule, release and sync. The tone and the glyph of a state are decided once
  in `lozenge.ts` (`LOZENGE_VOCABULARIES`); the word is the caller's and always drawn, so a state
  never rests on its colour (UX-7). A state keeps its tone in every form; its form says where it
  stands (`shape`):
  * the **lozenge** (`square`, the default): an edged chip with the state's glyph before the word,
    a neutral state without one. `bold` for the one state a screen must show first, `md` where it
    stands alone, and a `brand` tone for the reader's own work (*Mine*), which is no status.
    `hasChevron` draws a chevron after the word, inside its edge, where the lozenge is the face of
    a control that opens the choices (a row's or a card's state chip);
  * the **round form** (`round`): a pill without an edge and a dot of the tone in place of the
    glyph, for a parent's status at the head of its group (`GroupHead`, scene `#s5`). The scenes
    draw a dot there; the glyph is left out because the word beside the dot carries the state;
  * the **tag** (`tag`): mono capitals on the tone's surface, without an edge or the vocabulary's
    glyph, for what a setting or a product stands under or brings - *Always on*, *Standard set*,
    *2 changes*, *Locked by the plan*, *Not allowed*, *Needs nothing more*, *Also adds …* (scenes
    `#s4`, `#s10e`, `#s10f`, `#s10h`). A lock goes before the word where the mark names a hold,
    the caller's `icon`; the word carries the mark otherwise, and a reader hears it in its own
    case.

  `Badge` stays the system's vocabulary about itself.
* **`StatusButton`** — the status as a lozenge button in its category's tone. Pressed (or ↓), it
  opens "from *X* on" (E-23): every allowed step with its target lozenge and what it asks, the
  steps the reader may not take as rows with their reason (focusable, `aria-disabled`, never
  taken), how the done category is reached, and *View workflow* with where the workflow applies.
  Without a workflow it lists every status, the current one ticked (`menuitemradio`), the done one
  saying it completes the entry. Below `medium` the same rows open in a `Sheet`. Read only, it is
  the lozenge without a chevron and the reason beside it. `primaryStep` in `steps.ts` chooses the
  next step: the workflow's marked one if the reader may take it, otherwise the first allowed step
  forward, never a step back; `defaultSteps` makes every status reachable with *Done* as the next.
* **`StateMark`** — the one press of an entry's state control in a row and on a card: a small round
  mark in the checkbox's place on every level, before the column or status chip where there is
  one. Empty where one press completes, filled with a tick once done, an arrow where the press takes
  a step that does not complete the entry. Where it completes or reopens it is the APG Checkbox
  pattern (`role="checkbox"`, `aria-checked`), otherwise a button named by its step; the drawn
  mark stays small and its hit area reaches `layout.target` on a phone or with a coarse pointer.
  Not pressable now, its edge breaks and the reason is said at the mark. ↓ on it opens the chip's
  menu beside it; a mark alone in a list walks to the next row's mark instead.
* **`ObjectHead`** — one head for entry, ticket, inventory object, goal, release, agent and
  portfolio (WB-1): the breadcrumb and the tools (hidden on a phone, where the bar carries them), the
  key with its product's tile, the type lozenge and a meta line, an entry's level as its symbol
  before the title (`mark`, scene #s7; not read aloud), the title edited in place (the
  words or the pencil; Enter keeps, Escape gives the old title back, blur keeps), and the action
  bar — the status, the next step as the one primary, a second step the workflow offers (or
  *Reopen* with its arrow back once done; either step with its reason where it cannot be taken now), a
  divider, the person (an empty one said), the due date, **one** deadline chip (what is breached
  and the next deadline, ET-6), quiet facts and the end tools. On a phone the steps live in the
  status's sheet - where the status opens none now, as under a paused workflow, its step stays in
  the bar (`hasStepOnPhone`) - and the person is the avatar alone (WB-8). ↓ on a step opens the
  status's choices (`onopenstatus`), as ↓ on the status does.
* **`Property`** and **`PropertyRail`** — the rail of ET-1, `layout.rail` wide: sections products
  register (`RailSection`: a title, a product's tile, a count, folded or empty), the form's groups
  in the form's order. A head is a twist (`aria-expanded`); an empty section is one line with "+"
  that adds its first value (WB-3); *More fields* stays folded. A `Property` is a name and a value
  in two columns, an empty value said, a required one starred and named. Below `medium` the rail
  is *All properties (n)* opening a sheet, with up to three properties above it (§7).
* **`JumpMarks`** — the sections of an object with their counts (ET-2), sticking under
  `--page-sticky-top`; the mark in view is `aria-current="location"`, followed by an
  `IntersectionObserver`. A press scrolls to the section and moves focus there. Below `medium` they
  are one row that scrolls sideways and the switch between sections: the caller shows the chosen one.
* **`StepBar`** — a path an object walks, drawn as arrows in a row (IN-2): an inventory object's
  stage. The steps before the current one are done and carry a check, the current one is filled in
  the brand's primary and `aria-current="step"`, the later ones quiet - the glyph and the fill say
  it, not the colour alone. It shows where the object stands; changing it is the caller's act beside
  it. Right to left the arrows are mirrored; below `medium` the bar scrolls sideways with the
  current step in view.
* **`FoldingSection`** — a section of the main column with its heading, count and tools that folds
  itself (ET-3): text clamped to 3, 5, 8 or 12 of its own lines, measured, so a short text shows no
  *Show more*; a list cut to its first rows or its newest ones (`foldWindow`), never hiding a single
  row. Focus arriving inside the clamped text opens the fold, so it is never hidden (2.4.11). A
  list that is done in parts carries its `progress` (scene #s7): a short bar between the title and
  the count, which says the same in figures - *2 of 3* - and names the bar; the success accent once
  all are done, no bar over none.
* **`ProductBand`** — a product home's head (WB-2, WB-5): `PageHeader` with the product's tile
  (`ProductTile` `xl` through `product.<id>`) as its mark and the figures as its line, the first
  set bold. On a phone the tile is smaller, two figures stay, and the primary floats above the
  bottom bar as every page's does.
* **`Card`** — the one surface of a region or an item (the surfaces and levels, 1 and 1′):
  `bg.surface`, a `border.subtle` hairline, `r.lg`, no shadow, and pressed whole the hover of an
  item. `Widget` stands on it, and so does every tile beside one - a collection's card, *What
  happened* on the hub overview - so an overview never mixes two surfaces in either theme.
* **`Widget`** — one anatomy for Today and the overview (§6.1): tile, title, a quiet count, the one
  act as a button, the figure, a line, the content. With a figure it is a card of Today's strip;
  with content, a tile. While loading its place is held by lines (`aria-busy`). A widget whose
  module is off is not drawn (P-17).
* **`Composer`** — one input for comment, reply and internal note (ET-7): with `modes`, two tabs
  (*Reply to Hannah Albers | Internal note*, the arrows between them), who sees it beside them, the
  note yellow with a lock and the button saying *Save note*; attachments, snippets (also "/" at the
  start of a line) and the macros — a `Menu` whose items say what each does (`MenuItem.description`)
  — in its bar; Ctrl+↵ sends. The editor is the caller's slot (E-3); without one, a text field.
  Below `medium` it docks above the bottom bar. Refused, it says why instead of a field.
* **`QueryLine`** — the line of §6.11 as a shell: chips and text chips in one line (Q-2), a press on
  a chip gives its spelling back to edit, Backspace in an empty field takes the last chip back; a
  `combobox` with a `listbox` of suggestions — fields with kind and example, then a field's values
  with their counts (`suggest` in `query.ts`, Q-3); a count slot that answers while typing and an
  error at its chip with the spelling that fixes it (Q-4). It knows no grammar: the language
  (`QueryLanguage`: `parse`, `format`) and the `FieldCatalogue` are handed in, so the one parser on
  the server (Q-1) brings the dialect and the line never invents one. A chip shows the field's and
  the values' names in the reader's words, never a key; a negated chip says the reader's *not*
  before its values (`notLabel`: *Level · not · Log entry*), a minus only where no word is given.
* **`DataTable`**, extended for a collection (WB-4, `kind="work"`): the head in small capitals, groups
  with a `groupHead` (a status's lozenge), their count and a twist that folds them, "+ Entry in …"
  as each group's last row (`add`, opening the capture there, C-4), `density` comfortable or
  compact at `density.<mode>.row.height` — the device keeps the choice through `density.ts` —, the
  row act and ⋯ coming forward on hover and focus on a device that hovers. Below `medium` a `stack`
  snippet draws the stacked row — title, meta line, SLA bar —, and `swipe` lets a row be swiped:
  right takes its act, left opens its menu; the act also heads the row's menu, so no act needs the
  gesture (2.5.7). The row moves by token steps through `data-swipe`, never by a written length.

* **`WidgetStrip`**, **`PriorityMark`**, **`DeadlineBar`**, **`DeadlineList`**, **`DensitySwitch`** — the
  small parts the review of the foundation asked for, so a product never draws them itself: Today's
  cards sharing a row equally and swiping on a phone; a priority as glyph and word in tone; a
  deadline's bar with words (a paused clock with its mark, the track a hairline's colour so it shows
  on the dark surface); a ticket's deadlines by urgency with bar and due time, the kept line and
  *All deadlines as a table* (ET-6); *Comfortable | Compact* kept on the device, gone on a phone.

* **`TrustLine`**, **`PageOutline`** — the two blocks of a page in Knowledge that frame its reading
  (S-2, S-3): under the title who answers for the page, the verification as a `StateLozenge`
  (*verified until …* or *review due*, a button for a writer), the last change and the labels; beside
  the reading column (`layout.reading`, running text at `font.size.250` with the loose line height)
  the headings of levels 2 and 3, the one in view marked and followed while the page scrolls.

* **`FloatingToolbar`**, **`BlockHandle`**, **`BoxPopover`** — the tools of a page while writing (S-1): the bar above
  selected words, "+" with the handle at the start of a line, the handle's menu being the way
  that needs no dragging, and what "/" or "+" offers opened under that line. **`InsertList`** is
  that offer: a listbox in groups, each choice with its tile and one line of what it puts in; the
  arrows choose, Enter inserts, a letter jumps, Escape closes, and the keys' line says so. Opened
  by "/" the focus stays in the line and the editor hands it the keys; the words typed after "/"
  keep only the choices holding them in label or detail, marked, and with none left the list says so.
* **`LiveBlock`** — work living in a page (S-4): the product's tile, what it is, *Live* in words
  beside a mark and the way to the original over the live content. Neither is an element's overlay: both are anchored to a box (the
  selection, the line) through a phantom element `rectAnchor` lays over it inside the container
  (`anchor.ts`), so no call site measures where an overlay goes.

**Fixes after review (2026-11-13).** A `work` row is one line at the density's height: no cell
wraps, the title is cut with an ellipsis and shows its whole words on hover (`titleText`) and while
the row has focus; the head's rule is a hairline, the body 13 px; the act and ⋯ stand in the title's
cell, no column held for them. The leading checkbox selects (`isSelecting`), it never completes —
completing is the swipe and the menu. Where the pointer is coarse or the window a phone's, a row's
checkbox, ⋯, a group's twist and the composer's icons grow to `layout.target` (44 px). `QueryLine`
opens its suggestions in the top layer, never clipped; offers *+ Condition* and *+ Group (or)*; and
on a phone shows one strip with "+n" and the filters in a sheet. `Widget` titles break between
words only, and `figureTone` sets a lozenge with glyph and word beside a figure that warns. A
`Property` with `onedit` is an inline select. `SummaryCard` `lead="figure"` is a KPI; a product
home's KPIs stand in a `SummaryStrip` under its band - four in a row, two rows on a tablet, the two
the home names on a phone (§7). One figure size for a KPI and a `Widget`'s figure (`fs-450`); a
`Widget` with `href` is a way to its tool, its title the link over the whole tile, a chevron at the
head's end (scene hub). The
`ProductBand` sets a 32 px name over its figures, the menu after the primary. The head's action bar
is one type size; its deadline chip shows a clock until breached. `FoldingSection` clamps whole
lines. The `Composer` takes `format`, a formatting bar inside its frame, and grows with its text.
`FloatingBar` is the one floating surface - `FloatingToolbar`, a board's islands and its selection
bar - at `r-lg` on `bg-raised`.

* **`Dock`**, **`CanvasIsland`**, **`CanvasPane`** — a canvas's chrome, built from the design
  system's components, so the board styles only what it draws. `Dock` is the tools at the foot on
  `FloatingBar` and `Toolbar`: groups split by seams, one tab stop with the arrows inside, each
  tool its glyph over its key in mono, the pressed look `IconButton`'s tint and edge, a dot for a
  held tool, a corner mark for a fan or a tool's options, the tooltip giving way only while that
  fan is drawn (`isFanOpen`), a `tone` for the colour a pen draws in (a
  dot of `sp-100` at the top inline-end corner, ringed in `border.default`, at `opacity.marker`
  when see-through, its colour kept under forced colours); the key is never in the name but in `aria-keyshortcuts` and the tooltip, which names the
  tool, says in a few words what it does and shows the key (`Tooltip`'s `keys` and `detail`). Below
  `medium` the tools grow to `layout.target` and lose their keys. `CanvasIsland` is a group of
  controls in a corner of the canvas or at its top centre, named, placed by its corner and raised
  by the `raised` layer, never by a `z-index` at the call site. `CanvasPane` is the one pane beside
  the canvas: a complementary region named by its heading, the opening control's glyph before it,
  under the top islands, focus on the heading when it opens, `Escape` inside it closing it; not modal, because the canvas beside it
  stays live; below `medium` a sheet from the foot with its grabber. `SessionBar` is what runs in
  a canvas's session, a `CanvasIsland` at the top centre: its timer, vote and mode, each the caller's
  part with a seam between, level with the top islands or below them, on a phone across the width
  under them; where one row is wider than the `room` it is given, the parts stand one under another
  and a part wider still wraps its words. A `MenuItem` with a
  `shortcut` draws its keys at its end and names them in `aria-keyshortcuts`. `BarSeam` is the
  hairline between the groups of a raised strip; `FloatingBar`'s thumb target leaves it a hairline
  on a coarse pointer and below `medium`. A `Dock` narrower than its tools scrolls inside its bar,
  so the bar's shadow is never cut. `SwatchGroup` is a choice of one colour: a radio group of round
  swatches, each a 24 px target (`layout.target` on a coarse pointer) with its colour inside as
  `data-token`, its word under it, the chosen one ringed and ticked; its `look` is a fill's pale
  tone, a line's deep tone (`line`), that tone at `opacity.marker` (`marker`) or a board's paper of
  the colour (`board`, its *Default* the colour `canvas`, with air between the columns for the
  words), the tick readable on each. `HandleSet` is the box round
  what a canvas has chosen, drawn in its SVG at the screen's size: the outline, eight resize
  handles (`layout.handle`), the turn and the quick handles; handles are pointer marks, their
  keyboard way the caller's, and a locked choice draws the box dashed without them. `DrawnIcon` is
  an icon of the set inside such an SVG, centred on its group's origin, its side a length token
  written as the nested drawing's attributes, which take no size from a stylesheet.
  `FloatingToolbar` takes a `room`: the bar and its anchor lie in that element, are not raised to the
  top layer, and flip and shift inside it, so a canvas's bar never covers its islands or its dock;
  what does not fit the room's width folds, in order, under the `overflow` snippet's ⋯.
  `ContextMenu` is a menu opened at a point, not at a trigger - a right click, a long press or
  Shift+F10 on what has no element of its own, an object on a canvas: `Menu`'s keys and layers, a
  sheet from the foot on a phone, and, given a `room`, kept inside it, moved up and back and
  scrolled inside where it is taller. `IconButton`'s `count` is a mark at the glyph's end corner,
  not read out, since the button's name says it.
The status sheet's rows are 64 px with hairlines.

**The work surface's tokens.** `product.<id>.surface` and `.ink` for the eight products alias the
label pair `navigation.ts` gives each (plans orange, pages teal, whiteboards amber, desk magenta,
assets slate, time lime, goals green, agents violet): a component names the product, never its
colour (WB-2), and the contrast test measures each ink on its surface. A product without an alias
takes its row's label colour (Posts red, Insight blue); a product has that one colour on its row,
its card, its head band and every tile of it. `chart.categorical.1–7` are
a chart's series in a fixed order — indigo, sky, mint, amber, violet, raspberry, neutral —, the
light theme's from the darker steps and the dark theme's from the lighter, each at least 3:1
against every surface (1.4.11); beyond seven a chart groups the rest, and every chart has its table.
`layout.rail` (320 px) is the property rail, `layout.reading` (720 px) the measure of running text,
`layout.target` (44 px) the least hit area on a coarse pointer or a phone,
and `density.<mode>.row.height` a row of a calm table: 40 px comfortable, 32 px compact (the
concept's `density.row.compact`), 48 px spacious — inside each density mode, so the one
vocabulary every mode declares holds.

---

## 5. Naming in code

```
Token in JSON:      area.role.step         accent.primary-hover, label.teal.fg
CSS variable:       --area-role-step       --accent-primary-hover
TS export:          nested camelCase       tokens.accent.primaryHover
Go constant:        LabelToken<Name>       LabelTokenTeal
Component file:     PascalCase             TaskRow, BucketColumn
Prop:               camelCase, question for booleans  size, tone, isDisabled, hasIcon
```

Script takes the custom-property reference from `tokens.ts` (`var(--accent-primary)`), never the
resolved literal.

States (`hover`, `pressed`, `focus`, `disabled`) are CSS states, never variants.

**`size` and density are two questions.** `size` is how prominent one control is beside another — a
prop, decided per control. Density is how much air a region carries — `data-density` on an ancestor,
the way `data-theme` travels. Three steps: `compact`, `comfortable` (the default, set in `:root`) and
`spacious` — a 48 px control and a wider row, set on the frame below `medium` and wherever the
pointer is coarse (§11.9). The two multiply: `sm` in a compact region is the tightest control the
tokens allow, and it is still 24 px, WCAG 2.2 SC 2.5.8's floor. The token test fails any step
below it.

**One control height in a row.** Input, select, search field, segmented control and button share
the height of their `size` — `density.<mode>.control.md.min` or `control.sm.min` — so controls that
stand in one row take one size: a form `md`, a toolbar or a table cell `sm`. A button beside a field
takes the field's size (`apps/webapp/src/lib/coherence.test.ts` fails a row that mixes them).

---

## 6. The six rules

1. **Depth carries meaning.** Separation comes from space, a heading and a hairline first; a
   container only where an object stands on its own, never a container in a container (the
   surfaces and levels below). **No shadow without movement or an overlay**: `elevation.raised`
   for what moves and for at most one focal card per screen, the overlay shadow for dialogs, sheets
   and menus. A region differs from the canvas by at least 1.18:1, and the one primary action of a
   page may carry the accent's glow (decision #1624). The
   frame — app bar, navigation column, bottom bar — is a plane of `bg.surface` above the content's
   `bg.canvas`, separated by hairlines, with no elevation.
2. **Only overlays blur.** Never more than one glass surface visible at a time. `backdrop-filter`
   always needs an opaque fallback that does not shift layout.
3. **Colour never stands alone.** A **status** is the standing state of a thing shown beside it —
   health, connection, over a limit, open, trashed, broken, needs attention, done, checked,
   invalid. It is drawn as a tinted surface with text or an icon: `Badge` where it is a word, the
   tone's `surface` (or its `accent` as a fill) under it where it is a row, a mark or a block. A
   sentence about an act just refused is not a status; it is text in `text.danger` on `color`.
   `build/lint-status.js` holds both, by token rather than by class name, in the design system's
   test and in both clients' `pnpm lint`. A status has a subtle and a bold form (`Badge`'s
   `emphasis`, subtle by default); bold is for the one status on a screen that must be seen first,
   and a screen with several has misread it.
4. **Everything grows by 40 %.** German, Finnish and Russian break any layout measured against
   English. No fixed widths outside genuine exceptions.
5. **Focus is always visible.** 2 px ring, 2 px offset, `--focus-ring`; a control with a border of
   its own — a text field, a select, a search field, a checkbox, a radio, a switch's track, a
   segment of a segmented control and a filter chip — instead turns that border into the 2 px focus colour, the edge
   the person sees, with no ring a gap outside it (the owner's word, feedback round 1; the switch,
   feedback round 2). A ticked box, a chosen radio or a switch that is on, whose border is already
   the accent, shows a ring of the surface inside its fill as well. Each of
   them also carries a transparent outline, which draws nothing until forced colours paint it.
   A box's and a radio's focus is drawn by its picture, `CheckMark` or `RadioMark`, from the
   control that hosts it (§4, one picture per mark); `test/conventions.test.js` holds both
   pictures to this rule.
   The app is fully operable by keyboard. A box sized in percent is `border-box`, and a scroll container keeps a gutter no
   narrower than the focus ring, or the container cuts the ring.
6. **Motion only in `opacity` and `transform`.** Layout is never animated. A component animates
   through a `motion.<role>` token — a duration paired with an easing — never a primitive. The roles
   are `state`, `pending`, `attach`, `entrance`, `exit`, `emphasis`, `reorder`, `reveal` and
   `celebration`; `attach`
   (arriving against the pointer, a tooltip) and `entrance` (arriving away from it, a dialog) are
   different roles. `--dur-instant` stays a primitive: the floor is the *absence* of movement. Under
   reduced motion the completion celebration reduces to a colour change and the acknowledgement is
   never absent. Component CSS honours `[data-motion="reduced"]` alongside
   `prefers-reduced-motion` ([ADR-0037](../adr/ADR-0037-component-workbench.md)); in the web app
   `apps/webapp/src/lib/motion.ts` is the one module that sets `data-motion`, and the choice is the
   device's (§11.10). A list's movement goes through `packages/design-system/src/motion.ts`
   ([user-experience.md §6](../architecture/user-experience.md#6-motion-and-liveliness)): a row
   arrives (`arrive` on `ListRow`, `arrivals` on `Table`'s body and `BucketColumn`'s cards; the
   first eight of one arrival a `--dur-stagger` apart), a keyed card travels to its new place
   (`animate:flip`), an opened section's content is revealed; each reads its role's custom
   properties at run time and does nothing under reduced motion.
   A sound's lengths are `sound.*` tokens beside the motion roles (`--sound-tone-duration`,
   `--sound-tone-gap`), read at run time by the one caller that makes a sound, the whiteboard's
   timer; a sound is made in the browser, never loaded from a file.

**The surfaces and levels** (page-system §4.2, PS-16). Two levels of containment at most in the
content: the canvas and one region.

| Level | Tokens | What sits on it | Never |
|---|---|---|---|
| 0 Canvas | `bg.canvas` | the page: head, strip, filter bar, headings, the regions | a shadow |
| 1 Region | `bg.surface`, a `border.subtle` hairline, `r.lg`, no shadow | one per thing the page is about: a table, a settings section's rows, a block list, a form on a page | a region in a region; raised cards inside |
| 1′ Item | as a region; hover `bg.surface-hover` and `border.default` | items picked from (templates, hubs), directly on the canvas | a form, scrolling inside |
| 2 Raised | `bg.raised` + `elevation.raised` | only what moves (a board's card) and at most one focal card | grouping |
| 3 Overlay | `bg.raised` + the overlay shadow, `bg.scrim` behind a dialog | dialogs, sheets, menus, popovers | a second dialog over the first, except *Discard changes?* |
| Sunken | `bg.surface-sunken` | a backdrop inside level 0 or 1: a board's column, a code sample, a group row | on raised or overlay |
| Stage | `stage.surface`, its rail `stage.raised`, its buttons and tiles `stage.control`, ink `stage.ink`/`stage.ink-subtle`; the same in both modes | the file viewer's room: the file is what is lit | anywhere but the viewer |

Inside a region, rows are parted by hairlines and groups by a quiet uppercase label, never by a
nested box. A table's filter bar stands on the canvas above it and its foot (the count, *Show
more*, rows per page) inside it; a settings section's heading on the canvas above its region; a
grid of items on the canvas, never inside a section — so a catalogue is a page of its own, never
a section of another. One accent per screen draws the eye: the head's primary (rule 1). The
elevation ladder is therefore canvas → region → raised → overlay, each step with one job; the
gates `apps/webapp/build/pagekinds.test.js` and `dialogs.test.js` hold the region and overlay
rows on every routed view and dialog.

**The layering scale.** `primitive.layer` is the only source of a `z-index`: `base` · `raised` ·
`sticky` · `overlay` · `dialog` · `popover` · `tooltip` · `toast`, ten apart so a component may sit
one above its own layer. A number at a call site is the failure this prevents.

**The see-throughs.** `primitive.opacity` holds the see-throughs of the board's pen marks and
background: `marker` (a marker's line), `pattern` (a board's background) and `erasing` (a stroke
the eraser holds), `--opacity-*` in CSS. A picture drawn outside the page, an exported board, reads them resolved
from `opacityValues` in `tokens.ts`.

**The board's tokens.** The semantic group `board` holds what a whiteboard draws besides its
objects' own colours. `board.picture-plate` (`--board-picture-plate`) is the plate behind a
see-through picture that would vanish on the board a person sees: `neutral.875` in light,
`neutral.100` in dark, the other light's tone. The contrast test gives it the role
`picture-plate`: no text stands on it, and it holds 3:1 against the board's bases.
`board.paper.amber`, `.blue`, `.green` and `.violet` (`--board-paper-*`) are a board's colours: the
100 step of `amber`, `sky`, `mint` and `violet` in light, their 1000 step in dark; a board's
*Default* is `bg.canvas` and has no token. Each paper has the role `surface`, and the board's bases
are `bg.canvas` and the four papers. Ink (`text.primary`) and the ten pens (the labels' `fg`) hold
4.5:1 on every base in both modes, and the words on a note (`text.primary`) 4.5:1 on each label's
`bg`. An export reads the plate and the papers resolved from `values` in `tokens.ts`.

**Overlays are positioned by CSS** ([ADR-0039](../adr/ADR-0039-overlay-positioning.md)): anchor
positioning (`anchor-name`, `position-area`, `position-try-fallbacks`) through `src/anchor.ts`
alone. No component measures anything, no positioning library, no offset as an inline style. Every
engine on the support row ([`support-matrix.md`](../architecture/support-matrix.md) §5) has anchor
positioning, which the `engines` job proves, so there is no JavaScript fallback. **One exception:**
a surface with a tip — the reason bubble, `Tooltip`, `HelpTip` — is placed by measurement in
`anchor.ts` (`placeWithTip`, [ADR-0116](../adr/ADR-0116-a-surface-with-a-tip-is-placed-by-measurement.md)),
because its tip must know the side it took and the surface may come nearer the window's edge only
so far as the tip needs (§4, "Where a bubble stands"), which CSS cannot say. It too writes into the
constructed stylesheet, never an inline style, and no component measures for it. An overlay
flips to the side with room; where neither side holds it — a long menu at the foot of a phone's
screen — it takes the larger side, shrinks to it and scrolls inside, and never runs past the
viewport. Where the browser has it, an anchored overlay is raised into the **top layer**, so no
transformed, filtered or `contain` ancestor clips it; the scale still decides for everything in the
flow.

**A scroll shade** says that a scrolling surface goes on: a menu, a sheet, a popover, a dialog's
body, a drawer, a pick list. `scrollEdges` (`src/scrollEdges.ts` and `.css`) marks the frame
around the scroller, and a shade shows only at an edge with more beyond it — the start, the end,
both or none, never on a list that does not scroll. It lies over the rows, so a hovered row does not
cover it, and takes the frame's corners, so it never stands past the surface's rounding. A sheet's
body frame reaches the sheet's sides, so its shade runs edge to edge instead of ending at the
padding. Its colours
are `bg.scroll-shade-edge` and `bg.scroll-shade-ease`, `bg.scrim`'s faint at the edge and eased
out, so it darkens the surface in both themes; a tint of the text colour would lighten a dark
surface into a bar. The dark theme takes a larger share of the scrim, so the shade darkens a dark
surface's edge by about as much as a light one's. `Table` keeps its own fade.

**One scrollbar** serves every scrolling surface — the page, a menu, a popover, a dialog, a sheet, a
list, a table — written once in `scrollbar.css`, with no attribute at the place. Its hit zone is
`layout.nav.scrollbar`; the thumb inside it is round, inset by `sp-025` from either edge and by
`sp-100` from either end, so it stays inside a surface's rounded corners and runs under the scroll
shade, which takes no pointer. The track is not drawn. The thumb is faint at rest — `border.default`
at 45 % — and `border.default` itself while its surface is hovered, holds focus or scrolls
(`data-scrolling`, for `dur-intent` after the last scroll). The page is hovered and holds the focus
nearly always, so its thumb turns full only while it scrolls. Under the pointer the thumb widens and
takes `border.strong`. The page and every overlay's scroll box keep the bar's room before they scroll
(`scrollbar-gutter: var(--scrollbar-gutter)`), so nothing shifts once they do. Only the box that
scrolls keeps it: a sized dialog, a sheet and a drawer from the bottom keep it on their body, not
on their panel as well. The page scrolls
always: measured in this app, Chromium kept no gutter for the root before the page scrolled,
though a bare page keeps it; the cause is not found. A surface that hides its bar — a
strip of tabs, `scrollbar-width: none` — still does. Chromium and WebKit draw the pseudo-elements;
Firefox takes `scrollbar-width: thin` and `scrollbar-color`, which are written only where the
pseudo-elements do not exist, because Chromium ignores them once either is set. A system that
overlays its scrollbars — macOS with a trackpad, a phone — keeps its own: `watchScrollbars` in each
client's entry asks a box that always scrolls whether its bar takes room, and sets
`data-scrollbars="overlay"` on the root where it does not; then none of this applies. It asks
again when the window is resized, shown or focused, so switching the system between overlay and
classic bars applies without a reload. Forced colours
keep the system's bar too. Each theme block of the tokens sets `color-scheme` to its mode, so what
the browser draws itself — an overlay bar, a native control's parts — is drawn for a dark page in
the dark theme. `apps/webapp/e2e/scrollbar.test.mjs` walks it with classic scrollbars
shown.

What paints over what and what `Escape` reaches are **different lists**. A tooltip paints above a
dialog and is not in the register: it closes on the `Escape` pressed while it shows (WCAG 1.4.13)
and leaves every other one to the dialog; a popover opened from inside a dialog closes first,
whatever the opening order. `src/layers.ts` holds that second order as one register for every component.

**The five widths.** `primitive.breakpoint` carries five steps, each described in `tokens.json`:

| Width | Navigation | Content | Detail |
|---|---|---|---|
| `compact` 0–599 | the Browse stack and the `BottomBar` (§11.3); a section's `NavDrawer` from ☰ | one column, `density.spacious` | its own page |
| `medium` 600–904 | `NavDrawer` | one column | its own page |
| `expanded` 905–1239 | `SideNav` pinned, collapsible to a rail | one column | its own page |
| `large` 1240–1599 | `SideNav` pinned | the list | `DetailPane` beside it |
| `xlarge` ≥ 1600 | as `large` | capped at `layout.content.max`, centred | as `large` |

Width is not platform. A media query written from the token decides whether a bar or a drawer
appears, never `src/lib/platform/`; the desktop shell dragged to 500 px behaves like a phone, and
the phone shell is the web app's phone layout.

---

## 7. Rewarding interactions

Completing work that matters is acknowledged through moments and through progress a person can
see — never through points. **Points, experience, levels, badges for activity, streaks that break,
and leaderboards are excluded**: a task tool that pays out tokens trains people to farm them
(decision #1623). What is allowed is bounded to outcomes, below under *What stays visible*.

The moments and their slots are called **"celebration"** everywhere — documentation, code, tokens —
never "reward": a celebration marks a moment and hands over nothing.

### The guardrails

Modern, vivid and rewarding — indigo, raspberry, mint, amber and sky on clear surfaces
(decision #1624) — with the calm of a tool people work in all day:

* **Sparing and short.** A celebration is the exception that proves the calm default.
* **On by default, and each user can switch it off.** One preference for all tiers: the account's
  `celebrations` preference (`AccountPreferences`), not the device's. Off mounts no component.
* **Reduced motion reduces automatically** to rule 6's colour change; the acknowledgement stays.
* **Never blocking.** No celebration delays input, navigation, or the next completion.
* **Never on trivial actions.** Opening a menu is not a moment.

### The three tiers

The WorkItem hierarchy, not a heuristic, says what is special.

| Tier | Trigger | Character |
|---|---|---|
| **1 — always, subtle** | Every completion | A micro-animation, part of the normal motion system. No trigger logic |
| **2 — structural, medium** | A completion completes the next level up: every sibling under the parent is now complete | Deterministic, read directly off the domain model |
| **3 — rare, the big moment** | A collection or a hub with nothing open left; the last entry due today completed; the **first-ever completion** — any completion while the account's `onboarding_completed_at` is null, or the first after the tour led to creating one in this tab (§8) | At most **one tier-3 celebration per day**. A second qualifying event on the same day falls back to tier 2 |

### What stays visible

A celebration passes; what a person achieved stays on the page, bounded by what the collection
says counts ([UC-WRK-29](../usecases/work/UC-WRK-29-see-what-counts.md)):

* **Progress** — a ring or bar, only where a collection's entries have an end; a list never shows a
  percentage.
* **Rhythm** — the days of this week on which something was completed; it never resets to zero,
  never names a missed day, and weekends and absences cost nothing.
* **Milestones** — a collection or hub with nothing open records the moment with its date on it:
  the server records it at the completion that left nothing open, and the head of the collection
  or hub says "Everything done on" that day. It stays when entries are added afterwards.
* **Kudos** — one person's acknowledgement of another's completed entry, seen by the one who
  completed it; never counted per person. The entry's page offers one toggle to everybody else,
  and names the givers - never their number - to the one who completed it (domain-model.md §3.5).

**Figures about one person are that person's.** No administrator, auditor or report sees them, and
a team's figures count the collection, not people: per-person figures in a company are performance
monitoring. The `celebrations` preference switches the moments, the milestones and the kudos off
together; the collection's figure — progress, rhythm, what is open or due — stays, because it is
what counts in the collection, not a celebration (UC-WRK-29 check 7). The server counts a figure on
the collection's read and the client draws it (domain-model.md §2).

### Celebration slots, not fixed animations

**One slot per tier**, with guardrails as tokens under the `celebration` motion role: a duration per
tier (tier 1 the role's pair, tiers 2 and 3 longer and still short) and the slot's limits, `area`
and `travel`. Which animation fills a slot is an interchangeable asset.

### Triggering

Evaluated **client-side**, from the completion just performed and the entries the local copy holds;
nothing is added to the backend. The tier is a table over hierarchies in
`apps/webapp/src/lib/celebration.ts` — nothing heuristic, nothing random.

The daily cap lives in the local copy's metadata, so it is **per device**: two browsers can show two
tier-3 moments in a day. Accepted, because moving it to the account would cost a preference field
for no observed need.

A `celebrate` action for the automation rule engine
([ADR-0009](../adr/ADR-0009-automation-rules-cel.md)) would be a decision of its own.

### Rejected alternatives

Not triggers: **randomness** (arbitrary, invites toggling tasks to roll the dice);
**overdue thresholds** (negative framing, rewards procrastination, misses undated tasks); and
**behavioural heuristics or scoring of any kind**, which would be a new decision with its own ADR.

---

## 8. The onboarding tour

A **guided click-through on the real interface** — coach marks, a spotlight on actual elements —
gives one short, plain piece of information per feature. Never a slide show of screenshots.

* **It never starts by itself** (levels concept §7.8: nothing before the first entry). Today's
  first steps offer *Take a short tour* while the account's `onboarding_completed_at` is null, and
  *Take the tour again* in *Help and shortcuts* (§11.4) starts it at any time; both clear the
  field. Finishing or skipping writes it. The field is the account's (`AccountPreferences`): having
  been shown the product is a fact about the person. An address opened by link, bookmark or mail
  keeps its screen.
* **Skippable at every step.** Progress in this tab is kept in `sessionStorage` and dies with it.
* **The last step is the first celebration.** The tour ends by leading the user to create and
  complete a first task, which fires the tier-3 onboarding moment (§7). Reaching the end writes
  the field already - a dialog closed without an entry does not bring the tour back on the next
  sign-in - and the tab remembers that the next completion is still the first. Any completion
  while `onboarding_completed_at` is null also ends the tour.
* The design system defines the **pattern** (`Tour`, `CoachMark`, §4): presentation (spotlight,
  glass overlay per rule 2), tone ([`voice-and-tone.md`](./voice-and-tone.md), no exclamation marks)
  and interaction (next, back, skip, keyboard, visible focus). The steps are the client's, in
  `apps/webapp/src/lib/tour.ts`, anchored by `data-tour` attributes. Where a product is on, the
  second step, *Your products live here*, points at the products band's first row (user-experience.md
  §3.4). The tour and the starter never open together (user-experience.md §3.1).
* **A product's tour** is three steps on the same pattern - where to create, where to find it,
  where to configure it -, in `apps/webapp/src/lib/product/producttour.ts`. The first visit of a
  product's home opens it at its first step, once per person: the products seen are the account's
  `products_seen`, written when the tour ends, walked or skipped. *Help* and the product's first
  empty state offer it again (user-experience.md §3.4).

---

## 9. Still missing

- **Logo and wordmark** — fixed provisionally (decision #1630): an open outline (the hub) around
  a plane (the collection) and a core (the task), with a spark at the outline's end (the moment of
  completion); the wordmark is IBM Plex Sans Condensed 700 in lower case. A trademark search and a
  graphic refinement precede its final release. The mark is never a symbol of a level: levels are
  presets a collection changes, and a fixed symbol would claim what the settings may no longer be.
  **Built provisionally** as `Logo` (§4, wave 5): the geometry lives in
  `packages/design-system/src/mark.ts`, the reduced form below 24 pixels (`sm`) has a heavier
  outline, no core and a larger spark. Each part draws a semantic token — outline `brand.outline`
  (indigo), plane `brand.plane` (raspberry), core `brand.core` and spark `brand.spark` (amber);
  the outline holds 3:1 against every surface. The build generates the tab icon
  (`dist/mark/favicon.svg`, the reduced mark, light and dark by the system's scheme) and the
  installed apps' icon source (`dist/mark/app-icon.svg`, the full mark at 72 % on a `brand.tile`
  square with a white outline, one form for light and dark launchers).
- **The system conventions of the installed clients** — the back gesture and swipe as history, the
  share sheet, the keyboard's accessory row, the status bar's colour, and the administration row as
  [ADR-0032](../adr/ADR-0032-client-capability-matrix.md)'s affordance in a build that excludes the
  routes. All other platform adaptation is the web app's layout by width (§6, §11), which the shells
  render as it is.

The first two are tracked in [roadmap.md](../roadmap.md).

---

## 10. Accessibility

The accessibility half of the binding client requirements, which
[`data-protection.md`](../architecture/data-protection.md) §7 points at; the localisation half is
[`i18n-l10n.md` §6](../architecture/i18n-l10n.md#6-text-direction-and-presentation). The European
Accessibility Act lands here.

**The bar is WCAG 2.2 level AA**, for the web app and the shells that render it. Each criterion
below names its proof: a rule above, or a walk filed in `docs/evidence/`.

| Criterion | What the product commits to | Proved by |
|---|---|---|
| 1.1.1 Non-text content | Every `Icon` carries a name or is marked decorative; an uploaded image carries the description its uploader gave | The `Icon` contract (§12); the stories; every icon on every route read from the tree ([A11Y-2026-09-16.md](../archive/evidence/A11Y-2026-09-16.md)) |
| 1.3.1 Info and relationships | Structure is markup: headings, lists, tables, labels bound to controls, `VisuallyHidden` where a name is not on screen | The tab-order walk; the tree of every route; the residue test (one `h1` per screen). The reader pass is still owed ([A11Y-2026-09-16.md](../archive/evidence/A11Y-2026-09-16.md)) |
| 1.4.1 Use of colour | Colour never stands alone — rule 3 | Rule 3, reviewed per story |
| 1.4.3 / 1.4.11 Contrast | Text 4.5:1, controls and the focus ring 3:1, both modes, every surface | `test/contrast.test.js` (§1) |
| 1.4.4 Resize text | 200 % through page zoom without loss (§3) | The zoom axis, repeated before `1.0.0` |
| 1.4.10 Reflow | 320 CSS px without horizontal scrolling for content that does not require it | The workbench's five breakpoints |
| 1.4.12 Text spacing | Nothing breaks when spacing is widened | Every route walked with the text-spacing bookmarklet |
| 2.1.1 / 2.1.2 Keyboard | Everything operable by keyboard, no trap; `Dialog` traps focus and returns it | Rule 5; `layers.ts` (§6); every route by `Tab` ([A11Y-keyboard-2026-09-16.md](../archive/evidence/A11Y-keyboard-2026-09-16.md)) |
| 2.4.1 Bypass blocks | The frame's first stop is a skip link to `<main>`; every route renders exactly one `<main>` and one `h1` | The residue test; the keyboard walk |
| 2.4.3 Focus order | DOM order is the sensible order; focus never falls to `body` after a write, an inline edit or a card changing column | Every route walked; `SyncEngine` keeps a `ready` state through a reload, and `focusFirst()` |
| 2.4.7 / 2.4.11 Focus visible, not obscured | 2 px ring, 2 px offset, `--focus-ring`; a bordered control's own border in the focus colour instead, with a transparent outline for forced colours (rule 5); never hidden by a sticky region - a board's sticky heads keep their height free above a focused card | Rule 5; the layering scale (§6); every stop walked |
| 2.5.7 Dragging movements | Every drag has a keyboard or button alternative | The row's menu, the card's menu, the collection's toolbar — announced, focus kept (§11.9) |
| 2.5.8 Target size | 24 × 24 CSS px minimum in every density | `density` (§5) and its token test. **One exception**: a `Timeline` bar's end handles are one column wide — 24, 8, 4, 2 or 1 px at the day, week, month, quarter and year scales. This rests on SC 2.5.8's **Equivalent** clause: the row's title opens the entry, where `DueDateControl` sets both dates at full size |
| 2.3.3 Animation from interactions | Reduced motion from the media query and from the product's own switch on *On this device* | Rule 6; `[data-motion="reduced"]`; `lib/motion.ts` |
| 3.1.1 / 3.1.2 Language of page and parts | `lang` on the root from the negotiated locale; `lang` on an entry in another language (`content_language`) | [`i18n-l10n.md`](../architecture/i18n-l10n.md) §6; the tree (`h1[lang=pt-BR]`) |
| 3.2.6 Consistent help | Help is in one place on every screen: the frame's help (`HelpDialog`, the tour beside it), never moved or dropped by a screen | The frame (§11), which every signed-in route renders inside |
| 3.2.1 / 3.2.2 On focus, on input | Nothing navigates or submits on focus or on a change alone | No `onfocus` handler in either client tree, no `onchange` that navigates |
| 3.3.1 / 3.3.3 Error identification and suggestion | A refusal names the field and what would be accepted — the problem document's `fields[]`, rendered from codes; a form's refusal is an alert. **A refused password gets no banner**: the field is `aria-invalid`, the rules list names each rule broken, the live region announces the count once | The problem-details rendering; the tree of every route |
| 3.3.7 Redundant entry | Nothing asks twice for what the flow already has; a second proof for a second privileged action is the security exception (one grant, one action) | Reviewed per flow |
| 3.3.8 Accessible authentication | No cognitive test at sign-in; the TOTP code may be pasted. **A new password is typed once**, in one field with the eye | The sign-in, step-up and password surfaces |
| 4.1.2 Name, role, value | Every control exposes a name, a role and a state — native elements first, ARIA only where nothing native exists | The tab-order walk; every control named in the tree; the reader pass is still owed |
| 4.1.3 Status messages | An unfocused change is announced — a save, a job ending, a proposal arriving, the health report, a bulk count — through the frame's one live region; a refusal beside its form is an alert | Every write in `lib/data/` audited; `announce.svelte.ts` |

**Two walks, filed as evidence** and repeated before `1.0.0`: a screen-reader pass with VoiceOver
(macOS and iOS), NVDA (Windows) and Orca (GNOME) through every route in the capability manifest, as
`docs/evidence/A11Y-<date>.md`; and a keyboard walk of every route as a whole.

**The accessibility statement.** As the European Accessibility Act expects of a product made available in the EU after 28 June 2025: a public statement
naming the standard (EN 301 549, carrying WCAG 2.2 AA), the conformance status, the known exceptions
with reasons and dates, a way to report a barrier, and the date of the last assessment. Published on
the website, reachable from the application, unversioned, and updated with every assessment.

**Where the application offers it.** *About Hubtask* (`/installation`) while there is a session.
Before one — sign-in, an invitation, a consent — the foot carries the **operator's** links, the
accessibility statement among them, only where the operator set one
([UC-ID-18](../usecases/identity/UC-ID-18-show-the-legal-information-before-sign-in.md) checks 4 and
5): the project's statement never stands in for the operator's. It is **not** a footer on every
screen. The operator sets it on *Installation → Defaults* (`legal.accessibility_url`); an
installation in multi mode that set none is named in the health report
(`config.accessibility_statement_missing`, info), a private installation never.

**What is deliberately not promised.** Level AAA anywhere; sign language or audio description (the
product has no video); a conformance claim for a third-party client.

### 10.1 The EN 301 549 v4.1.1 programme

EN 301 549 v4.1.1 (published 2026-09, carrying WCAG 2.2 AA, its citation as the harmonised standard
expected for 2026-12) is the standard the accessibility statement names; the table above is its
clause 9. The programme is how the rest is kept, clause by clause:

| Clause | What it asks of Hubtask | How it is kept |
|---|---|---|
| 4 Functional performance | Usable without vision, with limited vision, without perception of colour, without hearing, with limited manipulation, with limited cognition | Follows from clauses 9 and 11; the screen-reader pass and the keyboard walk test it as a whole |
| 5 Generic | Closed functionality none (the clients are open web content); accessibility features activated without help (5.2); no biometric as the only way in (5.3: Hubtask reads no biometric; a passkey is unlocked by whatever the device offers, a PIN among it) | [identity.md](../architecture/identity.md) §23; the sign-in surfaces |
| 9 Web | WCAG 2.2 AA, the table above | The proofs named in each row |
| 10 Non-web documents | The documents the product produces for a person - exports, the calendar feed, mails - carry structure (headings, table headers, a language) | The export and mail templates; reviewed per format |
| 11 Software | The desktop and mobile shells render the web app and add only the platform's own chrome; 11.5 platform accessibility services are the web view's, 11.6 user preferences (contrast, text size, reduced motion) are honoured from the platform | The shells inherit clause 9; a shell's own control is a row here when one is added |
| 12 Documentation and support | The documentation lists the accessibility features and how to use them; support channels reachable without a single sense | The documentation site; `SECURITY.md` and the issue tracker are text channels |

**The cadence.** Each release that changes a screen keeps its proofs green; before each major and at
least once a year, the two walks are repeated and filed, and the **Accessibility Conformance Report**
(the EN 301 549 edition of the VPAT form) is written from this table as `docs/evidence/ACR-<date>.md`
- every clause and criterion with *Supports*, *Partially supports* or *Does not support* and the
reason, an exception carrying its date. The statement (above) is updated from the newest report;
a regression found between two reports is a defect with the criterion's number in its title.

---

## 11. The shell and navigation

The frame every page of the web app is drawn in: the app bar, the navigation, the page head and the
detail pane (wave 5, §4), drawn from the five widths (§6). Reasons:
[ADR-0061](../adr/ADR-0061-page-anatomy-and-the-shell.md),
[ADR-0063](../adr/ADR-0063-navigation-and-the-working-surface.md),
[ADR-0065](../adr/ADR-0065-the-second-walk-of-the-shell.md),
[ADR-0066](../adr/ADR-0066-search-is-one-question.md). Three constraints bound it:

* **Parity across clients** ([ADR-0032](../adr/ADR-0032-client-capability-matrix.md)). A narrow
  layout may move a control, never remove one.
* **One bundle in every shell** ([ADR-0031](../adr/ADR-0031-tauri-app-shell.md),
  [ADR-0033](../adr/ADR-0033-shared-client-architecture.md)). What the web app draws is what an installed app
  shows; there is no second frame for narrow widths.
* **Width is not platform** (§6). Width and the pointer decide; `src/lib/platform/` never does.

### 11.1 The anatomy of a page

* **Regions.** The app bar (§11.2); the navigation as a column, a drawer or a bottom bar by width
  (§11.3); the content; from `large` up the detail pane (§11.8). The frame is `bg.surface` above the
  content's `bg.canvas` (rule 1).
* **One `<main>`, one `h1`, a skip link** to `<main>` as the frame's first tab stop.
* **Every screen is one page kind** (page-system PS-1, [ADR-0101](../adr/ADR-0101-one-page-system.md)):
  its root carries exactly one `data-page-kind`, and the kind fixes which compositions sit in
  which slot (wave 6, §4). `ListPage` — objects to find and act on: head, at most one strip of
  sibling lists, `FilterBar`, `DataTable` or `ResourceGrid`, the foot. `RecordPage` — one
  administered object: `RecordHead`, its own lists as regions each with its *Add*, its facts,
  `DangerZone`. `SettingsLayout` (`settings`) — values that configure a place: `SectionNav`, one
  `SettingsSection` at its address, `SaveBar`. `EditorPage` — a composite object built from
  blocks (workflows, types and forms, views, classes): the object list, the object's
  `BlockList`s, the draft bar. `OverviewPage` — what needs a look: `SummaryCard`s in a `Grid`,
  at most one raised focal card. `LogPage` — what happened: a `ListPage` with the time range first
  and rows grouped by day. `CreatePage` — creating something larger than a dialog, at the
  content's full width; `isFilled` takes the region a filled page gets, the head edge to edge over
  a hairline and two panes beneath it that scroll on their own (*Create hub*, ADR-0111); below
`medium` it is the phone's whole screen - ✕ and the title in one bar, the primary across the width
in a bar at the foot, above the safe area and the on-screen keyboard - and the frame draws neither
of its own bars beside it (`page.takeScreen`). `WorkPage` and `DetailPage` — the work surfaces and one object read and
  edited in place, as built. `StandalonePage` — outside the frame (`card`, `public`). Every kind
  works at the five widths with the same functions; only what is visible at once changes
  (PS-18). The content has two levels of containment at most, the canvas and one region (§6).
* **Every screen carries `PageHeader`**: the trail, the title, one primary action, at most two
  secondary ones, the rest in its menu. **The head is about the place; a toolbar under it is about
  what the place holds.** On a collection the head carries its people and its own menu (*Settings…*
  is its first item; no ⚙ beside it), and no add: the bar's *Capture* and the list's own add at its end (a column's at its
  foot, in the brand ink, outlined on hover) are the ways in. The toolbar under it carries the
  layouts as segments at the start and *Filter*, *Sort*, *Views* and *Select* at the end, and stays
  under the bar while the list scrolls. On a hub the collections are cards, and a dashed card at
  their end creates one. On `compact` the toolbar keeps the layouts and one *Filter*, whose sheet
  holds the views and selecting.
* **On `compact` the bar carries the title and the page menu.** Every screen with an `h1` hands its
  title to the bar (`page.entitle`, `apps/webapp/src/lib/frame/page.svelte.ts`), and `PageHeader`
  hands its folded menu into the bar's menu slot. The `h1` stays in the content for the reader, not
  drawn twice. The frame never derives titles from routes.
* **A notice about the page** — a refused write, a check's findings — is drawn by `PageHeader`. **If
  it would say the same on every screen, it belongs to the bar** (§11.6) — the reader's emergency
  notices too, after the dialog that told them once.
* **Width of content.** The reading measure belongs to running text, and `app.css` gives it every
  paragraph. A form keeps a column wide enough for its fields. A table, a list of rows, a matrix and
  a card take the region.
* **A page that fills the region** (`page.fill()`) takes the content region whole, width and height,
  and draws its own edges: what scrolls inside it scrolls on its own, the page does not. The
  automation rule editor is one and draws no border. No filled page is bounded in a window less
  high than `medium`'s width or narrower than `expanded`: there the page scrolls, its head with it,
  so nothing above the canvas is cut off (WCAG 1.4.10).
* **Insets.** `index.html` declares `viewport-fit=cover`; the bars read the safe-area insets into
  their padding and never write them.

### 11.2 The app bar

| Width | Start | Middle | End |
|---|---|---|---|
| `compact` | on a tab's root the avatar; deeper *‹ the level above* (a section: ☰, opening its `NavDrawer`) | the page's title | on a root the notice mark · the connection mark; deeper ☆ · the page menu; every control 44 px |
| `medium` | ☰ | the home link's mark (below) · a field's look that opens the palette in a dialog (*Search or run a command*, `⌘K`), shrinking with the bar, with *＋* (*Capture*, `Q`, its mark alone) beside it | the notice mark · the connection mark · the account menu |
| ≥ `expanded` | the rail toggle | the home link's mark (below) · the palette's field (*Search or run a command*, `⌘K`) with *＋ Capture* (`Q`) beside it | the notice mark · the connection mark · the account menu |

* **No page action in the bar** ([ADR-0061](../adr/ADR-0061-page-anatomy-and-the-shell.md),
  [ADR-0065](../adr/ADR-0065-the-second-walk-of-the-shell.md)). Its only page control is the page's
  folded menu on `compact`. *Capture* is no page's action but the product's: it opens the capture
  field wherever the reader is (UC-WRK-26), from `medium` up here and on `compact` as the bottom
  bar's ＋ (§11.3). It stands beside the palette's field, the two ways into everything together in
  the middle; from `expanded` the field alone is centred on the window and *Capture* stands past its
  end, on `medium` *Capture* is its mark alone. It is drawn only where the reader may create somewhere — in the jumble or in a
  collection they see — and absent otherwise (P-05).
* **The palette's field sits in the middle of the window** from `expanded` (§11.4). Used, it grows
  evenly to both sides around that middle, animated and at its height, and never into the logo's or
  the end's room (`layout.barsearch.side`). Below `expanded` there is no room for a field that grows:
  the field's look opens the palette in a dialog over the page, and shrinks with the bar before the
  logo or the end would give way; on `compact` the bottom bar's *Search* does the same.
* **The bar carries the person, the menu their name.** The account trigger is the avatar alone at
  every width; the name and the e-mail head the menu. On `compact` the account group is *You* in the
  bottom bar.
* **One control size.** The rail toggle, the notice mark, the connection mark and the avatar are
  the same square with the same hover shape (§13, G2).
* The two marks are §11.6. Nothing else moves into the bar beyond *Capture*.
* **The home link shows what the workspace chose** (UC-INS-22,
  [ADR-0112](../adr/ADR-0112-a-workspace-shows-its-own-name-and-logo.md)), drawn by `WorkspaceMark`
  in the web app: the product's mark and wordmark (the default), the workspace's square symbol -
  or two letters - with its name, or its logo alone. The box is fixed: a logo 32 px high
  (`space.400`) and at most `layout.field.sm` wide, contained and never stretched; the symbol 24 px
  beside the name; the name in the display face at `fontSize.300`, at most `layout.list.title`
  wide, then an ellipsis with the whole name as its tooltip. The link has one name - the product's,
  or the workspace's - and the picture beside a visible name is decorative. A picture is drawn as an
  avatar is; one still asked for keeps its box, and one that fails to load falls back by the
  choice's rule (the other theme's logo, the symbol, the product), never to a broken image. Both
  themes' drawings stand and the document's theme hides one, so a theme switch shows the other with
  nothing to load. Switched off above, the product's mark, whatever is stored. On `compact` the bar
  keeps the page's title; the workspace is named in the account sheet, its own row carrying its
  symbol. The sign-in card at the workspace's own address draws the same mark by the same choice,
  and the product's name and version stay on the about page (*… runs on hubtask · Version*).

### 11.3 One navigation list

**`apps/webapp/src/lib/navigation.ts` is the one list of destinations; every width draws it and
nothing else.** No second list, second tree or "advanced" navigation. Each destination carries a
route, a group, an icon, a message code, where the palette needs them a code of synonyms
(`words`), and, where the mobile build needs it, an `area` (§11.5).

**Two levels between a fixed top and foot** ([`user-experience.md`](../architecture/user-experience.md)
§2.1, §2.4; the concept [`backlog/navigation/README.md`](../backlog/navigation/README.md)). Nothing
outside a region, nothing in two.

| Region | What is in it | Where |
|---|---|---|
| *For you* | Today, Inbox, *Waiting for your yes* (where a module producing approvals is on) | Fixed at the top on both levels. Search is the palette's field |
| The workspace level | *Recent* (a flyout), *Starred* (from the first star), *Products* (one row per product switched on, by default in `Module.Keys()` order, personally ordered and hidden), *Hubs* (the shared order or personally *Recently visited* / *A–Z*; 12, then *n more*; ＋ makes a hub) | The scrolling middle, on Today, search, the inbox, a product home |
| The hub level | the hub's head (*‹ All hubs*, mark, name with the quick switch, ☆, ⋯), *Overview* and the tools in their fixed order (*Queues*, *Plan*, *Inventory*, *Time*, *Goals*), *Collections*, *Contents*, *Posts* at the foot (where POSTS is on) | The scrolling middle, on anything of a hub |
| The foot | *Administration*, only where the manifest's `workspace_permissions` carry `STRUCTURE` or the auditor's `READ_CONFIGURATION` - an address under `/administration` typed by anybody else answers as one that reaches nothing; *Archive*, *Trash* | Fixed at the foot on every width, after a hairline — where a reader looks when something is **missing** |

A row is 30 px high with a 7 px radius; each level indents 12 px, growing to the sixth level and no
further; the middle's scrollbar is the product's (§6, "One scrollbar"), its room reserved. A row's figure grows to `layout.nav.figure` at most and
is cut before the row's name, which keeps `layout.nav.name`. These lengths are tokens (rule 15).

**A hub or collection wears its own symbol and colour** (UC-WRK-33), chosen when it is created and
in its settings' *General* section, beside its name and description: one of the ten label colours and a symbol from the set
`build/icons.js` declares for it, each optional. The colour is drawn as the label's measured pair —
its ink on its tile — in the tree's mark, before the page head's title, and beside an entry's place
in a list that mixes collections (*Today*, search); *Today* puts the hub's mark before it. It is the place's, never a level's (§6),
and never says anything alone: the name stands beside it. A place nobody chose for keeps its type's
mark and no tile; a private hub with a symbol of its own says *Private* at the end of its row
instead of wearing the lock. A value the client does not offer is read as none chosen.

**A hub or collection is managed from its own row.** Where the reader may change the hub's shape, its
row and its collections' rows carry a *⋯* — on hover and focus where a pointer hovers, always on
touch, and the context-menu key or `Shift+F10` on the focused row — named *Manage <name>*. It holds
the place's own acts and nothing about its entries (§13, G7), the same list as the page's *⋯*
(`placeMenu.ts`): *Settings…*, *Move to another hub…* for a collection, *Import…*, *Change
position…*, *Archive* (taking effect at once and offering *Undo*), *Make private* where it applies,
*Move to the trash*. There is no *Edit* beside *Settings*: the name, description and look are the
settings' *General* section. Each is the page menu's own act: choosing it opens the place's page,
which runs it with its own handler. The figure and the *⋯* share one cell
at the end of the row, so a row with a menu wraps where one without does.

**A row's actions stand out from their row.** The row is hovered whenever its *⋯* or *＋* is, so an
action whose hover were the row's own would vanish into it. The action's background is a
translucent step laid over whatever the row shows, the side navigation's pattern of a nested
button on a neutral overlay, and on the selected row the accent's own overlay on the selection
surface. Each stands at least 1.2:1 above its row, its press at least 1.08:1 above its hover
(`ACTION_STEP` and `VISIBLE_STEP` in `test/contrast.test.js`; the walk `workbench-rowactions`):

| The row | The action at rest | Under the pointer, or its menu open | Pressed |
|---|---|---|---|
| At rest | hidden (shown on touch, transparent) | — the row is hovered then | — |
| Hovered, or focused from the keyboard | transparent: the row's colour | `bg.action-hover` over the row | `bg.action-pressed` |
| Selected, hovered or not | transparent: the selection surface | `bg.action-selected-hover` over it | `bg.action-selected-pressed` |
| Under forced colours | the system's | a hairline outline in the system's colour | as hovered |

The action takes the primary ink while it is hovered; its own keyboard focus is rule 5's ring. A
section head's *⋯* and *＋* (`NavGroup`) take the same steps.

**The account group is not in the column.** It is the bar's account menu behind the avatar on
every width, a menu from `medium` up and a sheet on `compact`. It holds only what is about the
person (user-experience.md §2.3), in `navigation.ts`'s order: the display name and e-mail as the
head; *Your settings*; *Appearance*; *Installation*, only for an account in the operator register, as the
manifest answers ([ADR-0070](../adr/ADR-0070-the-instance-layer.md)) - except on a single-workspace
installation, where an operator who reaches the administration finds it as the administration's last
group instead, "Installation · Applies to every workspace you create", and not in this menu; *Help and shortcuts* (§11.4), which holds the tour; *About
Hubtask*, opening `/installation` and never carrying the version; and *Sign out*, always **last**.
A row that does not apply is **absent, not disabled**. The server refuses the screens regardless; who sees a
section is never a client decision.

**The drawings by width:**

| Width | Drawing |
|---|---|
| `compact` | `BottomBar`: *Today · Browse · ＋ · Inbox · Search* (`phone.ts`), each tab its own stack, a second tap returning to its root; *＋* is *Capture* (a button, its mark filled), *Search* opens the palette, hidden on a whiteboard. *Browse* is a stack of routes (`/browse`, `/browse/hubs/:id`, `…/queues`, `…/contents?under=`) drawn by `WorkspaceNav` as touch rows; the top bar is the frame's `PhoneBar`: the avatar (the account `Sheet`, the workspaces listed in it) and the marks on a root, *‹ the level above*, the title, ☆ and ⋯ deeper; every change announced with its level. A section (administration, Your settings, the instance) keeps its list behind ☰ |
| `medium` | `NavDrawer`: both levels with their top and foot |
| ≥ `expanded` | `SideNav` pinned, foldable to a rail (§4, wave 2) with a peek after 300 ms of hover; whether it is folded is the device's (§11.10). Its end edge is a `ResizeHandle`: dragged, or moved by the arrows, between `layout.sidenav.min` and `layout.sidenav.max`, a double-click back to `layout.sidenav.width`; the width is the device's (§11.10) |

In a build that excludes the administration area — the installed mobile clients
([ADR-0032](../adr/ADR-0032-client-capability-matrix.md)) — the administration row names where the
capability lives, linked to the web app of the signed-in server; nothing else changes.

### 11.4 Search

**Search is a field and a place.** The palette's field is where a search is typed; `/search` is
where one is built, also with nothing typed. The field is the bar's from `medium` up, and in use it
grows over the space before it - never pushing *Capture* beside it away from a press; on `compact`
the bottom bar's *Search* opens the palette in a dialog, whose *Open search* leads to the place.
The two fields carry different accessible names.

**One filter language, one state.** A search is one string holding the words and the narrowing —
`Rechnungen who:me is:open in:Büro due:week` — defined by `apps/webapp/src/lib/data/searchquery.ts`.
Chips, the words field and the text editor all read and write it; nothing holds a second copy. What
the chips cannot express (`title:`, `note:`, `sort:`) is named and offered as text; the screen never
refuses to open.

* **Chips** under the field, each a `Popover`: where (hub or collection), label, who (assignee or
  member), state (open · done · archived), when (overdue · today · this week · no date), type. Values
  within a chip OR, chips AND. **A chip names what is chosen** — `Status: Open`, `Kind: Task +1` —
  never a count.
* **`sort:`** has a place in the line and no chip: a sort beside words is refused by name.
* **No language control.** The search document carries every word form of an entry
  ([`i18n-l10n.md`](../architecture/i18n-l10n.md) §5); this client does not send
  `ItemSearchQuery.language`.
* **The quick narrowings** without words are a fixed set in `searchquery.ts`. Whether saved views join
  them is open: a saved view carries an anchor, and a workspace-wide search has none.

**The address carries the narrowing, never the words** — a term in an address reaches access logs,
proxies and history ([`security.md`](../architecture/security.md) §9):

* The narrowing travels as one parameter, `?f=`, in the filter language.
* The words live in `sessionStorage` under a short handle in the address, minted and never derived
  from the term. Back, forward and reload restore the search; a copied link carries the narrowing
  only; signing out leaves nothing behind.
* No fragment (`#q=`) either.
* **Sharing and keeping a search is a saved view**, under the workspace's permissions.

**One palette for everything** (UC-WRK-27, `apps/webapp/src/lib/palette/`). `⌘K` and `Ctrl K`
open it on every framed page, and so does `/`; `?` opens *Help and shortcuts*; `Q` opens the capture
field (UC-WRK-26), where the reader may capture at all. One palette, two
drawings: from `medium` up the bar's field is its input and the list opens under it, focus staying
in the field; below `medium` the same field and list open in a dialog.

* **What it lists.** Before typing, under *Actions*: the frame's common actions (*Capture*,
  *Create collection in* the hub one stands in, *Create hub*), then the actions of this page; under
  *Recently opened*, the places this device opened last; then the narrowings that need no words.
  While typing, in groups — *Places* (hubs, collections, places and settings pages), *Actions*,
  *Settings*, *Entries* — the group with the best match first and each ranked by match (the label
  starting with the words, a word starting with them, the words inside it): the actions include a
  matched collection's *Search in*, *Open as* each layout it offers and *New … in*, and on an entry
  the same for its own collection; *Settings* are the rows of *You*, *On this device*, each
  notification category and *Password and sign-in*, each opening its screen with focus on its row
  (`data-setting`); the first five entries are a peek that never touches the search screen's
  state. Then the narrowings for *these words*, **All results** and **All results, with the filter
  open**. A row is found by its label and by words in the reader's language that mean it, never
  drawn — "anlegen" finds every way of making something, "Design" finds *Hell oder dunkel*.
* **It lists, it does not decide (P-05).** The actions of a page are its head's lists — the primary
  with its own list, the secondary ones, the menu, and the open detail pane's entry menu — handed
  over by the screen; an item carrying a reason is not listed. Places and settings pages are §11.3's
  lists. A matched collection's actions ask what its screen asks (`mayCreateIn`, `layoutsOffered`);
  the frame's actions ask what the frame's controls ask (`hubCreationHere`, `STRUCTURE` on the hub,
  `mayCaptureHere`); a role not read yet is not "yes". The actions in a page's body — a row's menu,
  the bulk bar — are not listed.
* **Keys.** `Enter` presses what is highlighted, or with nothing highlighted, the row the key is drawn
  on — the words, not the first match, because the entries arrive after the rest. `Escape` closes
  and returns focus to where it was; an action runs after focus is back, so a dialog it opens
  returns there too. A single-character shortcut never acts in a text field, a menu, a listbox or a
  grid; `Ctrl K` does not act in a text field, `⌘K` does. The list of every shortcut is
  `apps/webapp/src/lib/shortcuts.ts`, which *Help and shortcuts* draws.
* **Other features add rows** through `palette.provide` — *Ask* (UC-AI-08) — and show nothing where
  they do not apply.
* **Ask** (UC-AI-08, `apps/webapp/src/lib/ask/`). With words typed and AI consented to, one row
  *Ask: “…”*; without AI there is no row and nothing of AI is drawn. Choosing it asks at once and
  opens *Ask the workspace*: the question, editable and asked again with *Ask*, then the answer in
  the AI proposal (§7) headed *Proposed answer* — the text, *Based on* the entries it rests on as
  links (each read again, so one the reader can no longer open is left out), the provenance behind
  one collapsed line, and *As a filter*: the chips the answer implies (a place, the state, a due
  span, a person, labels), each removable and the state and due span changeable, framed rather than
  pills because a select carries its label. *Save as view* saves what the chips hold as the reader's
  own view; a view needs a place, so without one the place chip is marked on submit (§4, case 3).
  While the question runs the proposal is pending with *Stop*, and the nearly-spent note stands
  above it. *Dismiss* is the only decision about the answer; a new question carries nothing of the
  last one.

What the server answers — the workspace-wide read, its default order, word and prefix matching — is
[`api-guidelines.md`](../architecture/api-guidelines.md) and
[ADR-0064](../adr/ADR-0064-the-workspace-wide-read.md).

### 11.5 Areas and sections

**Every route in `apps/webapp/src/lib/routes.ts` declares its area**: `end-user`, `profile`,
`administration` or `instance`. A test holds `administration` to exactly the routes under
`/administration` and `instance` to those under `/instance`. The installed mobile clients ship
`end-user` and `profile` in full and exclude the other two
([ADR-0032](../adr/ADR-0032-client-capability-matrix.md),
[ADR-0070](../adr/ADR-0070-the-instance-layer.md)).

**Own security is not administration.** Profile configuration is everything about the person: the
language and the clock, the device's appearance, notifications, the password, the second factor and
recovery codes, the sessions, the synchronising devices, personal access tokens, and the third-party
apps allowed. Every client carries all of it.

**Three places are sections** — the administration, Your settings, and the installation level for
operators — with one anatomy:

* While the route's **area** is the section's, the column is the section's own list and the
  workspace tree is not drawn.
* **The first row leads out**, back to the workspace.
* **The section's own address opens its first screen** (`firstScreen` in `navigation.ts`); there is
  no index page. The administration's and the installation's first screen is an overview of what
  needs attention, each card linked to its page (UC-ID-24, UC-INS-12) — a reading, not a list of
  the column's rows.
* **The administration's groups** follow `ux-inventory.md` §E0: workspace and people · sign-in ·
  automation · data · records · AI, under the way out and the overview; every page is one row away.
* Every screen carries `PageHeader` with the trail *the section › this screen* and takes the region
  it is given (§11.1).
* **A row's word and a screen's heading may differ, only for room** (*Signed in*, *Where you are
  signed in*); nothing else about them may.
* **A screen of several views of one subject is `Tabs`** (*Sign-in*: passwords, sessions, ways and
  providers; *People*: people, groups, roles and permissions; *Machines and apps*: service
  accounts, third-party apps; *AI*: source, consent and people, budget), the tab in the address as
  `?tab=` so a reload or a link keeps it, and **one save bar per tab** that counts and sends that
  tab's rows only. The tabs stand outside the permission gate, so a reader who may change nothing
  still reads each one. An address whose screen became a tab replaces itself with that tab
  (`movedTo` in `routes.ts`), so bookmarks keep working.
* **One primary action per screen, even with several ways to do it**: the ways are the primary's
  own list (*People*: *Add people* invites, and lists the account without an address and a role
  for somebody already here); a way chosen opens its form above the list, one at a time.

The sections' groups and rows are `navigation.ts`'s. Where somebody is signed in and which devices
hold a copy are tables, newest first. The rules list is the way into automation and
`/administration/runs` the one record of every run ([`automation.md`](../architecture/automation.md)
§1.5).

### 11.6 What the application says about itself

Two marks in the app bar, and nothing else, say what is true wherever the reader stands. Unpressed a
mark says only that there is something; pressed it says all of it in a `Popover` (a `Drawer` on
`compact`).

**The connection mark** (`SyncStatus`, §4), drawn while there is a session:

| State | The mark | What it says without being asked |
|---|---|---|
| Connected, nothing waiting | The quiet dot, `status.success` | Nothing more |
| Writes waiting | The dot with the count | How many |
| Reconnecting | The ring, turning in the `pending` motion role, `status.warning` | That it is trying |
| Offline | The struck cloud, `status.warning` — tinted like reconnecting, not a filled block: working offline is a state the product is built for | That it is not connected |
| Something was refused | The mark with a `status.danger` dot | That there is something to read |

Pressed: one rounded band across the panel naming the most pressing of six states, in this order — a
conflict (`status.warning`, the two-way mark), changes not accepted (`status.danger`), offline,
reconnecting (both `status.warning`), synchronising (the brand tint) and all synchronised
(`status.success`). Under it, on the band's inner edge — one indent on the popover and the phone's sheet alike: the count and the age of the oldest change,
each waiting change on one quiet line, or the last synchronisation; a refusal as the entry's name and
the reason. **At most one action per state**: *Try again* while not connected, *Open the entry* for a
refusal (with *Dismiss* beside it), *Resolve* for a conflict. **Connected means the stream was
accepted**, not that a record arrived.

**An act that needs the server, offline**, is said in one shape: the act's control is unavailable
with the reason "*The act* needs a connection.", and where the act is a form or a group - a create
page or dialog, the emergency notice, *Logo and app bar* - the same sentence stands once as a quiet
line where the form's refusals go. Never a warning callout: being offline is a state the product
is built for.

**The notice mark** (`apps/webapp/src/lib/frame/NoticeMark.svelte`) is drawn signed in or not,
whenever there is something wrong to say, and while the reader has an emergency notice of the last
thirty days:

| What | The mark | Pressed |
|---|---|---|
| The health report says something is wrong | The mark with a `status.warning` dot | The report's own words, per component |
| The manifest could not be read | The mark with a dot | That it could not, and the way to ask again |
| Both | The dot | Both, the report first |
| A private hub of the reader's was opened through the emergency access, unconfirmed | `shield` with the dot, on the `status.warning` surface | *Emergency access to your private hubs*: each notice with its hub as a link, who, when, until when, the reason in two lines, and *Acknowledged* |
| Only confirmed notices of the last thirty days | `shield`, quiet: no dot, no tint | The same section, each notice marked confirmed |
| A notice and a fault | The triangle with the dot | The reader's section first, then the fault's |

With none of these, no mark is drawn. The mark's name says what it holds ("…: one notice not yet
acknowledged", "…: notices of the last 30 days"); the dot is not the only sign. On a phone the mark
stands on the roots, as the bar's marks do.

**The emergency notice** (ADR-0073 §4, UC-ID-16 check 11) is told **once, when the app opens**, on
whatever view it opens at: a `Dialog` S with `isAlert` (an M with several notices from `medium` up;
on a phone the centred card for any number), titled with what happened, its body who, which hub,
when, until when and why, its foot *Open the hub* first - where the focus starts - and
*Acknowledged*. It waits for a moment nothing else holds the reader: no layer open, nothing being
typed, neither the starter nor a tour on screen. ✕ and Escape close it without confirming, and it
asks again at the next opening; a click beside it does not close it. A refused confirmation keeps
it open and says so; offline the confirmation is unavailable and says why. Nothing is queued: a
confirmation is the proof the reader read it. Afterwards the mark above and the hub's row carry it:
for thirty days the hub's badge is `shield` in the lock's place, named "Private · opened through
the emergency access, until …" while the hour runs (on the `status.warning` surface, an extra) and
"… on …" afterwards. The folded rail and the hub level's head stay unmarked; the hub's own notice
is on its page. **No view draws a banner for it.** The product's maturity stage is not stated in the application, only
in the release notes ([ADR-0107](../adr/ADR-0107-the-application-does-not-state-its-maturity-stage.md),
[`versioning-release.md`](../architecture/versioning-release.md) §5). No banner above a page states
the health report.

### 11.7 Today, the archive and the trash

**Today (`/`)** is the page the app opens on and what is the reader's today across every hub
([UC-WRK-34](../usecases/work/UC-WRK-34-see-my-day.md)). Its row's word is `app.nav.today`, and it
carries no head action: a hub is made in the navigation, or from the empty workspace's one action.
Its heading greets the person by the hour where they are, with the first word of their name, and the
date stands at the head's end. From `expanded` the panels are two columns, *On you* the wider and
the others stacked beside it; below, one. Top to bottom:

* **The day at a glance** — a row of figures, each a link to the search that lists it: due today,
  overdue (in the danger ink with its mark, where there is any), coming up, waiting in the jumble
  (for a reader of it), open on the person.

* **On you** — the reader's open dated entries in three bands of their own day: *Overdue* (past
  due), *Today* (due before their next day begins) and *Coming up*. Each row has its working
  round mark (`StateMark`) — the ordinary completion, queued while offline — and its place, the hub's mark before
  the collection's. What is past carries the overdue mark with its date; nothing blames.
* **Lists** — every collection whose figure is *open*, as one tile with the figure, drawn in the
  collection's colour where it has one; its entries are not rows in the bands.
* **Projects** — every collection whose figure is *progress*, with the figure and the next due step,
  which can be ticked off there.
* **In the jumble** — a small inbox for a reader of the jumble: how many wait, and the first three
  each with its channel, sender and age and *Sort in* and *Dismiss* at the row.
* **Recently opened** — what this device opened last (§11.10), sent nowhere, as tiles with the
  place's mark, its place and when.

A card with nothing to say is not drawn; with nothing beside it *On you* takes the width. *On you*
shows six rows at most, then how many more and the way to the search, and its count in its head;
empty, it says so with *Capture*. A workspace with nothing for the reader yet - no entry on them,
no list, no project, nothing opened, nothing waiting - shows *First steps* instead, each with its
act, but only while no hub holds an entry the reader can see. Where one does (an owner of a busy
workspace who holds nothing themselves), *On you* says it is empty and *In use here* stands beside
it: the hubs that hold entries, each with its count of collections, and the products switched on,
each leading to its home. It uses only existing reads — the workspace-wide search with a filter
([ADR-0064](../adr/ADR-0064-the-workspace-wide-read.md)), each hub's collections with their figures,
one anchored query per project, the jumble's first page and, while the page looks new, one anchored
query of one entry per hub.

**The archive (`/archive`)** lists the archived containers and entries the reader may see, each with
where it lives and the way back, from the container list and the collection's query with
`include_archived` — no new endpoint. An archived entry also stays in its list and says so; an
archived container leaves the tree.

**The trash (`/trash`)** is the other row of the `keeping` band.

### 11.8 The screen patterns

**Create hub** is a create page of its own, `/hubs/new` ([ADR-0111](../adr/ADR-0111-creating-a-hub-is-a-page.md),
[`user-experience.md`](../architecture/user-experience.md) §5.2): `CreatePage` filled, the details
at `layout.pane.width`, from `large` at `layout.pane.wide` - mark and name, *Private* as a bordered box with its switch and sentence,
colour and symbol open (`LookFields`: round swatches, square symbols, "none" dashed), description,
the start's summary - beside the starts: a heading, a search, the families as pills that are one
radio group with their counts, the count as a status, and the tiles as `ChoiceCards`, *Empty hub*
first. Below `medium` the details are the page, *Colour and symbol* a `Disclosure` row, and the
summary's *Choose a template* (*Change* once one is chosen) opens the starts as a second step: a
`Dialog` L with `isStep` - ‹, the title, *Done* -, the search across the width, the families one
row that scrolls sideways, one tile per row; its address is the page's, and back closes it. A
collection keeps *Dialog M*: its name, its kinds as the same tiles - *Like its hub* first and
chosen, then the presets, *Scrum*, *Desk* -, *Colour and symbol* one closed `Disclosure` row at
every width, as on a phone's create-hub page, and the description open under it - the dialog's
one `Disclosure` is the look. It is the one *Dialog M* whose body may scroll at 1280×800 (decision
#1865): its kinds are data and grow by a row with every two saved presets, so no fixed size holds
them; its head with the name and its foot with *Create* stay in view while the body scrolls.

**A container screen.** `PageHeader` with one primary action:

* **On a hub**: *Create collection*, with *Import* as the secondary action (`POST /imports` needs
  `STRUCTURE` on the hub). The file goes through the media flow; the report is drawn by the same
  component as a restore's dry run, refused rows beneath it by number and code.
* **No tab strip under the head** ([ADR-0100](../adr/ADR-0100-a-hub-level-in-the-navigation-and-one-content-tree.md)):
  a hub's products are its level in the sidebar (§11.3) — the tools, the collections, the contents
  — and a collection, a tool and a product home carry one `ViewBar`. No product is a head button or
  an item of the place's menu, which holds only verbs on the place; the palette offers each tool
  as *Go to <hub> › <tool>*.
* **On a collection**: *Add entry*, which opens capture pointed at the collection — no split, its
  other ways being capture's modes. The filter is the toolbar's, with its count — inline from
  `expanded` up, a `Drawer` below.
* **One add.** Capture is the one way an entry is added (UC-WRK-26 check 7). Every add control is a
  door into it that already knows where it stands: the head's *Add entry*, the end of a list, a
  row's ＋ (the entry it goes under), a board column's foot (the column). The dialog shows what the
  door knew as chips at its top — *In:* the place, *Under:* the parent with its ×, *Kind:* where
  several levels may be added — each one press to change. While `@`, `#`, `+` or `!` is typed it
  lists the matching collections (with their hub), hubs, people and labels: arrows move, Enter or
  Tab take, Escape closes the list alone (`lib/capture/suggest.ts`); the line under the field names
  the tokens and types their sigil. Its four ways - one entry, several lines, from a template,
  import - are one segmented switch under the title, chosen before anything is written; a way
  not open here (a template or an import with no collection, an import without the right to
  shape) is drawn quieter with its reason. On an entry's page capture is under that entry; on a
  hub's page it goes to the hub's first collection; a place's *Import…* opens it on its import. *Keep capturing* leaves the field open after
  Enter, on where a list is typed line after line; in such a list what was ticked before and
  matches the line is offered under the field, to put back rather than add twice (UC-WRK-25 check
  4). No list draws an add form of its own.
* **On a phone** the head pins a hub's primary above the bottom bar, and the page ends a control's
  height lower so its last row scrolls clear of it. A collection pins none: the bottom bar's ＋ opens
  capture pointed at it.

**The place's own menu** holds what is done to the place itself, in a fixed order: *Edit* (name,
description, colour and symbol, and a hub's default preset), move to another hub (a collection; a
hub sits in nothing), *Change position…* (the level in its order, Up and Down on every place of it, the one it was opened from marked), archive; privacy; and trash, last and alone. Selecting
entries is the toolbar's; *Settings…* opens the settings page; the same menu is the place's row menu in the
navigation (§11.3). An item unusable now stays with its reason. The people are the head's faces for
everybody. **A hub's collections are cards** in a grid, each with its mark, description and the
figure its own head shows (UC-WRK-29); one column on `compact`.

**Settings are pages, one section per address** (UC-WRK-23, page-system PS-9, decision D-2):
`/collections/:id/settings/:section` and `/hubs/:id/settings/:section`, in the administration's
shape (`SettingsLayout`) — the sections as a list at the start saying each one's state, the open
one beside it with its own save bar, each at its own address; the sections are never links into
one long page. Below `expanded` the list is the page and a section opens as its own with *‹ back*,
the tablet's portrait width included (D-4). A page of one section — the administration's legal
links — draws no list: the section stands alone across the page, with no way back to a list. One save model per section (PS-10); a setting is one
row, its name, source and help beside its control at the control's width (PS-11, PS-13). The sections are one list in one order
(`user-experience.md` §5.7; `lib/workspace/placeSections.ts`, its test pinning the order per level):
a collection's *General · Templates and presets · Types & forms · Fields · Labels · Entry templates · Workflow ·
Views · From this hub's products · Rules · Policies · People*, a hub's *General · Products · Templates and presets · Types & forms · Workflow · Views ·
Rules*, its working hours, code and chat, and *People*. *General* is the edit dialog's fields in
place. The structure's preset and settings are spread over *Templates and presets* (the preset), *Types &
forms* (levels, fields, entry types), *Workflow* (completion, a hub's workflows), *Views* (views,
what counts, capture, success) and *Rules* (the automation behaviours, above a collection's rules),
held by one draft and one save bar. What each level carries is a `MultiSelect` field in four groups
(*Status and time*, *People*, *Content*, *Extensions*; a capability they do not name is an
extension) whose closed field says "All 15 fields" or "All except Amount" with at most two off and
the chips otherwise - an Activity's five as well, so that the rows of one table share one look;
the levels, the views offered, capture and the automation behaviours are its
inline ticks, the views required. Each setting has its `SourceChip`, a reset where the value is
set here, and a lock drawn as the chip's lock with the controls still readable and unavailable,
their reason naming who set it (§4, cases 2 and 6). When the settings change elsewhere while the
draft holds a change of the reader's, a warning `Banner` above the section's rows says so and names
the settings changed on both sides; the save bar counts the reader's own change and offers no
*Save* until *Apply my changes to the current settings* lays it over what is in force, beside *Show
the current settings* (UC-WRK-23 check 10). The old addresses `…/settings/structure` and
`…/settings/automation` open *Types & forms* and *Rules*. The other sections are each the same
component that is a dialog elsewhere (`PanelOrDialog`). Only a reader who may change
the shape is offered *Settings…*; anybody else at the address reads whose the settings are.
What a collection's structure does not offer is not drawn anywhere: no field row, child, twist,
view or bulk operation for it — the installation's manifest narrowed to the structure in force
(`apps/webapp/src/lib/data/offer.ts`). A set-up dialog used daily is
also reachable where it is used — templates from capture's modes, people from the member avatars —
opening the same dialog. In the toolbar is the one *Views* menu: the saved views that apply here, each opened by its row with its query and layout, then saving what is
on screen, renaming, sharing or deleting a view, exporting the list as it is filtered, and the
calendar subscriptions; the page menu carries none of them.

**A workspace's own logo** (UC-INS-22). Its group under the name, *Logo and app bar*, draws the
app bar twice, each inside its own `data-theme` so a light and a dark surface stand side by side
whatever the reader's theme; then the choice as `Radio` - *Logo only* unavailable with its reason
until a logo or the symbol exists -; then one row per picture: an `UploadField` target while there
is none, otherwise the picture on its surface beside *Replace* (`UploadField` `button`) and
*Remove*. A stored picture is a stored picture whatever its bytes do: while they are read its box
stands empty and the line says it is loading; where they cannot be read here - no connection, a
file storage that refuses them or does not let the browser read them - the box holds the image
glyph, the line says that it is stored and why it cannot be shown, and the preview falls back past
it by G8 with a sentence under the pair saying so. A file the browser names as another type or past the limit is refused at its row before it
leaves, the server's refusal is said there too, and the focus moves to that row's upload. A line under
the picture says whether it reads on its surface - a heuristic on the picture's opaque pixels; it
warns and never blocks.

**Presets** (UC-WRK-30). Wherever a preset is offered — *Create collection*, *Create hub*, the
*Templates and presets* section's picker, a hub's *Edit* — each is marked with where it comes from: Hubtask's,
the installation's, the workspace's, yours. *Save as preset* sits under the panel's picker and saves what is in force, so it is
unavailable with its reason while the save bar holds changes; its dialog offers *For me*, *For the
workspace* (only to a reader who may shape the workspace) and *Replace* a preset the reader may
change. The workspace's presets have their own administration view, *Templates and presets*: each to rename or
withdraw — the default's *Withdraw* unavailable with its reason —, the preset a new hub starts
from, and the whole settings locked for every hub and collection, a lock from the installation or
the plan unavailable with where it comes from; an installation preset is never offered as the
workspace's default. The installation's presets (UC-INS-18) are a *Presets* section below the
values on *Installation → Defaults*, in multi mode only: each to rename, to start its settings
again from one of Hubtask's, or to withdraw — the default's *Withdraw* unavailable with its reason
—, the preset new workspaces start from, the whole settings that default locks in every
workspace, and a new preset by name from one of Hubtask's. A file that enforces the level lists
them with the default and its locks, and no control. A new workspace asks its first person once, on Home,
what it is used for, and sets up a hub and collections they can rename, change or remove; *Skip*
and dismissing the dialog both close the question for good.

Below `medium` the board shows one column with the columns as a strip above it; moving a card
between columns is the card's menu (§11.9).

**An entry screen**, top to bottom:

1. **The head**: the state control, the title and the notes edited in place — an input that
   looks like text until focused, the same `PATCH` and conflict path; where somebody else changed
   the same text meanwhile, saving writes nothing and an alert `Dialog` S asks first (UC-SYN-02
   check 10): who changed it and when, the saved version above the reader's, *Keep the saved
   version* (the focus starts there; the reader's text is dropped) and *Overwrite with mine* (one
   `PATCH` against the version in place; a refusal is said in the dialog, which stays); closing it
   leaves the text unsaved, and the next save asks again — and the set values as chips,
   one height whether or not they carry a mark. The state control is the state's lozenge
   (`StatusButton`) followed by the step as a labelled button (`ObjectHead`'s `next`): in a list the
   lozenge reads *Open* or *Done* and the button *Done* or *Reopen*; where the collection has columns, the column's lozenge
   is the menu that moves the entry to another column by `PATCH {bucket_id}`, the done column
   completing it as a drop on the board does. Where a workflow runs for the entry, the head
   carries its status with the steps the reader may take from it instead, and names the type in
   place of the level; neither the level nor *No column* is drawn there (`user-experience.md` §5.6).
   A set cover is drawn above the title; no room is taken for an absent one. Its menu is the one
   entry menu (UC-WRK-28 check 2) without *Open*, the page being the entry open; where the reader
   may not share, *People* reads who has access in *Share*'s place. Moving it to the trash leaves
   for its collection, with *Undo*.
2. **The whole subtree**: `EntryList` with a `rootId` — no second flatten, row menu or drag; its rows
   carry the one entry menu every place that shows an entry carries (UC-WRK-28 check 1), without
   *Select*, since no bulk bar acts there. Every
   level carries its round mark, type mark, twist and "done of total" count, each row one line ruled
   from the next (`TaskRow` `isOneLine`, the title losing its end); the section heading is the
   manifest's name for the child type. The top level ends in the capture field drawn in place
   (C-4: the same parser and chips, the level as its kind pill, Enter adds and the line stays);
   a row's "+" opens capture under that row, gated by `add_child`. The first three direct children that hold anything open, the rest
   and deeper levels closed, as the work surface's `task` scene draws them; "expand all" in the section
   head; which levels are open is the device's (§11.10). Depth comes from the tree, never a type
   name. The bottom level has no subtree; its breadcrumb is the way up.
3. **The details column**, beside the text from `expanded` up, below it on `compact` and in the
   `DetailPane` as a grid of two. It shows what is set; the fields with nothing set wait behind
   *More fields (n)* - *Add a field* where nothing is set - and are never folded over a standing
   proposal. The head beside the title carries only the level (the type where a workflow runs), the column
   or the status, and *archived*.
4. **The description, the parts and the activity** in the main column: the description a box,
   one quiet line while empty; the parts one card; comments and activity as tabs, writing first,
   the five newest under it, then ten more at a time before the server's older page.

**One list for everything** (concept round 2, §2; `lib/entries/listview.ts`). Every list draws the
same row - grip, box, the level's mark below the top, title, fields, the tools over its end - in
the collection's list, the subtree, Today and search; the simple list is the same row without
the twist. **The twist is drawn only on an entry with parts** (its counts, or its children once
read); a row without one keeps the twist's room, so every title of a level starts at one line, and
a simple list's box stands in the middle of its tick target, clear of the row's edge. What differs is an arrangement the device keeps per collection and a template brings:
the **fields** that stand beside each title as columns with a head from `expanded` up (amount,
column, due, people, labels, parts; *Fields* in the toolbar; a sortable head orders by its field),
the **grouping** of the top level (none, category, column, assignee, due; *Group*), each group
under one head with its count, the list's one add at its end; and where **done** entries go (where
they stand, gathered at the end in a folded *Done*, or hidden). Grouped or sorted, a list is not
its manual order, so nothing is dragged in it; the menu's moves stay.

**A simple list** is how the list layout draws a collection whose levels in force are one
([UC-WRK-25](../usecases/work/UC-WRK-25-keep-a-simple-list.md)): the open entries under the
collection's categories in their order, the entries ticked in the last 24 hours under the
collection's name for done entries (*Done* without one), and the older ones under *Recently*, most
often completed first. A line is its mark and its words, with no twist and no type mark: the list has
one level. Capture, opened there, takes several lines as several entries and reads a leading amount
where the collection offers one, showing it as a chip before submitting. **The mark ticks; the row opens**, here as in every list: a
row is ticked by a tap on its start — a target of at least 44 points around the mark — or by a swipe
towards the inline end, and a tap anywhere else but its controls opens the entry; a still hold opens
the row's menu with *Select* first ([ADR-0088](../adr/ADR-0088-a-long-press-opens-the-entry-menu.md)),
and the grip drags within its section. The row's menu holds the amount and the category. For somebody who may change the shape, the *Done* heading can be
renamed and *Categories* chosen and ordered where the list is used; the *Types & forms* section opens
the same dialog. The logic is `lib/entries/capture.ts`, `simplelist.ts` and `swipe.ts`, the board's
swipe included.

**One way to edit.** No edit form. Title, notes and completion are edited in place; every other
field is a details row opening its editor in a `Popover` from `medium` up and a `Drawer` below. An
empty field is a row that says "add".

**The details column is the capability matrix, drawn.** A row exists only where
`supports(item.type, capability)` permits it ([`domain-model.md`](../architecture/domain-model.md)
§2); a refused capability is an absent row, not a dead one. The start and the due are one row,
*Dates*, with one editor for both.

**Assignment is two named parts**, each with its distinguishing sentence: *Responsible* — one
person, the entry is theirs, last write wins — and *Also on it* — several people who follow it and
find it under theirs, added and removed one at a time. Auto-assign is offered only where the collection has an enabled auto-assign policy; elsewhere
the button is absent and the part says where a policy is set, linked for a reader who may set one.

**Where a task opens — a dialog or a page** (page-system §5.1, PS-5, decision D-3). No list has
a form split beside it, and an administered object has no side panel: a task takes the first rung
that fits what it holds. *In place* — one value that is the row's or the head's state. *Popover* —
one to three values from a short set, saved at once (a bottom `Sheet` on a phone). *Dialog S* — a
confirmation or one field. *Dialog M* — two to six fields in one group, at most one picker list of
eight visible rows and one *Advanced* fold, no scrolling at 1280×800 (one exception, *Create
collection*, §11.8). *Dialog L* — seven to twelve
fields in at most three titled groups, or one list to choose from with search, or a preview
beside a short form. *Create page* — more, or steps, or a table, or anything a person may leave
and come back to. *Record page* — an existing object with lists of its own, opened by its row,
whose head's *Edit* is a Dialog M of its own fields. A dialog holds no table, no tabs, no second
dialog except *Discard changes?* and at most one `Disclosure`; ✕ or *Cancel*, never both: a
dialog whose foot holds a way out (*Cancel*, *Close*) draws no ✕, and Escape still closes it; a
sentence about the answer is the foot's `footnote`, at its start, wrapping and centred on the
buttons, which stay side by side; M and
L are full screen below `medium`, with ✕ at the start and the primary in its bar; one that is a step of the page under it
(`isStep`: a choice made there is the page's at once) has *‹* named in words instead of ✕. A dialog is for doing, a page for
having. A row carries one quiet verb and a ⋯ menu, destructive acts only there, in a Dialog S or
a `DangerZone` (PS-6); a long list continues at its foot and says what is shown — *Showing 50 of
1 240* where the endpoint counts (`page.total`, `api-guidelines.md` §4), *Show more* by the
cursor, rows per page 25 · 50 · 100 kept by the device, no page numbers (PS-8, D-1).
**The entry's panel stays**: it is the work surface a person chooses beside a collection, not
administration, and the paragraphs below hold for it.

**The detail pane is a place, not a feature.** `/items/:id` renders the full page on every width.
`/collections/:id?item=:itemId` is the collection with an entry open: the list and the `DetailPane`
from `large` up, a redirect to `/items/:itemId` below. Opening from the list sets the parameter and
keeps the row `aria-current` and the focus in the list.

**The panel lies over the list.** From `large` up the `DetailPane` opens over the content, below the
bar and at the end of the line, raised as an overlay, so the list keeps its width; its shadow falls
on the list and never on the bar, and it scrolls without carrying the page; the bar's line runs on
across its top. Its head names where the entry is (hub › collection), the view switch and the close;
the entry's title is its own field below,
and the details inside it are a table, not a second raised layer. It opens at
`layout.panel.width`; its start edge is a `ResizeHandle` between `layout.panel.min` and seven tenths
of the window, and the width is the device's (§11.10). **The person chooses how an entry opens**:
in the panel beside the list, or whole, as its page — under *On this device* and, where the
person notices they want it, by one switch of two marks, *Side panel | Full page*, in the panel's
head and in the entry page's head alike: choosing opens this entry that way and every one after
it, so the way back is where the way there was. Below
`large` an entry always opens whole.

### 11.9 Selection, drag and the pointer

**Selection is a mode, off by default.** No list draws a selection control until somebody selects:
the toolbar's *Select*, the entry menu's *Select* (a long press on a coarse pointer opens it), or
`Ctrl`/`Cmd`-click on a row. While on,
rows carry the selection checkbox, the page head becomes the count and the bulk verbs, and `Escape`
ends it. Otherwise a row's leading slot holds the round completion mark (`StateMark`), followed by
the column or status chip where the entry stands on a board or under a workflow, and the type is a mark on the
title's line. List and board share one selection store; switching keeps the selection.

**A list row's tools show where the reader is.** Where the pointer hovers (`hover: hover`) and from
`medium` up, the labels button, ＋ and *⋯* are out of sight until the pointer is over the row or the
focus is in it, and while one of them is open; the grip stands in the gutter before the row, faded
the same way; the chips - people, the date, the labels - always stand. Out of sight, not removed:
the tools take no width, so the chips stand at the row's end, but they keep their place in the
reading and tab order, and focusing one draws it; a right-click, `Shift`+`F10` or a hold opens the
menu as before. A touch screen and a narrow window draw them always. A
mark the type does not carry in the collection (a date on a *List*) is not drawn.

**A card has fixed zones** (concept round 2, §3), each drawn only where it holds something: a
cover; the labels above the title, two and "+n"; the title, three lines at most; one footer line
with the date and the counts - parts done of total, comments, attachments, which `items:query`
answers with `expand: ["counts"]` - at its start and the people at its end.

**The board's card is the thing you move.** No grip. A press that travels past the threshold drags;
one that does not opens the entry - anywhere on the card, not only on its title (a touch screen's
press held still is the card's menu, ADR-0088). The board scrolls sideways within the page's own
width, so a column past an edge ends under that edge's fade. The card's slot stays, unseen, and a copy fixed to the window
follows the pointer on both axes, above every column and tilted a little, so no column can paint
over it or cut it; the column it would land in draws the accent ring inside its edge and grows by
the gap, and a column it may not enter draws no ring, dimmed and saying why. Columns are
`layout.board.column` wide; more columns past an edge are said by a fade at that edge, and the last
column is a dashed *Create column*. A card's *⋯* stands in its corner, drawn on hover and focus. **The cards it passes slide aside by
its height**, so where it lands is a gap and no card is ever drawn over another; the column it left
closes up. The slide is a transform, and the drag measures where the layout put each card, never
where a transform drew it. Under reduced motion nothing travels or slides. The card menu's *move to
column* stays as SC 2.5.7's alternative. **Entries without a column stand in *Ohne Spalte*,
last and folded** (its count in the fold, never hidden; the work-surface build plan §5): the columns
are the states, and a board with entries and no columns is that one lane.
**A board in lanes is one scroller.** From `medium`, in a window at least as tall as `medium` is
wide, it takes the rest of the page (`page.fill`) and scrolls both ways by itself, so what sticks
sticks to it: the columns' heads at its top, each with its count across every lane, and a lane's
head under them while its lane is in view and at its start while the columns scroll sideways. A
card that takes focus stops below those heads, and a card carried over a head drops into the column
beneath it. A lower window scrolls the page, the head with it (WCAG 1.4.10). A lane by parent folds by its twist or with all others at once;
folded, it is its head and one line of counts under its columns - a plus where a column has more to
read -, and the device keeps which lanes are folded (§11.10). Below `medium` the board shows one column at a time and the page scrolls.

**Pointer and touch: one layout, two input rules.** Layout is width alone. What the pointer changes
is written here and lives in `apps/webapp/src/lib/frame/viewport.svelte.ts` and the drag helper; no
view branches on the input.

* `pointer: coarse` takes `density.spacious` and the 48 px control at every width — for controls in
  the frame, not marks inside a data picture; where a mark cannot reach the 24 px floor, SC 2.5.8's
  *Equivalent* clause applies and the equivalent is named (§10, 2.5.8).
* A drag starts on movement for a fine pointer and after a 300 ms hold for a coarse one, so a board
  still scrolls under a finger.
* A still long press on a coarse pointer opens the entry menu on release, *Select* first; a hold that
  then moves drags as above. A mouse has the right click and `Ctrl`/`Cmd`-click (decision #1685,
  [ADR-0088](../adr/ADR-0088-a-long-press-opens-the-entry-menu.md)).
* Nothing that appears only on hover may be the only way to a function. A row's actions are its
  menu, a real control on every input.

**The sidebar's drag** (UC-WRK-38; the concept's §5.4). The grip appears on hover where ordering is
allowed; a drag starts after 4 px. Over a row: its upper quarter places before, the middle inside
(pages only), the lower quarter after; the line stands at the target level's indent, *inside*
outlines the row; below a last child a move to the start outdents. A folded page opens after 600 ms
of hover; within 48 px of the sidebar's edge it scrolls; a section head takes *to the start*. A drag
stays inside its part (collections, contents); an entry from the content region may land on a
collection. A refused target draws no line, the *not allowed* pointer and one sentence on the drag
image. `Esc` cancels. The drop settles, is highlighted, and a `Toast` offers *Undo* for 8 s with
`Cmd/Ctrl+Z`; the position is announced. `Alt+↑/↓` orders, `Alt+→/←` indents, `M` opens *Move to…*.
On a coarse pointer the hold above opens the context sheet; the sidebar drags only in reorder mode
(grips at the end, *Done*). Offline a move shows at once with *waiting* and springs back with its
reason if refused. Another hub is never a drop target.

### 11.10 What the device keeps

A device convenience is kept in the browser, never on the account, and sent nowhere. Every read and
write falls back in silence where storage is refused.

| What | Where | Owner |
|---|---|---|
| The theme — System, Light or Dark | `localStorage` | `lib/theme.ts`, the one setter of `data-theme` ([ADR-0043](../adr/ADR-0043-theme-per-device.md)) |
| Reduced motion | `localStorage` | `lib/motion.ts`, the one setter of `data-motion` (rule 6) |
| Whether the navigation is folded to a rail | `localStorage` | `AppFrame` |
| How wide the pinned navigation is | `localStorage`, `hubtask.nav.width`, kept only inside the tokens' bounds | `AppFrame` |
| How an entry opens from a list — in the panel, or whole | `localStorage`, `hubtask.entries.open` | `lib/device.svelte.ts` |
| How wide the entry panel is | `localStorage`, `hubtask.panel.width` | `lib/device.svelte.ts`, `ContainerView` |
| What was opened last, for *Today* and the sidebar's *Recent* | `localStorage` | `lib/recents.svelte.ts` |
| Which levels of an entry's subtree are open | `sessionStorage`, per entry | `EntryList` |
| The layout chosen for a collection — list, board, timeline — per person | `localStorage`, `hubtask.layout.<account>.<collection>`; a layout the collection no longer offers gives way to its default | `lib/entries/layoutmemory.ts`, `ContainerView` |
| How a collection's list is arranged — its fields, grouping and where done entries stand — per person; a saved view's own arrangement is the view's and never written here | `localStorage`, `hubtask.list.<account>.<collection>` | `lib/entries/listview.ts`, `ContainerView` |
| Which lanes of a board by parent are folded, per person | `localStorage`, `hubtask.lanes.<account>.<collection>`, the lanes' keys only (a parent's id, none, unavailable) and never a title (rule 10) | `lib/entries/layoutmemory.ts`, `Board` |
| The words of a search | `sessionStorage`, under the address's handle | `lib/data/search.svelte.ts` |
| A resizable sheet's size | wherever its caller keeps it — the rule editor uses `localStorage` | the caller, never `Drawer` |
| The last sign-in method used | `localStorage` | `lib/signin/lastMethod.ts` |

The person's own preferences are the account's: the language, the time zone and the first day of the
week ([`i18n-l10n.md`](../architecture/i18n-l10n.md) §2), the celebrations and
`onboarding_completed_at` (§7, §8), and the sidebar's arrangement — the order and hiding of
*Products*, the order of *Hubs*, the mode of *Contents* — and the stars, which follow the person to
another device ([`backlog/navigation/README.md`](../backlog/navigation/README.md) §7.1, §7.5).

---

## 12. Icons and marks

**Lucide, cut down to a declared subset, behind one `Icon`**
([ADR-0041](../adr/ADR-0041-icon-set.md)).

* `build/icons.js` holds the declared list and generates the committed `src/icons/base.ts`; an
  undeclared icon is not in `src/`. `lucide-static` is a devDependency of the design system alone;
  `icons.test.js` compares the committed file with a fresh render; `make icons` regenerates it.
* **Our own names, the source's beside them** ([ADR-0114](../adr/ADR-0114-icons-carry-our-own-names.md)).
  Each declared icon is our name, then Lucide's. Code, templates and stored entry types name only
  ours; an upstream rename changes the source name in that one line.
* **One `Icon` taking a name**, over one merged set of base icons and our own marks
  (`src/icons/custom.ts`). Icons are nodes — `[tag, attributes]` rendered as elements — never markup
  through `{@html}`.
* **`currentColor`, never a token.** The only colour values an icon may name are `currentColor` and
  `none`.
* **The stroke scales with the box**: 1.5 at 24 px, 2.25 at 16 px.
* Every icon carries an accessible name or is marked decorative (§10, 1.1.1). A directional mark is
  in the mirrored set and turns under `[dir='rtl']` (§3).
* **A place's own symbols are a group of their own** in `build/icons.js`: nouns a person names an
  area of life or work by, never the mark of a level or of a container type (§11.3).
* **A mark joins the list when it names a concept the product repeats**, not to decorate one row;
  otherwise the row takes the nearest existing mark. It is added by naming it in `build/icons.js`
  under the group that asks for it and running `make icons`; an upstream rename stops the build
  rather than dropping a glyph.
* **A product has one mark** (scene #s10g): its catalogue card, its sidebar row and its home draw
  the same glyph, from the group *The products* or one declared before it. The Wiki draws `book`,
  Agents `bot`; `book-open` stays a space of pages and `zap` an event.
* **Our own marks are domain nouns** from `domain-model.md`: the levels sharing one aggregate, the
  collection, the bucket, the jumble, the capability, and the relationships a general set has no
  word for. Where Lucide already says a noun well — a label `tag`, a comment `message-square`, a
  reminder `bell`, a hub `gallery-vertical-end` under our name `hub` — nothing is drawn.
* **A workspace's own symbol is data, not an icon**: a picture the workspace uploaded, drawn in a
  fixed square box (`WorkspaceSymbol`) with two letters where there is none or it fails to load,
  decorative wherever a name stands beside it - the switcher's row, a navigation row's mark
  (`NavItem`'s `mark`), the header beside the name (§11.2).
* **An automation building block is drawn with its kind's icon from one table, falling back to its
  group's icon** (`apps/webapp/src/lib/automation/words.ts`), the same in the panel, the `+` popover
  and the card. Every icon that table names is declared in `build/icons.js`.

**A third-party brand mark is content, and the button stays ours**
([ADR-0069](../adr/ADR-0069-third-party-brand-marks.md)).

* A provider's sign-in button is `Button` with `tone="secondary"`, the label centred and the mark at
  the start edge. **No brand colour becomes a surface.**
* A brand mark's colours are data with an owner, not tokens: each carries the `lint-no-literals`
  exemption with its reason; each mark is reproduced as its owner publishes it — never recoloured or
  simplified, never `currentColor` unless its guideline is monochrome; each has a
  `THIRD-PARTY-LICENSES.md` entry naming the source, the guideline and the permitted use, written
  in `tools/licenses.md.tpl`. `make gate-licenses` (`scripts/check-brand-marks.sh`) refuses a mark
  without its entry, an entry without its mark, and a mark for a kind `IdentityProviderKind` does
  not have.
* A mark ships only where its owner's guideline clearly permits the sign-in use, and only for a
  provider preset. A provider without
  one gets a square tile with the first character of its name in one of the ten label colours,
  derived from the name. There is no logo upload.
* The marks live in `apps/webapp/src/lib/signin/ProviderMark.svelte` until a second client draws
  one; then they move into the design system with a story and a row in §4.

---

## 13. The grammar

Every screen follows eight rules, so that the product reads as one system and not as screens built
one at a time. G1–G4 are measured by a layout walk per screen at 390, 800, 1280 and 1600 pixels in
both modes; G5–G8 by the walks of each act.

| # | Rule |
|---|---|
| G1 | **One edge.** The trail, the title, the toolbar and the content of a page share one inline-start edge. |
| G2 | **One control size.** Every icon control in one region — the bar, a toolbar, a row — is the same square with the same hover shape; text buttons share one height per density. |
| G3 | **Text never breaks inside a word.** Names in rows, tabs, chips, menus and the tree are one line cut with an ellipsis and the full name as their title, or wrap between words where two lines are the drawing (a card's title); the tree's names are one line (user-experience.md §2.5); buttons never wrap. |
| G4 | **What is centred.** Empty states, a page's single message and a lone primary action are centred in their region; forms, lists, tables and settings start at the edge; a dialog's actions end at the inline end. |
| G5 | **Where feedback goes.** A field's error under the field, a summary at the form's top on submit and the focus on the first; a refused act as a toast with the reason; a page-wide problem as one banner under the page head; a done act as a toast with *Undo* where it can be undone; loading as a skeleton in place. |
| G6 | **One surface per job.** A dialog creates or decides; a popover changes one value; the entry panel shows one entry beside its list; a page holds settings. |
| G7 | **A menu holds one object.** An entry's menu acts on entries, a collection's on the collection, a hub's on the hub. |
| G8 | **Every field everywhere.** A value an entry carries is changed with the same editor in every place the entry is shown whole, and seen where it is summarised. |
