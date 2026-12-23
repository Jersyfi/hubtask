# Open items — the clients

The web app, the sync engine, the editor, the whiteboard package, the design system and the
website as the concept [Open items](../README.md) changes them: each component against its scene,
the stores, the device's copy and the offline queue, the realtime client, every locale key with its
words, keyboard, focus and screen-reader behaviour, the tokens, and the walk that proves each
use-case check. Names and numbers come from the ledger, [`README.md`](./README.md); the scenes are
those of the concept's §7, drawn in [`../mockups.html`](../mockups.html).

Read on `main` at `05ba18b48`. Paths: `W/` is `apps/webapp/src/lib/`, `DS/` is
`packages/design-system/src/`, `WB/` is `apps/webapp/src/lib/whiteboards/`, `SE/` is
`packages/sync-engine/src/`.

## How every stage holds the rules of the clients

- **Words.** A component calls `t('code', params)`; every new key stands in `locales/en.json` and
  `locales/de.json`, the two locales the repository ships. The words follow
  `docs/design/voice-and-tone.md`: second person, plain, no blame, German in the informal *du*. A
  problem code's words are in `contract.md`; where this file repeats one, `contract.md` is binding.
- **Values.** No colour, spacing, radius or duration outside `tokens.json` (rule 15). Each stage
  names the tokens its components read. A new token is a design-system change of its own
  (`packages/design-system/AGENTS.md`), released by point 10.
- **Transport.** No `fetch`, no IndexedDB, no `EventSource` in the web app: every request goes
  through `@hubtask/sync-engine`. The engine merges nothing and rolls nothing back.
- **The announcer.** One live region in the frame (`W/announce.svelte.ts`, region in
  `W/frame/AppFrame.svelte:1142`). No component adds an `aria-live` of its own.
- **Where the reasons come from.** The keyboard, focus and screen-reader behaviour below takes its
  patterns from the design study `research-design.md`; its sources stay in that note.

## How a check is walked

- A walk is a suite in `apps/webapp/e2e/`, run with `make e2e SUITES="<suites>"`. Its top comment
  names the checks it proves (`apps/webapp/e2e/AGENTS.md`).
- Every walk of a changed screen runs at **1440 wide** and at **390 × 844**, each in the **light and
  the dark** colour scheme, unless the check names a width, in which case it walks that width
  (the e2e rule "no check walked at other widths than it names").
- A walk that changes something asserts the request that left the browser and what the screen
  shows afterwards. A check that crosses the server is proven by a server test of the same
  operation and, where a screen shows its outcome, by a walk as well; both stand in the use case's
  `checked_by`. A check whose outcome no screen shows apart from what the device's copy holds
  (UC-SYN-04 check 1) is proven by the engine's and the server's tests alone, and says so.
- A suite named below that does not exist today is marked *new*. A suite marked *chosen here* is the
  one that cites the check today; the step confirms it.

---

## §1 Stage 1 — Supply chain and CI

No component, store or locale key changes. Two walks hold what the raised packages touch:
`make e2e SUITES="entry fileviewer"` — the editor's diagram rendering (the diagram library with the
raised sanitiser) and the file viewer. The website's Apple-silicon sentence is stage 8's.

---

## §2 Stage 2 — Files, erasure and privacy

### Family: privacy cases

Cases are online only (`W/data/privacy.svelte.ts:117,165-166`); nothing of them enters the device's
copy.

- **`apps/webapp/src/views/PrivacyView.svelte`** — scene `privacy-list`. A waiting case shows the
  state *Waiting for you* with its icon and the reason's one line under the person; the *State*
  filter gains *Waiting for you*; a waiting case counts among the open ones. States: full with a
  waiting case, empty, refused (member, auditor), offline as today.
- **`apps/webapp/src/views/PrivacyCaseView.svelte`** — scenes `privacy-case-owner`,
  `privacy-case-admin`. `isOpenCase` admits `BLOCKED`. A warning banner names the reason (one
  state per reason: rule, integration, last owner, gave up) and the moment it began to wait.
  For an owner: *Start again*; for an administrator: the sentence that only an owner can start it
  again, and no button. *Mark it answered* is not offered while it waits (today offered at
  `:104-110`).
- **`apps/webapp/src/lib/privacy/ConfirmEraseDialog.svelte`** — scene `privacy-restart`. The *Start
  again* confirmation uses the erasure's confirmation; its two sentences change (below). Refused at
  once for the last owner with `memberships.last_owner`. Offline: the existing "needs a connection"
  refusal.
- **`W/data/privacy.ts`** — `refusalPhrase` (new) words a refusal; `keptPhrase` gains the
  integration line (today `:112-118`).
- **`W/privacy/words.svelte.ts`** — `statusTone('BLOCKED')` is `warning`.
- **The audit view** (`apps/webapp/src/views/AuditView.svelte`, words from `W/audit/words.ts:34-38`)
  — scene `privacy-trail-entry`. The trail words an entry as "{thing} {verb}" from the action's
  first and last parts (`W/audit/words.ts:17-23`). `dsr.blocked` finds the thing "Privacy request"
  (`app.audit.thing.dsr`) and, with the new `app.audit.verb.blocked`, reads "Privacy request
  stopped". The columns stay today's: What, When, Who, About and Outcome
  (`AuditView.svelte:187-191`); no column is added.

### Family: pictures

- **`W/profile/PictureField.svelte`**, **`W/servicedesk/DeskLogoPanel.svelte`**,
  **`W/workspace/BrandingPicture.svelte`** — scene `pictures-refused`. A refusal for type or size is
  drawn by the existing problem rendering (`W/problem.ts`); `media.picture_too_large` gets its words
  in `contract.md`. The pickers already offer the four types (`PictureField.svelte:88`,
  `DeskLogoPanel.svelte:80`). No new component.

### Family: a board's files

- **`W/data/whiteboards.ts`** — `placeCarried` (`:127-131`) adopts `placeTemplateFiles`' rewrite
  (`:139-156`), so an object names the `placed_media_id` the server answers. Called from
  `WB/stage/Stage.svelte:640`, `WB/store/BoardStore.svelte.ts:2623`,
  `apps/webapp/src/views/ContentsView.svelte:305`. After point 13. No scene: nothing visible
  changes but which file the object names.
- **A page's files** (#1963, after point 13). The page's attach reads the answer's new
  `placed_media_id` and writes that file into the body, as the board does. The office editing door
  sends `holder`, the board, page or entry the person opened the file from
  (`startMediaEditing`); without it, as from an older app, the server asks only at the place the
  file was first put and otherwise opens it read only (`application.md` §2.6). No scene.
- #2030 has no screen of its own. A refused attach of a marked file shows the existing
  `media.not_found`. Deleting a file that an entry, a board or a page shows is refused with
  `media.still_referenced`, whose words change (`contract.md` §2.3): "This file is still shown on an
  entry, a board or a page, so it is not deleted. It is removed once nothing shows it any more." The
  web app sends no `DELETE /media/{id}` (`W/data/media.svelte.ts:15`); a person meets the refusal
  through the API, `hubctl` or an agent.

### Locale keys

New, en and de:
- `app.privacy.status_blocked` — en: "Waiting for you" — de: "Wartet auf dich"
- `app.privacy.blocked_rule` — en: "Waiting: the person still runs automation rules ({rules}). Point
  them at another account or remove them, then start again." — de: "Wartet: Die Person betreibt
  noch Automatisierungsregeln ({rules}). Richte sie auf ein anderes Konto aus oder entferne sie,
  dann starte neu."
- `app.privacy.blocked_integration` — en: "Waiting: integrations still act as the person ({list}).
  Hand them to another account or switch them off, then start again." — de: "Wartet: In ihrem
  Namen arbeiten noch Integrationen ({list}). Übergib sie einem anderen Konto oder schalte sie ab,
  dann starte neu."
- `{list}` is built by `refusalPhrase` from the three parts below, each only where its count is
  above zero, joined by the locale's list (`Intl.ListFormat`, `type: 'conjunction'`, as
  `W/data/kudos.ts:35` does). The refusal's counts arrive as strings and are read as numbers.
