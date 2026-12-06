# Design systems study: composing a hub (Atlassian and Spectrum), 2026-11

Research for the hub-composition concept: a small always-on base (a list and a note), products and
options added where they are needed — views from a view bar's "+", abilities of a list in a
"Customise" panel, tools of a hub from "+ Add" in the sidebar — an administration page where an
admin allows or locks products for the workspace, and templates as bundles added to an existing hub.

Sources are the systems' own documentation, read 2026-11-23: the Atlassian Design System
(atlassian.design, "ADS"), Atlassian's product support pages, and Adobe Spectrum. Spectrum's site
now runs as "Spectrum Hub" (spectrum.adobe.com; `s2.spectrum.adobe.com` redirects there) with
component pages under `/web/rsp/components/<name>` whose text lives in fragments under
`/fragments/components/<name>/<section>`; those fragment URLs are cited. Several older
`spectrum.adobe.com/page/...` URLs now return 404 (switch, checkbox, cards, button, alert-dialog);
the content-writing pages under `/page/` still load. Items marked **[unconfirmed]** come only from
search snippets or community posts, not from a page that was read.

## 1. Turning features on and off

### What the systems prescribe

**Toggle vs checkbox — both systems agree on the core rule.**

- ADS *Toggle*: use a toggle "to turn something on or off instantly", where a physical switch would
  work; toggles "should never require people to press a button to apply the settings"; a toggle does
  not belong inside a submitted form; use a checkbox when the choice needs a button press to apply.
  Keep the label the same in both states; explain what happens on switching; if the toggle is
  disabled, explain why, with visually hidden text so screen-reader users know the option exists.
  <https://atlassian.design/components/toggle/usage>
- ADS *Checkbox*: for choosing zero-to-many related options and "when the user must explicitly
  confirm before settings apply"; avoid disabled checkboxes that must stay reachable — use
  validation instead. <https://atlassian.design/components/checkbox/usage>
- Spectrum *Switch*: a switch communicates **activation** (a setting on/off); a checkbox
  communicates **selection**; a switch cannot show a partial state — use a checkbox then. Mixed
  values show as off; a parent switch is off unless all children are on, and turning it on turns all
  children on. Use the emphasized style in forms and settings.
  <https://spectrum.adobe.com/fragments/components/switch/usage-guidelines>
- Spectrum *Checkbox*: "Don't use checkboxes to turn settings on or off. Use switches"; only
  checkboxes can show an error state; every checkbox group needs a label.
  <https://spectrum.adobe.com/fragments/components/checkbox/usage-guidelines>
- Spectrum switch content: 1–3 words, usually a noun; never "Turn on…/Turn off…" in the label; keep
  labels in one view parallel (all nouns or all verbs); neutral tone; sentence case.
  <https://spectrum.adobe.com/fragments/components/switch/content-standards>

Neither system's toggle/switch page says whether a switch change is immediate in Spectrum (the
Spectrum usage fragment is silent; ADS is explicit). **[gap in Spectrum]**

**Destructive switches and confirmation.**

- ADS warning-message writing: the "Confirm a risky action" pattern — ask whether to proceed, explain
  why one might not, a commit button and a cancel button, and **state whether the action can be
  undone**; specific verb buttons ("Remove"), never vague ("Done").
  <https://atlassian.design/foundations/content/designing-messages/warning-messages>
- ADS *Form*: destructive actions get a confirmation step with an explicit final confirmation,
  buttons kept enabled. <https://atlassian.design/components/form/usage>
- ADS *Modal dialog*: invasive, use sparingly; primary button mirrors the title ("Select a
  template" → "Select"); never open a dialog from a dialog.
  <https://atlassian.design/components/modal-dialog/usage>
- Spectrum *Alert dialog*: only for critical content the user must acknowledge; "Don't" use for
  "unnecessary confirmations"; one at a time; never nested.
  <https://spectrum.adobe.com/fragments/components/alert-dialog/usage-guidelines>. Content: the title
  states the outcome, not a question; the button repeats the title's verb ("Delete conversation" →
  "Delete"); the *destructive* variant makes the data impact clear.
  <https://spectrum.adobe.com/fragments/components/alert-dialog/content-standards>

**Dependencies — inline messages.**