- `app.privacy.integration_connectors` — en: "{count, plural, one {# inventory connector} other
  {# inventory connectors}}" — de: "{count, plural, one {# Inventar-Connector} other
  {# Inventar-Connectoren}}"
- `app.privacy.integration_hooks` — en: "{count, plural, one {# forge hook} other {# forge
  hooks}}" — de: "{count, plural, one {# Forge-Hook} other {# Forge-Hooks}}"
- `app.privacy.integration_agents` — en: "{count, plural, one {# agent} other {# agents}}" — de:
  "{count, plural, one {# Agent} other {# Agenten}}"
- `app.privacy.blocked_owner` — en: "Waiting: the person is this workspace's only owner. Give
  somebody else Owner, then start again." — de: "Wartet: Die Person ist der einzige Eigentümer
  dieses Workspace. Gib jemand anderem die Eigentümer-Rolle, dann starte neu."
- `app.privacy.blocked_gave_up` — en: "Waiting: the erasure did not finish after {attempts, plural,
  one {# attempt} other {# attempts}}, so it stopped. Start it again." — de: "Wartet: Die Löschung
  ist nach {attempts, plural, one {# Versuch} other {# Versuchen}} nicht fertig geworden und wurde
  angehalten. Starte sie neu."
- `app.privacy.blocked_export_gave_up` — the same for an access or portability case's export:
  en "Waiting: the export did not finish after …, so it stopped. Start it again." — de "Wartet:
  Der Export ist nach … nicht fertig geworden und wurde angehalten. Starte ihn neu."
- `app.privacy.blocked_since` — en: "Waiting since {at}" — de: "Wartet seit {at}"
- `app.privacy.restart` — en: "Start again" — de: "Neu starten"
- `app.privacy.restart_owner_only` — en: "Only an owner can start it again." — de: "Nur ein
  Eigentümer kann sie neu starten."
- `app.privacy.kept_waits_integration` — en: "Partly completed. The rest waits: integrations still
  act as the person ({list}). Hand them to another account or switch them off." — de: "Teilweise
  erledigt. Der Rest wartet: In ihrem Namen arbeiten noch Integrationen ({list}). Übergib sie
  einem anderen Konto oder schalte sie ab." `{list}` as above.
- `app.privacy.chip_state` — en: "State: {state}" — de: "Stand: {state}"
- `app.audit.verb.blocked` — en: "stopped" — de: "angehalten". With `app.audit.what` ("{thing}
  {verb}") the entry `dsr.blocked` reads "Privacy request stopped" — de: "Datenschutzanfrage
  angehalten".

Changed, the two confirmations, en and de:
- `app.privacy.confirm_erase_anonymize` — en: "{name}'s name, address, password, second factor,
  recovery codes, passkeys, single sign-on links, open sessions, allowed apps and every token and
  device go, and their authorship becomes a former user. What they wrote stays where other people
  rely on it. This cannot be undone." — de: "Name, Adresse, Passwort, zweiter Faktor,
  Wiederherstellungscodes, Passkeys, Single-Sign-on-Verknüpfungen, offene Sitzungen, erlaubte Apps
  und jedes Token und Gerät von {name} gehen, und die Urheberschaft wird die einer ehemaligen
  Person. Was {name} geschrieben hat, bleibt, wo andere darauf angewiesen sind. Das lässt sich
  nicht rückgängig machen."
- `app.privacy.confirm_erase_full_delete` — en: "{name}'s account goes with every way they signed
  in, and every comment they wrote goes with it. The entries they created stay, credited to
  nobody. This cannot be undone." — de: "Das Konto von {name} geht mit jedem Weg, sich anzumelden,
  und jeder Kommentar, den {name} geschrieben hat, mit ihm. Die angelegten Einträge bleiben, ohne
  Urheber. Das lässt sich nicht rückgängig machen."

With point 4's option (1) a kept account keeps its passkeys; the confirmations describe an erasure
that nothing keeps, as today.

### Keyboard, focus, screen reader

- The banner is a status, not an alert: it is read in the page's order. The state is shown by icon
  and words, never by colour alone.
- *Start again* opens the confirmation as a modal dialog; the focus lands on the safe answer
  (*Keep the case open*), as the erasure's confirmation does today (`safeAnswer`), and returns to
  *Start again* on close.
- After a start, the announcer says the case's new state once.

### Tokens

`--status-warning-surface`, `--status-warning-border`, `--status-warning-text` and
`--status-warning-accent` for the banner and the state's tone; `--text-subtle` for the reason line.
No new token.

### Walks

- UC-PRV-03's checks 5, 14 and new 15 and UC-PRV-01 checks 3, 4, 5, 9 — `make e2e SUITES="privacy"`
  (`apps/webapp/e2e/privacy.test.mjs`): a full deletion of a rule runner waits with its reason; the
  owner starts it again and the request leaves with `IN_PROGRESS`; an administrator sees the
  owner-only sentence and no button; a case that gave up after one attempt waits and offers no
  *Mark it answered*; the *State* filter finds it. Server side: `Request_test.go`,
  `Perform_test.go`, `Runner_test.go`. Unit: `W/data/privacy.test.ts`.
- UC-CNV-08 check 2 — `W/data/whiteboards.test.ts` (`placeCarried` rewrites to `placed_media_id`)
  with the server's placing test; walk `whiteboardmedia`: the placed object names the copy.
- UC-INS-22 check 2, UC-SVC-05 check 9 — server tests (`UploadGuard_test.go`, `Object_test.go`);
  the refusal's words are walked in `branding` (*chosen here*) for the workspace picture.

---

## §3 Stage 3 — The audit trail, the managed database, restore and the recovery doors

Only #1407 changes a screen, and only after point 17.

### Family: single mode

- **`apps/webapp/src/views/InstanceOverviewView.svelte:92-96`** — scene `instance-operators-single`.
  With the register empty in single mode, the operators tile says the single-mode sentence
  instead of `app.instance.digest_operators_sole`. Multi mode unchanged.
- **`W/data/source.ts`**, **`W/settings/control.ts:80`**, **`W/workspace/PolicySwitch.svelte`**,
  **`apps/webapp/src/views/QuotasView.svelte`**,
  **`apps/webapp/src/views/SignInSettingsView.svelte`** — scene `settings-source-single`. In single
  mode a setting from the installation reads "Applies to every workspace", never naming an
  installation. Which mode applies comes from the manifest the app reads at boot, never from a
  guess.

### Locale keys

New, en and de, each the single-mode twin of today's key; all wait for owner's point 17, and none
is written if the owner keeps today's words:
- `app.instance.digest_operators_single` (for `app.instance.digest_operators_sole`) — en: "You run
  this because nobody else is registered." — de: "Du betreibst das, weil niemand sonst eingetragen
  ist."
- `app.source.label_single` (for `label_instance`) — en: "Applies to every workspace" — de: "Gilt
  für jeden Arbeitsbereich"
- `app.source.locked_single` (for `locked_instance`) — en: "Locked for every workspace" — de: "Für
  jeden Arbeitsbereich gesperrt"
- `app.source.sentence_single` (for `sentence_instance`) — en: "Applies to every workspace." — de:
  "Gilt für jeden Arbeitsbereich."
- `app.source.locked_sentence_single` (for `locked_sentence_instance`) — en: "Applies to every
  workspace, and locked: it cannot be changed here." — de: "Gilt für jeden Arbeitsbereich und ist
  gesperrt: Hier lässt es sich nicht ändern."
- `app.source.ask_yourself_single` (for `ask_yourself`, today "You run this installation: change
  it under Installation.", `locales/en.json:3461`) — en: "You set this yourself, for every
  workspace: change it under {area}." — de: "Du legst das selbst fest, für jeden Arbeitsbereich:
  Ändern lässt es sich unter {area}." `{area}` is the label the navigation gives the area where
  the person changes it; which label single mode shows there was not read, so the words are a
  proposal for point 17. `ask_yourself_plan` likewise gets `ask_yourself_plan_single` — en: "You
  set this yourself, for every workspace: change it in the plan, under {area}." — de: "Du legst das
  selbst fest, für jeden Arbeitsbereich: Ändern lässt es sich im Plan, unter {area}."
- `app.signin_settings.locked_single` (for `app.signin_settings.locked_installation`,
  `locales/en.json:2844`) — en: "Applies to every workspace." — de: "Gilt für jeden
  Arbeitsbereich."
- `app.quotas.locked_single` (for `app.quotas.locked_installation`, `:6353`) — en: "Applies to
  every workspace" — de: "Gilt für jeden Arbeitsbereich"

The server's command line (#1616), terminal output only, no scene:
- `cli.workspace_usage` — extended: today's text (`locales/en.json:587`, de `:2196`) gains, after
  its last alternative and the same separator, `hubtask workspace grant-owner --workspace <short
  name> --email <address>` — de: `hubtask workspace grant-owner --workspace <Kurzname> --email
  <Adresse>`.
- `cli.workspace_owner_granted` — new — en: "The member is now an owner of the workspace
  {workspace}." — de: "Das Mitglied ist jetzt Eigentümer des Arbeitsbereichs {workspace}."

The address the operator typed is never printed back.

### Keyboard, focus, screen reader; tokens

No change: the words change, not the controls.

### Walks

- UC-INS-12 check 2, UC-INS-09 check 5 — `W/data/source.test.ts` and `W/settings/control.test.ts`
  (single mode and multi mode, red first); walks `make e2e SUITES="instanceoverview
  instancesettings"`: the overview in single mode with an empty register names neither an
  installation nor an operator; a locked setting's source line in single mode says "Applies to
  every workspace" and in multi mode keeps today's words.

---

## §4 Stage 4 — The copy on the device and the offline queue

### The device's copy

**Filing by the envelope (#1897).**
- Today: `StoredRecord` is `id, document, version, seenAt, sets?, hlc?, pending?, tombstone?`
  (`SE/schema.ts:25-53`). `ACCESS_REVOKED` runs `#deleteSubtree` (`SE/replica.ts:225-229`), which
  removes only records whose own document names a gone collection or container (`:308-338`) and
  skips the own collections (`:326`). `#upsert` (`:237-282`) never stores the envelope's
  `container_id`.
- Target: `StoredRecord.containerId?: string | null` (`data.md` §4.2), with three meanings that
  never mix: a string is the container the server filed the record under; `null` is "filed under
  no container", which every workspace-wide record is (entry types, link types, workflows, the
  workflow scheme, custom roles, portfolios, the inventory's catalogue, the agent registry); an
  absent key means "written before this build, not yet filed". `#upsert` writes the key on every
  record a pull or a snapshot delivers: the string where the envelope names a container, `null`
  where it names none. A prediction or a per-field delta that carries no envelope keeps the held
  value.
- The removal: the gone set by `parent_id` as today; every non-own record whose `containerId` is in
  it; a record without the key by today's document test; the conflicts whose entry was removed
  (their `theirs` holds another person's words). A record whose key is `null` stays. The queue,
  `rejected`, `files` and `live_unsent` stay.
- Existing copies (point 54): when the store holds a record without the key, the app asks once
  per device for `engine.resynchronise('filing')` (the precedent `fetchStructureAfresh`,
  `W/data/replica.ts:160-182`). When that snapshot completes, the engine deletes exactly the
  non-own records whose key is still absent: the snapshot should have rewritten them and did not,
  so the person can no longer read them. A record whose key is `null` is never deleted by it.
- **An answer after a revocation** (`SE/queue.ts:279-282`, `#adopt` `:324-332`). `settle` adopts an
  answer's `server_state` only into a record the copy still holds, as a prediction or as the
  earlier state. A record a revocation removed while the push was on its way is not brought back;
  the refused list keeps the mutation's outcome as today.
- The engine learns no product: it reads the envelope, never `hub_id`.

**The captured bytes (P-37).** `files` joins `OWN_COLLECTIONS` (`SE/replica.ts:35`), so `empty()`
(`:359-365`) keeps a captured file's bytes after `sync.cursor_too_old` (`SE/SyncEngine.ts:1400`), a
session that ended unasked (`release()`, `:1488-1505`) and a narrowed copy (`#holdScope`,
`:1544-1547`). `sync.capture_lost` gets its first words.

### The offline queue

**Three moves (#1810).**
- `W/data/replica.ts` `mutationFor` (`:1270-1400`) maps `POST /pages/{id}:move` to `PAGE_MOVE`,
  `POST /whiteboards/{id}:move` to `WHITEBOARD_MOVE` and `POST /containers/{id}:reorder` to
  `CONTAINER_REORDER`, only where the manifest answers `features.offline_moves: true`. A
  container's `:move` stays unmapped: a collection's move to another hub is online.
- The prediction writes the subject's place (a page: `parent_id` and its position; a board:
  `parent_page_id` and its rank; a container: `order_key`) with a key minted between the
  neighbours the copy holds (`SE/ordering.ts`), marked pending.
- `SE/queue.ts` `familyOf` and `subjectOf` (`:35-49`) learn the three kinds' entities.
- A refused move adopts the `server_state` the server answers (`SE/queue.ts:316-318`), so the row
  returns in the copy, not only on the screen.
- *Undo* after an offline move queues the opposite move, in order.

**The entry the copy lacks (#1894).** `mutationFor` answers `undefined` for `ITEM_PATCH`, `MOVE`,
`SET_ADD`, `SET_REMOVE` and the `*_PATCH` kinds that take the same path, when the copy holds no
record of the subject, as `timerOf` does (`W/data/replica.ts:1403-1430`). Online the write goes
direct; offline it is refused where it is made with `sync.needs_connection`. The engine does not
change.

**What the queue shows.** Three states, one vocabulary in every product, by icon and words:
*Waiting to be sent* (`app.nav.waiting`), refused with the server's reason, and put back where the
server's version won. A refused change whose subject the copy lost says "no longer available to
you" as its *where*.

### Family: the sidebar and the sync line

- **`W/frame/WorkspaceNav.svelte:659-663`** with the design system's navigation tree — scene
  `sync-move-offline`. Offline a move stands at once with *Waiting to be sent*; online it is sent
  once and the mark goes; a refused move returns the row and says why. Without the feature key,
  today's `app.nav.move_offline`.
- **`W/frame/SyncLine.svelte`**, **`W/data/queue.svelte.ts:17-85`** — scene `sync-queue-panel`.
  `whatOf` learns the three kinds; `whereOf` reads a page's, a board's or a container's title
  (today `titleOf` reads entries only, `:46-50`); a subject the copy lost reads
  `app.sync.where.unavailable`; a lost capture shows `sync.capture_lost`'s words.
- **`apps/webapp/src/views/ItemView.svelte`** — scene `sync-entry-not-held`. An offline write to an
  entry the copy lacks shows `sync.needs_connection` at the field instead of a partial entry.
- The sidebar after a revocation — scene `sync-hub-revoked`: the hub's pages and boards leave with
  it; an open page of that hub shows `app.live.access_revoked`.

### Locale keys

New, en and de:
- `app.sync.what.page_move` — en: "Page moved" — de: "Seite verschoben"
- `app.sync.what.whiteboard_move` — en: "Whiteboard moved" — de: "Whiteboard verschoben"
- `app.sync.what.container_reorder` — en: "Order in the sidebar changed" — de: "Reihenfolge in der
  Seitenleiste geändert"
- `app.sync.where.unavailable` — en: "No longer available to you" — de: "Für dich nicht mehr
  verfügbar"
- `app.nav.moved_waiting` — en: "{moved} Waiting to be sent." — de: "{moved} Wartet auf das
  Senden." (the announcer's words after a move that was queued, below)
- `app.nav.move_server_behind` — en: "This server cannot take a move made offline yet. Nothing
  changed - move it again." — de: "Dieser Server kann eine offline gemachte Verschiebung noch nicht
  annehmen. Nichts wurde geändert – verschiebe es erneut." (a move an older server refused as
  `sync.kind_unknown` during a rolling update: the person is online then)

First words for an existing code (binding words in `contract.md` §4):
- `sync.capture_lost` — en: "The file waiting on this device to be uploaded is no longer here, so
  it cannot be sent. Attach it again." — de: "Die Datei, die auf diesem Gerät auf das Hochladen
  gewartet hat, ist nicht mehr da und kann nicht gesendet werden. Hänge sie erneut an."

Reused: `app.nav.waiting`, `app.nav.move_offline`, `sync.needs_connection`,
`app.live.access_revoked`.

### Keyboard, focus, screen reader

- A move by keyboard (`Alt+ArrowUp`, `Alt+ArrowDown`, the vertical pair `DS/reorder.ts` uses) keeps
  the focus on the moved row offline as online; the announcer says the new place once and, when
  offline, that it waits to be sent.
- A refused move returns the row and the announcer says why; the focus stays on the row.
- State changes in the queue are announced batched, through the one announcer.

### Tokens

`--status-info-text` on `--status-info-surface` for *Waiting to be sent*, as the scene
`sync-move-offline` draws the row; `--text-danger` for the older server's sentence, which stands
under the tree of the row that was moved. It resolves to the scene's `--status-danger-text`, which
`lint-status.js` allows only over the danger surface. No new token.

### Walks

- UC-SYN-04 check 1 — `packages/sync-engine/test/replica.test.ts` (a revocation removes a page, a
  board, a board comment, a hub's entry type and a notes conflict, and keeps the queue and the
  refused list; both stores; the filing snapshot keeps an entry type and a workflow filed under no
  container and sweeps only a record left without the key), `packages/sync-engine/test/
  engine.test.ts` (a push's answer that arrives after the revocation does not bring the entry
  back) and `conformance.test.ts` with a page on the fake server. No walk, by the rule above.
- UC-SYN-01 check 6 — `packages/sync-engine/test/beyond.test.ts`.
- UC-SYN-01 check 3 — `W/data/replica.test.ts`; walk `meanwhile`: no partial entry.
- UC-WRK-38 check 8 — `make e2e SUITES="kompassmove"` (`kompassmove.test.mjs`, rewritten on
  purpose): offline a move stands with *Waiting to be sent*, nothing leaves, a reload keeps it;
  online it is sent once; a refused move returns and says why; without the feature key today's
  sentence. Server side: the `test/sync` move tests.
- UC-TIM-01 check 9 — server tests only (`Timers_test.go`, `Entity_test.go`).

---

## §5 Stage 5 — Live documents and the sync engine

### The sync engine

- **The upload after a session (#2009).** `#upload(queue, pending, session)`: an ended session is
  checked before each of the three requests, `#attempt` carries the session, and the transfer
  carries its signal (today `SE/SyncEngine.ts:970-999`). An ended session leaves the queue as it
  was.
- **One push per session (#2010).** `#pushing` holds the session with the promise; `push()` joins
  only a push of the current session; `#pushEnded` publishes only for it (today `:1016-1020`,
  `:1094-1097`).
- **Reads against writes (#1873).** The engine keeps the writes in flight with the prefixes they
  invalidate. A read's answer is not published where a covering write was in flight at its start or
  began before it was answered; the write's own invalidation, on success and now on failure, reads
  it again. No request is added.
- **Isolated listeners (#1980).** `#publish` (`:2029-2032`) and `subscribe`'s first call (`:667`)
  call each listener inside its own guard; a throw goes to `SyncEngineOptions.onListenerError`,
  by default thrown again in a microtask so the app's crash logging sees it.
  `docs/architecture/known-traps.md:74` is removed.

### The realtime client

`packages/editor/src/live.ts`, inside `hubtask.v1`:
- **`102 HANDED_OUT`** (the last place handed out) — on it `#handedOut` turns true, and for a
  reader `onSynced` fires (today a reader's stays false, `:194-200`).
- **The generation** (#1819) — the opening's statement, `103`, the seed, `106`, the closes `4409`
  and `4403`, no empty answer to `SyncStep1` and the kept record are Part 1 of the page-restore
  proposal (`page-restore.md` §3.5), built only with point 73; the erasure count and the per-tab
  kept records are its Part 2 (§12).
- **Step 2 in parts (#1958).** `#unsent` (`:125`, `:393-396`) becomes a list of parts under the
  update bound less its framing; `#answerStep1` (`:359-389`) sends the difference where it fits,
  else the parts in order, then the rest if it fits. How a part is cut is tried first in the
  editor's step (`build.md` §5): by one writer's identifier at a time if the merge library encodes
  so; else the person's unsent updates as they were recorded, one by one, without merging them
  first (`:154-155` merges them today).
- **The final refusal.** On close 1008 with `realtime.update_too_large` no reconnect (today
  `:281-299` reconnects); the status is `refused` with `refusedFor: 'too_large'` and a public
  `retry()`.
- **Awareness** carries `restore.version` (#1987). `writes` and `account` are stamped by the relay;
  the client reads them and no longer trusts its own peers' `writes`.

### Family: live documents

- **`W/pages/PageEditor.svelte`** — scene `live-too-large-page`. The status line (`:701-704`) gains
  the `too_large` state with *Try again*. With Part 1 of point 73 the editor also opens again on a
  moved generation, says `app.pages.live_moved_lost` where unsaved text went, shows
  `app.pages.status_too_large` for a seed above the bound, and `pages.saveBody` names the generation
  (`page-restore.md` §3.5, §6); with Part 2 it keeps the draft instead of losing the text (§12.1).
- **`WB/chrome/TitleIsland.svelte`** (state `:47-60`), **`WB/store/BoardStore.svelte.ts:739`** —
  scene `live-too-large-board`. The island's state gains `too_large`: the word
  `app.whiteboards.status_failed` ("Not saved"), the detail `app.live.too_large`, tone danger,
  glyph `circle-alert`, and *Try again*. On a phone the island hands its acts to the frame's bar
  and the line under the title says the state's word (`phoneLine`, `:151-152`), so "Not saved"
  stands there; the detail and *Try again* stand where the island's detail of every other state
  stands on a phone. How that detail is reached on a phone was not read; the step reads it and
  keeps *Try again* at `--layout-target`. With point 73 a board's scene save names its generation,
  and a board opened again on a moved generation does not save on its teardown and reads its scene
  from the server before it seeds (`page-restore.md` §3.5, §3.6).
- **`WB/store/sessionstate.svelte.ts:121-140`** — scene `live-reader-private`. A reader handed out
  is told `app.whiteboards.private_started` once; no rule changes.
- **`WB/chrome/FollowNote.svelte`**, **`WB/store/presence.svelte.ts:115`** — scene
  `live-follow-ends`. A follow begun while the followed person presented ends with the
  presentation (point 42); both ends are said.
- **`WB/store/presence.svelte.ts:126-139,179-183`** — scene `live-restore-message`. The others'
  message names the exact version by `restore.version`, and falls back to the time for a peer that
  sends none.
- **`WB/chrome/panes/HistoryPane.svelte:63`** — scene `live-history-pane`. Two versions of one
  minute are shown with seconds; a version with `before_restore_of` set reads
  `app.whiteboards.before_restore` or `before_restore_earlier`.
- **`WB/stage/render/Card.svelte`**, **`W/entries/ReferenceChip.svelte`**,
  **`W/entries/LinksSection.svelte`**, **`W/pages/PageEditor.svelte`** — scene `live-trashed-card`.
  `TRASHED` reads *In the trash*.
- **`W/pages/LiveEmbed.svelte:38`**, **`W/entries/RichText.svelte:75-82`** — scene
  `live-embed-failed`. Both callers pass `onFailed` to `resolveAll`
  (`W/data/links.svelte.ts:50-62`); the head says it could not be read, with *Try again*, instead of
  "…".
- **`WB/chrome/dialogs/ImportDialog.svelte`**, **`WB/import/flow.ts:65-76,302-307`** — scene
  `live-import-working`. `idempotency.in_progress` counts as passing with its own words; *Try
  again* keeps the key, so a finished first attempt is answered.
- **`packages/whiteboard/src/saver.ts:41-44`** — among silenced writers only the one of the highest
  version, then the lowest id, saves (#2017). No scene.
- **`W/data/whiteboards.svelte.ts:48-54`** — a rename refused as changed meanwhile reads the board
  again and sends once more where the title is still the one read (#2006). No scene.
- **`W/workspace/structureDraft.ts:40-41,66,74-99`** — the bookkeeping `answered` and `seen` goes.
- **`WB/chrome/panes/HistoryPane.svelte`** — `nameWhiteboardVersion` sends `before_restore_of` only
  where the server announces `features.whiteboard_restore_marker`; elsewhere, and after a `422
  usecase.field_unknown`, it names the version as today.

### The draft (#1819)

With Part 2 of point 73, what a writer had on screen and not yet saved is kept on the device as a
draft, one per tab, with *Show*, *Copy text*, *Keep as a new page* and *Discard*, listed under
*Kept texts* in the account menu, and removed with the person's access and at every end of a
session: its behaviour is `page-restore.md` §12, its words, focus and announcing §14. Without Part
2 nothing here is built, and Part 1 tells the person what was lost (§4).

### Family: the sidebar's reads (#1974)

- **`W/data/containers.svelte.ts`** reads hubs with `expand=viewer`.
- **`W/frame/WorkspaceNav.svelte`** reads the role (`:600-601`) and the review count (`:189-195`)
  from `viewer`; `people.open({hubId})` per hub (`:254-257`, `W/frame/AppFrame.svelte:467`) goes.
- **`W/data/optionsanywhere.svelte.ts:29`**, **`W/palette/Palette.svelte:174`**,
  **`W/data/reviews.svelte.ts:26,29`** read the modules and the count from `viewer`.
- A hub's collections are read for the hub shown, an expanded hub, a starred collection and a deep
  link only.
- Scene `live-sidebar-loading` is drawn only if the measurement after #1974 shows a bare section.

### The kept live documents (#1796, #1973), built last in the stage

Built after Part 1 of the page-restore proposal, after points 73, 8 and 9 (`build.md` §5e): a kept
state states the generation of its live document when it opens (`page-restore.md` §3.5), and it
waits with Part 1. With Part 2 it also carries the page's erasure count (§12.2).

**The device's store.**
- Collection `live_state`, record `{ id: '<kind>:<id>', containerId, generation, state, bytes,
  openedAt, writable }`, beside `live_unsent`. Not an own collection: `empty()` drops it with the
  server's content; a revocation drops it by `containerId`; a deletion of its page or board drops
  it; sign-out deletes the store.
- Bound (point 8): proposed at the 20 most recently opened pages and boards per account, at most
  32 MiB together, nothing over 8 MiB kept, the least recently opened leaves first; held by the
  app's keeper (`W/data/unsentdocs.ts`). The numbers are a proposal until the first step of
  `build.md` §5e measures the apply time of a 1.3 MiB kept state before the first draw (against
  QS-32's 3 seconds) and the browser's storage quota; the bound that ships is the measured one.
- A state is kept only with the generation a server's `103` named; where no `103` comes, nothing
  is kept, and the person's own unsent updates are sent as today.
- `W/data/replica.ts:734` (a page) and `:986` (a board) answer `writable` from the kept record
  where a state is kept, `false` otherwise.
- The filing's removal of stage 4 drops the `live_state` records of a lost hub by `containerId`.

**Documents offline.**
- **`W/pages/PageEditor.svelte:690-730`** (status `:855-861`) — scenes `sync-page-offline` and
  `sync-note-offline`. Offline from a kept state the writable editor starts at once, not only at
  `onSynced`; its status says the words are unsent. Never kept: read only, and the status says
  `app.pages.offline_not_kept` instead of today's `app.pages.status_offline` ("Not connected –
  trying again."). Refused on reconnect (`4403`): the words stay unsent with the status *refused*,
  as today for an open page. Reset on the server meanwhile (closed `4409` at opening): the kept
  state is deleted unseen, the person's kept words of it are deleted and `app.pages.live_moved_lost`
  is said with Part 1, and become the draft with Part 2 (`page-restore.md` §5, "A kept device
  state"; §13).
- **`WB/store/BoardStore.svelte.ts`** (`:188-209`, `:261`, `:274`),
  **`WB/chrome/BoardNotes.svelte:33`** — scene `sync-board-offline`. A kept board is drawable
  offline and shows no wait note; `isConnecting` is false once a kept state is applied; a never-kept
  board keeps `wait_offline`.

**The realtime client.** `packages/editor/src/live.ts`: `UpdateKeeper` (`:95-99`) gains
`loadState()` and `saveState(state, generation)`. Today `#restore` (`:144-156`) applies kept
updates before the connection, and `#answerStep1` (`:359-378`) answers an empty server vector with
the whole document. A kept state is applied before the connection as kept updates are, and its
generation is stated at opening (`page-restore.md` §3.5, the client's step 1); a moved generation
is closed before anything is handed out or sent. A state is kept only with a generation a `103`
named, and with Part 2 with the page's erasure count. The state is saved on `pagehide`, on
`destroy` and at most once a minute.

**Words.** New, en and de:
- `app.pages.offline_not_kept` — en: "Not connected. This device never opened this page before, so
  you can read it but not write in it until the connection is back." — de: "Keine Verbindung. Dieses
  Gerät hat die Seite noch nie geöffnet; du kannst sie lesen, aber erst wieder darin schreiben,
  wenn die Verbindung zurück ist." A note uses the same key; a board keeps today's
  `app.whiteboards.wait_offline`.

**Keyboard, focus, screen reader.** The editor's status line is read in the page's order, not as an
alert. When the connection goes or comes back, the announcer says the new state once
(`app.pages.status_offline`, `app.pages.offline_not_kept`), never on every retry. A read-only editor
keeps its text reachable by the reading keys and the caret; the focus does not move when the editor
turns writable. `--text-subtle` for the offline status; no new token.

**Walks.** UC-DOC-02 check 3, UC-DOC-19 check 7, UC-CNV-01 check 9 —
`packages/editor/test/live.test.ts` (a kept state of the document's generation merges; one of a
moved generation is dropped before anything is sent, and its unsent words become the draft);
walks: a page opened, closed and
reopened offline takes words that arrive once, a never-opened page shows
`app.pages.offline_not_kept` (`pageopen`, `notesbase`, *chosen here*); a board likewise
(`whiteboardsession`).

### Locale keys

New, en and de:
- `app.live.too_large` — en: "A change here is too large to send, so it is not saved. Make it
  smaller, then try again." — de: "Eine Änderung hier ist zu groß zum Senden und wird nicht
  gespeichert. Mach sie kleiner und versuche es dann erneut."
- With Part 1 of point 73, the reopening's keys (`app.pages.status_reopening`,
  `app.whiteboards.status_reopening`, `app.pages.live_moved_*` with `live_moved_lost`,
  `app.pages.status_too_large`) and their words in en and de stand in `page-restore.md` §6; with
  Part 2, the draft's keys (`app.live.draft_*`, `app.live.drafts_*`) in §14.
- `app.whiteboards.follow_presenting_ended` — en: "{name} stopped presenting, so you no longer
  follow." — de: "{name} präsentiert nicht mehr, darum folgst du nicht mehr."
- `app.whiteboards.follow_left` — en: "{name} left the whiteboard, so you no longer follow." — de:
  "{name} hat das Whiteboard verlassen, darum folgst du nicht mehr."
- In both follow keys `{name}` is the first name, as the follow bar writes it today
  (`firstName(presence.followed.name)`, `WB/chrome/FollowNote.svelte:59`); an unnamed person is
  `app.people.unnamed`.
- `app.whiteboards.card_trashed` — en: "In the trash" — de: "Im Papierkorb"
- `app.whiteboards.import_still_working` — en: "The server is still working on this file. Try again
  in a moment to get its answer." — de: "Der Server arbeitet noch an dieser Datei. Versuche es
  gleich noch einmal, um seine Antwort zu bekommen."
- `app.whiteboards.before_restore_earlier` — en: "Before bringing back an earlier version" — de:
  "Vor dem Zurückholen einer früheren Version" (D-08's words)
- `app.links.trashed` — en: "In the trash" — de: "Im Papierkorb"
- `app.pages.reference_failed` — en: "Could not be read" — de: "Konnte nicht gelesen werden"

Existing and kept: `app.whiteboards.before_restore` ("Before bringing back {when}" / "Vor dem
Zurückholen von {when}", `locales/en.json:16705`). *Try again* reuses `app.retry`.

### Keyboard, focus, screen reader

- *Try again* on a too-large change and on a failed embed is a button in the status line; the
  announcer says the refusal once when it happens, not on every reconnect.
- The follow's end is said through the announcer and shown in the follow bar; the focus does not
  move.
- *In the trash* is the card's accessible description, so a reader of the card list hears it.
- **The history pane.** Two versions of one minute are told apart in their accessible names by the
  seconds as well; the marker before a restore is part of the row's name. The row order and the
  keys stay today's.
- **The import dialog.** "The server is still working" is said once through the announcer and the
  focus moves to *Try again*, as scene `live-import-working` draws; the finished answer is
  announced once.
- **Reopening and the draft**, with point 73: `page-restore.md` §6 and §14, "Focus and
  announcing".

### Tokens

`--text-subtle` for *In the trash* and the failed head; the status warning tokens for the
too-large state. No new token.

### Walks

- UC-DOC-06 check 4, with point 73 — the tests and the walk `pagehistory` of `page-restore.md` §9
  (Part 1) and §17 (Part 2).
- UC-CNV-01 check 4 (#1958) — `packages/editor/test/live.test.ts`: 3 MiB kept offline in 300 KiB
  updates answers in parts under 1 MiB; a close `realtime.update_too_large` schedules no reconnect.
- UC-CNV-05 checks 3, 7, 9 (#1972, #1950) — `presentation/realtime/Awareness_test.go` (*new*),
  `Handler_test.go`; walk
  `whiteboardsession`: a reader is told that private mode is on; a reader's `writes` does not make
  them a saver.
- UC-CNV-05 checks 3, 8 (#1991) — walk `whiteboardpeers`: following ends with presenting and says
  so.
- UC-CNV-06 checks 2, 3 — `Version_test.go`; `WB/restore.test.ts` changed on purpose.
- #2009, #2010, #1873, #1980 — `packages/sync-engine/test/engine.test.ts`;
  `W/workspace/structureDraft.test.ts` loses its bookkeeping cases on purpose.
- #2016 — `WB/import/flow.test.ts`; walk `whiteboardimport`.
- #1974 — `make e2e SUITES="pageload"`: the same request count at 10 and 60 hubs, the bound of 200
  kept.
- Checkpoint: `make e2e SUITES="pageload pagehistory whiteboardsession whiteboardpeers
  whiteboardimport"`, and at the end of the stage also `pageopen notesbase`.

---

## §6 Stage 6 — The design system, accessibility, the phone, messages and the tour

Every component of `DS/` below changes as a design-system task of its own, released by point 10,
with a workbench story and `pnpm --filter @hubtask/design-system test`.

### Design-system changes and new tokens

- **Token `primitive.breakpoint.low`, 500px** — new; the height below which a window is low. Its
  description names that `viewport.isShort` (height below `medium`, 600) answers another question.
- **Semantic `text.disabled`** — new, light and dark; registered in `test/contrast.test.js` as an
  inactive role, exempt from 4.5:1, kept at 3:1 or more against its surface so the reason's
  trigger stays seen. Its values are the design-system task's.
- **Each label colour's `from` hue** — new, per D-17; `make tokens` regenerates
  `infrastructure/boardfile/LabelHues.gen.go` (written by `packages/design-system/build/
  formats.js:267-270`). No screen changes.
- Existing tokens the stage reads: `primitive.breakpoint.medium` (600px), `--layout-pane-width`,
  `--sp-200`, `--layout-bottombar-height`, `--dur-dwell-offering`, `--dur-intent`,
  `--motion-reorder-duration` and `--motion-reorder-easing` (token `motion.reorder`),
  `--motion-reveal-duration` and `--motion-reveal-easing` (token `motion.reveal`),
  `--accent-primary-subtle`, `--layout-target`,
  `--layout-sheet-radius`, `--text-subtle`, `--focus-ring`.

### Family: design-system overlays and controls

- **`DS/Button.svelte:231-234`, `DS/IconButton.svelte`** — scene `ds-quiet-unavailable`. A quiet
  (`subtle`) button that is unavailable has no box: transparent background, `--text-disabled`;
  `aria-disabled` and `disabledReason` stay. Scene `ds-anonymous-switch`: the session pane's switch
  looked at in dark (`WB/chrome/panes/SessionPane.svelte`).
- **`DS/focus.ts`** (`wrapTarget`, `tabbables`), **`DS/Dialog.svelte`**, **`DS/Sheet.svelte:129`**,
  **`DS/Drawer.svelte:165`** — scene `ds-modal-tab`. Tab and Shift+Tab wrap at the ends, by a
  keydown on the modal element. `focus.ts:150-154`'s sentence that a modal needs none of this is
  rewritten.
- **`DS/Dialog.svelte`** — scenes `ds-embed-dialog`, `ds-new-board-200`. While the focus still
  stands where the opening put it because no field was there, the first field that appears takes
  it, once (`:205-245`). Below `low` height an M or L dialog takes the whole window, its primary in
  the bar, as below `medium` width (`:447-470`). `W/pages/BoardEmbedDialog.svelte`'s two
  `aria-live` paragraphs (`:91`, `:100`) become one announcement when the list arrives.
- **`DS/ProgressBar.svelte:51-52`** — scene `ds-progress`. The value label loses `aria-live`; the
  bar carries `aria-valuetext`. Each running caller announces start and end once through the
  announcer: `WB/chrome/dialogs/ImportDialog.svelte`, `W/entries/ImportDialog.svelte`,
  `W/backup/JobProgress.svelte`, `apps/webapp/src/views/RestoreView.svelte`,
  `W/audit/ExportDialog.svelte`, `DS/UploadField.svelte`.
- **`DS/Menu.svelte`, `DS/ContextMenu.svelte`, `DS/Sheet.svelte`** — scenes `ds-menu-choices`,
  `ds-background-panel`. `onselect(id, how)` tells a press from a key (additive). With point 11 a
  choice's mark stands at the start in a reserved column, the checked row tinted
  `--accent-primary-subtle`; a locked choice keeps its sign at the end. `DS/overlay.ts:90-95` and
  `design-system.md` §4 change with it. `WB/chrome/TitleIsland.svelte:138` passes the press to
  `WB/chrome/BackgroundOptions.svelte:24` as `isOpenedByPress`.
- **`DS/NavLevel.svelte:62-68`** — scene `ds-navlevel`. A change of level moves the focus to the
  back button only when the focus was inside the navigation; `W/frame/WorkspaceNav.svelte:228-240,
  1652`'s workaround goes; `W/frame/AreaNav.svelte` is fixed with it.
- **`DS/Toast.svelte:46-59,91`** — scene `toasts-single`. Below `medium` the act stands under the
  sentence, at its end.
- **`DS/Avatar.svelte:28-40`** — scene `ds-avatar-unnamed`. `isUnnamed` draws a person sign instead
  of initials; the accessible name stays `app.people.unnamed`. The callers that pass
  `app.people.unnamed` as a name pass `isUnnamed` instead.
- **`DS/CanvasPane.svelte:82,108-113`** — scene `phone-board-low`. Below `low` height the pane
  stands at the foot.
- **`DS/ViewBar.svelte`** — scene `ds-viewbar-reorder`. The drag is wired (`onreorder`, today no
  caller); the tab's menu offers *Move left*, *Move right*, *Move to start*, *Move to end*
  (point 63); the first tab stays fixed.
- **`DS/navtree.ts:333-373`** with the frame's peek in `W/frame/AppFrame.svelte` — scene
  `ds-rail-peek`. On opening, the hovered mark's row stands where the mark stood.

### Family: messages and the announcer

- **`W/frame/toasts.ts:122-127`** — the model gains `shown(limit)` and `folded(limit)`: at most
  three shown at `medium` and up, one below; older ones fold into "{count} more", keep their timers
  and their *Undo*; `Cmd/Ctrl+Z` still takes the newest (`latestUndo`, `:89-90`).
- **`W/frame/ToastStack.svelte:137-179`** — scenes `toasts-stack`, `toasts-board-pane`,
  `toasts-phone-sheet`. The fold row; beside an open side pane the stack stands in the room before
  the pane (`inset-inline-end` grows by `--layout-pane-width` and `--sp-200`); below `medium` with
  a sheet open it keeps today's place under the top islands, one message tall (point 62).
- **`WB/store/BoardStore.svelte.ts`** — scene `toasts-removal-named`. The removal message names the
  object's first words (`app.whiteboards.removed_named`); an object without words is named by its
  kind (`app.whiteboards.removed_kind` with today's `app.whiteboards.kind_*`); a covered note is
  named `app.whiteboards.kind_covered_note`, never by its words, for the maker as for the others.
  Several objects at once keep today's `app.whiteboards.removed`. The builder
  lists every board message that can repeat (`toast.show(` under `WB/`). `Ctrl/⌘ Z` says
  `app.undo.done` (today `app.whiteboards.undone`, `:1380`).
- **`W/announce.ts`** (new, the pure `Utterances`) and **`W/announce.svelte.ts:37-42`** — scene
  `focus-live-region`. The sentences of one tick are joined, an exact repeat in the same tick
  dropped. The comments that state today's limit are rewritten (`W/frame/toasts.ts:58-62`,
  `BoardStore.svelte.ts:1444-1447`).

### Family: focus in the app

- **`W/palette/Palette.svelte:755`** — scene `focus-header-search`. No `onfocus`: a press, typing,
  `ArrowDown` and `Alt+ArrowDown` open the palette; its rows leave the Tab order (`tabindex="-1"`;
  `aria-activedescendant` already names the active one, `:760`).
- **`WB/stage/Stage.svelte:561-569`**, **`W/frame/modality.ts`** (new) — scene
  `focus-board-opening`. The frame records whether the last input before a navigation was a pointer
  or a key, one capture listener each on `window`, nothing stored; the board's opening focus draws
  no ring when opened by the pointer.

### Family: the board on a phone and in small windows

- **`WB/store/BoardStore.svelte.ts:1595-1607,1745-1752`** — scenes `phone-board-fit-import`,
  `phone-board-table-put`, `phone-board-pins`. Every fit counts what is drawn (`#reach`: a chosen
  table's "+", every comment pin's 44px hit) into the room beside the islands, the pane and the
  dock.
- **`WB/stage/render/Sticky.svelte:23-24`**, `Shape.svelte`, `Text.svelte`, `CoverMark.svelte:15-17`
  — scene `phone-board-covered`. At the fitted zoom the covered sign is drawn alone, at a least size
  on the screen, for the maker and the others; light and dark.
- **`WB/stage/render/Card.svelte:36-41,80-86,97-115`**, **`packages/whiteboard/src/svg.ts:299-310`**
  — scene `phone-board-card`. The lozenge stands at the start where no box is drawn, on the screen
  and in a picture. The entry card's key takes the open mark's rule only if #1993's ten taps show a
  tap opens the entry.
- **`WB/BoardList.svelte:99-108,138-153`** — scene `phone-board-list`. Below `medium` a row stacks:
  words on their own lines, meta beneath.
- **`WB/chrome/BoardDock.svelte`**, **`W/frame/viewport.svelte.ts`** (`isLow`) — scene
  `phone-board-low`, at 844 × 390 and 667 × 375, each of the seven panes.
- **`WB/stage/render/File.svelte`** — scene `phone-board-file`, after a reproduction only.

### Family: comments

- **`WB/BoardCanvas.svelte`** sets `store.hasComments` from the hub's `options_on`, false until
  read — scene `comments-off`. Gated by it: the comment button and pane
  (`WB/chrome/PeopleIsland.svelte:98`), the dock's tool and its key `C` (`WB/dock.ts:11`), the
  bar's act (`WB/bars.ts:20-29`), the pins, the object menu's row and the palette's command. A pane
  open when the option goes off closes.
- **`WB/CommentComposer.svelte`**, **`WB/BoardComments.svelte`**, **`DS/Composer.svelte`**,
  **`W/entries/RichText.svelte`** — scene `comments-chips`. One field with person chips for the
  board's three fields and the read view; the compact composer on a phone.
- **`W/people/PersonPicker.svelte`** — scene `comments-person-picker`. Two people of one name told
  apart by a second line, `app.people.picker_second_line`: their role in the board's hub. The face
  stays today's button with its popover, and on a phone the drawer from the foot
  (`PersonPicker.svelte:82-120`).
- The chips field in a reply and in a rewrite is labelled `app.whiteboards.comment_field_reply` and
  `app.whiteboards.comment_field_rewrite`; the acts keep `app.whiteboards.comment_reply` ("Reply")
  and `app.whiteboards.comment_rewrite` ("Edit").
- **`W/people/CommentPanel.svelte`**, **`W/entries/MentionDialog.svelte`** — scene
  `comments-entry-mention`. People offered beside entries and inventory objects.

### Family: tours and small items

- **`W/product/producttour.svelte.ts:99-117`** — scene `tour-product`. The product is written seen
  when its first step shows, not at its end (point 58); `user-experience.md` §3.4's as-built
  paragraph changes. Scene `tour-base-390` only after a reproduction of #1908.
- **`WB/chrome/dialogs/CardDialog.svelte:43-50`** — scene `small-card-dialog`. A board's row says
  the page it stands under with today's `app.whiteboards.card_page_under` ("Under “{title}”"),
  read from `parent_page_id` (today it reads `parent_id`); a board under no page says
  `app.whiteboards.card_board_changed`, when it changed and how many objects it holds.
- **`WB/chrome/SessionStrip.svelte:66`**, **`WB/store/sound.ts:78-89`** — scene `small-timer-bell`.
  On and waiting: the bell carries the reason; its own press primes the sound.
- **`WB/stage/render/Card.svelte`** — scene `small-card-lozenge` (above).
- **`apps/webapp/src/views/WhiteboardSettingsView.svelte:92-96`**, **`DS/SettingRow.svelte:86-87`**
  — scene `small-templates-row`. Templates get a section of their own.
- **`apps/webapp/src/lib/product/CreateDialog.svelte:46`**, opened by
  **`apps/webapp/src/views/ContentsView.svelte:392-423`** for a new board under a page — scene
  `small-board-title` (#2025). Today the title field shows no placeholder, and an emptied title
  becomes `emptyBoardName()` when the board is made (`ContentsView.svelte:293`). `CreateDialog`
  gains an optional `namePlaceholder`, passed to its `Input`, which hands it on; *Contents* passes
  `dayBoardName()`, the words of the existing `app.whiteboards.default_name` ("Whiteboard,
  {day}"). No new key.
- **`WB/chrome/dialogs/TaskDialog.svelte:28-33`** — scene `small-task-types`, after a reproduction.
- **`packages/whiteboard/src/templates.ts:259-269`** — scene `small-customer-journey`. The
  template's stored height follows its laid rows (point 56).

### Family: the view order (#1811)

**`W/workspace/PlaceViews.svelte:120-133`** passes `onreorder`; `placeViews.ts` sorts by
`position`. The write is `SavedViewUpdate.position`, sent only where the server announces
`features.saved_view_order`; without the key, and after a `422 usecase.field_unknown` from a pod
of the previous release, the bar keeps its local order and tries again. Saved views do not go
through the offline queue (`W/data/replica.ts:1233-1236`), so a move offline is refused with
`sync.needs_connection` where it is made. The tab menu's four moves are
`app.views.move_left`, `move_right`, `move_to_start`, `move_to_end`. The first tab stays first:
every move of the first tab, and *Move left* and *Move to start* of the second, are unavailable
with the reason `app.views.first_fixed` (the design system's `disabledReason`); the last tab's
*Move right* and *Move to end* are left out. After a move the announcer says `app.views.moved_to`.

### Locale keys

New, en and de:
- `app.toast.more` — en: "{count} more" — de: "{count} weitere"
- `app.whiteboards.removed_named` — en: "“{words}” taken off the whiteboard." — de: "„{words}“ vom
  Whiteboard genommen."
- `app.whiteboards.removed_kind` — en: "{kind} taken off the whiteboard." — de: "{kind} vom
  Whiteboard genommen."
- `app.whiteboards.kind_covered_note` — en: "A covered note" — de: "Eine verdeckte Notiz"
- `app.whiteboards.timer_sound_waits` — en: "Sound plays after your first press on the board." —
  de: "Der Ton spielt nach deinem ersten Tippen aufs Board."
- `app.whiteboards.card_board_changed` — en: "Changed {when}, {count, plural, one {# object} other
  {# objects}}" — de: "Geändert {when}, {count, plural, one {# Objekt} other {# Objekte}}"
- `app.whiteboards.comment_field_reply` — en: "Your reply" — de: "Deine Antwort"
- `app.whiteboards.comment_field_rewrite` — en: "Change your comment" — de: "Deinen Kommentar
  ändern"
- `app.people.picker_second_line` — en: "{role} in {hub}" — de: "{role} in {hub}"; `{role}` is the
  role's existing name, `{hub}` the hub's name.
- `app.views.move_left` — en: "Move left" — de: "Nach links"
- `app.views.move_right` — en: "Move right" — de: "Nach rechts"
- `app.views.move_to_start` — en: "Move to start" — de: "An den Anfang"
- `app.views.move_to_end` — en: "Move to end" — de: "Ans Ende"
- `app.views.first_fixed` — en: "The first view stays in its place." — de: "Die erste Ansicht bleibt
  an ihrem Platz."
- `app.views.moved_to` — en: "{name} is now view {position} of {count}." — de: "{name} ist jetzt
  Ansicht {position} von {count}."

Removed from both locales: `app.whiteboards.undone` ("Your last change is undone." / "Deine letzte
Änderung ist rückgängig gemacht."); `app.undo.done` ("Undone." / "Rückgängig gemacht.") takes its
place.

The emptied title (#2025) reuses `app.whiteboards.default_name`. No message key offers a link:
`toasts-single` draws success, warning and danger, each with *Undo* or an act, and no link.

### Keyboard, focus, screen reader

- **Messages.** One announcer; each message read once. The fold row is a button that opens on a
  press (pointer, Enter, Space), not on focus: `design-system.md:1364` forbids an `onfocus`
  handler. A message with an act does not leave by itself while hovered or focused (built). Every
  *Undo* stays reachable through the fold.
- **Dialogs, sheets, drawers.** Tab wraps from the last to the first and back. The first focus: a
  form's first field; a confirmation's safe answer; reading content or choices without a field, the
  heading, focusable by script only and drawn without a ring unless reached by key. On close the
  focus returns to the opener, else to the place the caller names, else `main`.
- **Menus.** `menuitemradio` and `menuitemcheckbox` with `aria-checked`; Space toggles a checkbox
  item without closing; Enter acts and closes. A panel opened from a row by the pointer opens
  without a ring; by a key, with it.
- **Progress.** The bar is read where the reader's cursor stands; the announcer says only the start
  and the end of a run, never every change of words.
- **The view bar.** A tab's menu opens from its button, `Shift+F10` and a long press; each move
  keeps the focus on the moved tab and the announcer names its new place. No `Alt+Left` or
  `Alt+Right`.
- **The rail's peek.** Opened by the pointer after `--dur-intent`; never by the keyboard, which uses
  the expand button; Escape closes; on touch a tap opens the full drawer.
- **Comments.** The person picker is a combobox list anchored at the caret (`aria-expanded`,
  `aria-activedescendant`, the arrows, Enter or Tab to pick, Escape closes the list only); a chip
  is one unit, removed by one Backspace, read as a mention with the person's name; on a phone the
  picker is a sheet above the keyboard.
- **The tour.** The step count is text, "2 of 3", visible and in the label.
- **The board on a phone.** Every handle and pin keeps a hit of `--layout-target` on the screen
  whatever the zoom. *Open* in the bar, Enter and the double tap stay the ways to open a card
  (#2018: nothing built before a screen-reader run).

### Walks

- UC-CNV-09 check 7 — `make e2e SUITES="whiteboardcards"`: in a hub without *Comments* no pin, no
  comment button, no `C` tool, no bar act; with it, all there. Server side: the existing
  `module.option_off` refusal test.
- UC-WRK-19 *Where it ends* ("@ for people") — `RecordNotifications_test.go`, `AddComment_test.go`;
  `packages/editor/test/markdown.test.ts`; the five `whiteboardcards` walks rewritten first.
- The design-system foundation — `packages/design-system/test/focus.test.js`, the conventions check,
  `contrast.test.js`, story tests; walk `dialogtab` (*new*): Tab wraps in a dialog, a sheet and a
  drawer.
- Messages and the announcer — `W/frame/toasts.test.ts` (four offering messages: three shown and
  one folded at 600 and wider, one shown below); `W/announce.test.ts` (*new*: two sentences in one
  tick both present); walks at 390 and 1280 with the history pane open: no message box meets the
  pane's or the sheet's heading (`whiteboardsession`, `shell`). The walk at 1280 names its width, so
  it walks 1280, not 1440.
- #2007 — `whiteboardsession.test.mjs:1634` changed first, on purpose, to "Undone.".
- #1811 — the saved-view order integration test with its cross-tenant negative; a drag walk and a
  menu walk (`views`, *chosen here*).
- #2004 — `make e2e SUITES="producttour"`: a fresh browser context meets no mark after the first.
- #1981 — `producttour` as an administrator at 1280: steps 1, 2, 3 in order; close if green.
- Checkpoint: `make e2e SUITES="dialogtab whiteboardsession whiteboardcards producttour shell
  views"`,
  every screen compared beside its scene.

---

## §7 Stage 7 — Search, import and the inventory's speed

### Family: search

- **`apps/webapp/src/views/ContentsView.svelte:164-181,357-361`** — scene `contents-search`. Words
  asked with the kind *All* or *Whiteboards*: beside `pages.search`, `POST /search:all` with
  `kinds: ['WHITEBOARD']` and the hub; the hits of both in one table with the kind column
  (`:111-115`), each linking to its own route, each board hit with its passage. Under a label no
  board hits (boards carry none); *own only* and *changed within* narrow boards by `created_by`
  and `updated_at` from the board list the screen holds. Offline: the failed search's state as
  today (`hits = []`, `:178`).
- **`W/sidebar.ts:258-263,278-287`**, **`W/frame/WorkspaceNav.svelte:449`** — scene `contents-tree`.
  `contentsTree` places a board by `shown_under_page_id ?? parent_page_id`; a board lifted out of
  its parent stands after the keyed siblings by title. Offline it stands at the top (point 66).
  Moving a board by drag keeps sending its real parent.

### Locale keys

`app.nav.kind_*` and `app.nav.contents_excerpt` exist. Today's search field says "Search the pages"
(`app.pages.search`) or "Search the notes" (`app.notes.search`), and the hit table is "Pages found"
or "Notes found" (`ContentsView.svelte:340,358`); once boards are searched with *All* or
*Whiteboards*, those words are false. New, en and de, used when boards are searched:
- `app.nav.contents_search_pages_boards` — en: "Search the pages and whiteboards" — de: "Seiten und
  Whiteboards durchsuchen"
- `app.nav.contents_search_notes_boards` — en: "Search the notes and whiteboards" — de: "Notizen und
  Whiteboards durchsuchen"
- `app.nav.contents_found` — en: "Found" — de: "Gefunden" (the hit table's label; each row's kind
  column names page, note or whiteboard)
- `app.nav.contents_no_board_labels` — en: "Whiteboards carry no labels, so none is listed under a
  label." — de: "Whiteboards tragen keine Labels, darum steht unter einem Label keines."

Under *Show: Pages* or *Notes* the field keeps today's words. `whiteboards.convert_too_large` says
"{maximum} bytes" in en and de; its words are in `contract.md` §7.

### Keyboard, focus, screen reader; tokens

The hit table keeps today's table semantics; the kind column is text, not an icon alone. No new
token.

### Walks

- UC-CNV-10 check 7 — the application test with a restricted parent two levels up;
  `W/navigation.test.ts` (its assertion of the top changes on purpose); walk `kompassscreens`
  (*chosen here*: it cites UC-CNV-10 today): a reader kept from a page sees the board under the page
  above it, a writer under its real parent.
- UC-CNV-01 check 25, UC-DOC-01 check 9 (#1998, #2023) — `whiteboard_search_words_test.go` at
  200 ms; walk on *Contents* under *Show: Whiteboards* with a board's words (`kompassscreens`,
  *chosen here*).
- UC-CNV-11 — server tests only (`Memory_test.go`, the `Tree` table test, the rich-text test, the
  `hubctl` problem test).
- Checkpoint: `make e2e SUITES="whiteboardimport entry kompassscreens"`, `kompassscreens` holding
  the *Contents* walk.

---

## §8 Stage 8 — Convergence

### The website

- **`apps/website/src/routes/download/+page.svelte`** — scene `site-download`, after point 7. The
  apps by file pattern (`hubtask-<version>-windows-x64-setup.exe`, `-linux-x86_64.AppImage`,
  `-linux-amd64.deb`, `-android-universal.apk`), a link to the latest release, its checksum file
  and signatures, the recorded keys (`docs/architecture/versioning-release.md:326-330`), that the
  apps are in no store before `2.0`, and the operating system's warning for an installer without a
  commercial signature. The false sentences at `:25`, `:90`, `:95` and the callout `:102-108` go;
  `:95`'s Apple silicon only once stage 1's macOS leg is green. With the recommended option (d)
  the page reads the file names and checksums from a data file in the site's own content, which a
  pull request opened by the release workflow writes after each release; the site's build makes no
  request (`apps/website/AGENTS.md`, "No API call"). With option (b) the page links the release's
  checksum file instead.
- **`apps/website/src/routes/roadmap/+page.svelte:110-125`** — scene `site-roadmap`. The rails say
  what is released (after point 22 for the convergence's name).
- Scene `site-licence` only if point 23 adopts the declaration.

The website holds its words in its pages, not in `locales/`: no locale key changes. Light and dark
are the site's own colour mode; no empty, refused or offline state.

### Keyboard, focus, screen reader

Each download is a link whose name says the system and the file; its checksum is text beside it,
selectable, not an image. The warning about an installer without a commercial signature is a
paragraph, not an alert. The headings keep the page's order.

### Walks

UC-SYN-07 checks 1, 2 — the website's test lane: the page names each file pattern with its checksum
from the site's content, the keys and the no-store sentence, and no longer says "being built"; a
unit test of the data file's reader against a fixture. The site is looked at at 1440 and 390 × 844,
light and dark.

---

## Carried into the ledger

Everything this file named as missing from the ledger now stands there (`README.md` §4.5): the
existing `app.whiteboards.before_restore` kept, only `before_restore_earlier` new; the single-mode
keys of point 17; the tab menu's moves, their reason and the sentence of a tab's new place; the
card dialog's hint; the audit verb for `dsr.blocked`; the offline words (the draft's and the
reopening's words are `page-restore.md`'s); the
removal by kind; the comment field labels and the picker's second line; the *Contents* search
words. The emptied title needs no key. The walk suites chosen here (`pageopen`, `notesbase`,
`pagehistory`, `kompassscreens`, `views`, `branding`) exist in `apps/webapp/e2e/`; each step
confirms that the suite cites the check. The whiteboard package's picture tests are
`packages/whiteboard/test/svg-*.test.ts`; there is no `svg.test`. The settings' and the overview's
walks are `instancesettings` and `instanceoverview`; there is no suite `instance`.