- ADS *Section message*: for a section of a screen, when an action may be destructive or the person
  must act to continue; title states the issue; links name their destination ("About user
  permissions", not "Learn more"); no dead ends.
  <https://atlassian.design/components/section-message/usage>
- ADS *Inline message*: small, in context, icon + optional title + up to five lines; a warning comes
  before the action and says what happens if the person proceeds.
  <https://atlassian.design/components/inline-message/usage>
- Spectrum *In-line alert* (S2 `InlineAlert`): non-modal message tied to objects in the view,
  variants neutral/informative/positive/notice/negative. <https://react-spectrum.adobe.com/InlineAlert>

**Disabled vs hidden, with a reason — the two systems differ in mechanism, agree in intent.**

- ADS *Button*: avoid disabling buttons; disabled buttons do not explain themselves, leave the tab
  order, get no hover/focus; "Never put tooltips on disabled buttons"; don't disable submit.
  <https://atlassian.design/components/button/usage>
- ADS *Tooltip*: no tooltips on disabled or non-interactive elements; essential information never
  only in a tooltip. <https://atlassian.design/components/tooltip/usage>
- ADS *Dropdown menu*: "Don't use disabled triggers."
  <https://atlassian.design/components/dropdown-menu/usage>
- Spectrum *Contextual help*: use it "to explain why a component is disabled and how to enable it";
  don't make the disabled component itself focusable or hoverable to show the reason; don't hide
  essential information in contextual help.
  <https://spectrum.adobe.com/fragments/components/contextual-help/usage-guidelines>
- Spectrum *Tooltip*: no crucial information, no links or actions inside.
  <https://spectrum.adobe.com/fragments/components/tooltip/usage-guidelines>

Net: put the reason **next to** the control in visible text or in a contextual-help popover, never in
a tooltip on the disabled control.

### How Atlassian applies it

- **Jira space Features page**: space ⋯ → *Space settings* → *Features*; "use the toggles to enable
  and disable features"; Atlassian advises to "only enable the features your team needs and disable
  everything else". Enabling a feature is separate from showing it: a view is added to the space
  navigation via "+" → *Add to navigation*.
  <https://support.atlassian.com/jira-software-cloud/docs/enable-agile-features-in-team-managed-projects/>
  Turning on Releases adds a *Fix versions* field and a *Releases* tab.
  <https://support.atlassian.com/jira-software-cloud/docs/enable-releases-and-versions>
  The card layout of the page, data handling on turn-off and confirmations are not documented on the
  pages read. **[unconfirmed]**
- Company-managed Jira spaces cannot toggle features — "Once you've picked a template, you're locked
  into the features that come with it." A cautionary example for "templates as bundles".
  <https://support.atlassian.com/jira-software-cloud/docs/how-do-features-differ-based-on-project-type/>
- **Confluence space Features**: *Space settings* → *General* → *Features* (Blogs, Calendars,
  Analytics, Automation, Whiteboards, Databases, Smart Links, Folders, Live docs, Slides); "Turning
  a feature off hides it from view"; existing content is not deleted; automations and apps still
  reach it; only app and space admins can change it.
  <https://support.atlassian.com/confluence-cloud/docs/edit-features-for-a-space/>
- Gap reported by customers: no site-wide off switch for whiteboards/databases (request closed as
  "Won't Do"), and a bug where a space-disabled whiteboard can still be created through a macro.
  <https://jira.atlassian.com/browse/CONFCLOUD-78127>,
  <https://jira.atlassian.com/browse/CONFCLOUD-84264> **[unconfirmed: search snippets]**
- Jira site-wide *Beta features* page: admins toggle a beta for all users.
  <https://support.atlassian.com/jira-cloud-administration/docs/enable-and-disable-beta-features/>
  **[unconfirmed: search snippet]**

## 2. Adding things in place

- **View bar "+"**: Jira's space navigation has a "+" that lists available views; choose one →
  *Add to navigation*; tabs are reordered by drag or ⋯ → move left/right; ⋯ → *Remove*; ⋯ → *Set as
  default*; "A space must always have a default tab"; List and Apps tabs cannot be removed; changes
  are visible to everyone in the space; only space/board admins may change them.
  <https://support.atlassian.com/jira-software-cloud/docs/manage-and-customize-the-project-navigation/>
- **Tabs**: ADS — tabs switch views in one context, few tabs, 1–2-word labels that don't overlap,
  ordered by importance, never to move between pages.
  <https://atlassian.design/components/tabs/usage>. Spectrum — tabs for sections of equal
  importance; on overflow scroll or collapse into a picker, never truncate labels; all tabs with
  icons or none; icon-only tabs need a tooltip; not a step flow; avoid nested tabs.
  <https://spectrum.adobe.com/fragments/components/tabs/usage-guidelines>
- **More (•••) menus**: ADS *Dropdown menu* — 5–15 items; group long lists under titled groups; verbs
  for actions ("Move"), nouns for links; no articles ("Add flag"); nested menus at most two layers;
  focus locked inside, first item focused when opened from the keyboard.
  <https://atlassian.design/components/dropdown-menu/usage>. Spectrum *Menu* — sentence case; an
  ellipsis only when the command needs more input.
  <https://spectrum.adobe.com/fragments/components/menu/usage-guidelines>
- **Add buttons**: ADS — one primary action per area; verb + object labels; buttons for actions,
  links for navigation. <https://atlassian.design/components/button/usage>. Spectrum — labels 1–2
  words (max 4, <20 characters), verbs that name the outcome, sentence case; a button may open a
  popover of options that "extend and parallel the button's action".
  <https://spectrum.adobe.com/fragments/components/button/content-standards>,
  <https://spectrum.adobe.com/fragments/components/button/usage-guidelines>. Spectrum *Action
  button*: icon-only needs a tooltip with name and shortcut; group only actions of one family.
  <https://spectrum.adobe.com/fragments/components/action-button/usage-guidelines>
- **Empty states with a primary action**: ADS *Empty state* — header required; optional
  illustration, description and buttons; tone by situation (first-use motivating, cleared
  celebratory, no-results neutral); verbs like Try/Create; few calls to action.
  <https://atlassian.design/components/empty-state/usage>. ADS writing separates the *blank slate*
  (never used) from the *empty state* (cleared).
  <https://atlassian.design/foundations/content/designing-messages/empty-state>. Spectrum
  *Illustrated message* — say what the empty state means and what to do next; a button for the
  primary action (more visible than a link); no promotions or unrelated upsells; one high-attention
  (gradient) illustration per view at most.
  <https://spectrum.adobe.com/fragments/components/illustrated-message/usage-guidelines>
- **App switcher and apps in navigation**: ADS *Navigation system* — the top nav holds only global,
  cross-app actions (`TopNavStart`: side-nav toggle, logo, app switcher; `TopNavMiddle`: search,
  create; `TopNavEnd`: help, notifications, settings, profile).
  <https://atlassian.design/components/navigation-system/migration-guide>. In Jira and Confluence
  *Apps* sits in the sidebar; admins open ⋯ next to *Apps* to find and manage Marketplace apps.
  <https://support.atlassian.com/navigation/docs/what-is-the-new-navigation-in-jira/>,
  <https://support.atlassian.com/navigation/docs/what-is-the-new-navigation-in-confluence/>.
  Atlassian Home: the switcher at the top switches sites or apps; the sidebar lets people "explore
  apps across Atlassian".
  <https://support.atlassian.com/navigation/docs/what-is-the-new-navigation-in-atlassian-home/>
- **Templates**: Confluence's template browser — filter by category, search, hover preview,
  *Use template*. <https://support.atlassian.com/confluence-cloud/docs/create-a-page-from-a-template/>
  **[partly unconfirmed: the steps came from a search snippet]**

## 3. Navigation

- **Structure (ADS, 2025 new navigation)**: top bar reduced to universal actions (search, create);
  product navigation moved into a resizable, collapsible, user-customisable side nav
  (<https://www.atlassian.com/blog/announcements/introducing-new-navigation>, 2025-03-16). The team
  folded hundreds of custom components into three — *menu button*, *flyout menu*, *expandable
  menu* — and states the lesson "consistency doesn't mean everything has to be identical", with
  progressive disclosure so newcomers get a simple experience and power users keep advanced
  functionality. <https://www.atlassian.com/blog/design/designing-atlassians-new-navigation>. Layout
  slots: Root, Banner, TopNav, SideNav (Header/Body/Footer), Main, Panel; menu items `LinkMenuItem`,
  `ButtonMenuItem`, `MenuSection`, `MenuSectionHeading`; nesting by expandable items; skip links via
  `useSkipLink`. <https://atlassian.design/components/navigation-system/migration-guide>
- **Sidebar contents (Jira)**: *For you*, *Recent*, *Starred*, *Apps*; *Spaces* (expand to navigate
  inside one); *Dashboards*, *Assets*, *Goals*; *More* holding further items and *Customize sidebar*.
  <https://support.atlassian.com/navigation/docs/what-is-the-new-navigation-in-jira/>. Confluence
  shows starred spaces when no space is open, and the space's content tree when one is.
  <https://support.atlassian.com/navigation/docs/what-is-the-new-navigation-in-confluence/>
- **Customize sidebar**: *More* → *Customize sidebar*; **checkboxes** show/hide items, drag or
  arrow keys reorder; personal to the account; changes apply instantly and persist; Atlassian
  advises keeping the sidebar short and adding items only when used regularly.
  <https://support.atlassian.com/navigation/docs/navigation-best-practices/>. Two levels of
  customisation therefore exist: personal (sidebar) and shared, admin-only (space tabs).
- **Side navigation (Spectrum)**: at most three levels; icons consistent within a level; 1–2-word
  labels (max 3), no truncation except user-generated names; generous width; a top-level item either
  navigates and expands or only expands — one behaviour throughout.
  <https://spectrum.adobe.com/fragments/components/side-navigation/usage-guidelines>
- **Page header (ADS)**: optional breadcrumbs, title (sentence case, avoid truncation), right-aligned
  actions; one page header per page, never in a dialog or drawer.
  <https://atlassian.design/components/page-header/usage>

## 4. Onboarding and progressive disclosure

- ADS *Spotlight* (the current package; the older *Onboarding* package is deprecated): aim for one
  step; tours at most three steps on one screen with a step count; dismiss always present, top
  right; headline ≤27 characters starting with a verb, body ≤75; "Done" to close, "Next"/"Back" in
  tours; never for upsells; "If a UI needs frequent spotlights, the core experience may need
  simplifying". <https://atlassian.design/components/spotlight/usage>
- ADS *Onboarding* (deprecated) still documents two patterns for existing users — *new experience*
  (dismissible entry, two to three benefits) and *new or updated feature* (passive pulse) — one
  spotlight at a time, limited pulses, not for brand-new sign-ups; it points to a *benefits modal*
  as the alternative. <https://atlassian.design/components/onboarding/usage>
- ADS voice: be "less bold and more practical" with new or trial users; "Don't overwhelm new users
  with bold, open-ended guidance. Be more prescriptive."
  <https://atlassian.design/foundations/content/voice-tone>
- Spectrum *Writing for onboarding*: tailor to experience and goals; one tool per tutorial; under
  about ten steps; set expectations first; coach marks, tours, empty states, banners, cards, tooltips
  as techniques; light words ("try", "explore"), define jargon, one technical term per sentence.
  <https://spectrum.adobe.com/page/writing-for-onboarding/>
- Learn-more: ADS link text names its destination, not "Learn more"
  (<https://atlassian.design/components/section-message/usage>); contextual help may link onward
  but holds nothing essential
  (<https://spectrum.adobe.com/fragments/components/contextual-help/usage-guidelines>).

## 5. Settings and administration

- **Forms (ADS)**: one column; visible labels above fields, nouns not verbs; required fields marked
  with an asterisk and a legend; helper text instead of placeholders; inline validation; one primary
  action with a link-style Cancel; never disable submit — explain what is missing; sections with a
  concise title and short description; smart defaults, no unneeded optional fields.
  <https://atlassian.design/components/form/usage>
- **Help text (Spectrum)**: a description and an error share one slot; the error replaces the
  description and keeps its essential information; show the solution, not only the problem.
  <https://spectrum.adobe.com/fragments/components/help-text/usage-guidelines>
- **Contextual help (Spectrum)**: a quiet icon-only button next to a section header opening a popover
  for view-level explanations; help text for anything critical.
  <https://spectrum.adobe.com/fragments/components/contextual-help/usage-guidelines>
- **State labels**: ADS *Lozenge* — for status, system state, permissions, promotional labels;
  semantic colours only for semantic meaning; sentence case, short; not interactive (use a lozenge
  dropdown for an inline switcher); never colour alone ("Off track", "Blocked").
  <https://atlassian.design/components/lozenge/usage>. Spectrum *Badge* — text label where possible;
  one badge per item; blue sparingly (it reads as an accent button); icon-only badges need a tooltip.
  <https://spectrum.adobe.com/fragments/components/badge/usage-guidelines>. Spectrum *Status light* —
  always with a text label; status colours only for status.
  <https://spectrum.adobe.com/fragments/components/status-light/usage-guidelines>
- **Admin hub in practice**: Atlassian keeps space feature settings inside the space (space admin)
  and site-level betas in a system page (site admin); Confluence offers no site-wide lock for
  space features (see §1). A dedicated ADS "settings page" pattern (left nav + sections) was not found
  on atlassian.design. **[unconfirmed whether one exists]**

## 6. Cards and tiles for choosing

- Spectrum *Card* (S2): `Card` for a selectable or navigable object (preview, title, description,
  footer, optional `ActionMenu`); `AssetCard`, `UserCard`, `ProductCard` (footer call to action);
  `CardView` for many cards with keyboard navigation, selection, loading and empty states.
  <https://react-spectrum.adobe.com/Card>. Usage: cards show "a taste" of the information, never
  overloaded; buttons only in the footer of standard cards (quiet cards have none); align groups of
  cards to the grid; no autoplay. <https://spectrum.adobe.com/fragments/components/cards/usage-guidelines>
- Spectrum selection: either a selection mode that shows a checkbox on every card or a checkbox on
  hover; an explicit *View*/*Open* button when a card has two or more actions
  (<https://spectrum.adobe.com/page/cards> — **[unconfirmed: search snippet, the page now 404s]**).
  *Quick actions* are deprecated because whole-card clicks conflict with nested actions; use an
  *Action bar* for single and bulk actions on selected items.
  <https://spectrum.adobe.com/fragments/components/action-bar/usage-guidelines>
- Atlassian template galleries: category filter, search, hover preview, *Use template* (§2). ADS
  checkbox/indeterminate rules apply to bundle contents
  (<https://atlassian.design/components/checkbox/usage>).

## 7. Content and voice

- **Atlassian**: voice "bold, optimistic, and practical with a wink"; six principles (inform,
  empower, encourage, motivate, satisfy, delight); no jokes when people are blocked; consistent
  vocabulary across apps. <https://atlassian.design/foundations/content/voice-tone>. Errors: what
  happened, what it affects, what to do; "we" not "you"; avoid "please" and "sorry"; don't invent a
  cause. <https://atlassian.design/foundations/content/designing-messages/error-messages>. Warnings
  come before the action; 3–4-word titles; say whether it can be undone.
  <https://atlassian.design/foundations/content/designing-messages/warning-messages>. Empty states:
  short, a next step, imperative CTA, "give flowers not puppies".
  <https://atlassian.design/foundations/content/designing-messages/empty-state>
- **Spectrum**: voice *rational*, *human*, *focused*; tone from motivational (rare) to instructive
  (most often) to supportive (rare); "only name things when necessary" — avoid creating new
  concepts. <https://spectrum.adobe.com/page/voice-and-tone/>. Errors: prevent first, lead with what
  happened, a clear next step, "we" for the interface and "you" for the person, never blame, "sorry"
  only for serious cases such as data loss; pick the component by consequence (alert dialog rare,
  in-line alert to aggregate, toast for low-consequence).
  <https://spectrum.adobe.com/page/writing-for-errors/>
- **Toggles**: label is a noun naming the setting, unchanged by state, no "Turn on/off" (both
  systems, §1).

## 8. Accessibility

- Switch keyboard: Tab/Shift+Tab move, Space or Enter toggles; WCAG 2.2 items: semantic role, not
  colour alone, text contrast 4.5:1 (3:1 large), non-text and focus indicator 3:1, usable at 200 %
  text, no keyboard trap, meaningful focus order.
  <https://spectrum.adobe.com/fragments/components/switch/accessibility>
- ADS: keyboard support built into components; 4.5:1 text, 3:1 large text and graphics; colour
  never the only carrier; visible labels; respect reduced motion.
  <https://atlassian.design/foundations/accessibility>
- Toggle labels associated by `id`/`htmlFor`; hidden text announcing unavailable options
  (<https://atlassian.design/components/toggle/usage>). Disabled buttons leave the tab order, hence
  avoid them (<https://atlassian.design/components/button/usage>).
- Tabs: arrow keys between tabs, Tab into content (<https://atlassian.design/components/tabs/usage>).
  Dropdown: focus locked, first item focused (<https://atlassian.design/components/dropdown-menu/usage>).
  Modal: title required, close button, Esc, focus returns to the trigger
  (<https://atlassian.design/components/modal-dialog/usage>). Spotlight: headline is the accessible
  name; focus order defined (<https://atlassian.design/components/spotlight/usage>). Lozenges are not
  focusable, so never truncate them (<https://atlassian.design/components/lozenge/usage>).
  Sidebar reorder by arrow keys as well as drag
  (<https://support.atlassian.com/navigation/docs/what-is-the-new-navigation-in-jira/>).

## Synthesis: design rules for hub composition

1. **Switch for an ability that takes effect at once; checkbox where a Save follows.** The list's
   "Customise" panel and a hub's tools use switches that apply immediately; the admin page, if it
   gathers several choices and a Save, uses checkboxes — never a switch inside a submitted form.
   (Both: ADS Toggle/Checkbox, Spectrum Switch/Checkbox.)
2. **Switch labels are nouns naming the ability** ("Due dates", "Estimates"), constant in both
   states, parallel within the panel, sentence case, no "Turn on". (Spectrum content standards; ADS
   Toggle.)
3. **Every switch carries one line saying what it adds**, visible, not in a tooltip. (ADS Toggle
   "explain what happens"; ADS/Spectrum Tooltip "no essential information".)
4. **Turning off hides, never deletes, and says so** next to the switch ("Your entries stay; turn it
   on again to see them"). Only a removal that loses data gets a confirmation, in the "Confirm a
   risky action" form with a verb button and an undo statement. (Atlassian Confluence Features
   behaviour; ADS warning messages; Spectrum alert dialog — no unnecessary confirmations.)
5. **Separate "enabled" from "shown"**: adding a view to the view bar and enabling an ability are two
   acts, as in Jira's Features vs *Add to navigation*; the "+" on the view bar may enable on the fly
   only when nothing else depends on it. (Atlassian Jira.)
6. **The view bar's "+" opens a menu of the views not yet added**, grouped and titled, verbs for
   actions, at most two levels; each tab's ⋯ holds Rename, Move left/right, Set as default, Remove;
   the default view cannot be removed. (ADS Dropdown menu; Jira space navigation.)
7. **Tabs never truncate**; on overflow scroll or collapse into a picker; icons on all tabs or none.
   (Spectrum Tabs; ADS Tabs.)
8. **One primary action per area**: "+ Add" in the sidebar is the hub's primary add; the view bar's
   "+" and the panel are secondary. (ADS Button.)
9. **A locked or unavailable option stays visible, enabled-looking only if it does something**: show
   it with a lozenge ("Locked", "Off") and a visible reason or a contextual-help popover beside it
   ("Your admin has turned this off for the workspace"); never a tooltip on a disabled control,
   never a disabled menu trigger. (ADS Button/Tooltip/Dropdown; Spectrum Contextual help.)
10. **Hide rather than disable when the person can do nothing about it and the option has no
    teaching value** — but in the admin's own view, always show locked items with their state.
    (Inferred from ADS Button/Toggle and Spectrum Contextual help; neither states this rule outright.)
11. **Dependencies are announced inline before the action** with an inline or section message that
    names the consequence and offers the fix as a link ("Turn on Dates first"). (ADS Inline/Section
    message.)
12. **Admin page = one-column form in titled sections**, helper text under each item, inline
    validation, Save never disabled, a section message at the top for workspace-wide effects. (ADS
    Form/Section message; Spectrum Help text.)
13. **State uses one lozenge per item with semantic colour and words** ("Locked", "Off", "Beta");
    no colour-only dots; status colours not reused for categories. (ADS Lozenge; Spectrum Badge and
    Status light.)
14. **Templates and products are cards with a short preview**, footer button for the action, an
    explicit *Preview* and *Add* rather than a whole-card click that competes with inner actions;
    multi-select through checkboxes and an action bar, not quick actions. (Spectrum Card/Action bar;
    Confluence template browser.)
15. **A bundle shows what it will add before it is added** — a checkbox list of its parts, with
    indeterminate state for partly present parts, and a dialog whose primary button repeats the
    title ("Add template" → "Add"). (ADS Checkbox/Modal; Spectrum alert-dialog content.)
16. **Empty base content shows a blank slate with one primary button** (Create the first entry) and
    at most one secondary link; no upsell of unrelated products in an empty state. (ADS Empty state;
    Spectrum Illustrated message.)
17. **Progressive disclosure through the base, not tours**: a newcomer sees list + note and one
    "+ Add"; a spotlight only for a new ability, one step, dismissible, headline ≤27 characters.
    (ADS Spotlight; Atlassian navigation design blog; Spectrum Writing for onboarding.)
18. **Two layers of sidebar customisation, named as such**: personal show/hide/reorder through
    *More → Customise sidebar* (applies instantly, only to me) and shared hub tools (hub admins,
    everyone sees). (Atlassian navigation support pages.)
19. **Sidebar labels 1–2 words, at most three levels, one expand behaviour, icons consistent per
    level, no truncation except user-made names.** (Spectrum Side navigation; ADS navigation
    system.)
20. **Top bar holds only global actions** (switcher, search, create, notifications, settings,
    profile); hub-specific tools live in the sidebar. (ADS Navigation system.)
21. **One vocabulary across products**: "Add" for putting something into a hub, "Remove" for taking
    it out of view, "Delete" only for data loss; no new concepts where a plain word serves.
    (Atlassian voice "consistent vocabulary"; Spectrum "only name things when necessary".)
22. **Errors and warnings follow one shape**: what happened, effect, next step; "we" for the system;
    no "sorry" unless data is lost; links that name their destination. (Both.)
23. **Keyboard parity for every composition gesture**: reorder by arrow keys as well as drag, menus
    with focus lock, switches on Space/Enter, focus returned to the trigger after a dialog, 3:1
    focus indicator. (Spectrum Switch accessibility; ADS components; Jira sidebar.)
24. **Admin locks must hold on every creation path** (menu, slash command, template, API), not only
    in the menu that lists products. (Lesson from the Confluence macro bug report — **[unconfirmed]**.)

## Anti-patterns both warn against

- A toggle that needs a Save, or a checkbox used for an on/off setting.
- Tooltips on disabled controls; essential information hidden in tooltips or help popovers.
- Disabled submit or disabled menu triggers with no explanation.
- Confirmations for reversible, minor actions; dialogs opened from dialogs.
- Truncated tab, navigation or lozenge labels; mixed icon/no-icon items in one level.
- Colour as the only signal of state.
- Many primary calls to action in one area; generic labels ("OK", "Submit", "Learn more").
- Multi-step tours for things the interface should make obvious; upsells in spotlights or empty
  states.
- Whole-card clicks competing with nested actions (Spectrum deprecated quick actions).
- Blame, jokes or invented causes in errors.

## What to take from which system

- **From Atlassian**: the information architecture — top nav for global actions, a customisable
  sidebar with *Recent/Starred/Spaces/Apps* and *More → Customise sidebar*, per-space tabs with "+"
  and ⋯ (default, reorder, remove), a Features page that hides without deleting; the
  toggle-applies-instantly rule; the strong "don't disable, explain" stance; lozenges for state;
  spotlight limits; the message-writing patterns (warning, error, empty state, "Confirm a risky
  action").
- **From Spectrum**: switch/checkbox semantics with parent and mixed states (useful for bundles), the
  precise label content standards, contextual help as the place for "why is this unavailable",
  help-text that swaps description and error, tabs overflow into a picker, side-navigation limits,
  card and action-bar selection (no quick actions), the alert-dialog content rules, and the explicit
  WCAG 2.2 component checklists.
- **Where Atlassian falls short** (and the suite should not copy): no workspace-wide lock for space
  features, a lock that can be bypassed through another creation path, and company-managed spaces
  whose template fixes the features for good.

## Unconfirmed or not found

- Layout of Jira's Features page (cards vs list), what happens to sprint/estimate data on turn-off,
  and whether it confirms — not on the pages read.
- Confluence site-wide lock absence and the macro bypass — from issue-tracker search snippets.
- Jira Beta features page details and the Confluence template-browser steps — search snippets.
- Spectrum card selection mode/hover checkbox and View/Open guidance — snippet of a page that now
  returns 404.
- Whether Spectrum prescribes immediate effect for switches — not stated in the fragment read.
- An ADS "settings page" pattern and a dedicated benefits-modal page — not found.
- The ADS side-navigation usage page under the navigation system is restricted to Atlassians per
  search results; only the migration guide was readable.
