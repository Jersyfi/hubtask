# Offline Capability and Synchronisation

Clients keep working without a network while other people edit the same objects. The
**synchronisation protocol is a backend contract**: it shapes the data model and is client-agnostic
([ADR-0021](../adr/ADR-0021-offline-sync.md)). The offline promise is carried by the installed
clients (Tauri desktop and mobile); the browser app holds a best-effort cache only
([ADR-0031](../adr/ADR-0031-tauri-app-shell.md)). The first-party client half is
`packages/sync-engine`; its design is in [its README](../../packages/sync-engine/README.md).

---

## 1. What "offline" means here

| Works offline | Does not work offline |
|---|---|
| Reading, creating, editing, completing, moving, and sorting items | Changing permissions and roles |
| Commenting, setting labels and members | Editing automation rules (a server-side check is required) |
| Setting due dates and reminders | Backups, restores, exports |
| Capturing attachments (the upload is caught up later) | Full-text search over data that is not cached |
| Using saved views and filters | AI features |
| Applying templates | Tenant administration, billing |

The right-hand column's outcome cannot be predicted without the server; faked offline, it produces
conflicts nobody can resolve.

**What each first-party client holds** ([ADR-0033](../adr/ADR-0033-shared-client-architecture.md)
§4), through the one engine behind its `Storage` port
([README](../../packages/sync-engine/README.md#the-replica)):

* The **browser** holds a replica in IndexedDB as a best-effort cache with no encryption of its own,
  deleted whole at sign-out, never the offline promise. It sends no scope - its replica is everything
  the caller may read - until that passes 100 000 entries (decided 2026-11-01): the walk then stops,
  and the copy holds the hubs this device opened in the last thirty days (a hub, or a collection in
  it, kept on the device by identifier, per account, until sign-out), most recent first, asked for as scopes (§3.1) on every snapshot
  and pull. A narrowed walk still past the bound holds the first half of those hubs, down to one,
  which is held whole; the stream's records outside the held hubs are not written to the copy and
  still make their reads stale. The rest is read online: a hub the copy leaves to the server says
  *Online only* in the navigation, and its lists are not answered from the copy while the server is
  away (`sync.needs_connection`). Each start asks the device's visits again and takes a narrowed copy afresh
  where they changed (`packages/sync-engine` `ReplicaBound`, `renarrow`). There is no pinned hub
  yet, so a hub is held for having been opened, and a workspace that shrinks below the bound stays
  narrowed until the store is deleted.
* The **shells** hold the same replica in SQLite encrypted at rest (SQLCipher), one database per
  server and account under a key created once for it and held only in the platform's keystore
  (`SqliteStorage` over the shell's `copy.rs`); the promise lives there. A reset, a revocation and
  a purge delete what they delete in the browser; signing out deletes the database and its key. A
  copy whose key is gone cannot be read by anybody and starts again empty.

**How the browser reads.** From the server while the server answers; the replica answers only a
read that failed to reach the server (a network failure, not a status), marked as of its last
synchronisation. A path the replica cannot answer (`/items:query`, `/search`, an activity history,
anything administrative) fails with `sync.needs_connection`. The replica is never consulted while
the server answers: two sources of truth on one screen is how a stale row survives. A read the
limiter refused (`429`) is asked again by the engine only while a screen listens or a caller awaits
it, and only when the server names a wait of at most 5 s (at least 1 s, none named counts as 1 s),
spread up to twice that; six refusals in a row, or a longer wait, publish the failure. A screen
that opens on a refusal nobody saw is handed `loading` while the read is asked again. A read is
so reported failed after at most five waits of up to 10 s each, about 50 s, besides the time its
six asks take. A screen closed during the wait leaves the read to the next one, and so does a refusal within those limits
that lands after its screen closed, which is published at once. A read sent as a `POST` is
declared one (a `POST` only) and asked again by the same rule while its caller awaits it, and its
caller's signal ends a wait at once: the web app declares the searches (`/search`,
`/search:all`), a query line's count (`/items:aggregate`), an entry form's evaluation
(`form:evaluate`), the previews of a structure, a policy, a workflow's publishing and the workflow
scheme, a step tried (`:try`) and the instance settings' plan (`settings:plan`). None of these passes
a signal today, so a search overtaken by a newer one is still asked again until it is answered or
fails, and its answer is then dropped. A request to the
AI provider (`/query:ask`, `/items:duplicates`) is not declared: like a write, it is sent again only
after the limiter's own refusal, which reached no provider.

**How a first-party client writes.** Directly to the route (with `Idempotency-Key` and `If-Match`)
while the queue is empty and the server answers. Otherwise — server unreachable, or something
already queued, which keeps the device's ordering (§3.2) — a write the push frame can carry is
queued as a pending prediction and pushed in order later; one it cannot carry is refused with
`sync.needs_connection` where the person made it. Never both, and never rolled back: a rejected
mutation stays visible with its code until dismissed (§9 rule 5).

A direct write the rate limiter refused - `429` with the detail code `access.rate_limit_exceeded` at
the level `credential`, `token` or `tenant`, for a request that carried a bearer - is sent again
unchanged, its `Idempotency-Key` and `If-Match` included, by the read's rule while its caller awaits
it and its signal has not stopped it. The limiter answers before anything reads or stores the
request, the idempotency guard included, so the write never ran (RFC 9110 §9.2.2). A write made
while one waits is sent after it, so writes reach the server in the order they were made; one
already on its way when an earlier one is refused is not held back. The writes held behind one
share its budget: when one is thrown for the limiter's refusal, those behind it are thrown with it
at once, so they end within one bound of about 50 s. Every other `429` - a use case's own code, the
limit of a sign-in or a public form - and every other failure reach the caller at once. A queued
write is not sent again so: a refused push stays queued until the next trigger. Sign-out and an
ended session (§9.6) end every write and read still waiting after the limiter's refusal at once:
none is sent under the next session's token. A reload on its way asks no further page then, a push
on its way sends no further batch, and a write on its way that fails to reach the server is not
queued for the next account.

**The browser offers offline exactly what the push frame carries** (§3.2): entries created, edited,
completed, moved, sorted and trashed; labels, members and attachments added or removed (bytes
uploaded online first, §4.2); comments added; reminders and an entry's series set, changed and
removed; a template applied; hubs, collections, label definitions and columns created, renamed and
deleted; and, where the server answers `features.offline_moves`, a page or a board moved in its hub
and a hub or a collection ranked among its siblings. A change to an entry, and a move of a page, a
board or a container, that the copy does not hold is refused offline, so the copy never predicts a
partial record. What stays
online although it is structure - a container's structure, policies and privacy, a collection's
move to another hub, a column's place, a template's definition, views - is refused offline with
`sync.needs_connection`. A file captured offline stays refused in the browser, whose copy is not
encrypted; the installed apps keep its bytes in their encrypted copy (the engine's `holdsFiles`)
and, when the connection returns, upload them, then add the attachment, before anything made after
it; a refusal at upload - size, type, quota - shows on the change like any refused mutation. A
file refused for the workspace's storage keeps its bytes with the refusal, so the person can free
space and send it again, as a new change at the end of the queue, or dismiss it.

---

## 2. The base model: server-authoritative with per-field merging

**Server-authoritative delta sync with per-field conflict resolution**, with CRDT building blocks
exactly where "last writer wins" would be demonstrably wrong (§4); the alternatives are in
[ADR-0021](../adr/ADR-0021-offline-sync.md).

* The server is the truth: it validates invariants, permissions and the tenant boundary, which no client bypasses, not even with manipulated timestamps.
* The client holds a complete local copy of its workspace and a **queue of local mutations**.
* Merging is **per field**, not per object: A's offline due date and B's title both survive.

---

## 3. The protocol

Two operations plus an event stream.

### 3.1 `POST /api/v1/sync:pull`

```json
{ "device_id": "0192…", "cursor": "…", "scopes": [{ "container_id": "…", "depth": "SUBTREE" }], "limit": 500 }
```

The response: the ordered changes since the cursor (upserts, tombstones, access revocations), a new
cursor, `has_more`, the server's time and the window in days. The cursor is opaque and signed; it
holds the position (`change_log.seq`, monotonic per tenant — a timestamp is not gap-safe), the
moment it was minted (against the window, §7) and the workspace's synchronisation epoch (§8).

A **null cursor is the initial synchronisation**: the current state, one kind at a time
(containers, buckets, labels, entries, set elements, comments, reminders, recurrence rules,
templates, entry types, link types, workflows, custom roles, links, the reader's own role grants,
pages, whiteboards and their comments, configuration items, their relations, the CMDB's catalogue, entry schedules, goal periods,
goals, check-ins, dashboards, sprints, entries' open sprints and estimates, releases and entries' releases, custom field definitions, the reader's own time records, running timer, weeks and capacities, the kinds of work, the time policy, the absences, the cost rates and the budgets, portfolios, the agents' models, agents, held acts, evaluation cases and runs, the workflow scheme, and the module switches), paged by identifier, each row
judged by the same permission as a delta record, with the log position taken *before* the first
page so a change landing mid-walk is the first delta's. Entry types, link types and workflows are
the workspace's vocabulary and reach every member; a custom role reaches whoever may read at the
workspace; a link is filed under its source's collection and reaches a reader only when they may
read its target's as well (`target_collection_id`), so that a link never tells of an entry out of
reach. A reader's own grants of custom roles (`role_grant`) are walked for that reader alone - named to
them or to a group they are in - so a device predicts a form's `actor.roles` and `actor.permissions`
offline; the server still decides (§4.3). A configuration item (`cmdb_ci`, merged ones left out of
the walk) and a relation between two (`cmdb_relation`) are filed under their hub, so READ there
decides who holds a hub's inventory; every write of either records it, a merge the duplicate's
relations as removed and the survivor's as they stand, and a sighting alone records nothing. The
CMDB's classes and relation types, shipped and the workspace's own, travel as one record
(`cmdb_catalogue`, under the workspace's identifier and no container, judged as a workspace-wide
read), recorded again whenever one is defined. While the server is away the web app answers a hub's
inventory, a CI with its relations and the catalogue from the copy, nothing writable: a CI is
written through the reconciliation, which needs the server. A goal period (`goal_period`) is
workspace-wide and judged as a workspace-wide read; a goal (`goal`), a check-in (`goal_check_in`, with
its goal's hub) and a dashboard (`dashboard`) are filed under their hub - none for the workspace's -,
a private dashboard reaches its owner alone and one shared with groups their members besides. A goal travels as its definition and its manual key
results' values, never a progress, a view's live value or a share of linked entries done, which
differ per reader (P-05) and are asked for online; every write of these records them, a period's
closing each graded goal, a goal's deletion the goals moved to its parent. They are written online
only; while the server is away the web app answers the periods, the goals and the dashboards from
the copy as their definitions. Portfolios are narrowed per reader (below). A link carries its dependency's kind
and lag (`dependency_kind`, `lag_days`) in the walk as in the delta, and setting them records the
link again. An entry's scheduling mode and milestone mark (`entry_schedule`, by the entry's
identifier) are filed under its collection and walked last; an entry without one is MANUAL and no
milestone. Both are written online only: the plan is scheduled by the server. A sprint
(`sprint`), an entry's open membership of one (`sprint_entry`, by the entry's identifier - one
open sprint per entry) and an entry's estimate (`entry_estimate`, by the entry's identifier) are
filed under the collection; every write records them - a start each member as committed, a close
a carried entry in the next sprint and the others as removed, a planned sprint's deletion its
entries as removed. A past membership, the burndown and the velocity are the server's, asked for
online; while it is away the web app answers a collection's sprints from the copy. All three are
written online only. A release (`release`) and an entry's membership of one (`release_entry`, by the
entry's identifier - one release per entry) are filed under the hub; a release, its entries
joining and leaving, its deletion and its release - its open entries carried or removed - record
them. Both are written online only. A custom field definition (`custom_field`, a deleted one left out) is filed
under its collection, a workspace-wide one under none and reaching every member as the types do:
a read-restricted field narrows its values (UC-ID-27), never its definition. Defining, changing
and deleting one records it; while the server is away the web app answers the definitions in force
from the copy, so an entry's form is drawn offline. A person's time records (`time_record`) and
running timer (`time_timer`, by the account) are walked for that person alone, filed under no
container and addressed by `account_id` - a removal as well -, so the stream delivers them to that
account only, as a custom role's grant (§4.3); the workspace's kinds of work (`time_work_types`)
and its time policy (`time_policy`, as in force under the installation and the plan) are one
record each under the workspace's identifier, walked once there is something to tell and reaching
every member. While the server is away the web app
answers the timer, its minutes counted on the device, the kinds of work and the policy from the
copy. A person's weeks (`timesheet`, by the week's row) and capacities (`time_capacities`, one
record per person) are theirs alone in the same way; the absences (`time_absence`) are the shared
calendar and reach every member; the cost rates (`time_cost_rates`, one record under the
workspace's identifier) and a budget (`time_budget`, filed under its hub or collection, never its
burn) reach only whoever holds `MANAGE_COSTS` there, as `ListCostRates` and `ReadBudget` ask. A
portfolio (`portfolio`) is filed under no container and reaches whoever may read at the workspace,
as `ListPortfolios` answers it; its record names each project by its container, and the walk and
the stream keep of them only those the reader may read - each judged as a change filed under it -,
so one record is narrowed per reader. Its names, counts and budgets are read for the reader online
or from the reader's own copy of the containers. The registry's rows - `agent_model`, `agent`,
`agent_request` (a held act), `agent_eval_case`, `agent_eval_run` - are filed under no container;
an agent, a held act and a run reach the agent's owner, whom a held act's and a run's record name as
`owner_id`, and every row reaches whoever administers agents (`MANAGE_MEMBERS` at the workspace), as
the registry's lists answer. An agent's record says whether its approval covers its model's revision
when it was written; a changed model records its agents again. The ledger, the jobs and the
spending are read online. The records Workflows and the service desk keep about an entry - an
approval with its trail (`approval`), one goal's SLA record (`entry_sla`) and a request's score (`satisfaction_rating`) -
are filed under the entry's collection and reach whoever reads the entry, as `ReadEntryApprovals`
and `ReadEntrySla` ask; every write of one records it as now stored, the stores themselves
announcing it, so the clocks and the timers do too. An approval's record grants nobody the leave to
decide: who may is asked online, and a decision needs the server; the reader's own waiting list
(`/approvals`) is read online for the same reason. While the server is away the web app answers an
entry's goals and approvals from the copy. An entry's commits, branches and pull requests
(`code_link`, UC-INT-13) and its files in a store (`file_link`, UC-INT-14) are filed under its
collection too and read from the copy while the server is away; a forge's hooks are read online. A
board's comment (`whiteboard_comment`, UC-CNV-09) is filed under its board's hub and walked after
the boards, so READ there decides who holds it; writing, rewriting, resolving, reopening and taking
one back record it as `ListWhiteboardComments` answers it - a comment taken back as an upsert that
keeps its place and carries no words. The sweeps write no record of a comment: a board trashed,
purged by retention or erased takes its comments with it on the device as on the server, so a
client drops a board's comments when it drops the board, and a walk leaves out those of a board in
the trash. A resolved thread a workspace's retention rule removes from a board that stays
([data-retention.md](./data-retention.md) §3, `WHITEBOARD_HISTORY`) therefore stays in a device's
copy until its next walk; a client that shows a board's threads reads them from the server while
it can. The module switches (`setting`, UC-INS-21) are one record per place, by the
place's identifier: the workspace's under no container, reaching every member and no requester, as
the capabilities' `modules_on` does; a hub's filed under the hub, reaching whoever may read it, as
`ListContainerModules` answers. A record carries each module and whether it is on there, each of its
options and whether it is in use there, and `collection_id` null - keys and booleans, never which
level decided or locked it, which `ListModules` answers whoever may shape the place. A
collection's record is filed under the collection, names its hub and itself, and carries only the
options a collection may decide; the rest it answers as its hub, so a walk hands a collection's
record only where the collection stores an option of its own. `SetModule`, `SetModuleOption`
and `SetModuleStandardSet` record the place they wrote - with a workspace's write also each hub it
wrote a value into, the hubs chosen and the hubs given their state as their own. A change of the
workspace's name or look - its name, its pictures, what its header shows, or whether it may show
its own name and logo (UC-INS-22) - writes the workspace's record as well, as it stands, in the
change's transaction ([ADR-0112](../adr/ADR-0112-a-workspace-shows-its-own-name-and-logo.md)): same
content, same receivers, and a client that receives it reads the workspace's look again beside the
switches. Nothing else writes a record: what the
installation or a plan decides for a workspace reaches a device on its next read of the manifest.
A workspace's switch records no hub it wrote nothing into, also where the hub's state turned with
it: a hub that stores on is off under a workspace switched off and on again when the workspace
is, and neither turn records the hub. A hub's record in a device's copy is therefore what the hub
resolved to when it was written or walked, not what it resolves to now, and a client never derives
a hub's modules from it while the server answers: on any `setting` record it re-reads every
place's modules. The web app does, with the workspace's switches and the manifest. While the
server is away, the web app answers a place's modules and options in use from the copy
(`apps/webapp/src/lib/data/replica.ts`, `GET /containers/{id}/modules`): the hub's record as last
written or walked, narrowed at a collection by the options its own record leaves out. The
switch of a module that narrows the replica still advances the epoch (§8): the record tells the
screens, the epoch moves the copy. A
mid-walk page cursor names the kind and key it resumes after; the pull continues it, the stream
refuses it.

**A kind whose read fails is skipped, not fatal.** One unreadable kind would otherwise stop every
device's first synchronisation of the workspace. The walk goes on without it, counts it
(`hubtask_sync_kinds_skipped_total`, A-39), and names it in the signed cursor and on the answer
(`skipped_kinds`). A pull from a delta cursor that names skipped kinds serves the delta first; once
the delta is current it walks those kinds again from the log position the delta reached - the
first walk's rule, so a change landing meanwhile is the next delta's. A kind that fails again stays
named and is tried on the next pull; the stream carries the names on and walks nothing. A cancelled
request is not a skip: the walk ends with it.

The device names itself on every pull and push (`device_id`, a client-minted UUIDv7) and registers by
turning up (§6).

**The same walk as one response** is `POST /api/v1/sync:snapshot`: `:pull`'s input without cursor or
page size, answered as `application/x-ndjson` — one `SyncChange` per line in walk order, then the
delta cursor as a last record (`{"cursor": …}`) minted from the position read before the first row,
permission and scope applied by the pages' code. It counts against the streams' caps, with its own
deadline and byte budget. A connection ending before the last line leaves no cursor: the client
starts again, and after two such snapshots walks `:pull` instead. The installed apps walk `:pull`
from the start and hold each page's cursor, so a first synchronisation the network or the system
cut short resumes after the last page held (§12, SY-B); the browser takes the snapshot.

### 3.2 `POST /api/v1/sync:push`

```json
{
  "device_id": "…",
  "mutations": [
    { "op_id": "0192…", "kind": "ITEM_PATCH", "item_id": "0192…",
      "base_version": 12,
      "fields": { "due_at": { "value": "2026-09-01T09:00:00Z", "hlc": "1755…:0007:dev-a3" } } },
    { "op_id": "0192…", "kind": "SET_ADD", "item_id": "0192…", "set": "labels", "element": "…", "hlc": "…" }
  ]
}
```

The entry's kinds are `ITEM_CREATE`, `ITEM_PATCH`, `ITEM_DELETE`, `SET_ADD`, `SET_REMOVE`, `MOVE`
and `COMMENT_ADD`. Beyond the entry, a reminder, a recurrence rule, a container, a label and a
bucket each have `*_CREATE` (the route's body as `payload`, the client's identifier as
`entity_id`), `*_PATCH` (`fields`, one reading each) and `*_DELETE`, merged by §4.2's row for the
object; a label's and a bucket's patch and deletion name their collection (`container_id`), and a
reminder's and a series' name their entry (`item_id`). `TEMPLATE_APPLY` carries the instantiation's
body; its entries arrive as ordinary creations. Each is applied through the route's own use case as
the pushing person, never a code path of its own. `ENTITY_UPSERT`, `ENTITY_PATCH` and
`ENTITY_DELETE` are for the workspace's vocabulary (`entity` and `entity_key` name what, §4.4). A
new kind is an additive enum value. Each mutation is answered `applied`, `merged` (with the
resulting object), `rejected` (with a stable code, its `params` and the `field_errors` a problem
document would carry) or `conflict` (with both values, §5). An `applied` `SET_ADD` whose element
the server put differently names it in `placed_element`: an office file the person may only read
is attached as their own copy, and the device's set holds the copy in place of the file it sent.
A repeated push answers the same `placed_element` from the operation log. A mutation still queued
for the same entry and set that names the sent element is rewritten to the placed one when the
answer arrives; so that it is, a push ends after an attachment's `SET_ADD` that such a mutation
follows. Only an attachment can be placed differently: the other sets stay one push.

`PAGE_MOVE`, `WHITEBOARD_MOVE` and `CONTAINER_REORDER` move a place: a page or a board under
another page, a hub or a collection among its siblings, named by `entity_id` and carrying the
online move's body (`parent_id` and `after_id`; `parent_page_id` and `after_id`;
`before_container_id`). Each is the online move (`MovePage`, `MoveWhiteboard`,
`ReorderContainer`) called as the pushing person; the subject is first read as that person
(`ReadPage`, `ReadWhiteboard`, `GetContainer`), and every state answered is that read. The latest
move wins on the place's own clock — `parent_id`, `parent_page_id` or `order_key` — which only
the online move stamps (§4.2); an older move is `merged` with the place as it stands. A refused
move is `rejected` with the place as the person still reads it, or with none. A server answers
these kinds where `Capabilities.features.offline_moves` is true; moving a collection to another
hub has no kind and stays online. An older server in a rolling update refuses such a move as
`sync.kind_unknown` and names no state; the client's engine then asks for a fresh snapshot itself,
since no pull brings back a place the server never moved.

* **The client assigns IDs** (UUIDv7): a repeated push is idempotent, and an item created offline has its final identity at once. An identifier already held — in this workspace or another, since every primary key is global — refuses the creation as `<area>.id_taken` (a `REJECTED` result, not a failure pushed again); it never reaches the row that holds it.
* **An `op_id` per mutation** is kept server-side for the offline window (`HUBTASK_TOMBSTONE_WINDOW`, 90 days by default — the one period the change log, the operation log and the tombstones share, retention kind `SYNC_LOG`); a duplicate push takes effect exactly once. So does one that arrives at the same moment, as when two tabs send the queue they share: the second waits for the first and answers what it was told, or applies the operation itself where the first rolled back.
* **A mutation's effect and its `sync_op_log` record commit in one transaction.**
* **Ordering within one device is preserved**; between devices the HLC decides (§4.1).
* **Partial success is normal.** A rejected mutation does not block the others; the client keeps it in a conflict state.

### 3.3 The event stream

While online, SSE (`GET /api/v1/stream`) carries the same change records, so no polling is needed;
after a drop, `:pull` catches up from the last cursor. The stream is an accelerator, not a second
source of truth.

* It resumes from `Last-Event-ID` as a change-log cursor; one past the window is `sync.cursor_too_old`.
* It authorises every record for its reader rather than trusting the subscription.
* It is capped per credential, per tenant and per process (`HUBTASK_STREAM_PER_*`, deployment.md);
  a refusal is `503` with `Retry-After`. Snapshots and live documents hold at most half of a
  tenant's and a process's share, so they never leave the streams without room. A client refused
  at a cap waits at least `Retry-After`, longer and spread with each refusal, pulls the delta on
  each turn and shows "live updates paused" rather than "reconnecting".
* A browser reads it through `fetch`, never `EventSource`, which cannot carry a bearer.
* A workspace's first commit wakes its streams at once; commits in the 250 ms after it wake them
  once more at the window's end (`ChangeListener`), so a burst of commits costs each stream one
  read per window, not one per commit.
* The web app gathers a burst of records for 300 ms and reloads each stale read once; an entry
  record of another collection leaves a collection's level or board alone unless the board shows
  that entry (`unaffected` in `apps/webapp/src/lib/data/live.ts`).

---

## 4. Conflict resolution per field type

### 4.1 The time base: hybrid logical clocks

Device clocks can be hours wrong, and "latest timestamp wins" lets a fast clock outvote everyone, so
every field change carries an **HLC** (physical time, counter, device ID). The server bounds the
deviation from server time (5 minutes by default); a value beyond it is set to server time and
logged.

### 4.2 Rules per kind of field

| Kind of field | Examples | Method |
|---|---|---|
| Scalar attributes | Title, amount, due date, bucket, cover, content language | LWW per field, via the HLC. A title and an amount are lines and merge silently as scalars |
| Status fields with meaning | `completed` | LWW, but "completed" beats "reopened" only if genuinely later; a reopen is never silently discarded and leaves a visible history entry. The entry's `completion_count` is the server's: it travels inside the completion's change log entry and is never pushed (`sync.field_not_mergeable`) |
| Sets | Labels, members, attachments | An **OR-set**: additions and removals carry their own tags, so a label added offline survives a concurrent removal of another. An attachment's bytes reach the server first, online (`RequestMediaUpload`, `ConfirmMediaUpload`); only then is the `SET_ADD` pushed. `watchers` is in the contract's enum but no use case writes one: a push naming it is `503 sync.set_unavailable`, not recorded, and kept by the client; any other unknown set is `sync.set_unknown` |
| Maps | Custom field values (`custom_fields`) | **LWW per key**, via the HLC: one change log entry per key, carrying only that key, one key written per call. A cleared key travels as an explicit null; an absent key means "not touched" |
| Ordering / position | Order in lists and boards | **Fractional indexing**: a lexicographic key between the neighbours, so devices insert without renumbering; collisions resolve through the device ID |
| Hierarchy | `parent_id`, moving | LWW with server-side cycle detection; a cycle is rejected (`sync.cycle_detected`) and shown to the user. A page's (`parent_id`), a board's (`parent_page_id`) and a hub's or collection's place (`order_key`) the same: the latest move wins on the place's own clock, which only a move stamps; an older one is answered `MERGED` with the place as it stands, a refused one `REJECTED` with the place as the person still reads it |
| An entry's level and its parent in another place | `level`, `part_of_id` on an entry ([domain-model.md](./domain-model.md) §2, §3.4) | **Server-side, never merged.** `ITEM_CREATE` takes `level`, judged as `CreateWorkItem` judges it (a door that names none gets the default level), and refuses `part_of_id`; `ITEM_PATCH` refuses both (`sync.field_not_mergeable`). A change of an entry's level (`ChangeEntryLevel`) and a parent in another place set or cleared are written online only. Every entry record carries `level`, a system level's key included. `part_of_id` reaches only a device whose account may read the parent's collection, named beside it in the record; any other device gets `part_of: {available: false}` and no id, and a record that names the id without that collection loses it. The initial sync judges the same way (`StreamChanges.partOfNarrowed`) |
| Appending lists | Comments, activities | Append-only, no conflicts |
| Child entities with an identity | Reminders | **Whole** for creation and deletion (an `UPSERT` with the whole reminder, a payload-less `DELETE`), then **LWW per field**, one entry per field that moved. `channels` and `recipients` merge as scalars. `fire_at` (derived from the offset and the due date) and `state` are the server's and never merge; `state` reaches a device as its own entry when a reminder fires or is cancelled, for reconciling local notifications (§8) |
| Series definitions | The recurrence rule | Like a reminder: whole on creation and deletion, **LWW per field** between. `last_materialized_at` never merges; the occurrences are the server's (§4.3) |
| Definitions carrying a tree | The template's `nodes` | **Whole**: one `UPSERT` with the document on every change, a payload-less `DELETE` when it goes, LWW over the whole document — two trees merged node by node would be a shape nobody designed. Applying a template is an act, not a state: it travels as `TEMPLATE_APPLY`, the server stamps it when the push arrives, and its entries arrive as ordinary creations |
| Definitions beside the entries | A container's name, description, icon and colour; a label; a bucket | Like a reminder: **whole** on creation (the client's identifier) and deletion, **LWW per field** between. A container's structure and privacy are refused in a patch (`sync.field_not_mergeable`), its policies and place and a bucket's place are not in the frame yet (`sync.field_unavailable`) |
| Suggestions | Everything on an `ai_suggestion` | **Server-side, not merged**: delivered as an `UPSERT` with the whole record and its status; the change a decision caused arrives as the entry's own `UPSERT`. A second answer to one proposal is refused as already decided |
| Module switches and a board's comments | A place's modules (`setting`); a comment on a board (`whiteboard_comment`) | **Server-side, never merged or pushed**: each record is an `UPSERT` with the whole state - every module of the place and whether it is on there; the comment as `ListWhiteboardComments` answers it - and a later record replaces the earlier one whole. A comment taken back is an `UPSERT` without its words, never a `DELETE`. Both are written online through their use cases, and neither is an entity of the push (`sync.entity_unknown`); a client re-reads on the record rather than applying it (§3.1) |
| Account preferences | `locale`, `time_zone`, `week_start`, `celebrations`, `onboarding_completed_at` | **Last writer wins** through `UpdateAccountPreferences`, never a push: an account is not a synchronised entity |
| Counters | Progress, derived values, a collection's figure | Computed server-side, never set by a client (a calculated field of an entry whose writes wait is shown as the browser computes it, `packages/expression`, until the server's answer lands); a collection's figure travels in no change record and is answered only by the server's read, so a read the replica answers carries none |
| A container's structure in force | `structure` on a hub or collection ([domain-model.md](./domain-model.md) §2) | **Resolved by the server, never merged or pushed**: the record carries the structure in force whole - each setting's value, its source and the locks - and a later record replaces it whole. A change of a layer records it for every container that inherits that layer, in the writer's transaction: a hub's for its collections, the workspace's for every hub and collection, past a thousand by advancing the epoch instead (§8). A structure is written online; a client offline offers no change of it (`sync.needs_connection`). A container record held from before the server answered `structure` lacks it; a client that finds `features.structure` and such a record takes a fresh snapshot once. A collection moved to another hub records its structure in force too, since it now inherits from there. An entry record never carries the `hidden` mark a read answers ([domain-model.md](./domain-model.md) §2): the client derives it from the container's structure and the installation's types, and a container record makes the entries under it stale |
| Provenance | `recurrence_rule_id`, `recurrence_source_id`, `origin_jumble_id` on an entry | Written by the materialisation or the conversion, never merged, delivered inside the item's `UPSERT`, never cleared when what they name is deleted. The jumble does not synchronise; a device reads the inbox online |
| Calendar address | `calendar_uid` on an entry | Set once by the create (the CalDAV tree's, for the client that chose the UID), never merged — a moved UID is a todo the client cannot find again; a patch naming it is `sync.field_not_mergeable`. Not the entry's identifier (§9 rule 1) |
| Free text edited concurrently | An entry's notes | LWW, the displaced version preserved as a comment (§5); no character-level merging in 1.0 (SY-A) |
| Retention announcements | `retention` on an entry | Server-side, never merged: `retention_pending_until`, `retention_rule_id` and `retention_action`, written by the engine alone, travel as one object in an `UPSERT`; clearing it (`:retain`, or the stage having acted) travels as a null |
| Lifecycle stamps | `archived_at`, `deleted_at`, `trash_batch_id` | Server-side, not merged: a deletion is a payload-less `DELETE`, a restore an `UPSERT`, so a client applies a state. A subtree deletion is announced by its root alone and applied by path prefix |

**How "per field" is written down.** A scalar update records **one change log entry per field that
moved**, each with its own HLC and only that field — one HLC for several fields would silently
discard whichever a second device wrote concurrently. Untouched fields are not logged. `version`, `updated_at`, `search_document` and `search_configuration` are derived and never
merged or sent by a device.

**How the server decides.** `field_clock` keeps the reading each field was last written under,
stamped in the transaction of the log entry naming the field — a server reading for an API write,
the device's for a push. A push's reading is compared per field: the later wins, a tie is broken by
device identifier as `HLC.Compare` does, and a winning field is applied through the use case that
owns it, as the pushing person, under the device's reading. A field with no row loses to any
reading; rows are not backfilled. After a restore that replaces the workspace, which takes every
row, a queued edit wins over the restored value ([backup-restore.md](./backup-restore.md) §8.3).

The write side distinguishes an absent field from an empty one all the way down from the merge
patch ([api-guidelines.md](./api-guidelines.md) §5).

**A comment's body merges.** An edit is LWW via the HLC, the displaced text *not* preserved. A
deletion is not a merge: the tombstone is the server's answer, and an edit racing it loses.

**The item history neither merges nor travels.** An `activity_entry` is written by the server for a
change it already decided, and is not in the change log; it is read through `ListActivity`
(`GET /items/{id}/activity`), offline only as far as cached.

**An automation rule does not travel**: what a rule may say depends on rights and the served
catalogue ([automation.md](./automation.md) §2.1), which no device can evaluate.

**Nothing the sign-in flow stores travels** — sessions, refresh families, the attempt ledger,
redemption tokens, second factors, recovery codes, pending credentials. A device holds only the pair
it was handed at sign-in; a revocation is not merged onto another device, it makes the next request
refuse.

**A calendar feed does not travel**: it is a credential over a view, minted and revoked on the
server.

### 4.3 What the server always decides itself

Permissions, the tenant boundary, the capability matrix's invariants, the ladder's rules (which
level under which, the depth, the default level), uniqueness, quotas, recurring follow-up instances, automatic assignment. A client may
predict them to show something at once, but adopts the server's result.

To predict, a device holds **its own person's grants of custom roles** and nobody else's. A grant
given is recorded as `role_grant` with the role's key, the place and its holder (`account_id` or
`group_id`); the stream delivers it to that account or to the group's members, asked at the moment
it is read. A grant taken away, a role deleted and a group deleted record a removal naming no
holder, delivered to every device - it carries an identifier only, and a device holding nothing
under it drops nothing. A person joining a group is sent the group's grants again; a person leaving
it is sent their removal addressed to them alone (`account_id`), so the members who stay keep
them. Built-in memberships stay out of the replica: the device learns them from `/access/explain`.

The `auto_assign` key of a collection's policies merges as one scalar, like `completion_policy`. A
`ROUND_ROBIN` rotation state is the server's, advanced under a row lock in the assigning transaction
and never sent to a client; the `item.assigned` record carries the answer.


### 4.4 Entity mutations: the vocabulary written offline

An `ENTITY_*` mutation writes one entity of the replica's vocabulary through the use case a person
would call - `entry_type` (`CreateEntryType`, `ChangeEntryType`, `DeleteEntryType`), `link_type`,
`workflow` (`CreateWorkflow`, `SaveWorkflowDraft`, `DeleteWorkflow`), `custom_role` (`CreateRole`,
`ChangeRole`, `DeleteRole`) and `entry_link` (`LinkEntries`, `UnlinkEntries`). Each entity declares
one merge rule (`core/domain/model/sync`, `Entity.Rule`):

* **Versioned** - types, link types, workflows, roles. A patch or upsert carrying `base_version` is
  applied only on that version; a stale one is `rejected` with the entity's own version conflict
  (`roles.version_conflict`, …) and the device adopts the server's copy from the next pull. There is
  no field-wise merge: a type, a workflow or a role is read and decided as a whole. An upsert asks the
  change first and creates on "not found"; of a held entity it leaves out what only a creation sets
  (a type's level, a link type's direction, cardinality, cycles and waits), so the server's stands.
* **Presence** - links. A link is drawn under the identifier the device minted (UUIDv7) or removed;
  `ENTITY_PATCH` is refused `sync.entity_not_patchable`.

Under either rule a deletion of an entity already gone is `applied`, and a deletion is not versioned:
the use case's own guards (a type in use, a system type) decide. A workflow is written to its
draft; publishing it moves entries and stays online, as does setting the scheme. The scheme itself
travels as one record (`workflow_scheme`, under the workspace's identifier and no container, reaching
every member as `ListWorkflows` does), recorded whenever a hub or collection takes or drops a workflow
and carrying the shipped workflow as the domain defines it, so a device that holds no row of it still
knows its statuses; the shipped workflow's first row, stored when it is first used, is recorded as a
`workflow` too. The workspace's **levels** travel as the entity `level` (walk kind `level`, the
record `ListLevels` answers with the rank's key `rank_key` in place of the rank, so a device orders
them as the server does): a workspace's level reaches every member, as an entry type does, and a
hub's own is filed under its hub, so the stream decides it by the hub. The web app holds them under
`levels` and answers `GET /levels` from them. Custom field definitions and the
levels are in the replica but have no entity mutation (`sync.entity_unknown`); they, grants of a
role, the configuration document and settings - a ladder among them - are written online.

A client queues them like an entry's: the web app maps a type's, link type's, workflow's or role's
creation, change and deletion and a link drawn or removed to the entity mutation
(`apps/webapp/src/lib/data/replica.ts`, `vocabularyOf`), a change carrying the version its copy holds
as `base_version`, and answers the type, link type and workflow lists - the workflows with the
scheme, so a board draws its columns and a step is offered - from the replica while offline. The
role catalogue (`GET /roles`) stays online: the permission catalogue and the shipped roles are the
server's, and the roles screen is an administrator's. A
creation is predicted under an identifier the device mints; the server's answer names the entity's
own and replaces the prediction. A change of an entity the copy does not hold goes online.

The person's own timer is the one entity outside the vocabulary: `time_timer` (UC-TIM-01). An upsert
starts it through `StartTimer` at the payload's `started_at`, a patch stops it through `StopTimer`
at `stopped_at` in `zone`, a deletion discards it through `DiscardTimer`; its key names nothing the
server reads, the timer being the caller's. The device's moments are held to the server's clock -
ahead of it is now, a start more than a day before it is `timers.ran_too_long` - so a timer started
and stopped without the server records the minutes it ran, not the minutes the push waited. The
answer names the caller's account, under which the walk hands the timer out; a stop answers nothing,
and the record it wrote and the timer's removal arrive with the stream. A stop that finds no timer
running, or whose moment lies more than the skew bound (§4.1) before the running timer's start - a
newer timer started on another device meanwhile - is answered `MERGED` and changes nothing: the
newer timer runs on. Within the bound the stop may be the person's own of that timer on a device
whose clock is behind, so `timers.not_started` stays `REJECTED` and is shown; the refusal names the
start as `started_at`. While a stop waits, the web app reads the timer as stopped.

The person's own time records are the second: `time_record` (user-experience.md §5.11). An upsert
records time through `LogTime` - its key is the identifier the device minted, which the server's
answer replaces - or, carrying `corrects`, records a correction of that record through
`CorrectTimeRecord`; a patch changes the record its key names through `UpdateTimeRecord`, a deletion
puts it in the trash through `DeleteTimeRecord`, each at the version the copy holds as
`base_version`. A
change or a deletion of a record the copy does not hold goes online. A refusal (a locked period, a
week handed in) is kept and opens as a draft at `/time`. A record recorded and then changed before
one push still names the minted identifier in its change, which the server does not hold; that
change is refused and kept as a draft.
---

## 5. Conflicts are visible, not silent

When two versions of an entry's notes collide, one loses but does not disappear:

* The displaced version is filed as a `SYSTEM` comment carrying `sync.displaced_version` (author, device, time).
* The activity entry marks the merge.
* The push answers `CONFLICT` with `field`, `mine`, `theirs` and `preserved_comment_id`, so a client can offer a choice.

In the push this applies to the notes only; titles and structured fields merge unambiguously.

Online, nothing is filed. The web app compares each of the title and the notes three ways — as
the person began, as they hold it, as the entry holds it now — and sends only what the person
changed, so a field somebody else changed meanwhile is never sent back. Where both changed the
same field to different texts, it writes nothing and asks first: an alert dialog says who changed
it and when, shows both versions, and the person takes the other's text — their own is dropped —
or overwrites it with their own, one write against the version in place. What a
field said before is read in the entry's history, which keeps both sides of a title and of the
notes only that they changed ([domain-model.md](./domain-model.md) §3.5).

The kept version of the push is bounded as the field it holds, not as a comment: notes by no
bound of their own (the column is unbounded text; only the request body limit caps them), so
notes longer than a comment's 20 000 characters are kept whole. A comment somebody writes keeps
its bound.

A client renders a kept version's heading from its code and parameters, never as a post by the
person it was filed for, and shows its text as filed. The web app addresses one comment as
`/items/{id}?comment={commentId}`: the conflict's `preserved_comment_id` leads there, and the
conversation opens on it.

---

## 6. Permissions and offline data

A device may hold data whose access was revoked long ago.

* `:pull` delivers `ACCESS_REVOKED` records; the client **must** delete the affected objects (§9 rule 3).
* The record is written in the transaction of every act that ends an account's *effective* read access to a container — a membership revoked, a member taken out of a group, a group deleted, a collection moved under an unreadable hub, a hub made private — and not while a second path remains (asked of the request-time resolution). It names the root (`container_id`) and the person (`actor_id`); a lost workspace role is announced per hub, a revoked share for the entry under its collection, a lost hub with collections still partly readable as the collections lost. The device applies it by path prefix, like a subtree deletion (§4.2).
* The workspace owner's emergency access to a private hub never reaches a replica at all
  ([identity.md](./identity.md) §22): the sync service judges with the actor marked as filling a
  copy, so the hour leaves nothing on a device and no record is owed when it ends.
* It is the one record permission does not filter: it goes to the account it names and nobody else, and no scope narrows it.
* The event stream also notifies the device.
* **Devices.** A device identifier bound to another account is `sync.device_foreign`. A forgotten device is blocked, not erased: `sync.device_revoked` until it registers under a new identifier. A device silent longer than the `DEVICE` retention period (30 days by default) is removed by the retention sweep, which first revokes the session it last synchronised under, so it must sign in again and discards its cache.
* Mutations on objects without current permission are rejected with `forbidden` and shown as rejected, never swallowed.
* The device files every record by the container its envelope names (`container_id`, `null` for
  what belongs to the whole workspace), so `ACCESS_REVOKED` removes a hub's pages, boards, board
  comments, entry types and stored conflicts with it, and what belongs to the workspace stays. A
  copy filed before this rule takes one fresh snapshot and drops the records it no longer delivers.
  An answer to a push that arrives after the revocation brings nothing back; a refused change whose
  subject is gone is listed as no longer available.
* The local cache is personal data on an end device: encrypted at rest, deleted completely on sign-out, never holding another tenant's data (§9 rule 6).

---

## 7. Deletion, tombstones, and retention

The classic bug: a device offline for eight weeks recreates an item deleted meanwhile.

* Every deletion produces a **tombstone** in the change log with a `seq`, and removes the entity's earlier records in the same transaction: a device behind the cursor pulls only the tombstone, never the text the entity once held ([data-protection.md](./data-protection.md) §5). The cursor does not notice: a gap in a workspace's sequence is already another workspace's row.
* The **minimum tombstone period** equals the maximum offline window (90 days by default) and is the lower bound for the hard delete in [data-retention.md](./data-retention.md) §4.
* A cursor older than that period is answered `sync.cursor_too_old`; the client performs a **full resynchronisation** — a delta across a gap would be silently wrong.
* Mutations on a purged object are rejected with `sync.gone`; the client discards them and may offer the local state for safekeeping.

---

## 8. Interaction with automation, reminders, and recurrence

* **Automation runs only server-side.** Offline changes trigger rules at sync time with `occurred_at` from the HLC and `received_at` as server time; time conditions evaluate `received_at`, so a three-day-old change triggers no retroactive deadline logic.
* **Events stay complete; webhook deliveries are bundled.** Every applied mutation raises its event; webhook deliveries collapse to one per subscription, subject and event type per push, carrying the last payload — 400 offline changes to 40 entries are not 400 calls.
* **Recurring tasks:** only the server creates a follow-up instance, bound to the status transition rather than to the event. An `ON_COMPLETION` series owes an occurrence only while nothing of it is open, so a second completion writes and seeds nothing; two concurrent passes are decided by the watermark's compare-and-set. **No client expands an RRULE**, for a series or a backup schedule ([ADR-0008](../adr/ADR-0008-jobs-and-scheduling.md)).
* **Reminders** fire server-side. A client may schedule local notifications but must reconcile them on sync. `LAPSED` — a reminder whose moment passed while the data sat in an archive ([backup-restore.md](./backup-restore.md) §8.4) — means to a device what a cancellation means: do not remind.
* **A structure change too large to send row by row resynchronises the workspace.** A change of the workspace's or a hub's structure that more than a thousand containers inherit advances the workspace's epoch rather than recording a row for each (§4.2); so does a migration that narrows the installation's capability profile, which changes the structure in force of containers without writing them.
* **The goals reach a device only while their module is on.** Periods, goals, check-ins and portfolios are withheld by the walk and the stream while the GOALS module is off at the workspace, the question the registry's gate asks ([UC-INS-21](../usecases/admin/UC-INS-21-switch-a-module-on.md) check 5); a removal is withheld alike. A switch at the workspace that changes what the module resolves to advances the epoch, so every device walks again and holds the goals exactly while they are on. A dashboard is Insight's, which narrows no copy, so it stays whatever Goals. Every other module's records stay in the copy - the base product's screens draw from them - and the client hides them. A hub's narrowing narrows nothing in the copy - the registry's gate refuses the module's operations that name a place in that hub; a switch at the installation or a plan advances no workspace's epoch and reaches a device that walked before it at its next walk.
* **A restored workspace resynchronises by itself.** A restore writes rows without change log entries, so a successful restore into a workspace advances its synchronisation epoch, and a cursor from an older one is `sync.cursor_too_old` (§3.1, [backup-restore.md](./backup-restore.md) §8.3). A restore into a new workspace advances nothing.

---

## 9. Requirements on clients

Binding for every client, including third-party implementations:

1. Local IDs are UUIDv7 and final.
2. Every mutation carries an `op_id` and an HLC; repetition is allowed and must stay idempotent.
3. After `ACCESS_REVOKED` or `sync.gone`, local data is deleted.
4. On `sync.cursor_too_old`, a full resynchronisation follows.
5. Server responses overwrite local predictions; rejected mutations are shown to the user.
6. Local storage is encrypted and discarded completely on sign-out. Changes not sent yet are never discarded unasked: a sign-out with a non-empty queue first asks *send first* or *discard*, and a session that ends without one - expired, ended by an administrator, a refused credential - deletes the copy and keeps the queue, the refused changes and the device in the account's store, pushed when the same account signs in again and deleted when a different one does.
7. Unknown fields and enum values are tolerated and written back unchanged (forward compatibility).
8. Nothing in the right-hand column of §1 is offered offline.
9. A document the replica assembled from field records carries no version the server confirmed: a read answered from the local copy carries no `ETag`, a direct write made from it sends no `If-Match`, and a queued mutation's `base_version` is the version of the last whole object received (the initial synchronisation or a full-object record).

**The conformance test.** `hubctl sync-conformance` checks rules 1–5, 7 and 8 from the server's
side, as two devices against a running instance, one row per rule in the evidence files' shape; a
field the server does not know is named in the refusal, never dropped in silence (7). Rule 6 is
invisible from the server, and a cursor past the window cannot be minted from outside (SY-5 covers
it). The client half is the engine's conformance runner
([sync-engine README](../../packages/sync-engine/README.md#testing)), run against the Compose stack
on every pull request ([ci-cd.md](./ci-cd.md) §3); 6 is not testable from a browser engine
(ADR-0033 §4) and 8 holds by construction. The installed apps prove 6 in the `shell` lane
(`apps/webapp/src-tauri/src/copy.rs`: the file unreadable without its key, sign-out removing
file and key), and both runners' row for it names that evidence.

---

## 10. Server-side building blocks

| Building block | Purpose |
|---|---|
| `change_log` | The monotonic per-tenant sequence of every change (`seq`, `entity`, `entity_id`, `op`, `container_id`, `actor_id`, `device_id`, `hlc`, `occurred_at`, `payload`) — the basis for `:pull`; partitioned by month, a month dropped once it has wholly aged out of the window |
| `tombstone` | Purged objects with their purge date, kept for the offline window; consulted before a push applies (§7) |
| `sync_device` | A device per account: platform, name, last cursor, last contact, the credential it last synchronised under, block status (§6). `push_token` is a column nothing writes yet |
| `sync_op_log` | Processed `op_id`s with their answers, kept for the offline window (§3.2) |
| `order_key` on the row | The fractional index is a column of the entry, the bucket and the container, one key per row per level, computed by the client between two neighbours (§4.2) |
| `set_element` | OR-set tags for labels, members and attachments |
| `field_clock` | The server's clock per field, compared against a push's reading (§4.2). Not backfilled |
| Sync service | `core/application/service/sync` (`StreamChanges` and `PullChanges` share one reader); `access.Revocations` writes the revocation record (§6) |

The change log is not the event outbox: the outbox carries versioned business events outwards as a
public contract, the change log state deltas to clients.

---

## 11. Evidence

[`test/sync/`](../../test/sync/) holds or names (by file and function, checked to exist) one test
per row against a real PostgreSQL in the data gate. The walk on the integration environment (QS-24
to QS-27 of [arc42.md](./arc42.md) §10) is filed under `docs/evidence/SY-<date>.md`.

| Test | Contents |
|---|---|
| SY-1 | Two devices change different fields of the same item offline → both changes survive |
| SY-2 | A device with a clock three hours out does not outvote the others (HLC bounding) |
| SY-3 | Concurrently adding and removing labels yields the OR-set result, with no loss |
| SY-4 | 1,000 concurrent reorderings produce a stable, convergent order with no renumbering |
| SY-5 | 90 days offline: `cursor_too_old` → full sync; deleted objects do not come back |
| SY-6 | Access revoked during an offline phase: mutations rejected, `ACCESS_REVOKED` delivered |
| SY-7 | A duplicate push of the same mutations takes effect exactly once, also when both arrive at the same moment |
| SY-8 | A recurrence completed offline produces exactly one follow-up instance, even on double completion |
| SY-9 | 400 offline changes produce bundled deliveries, not 400 individual webhook calls |
| SY-10 | A displaced free text version is findable again after the merge |
| SY-11 | Cross-tenant: `:pull` never returns another tenant's changes (RLS applies to the change log too) |
| SY-12 | A cycle created by a concurrent move is detected and rejected |

---

## 12. Open points

| # | Point | Needed by |
|---|---|---|
| SY-A | Character-level merging for long notes (CRDT text) — assess the need after user feedback | After `1.0.0` |
| SY-B | The default sync scope on a mobile shell (everything vs. subscribed containers). The browser asks for everything (§1): 66,867 entries measured 60 MB (4.1 MB gzipped), 6–11 s, once. The phone asks for everything too unless a measurement rules it out (F7 Decision 7), and its first synchronisation walks the pages so that an interruption resumes where it stopped (§3.1). Open until the first synchronisation of that workspace is measured on a reference phone - time, storage, memory, a resumption - and filed under `docs/evidence/` | The shells |
| SY-D | The local cache encryption of a third-party client. First-party clients use SQLite encrypted at rest with the key in the platform keystore ([ADR-0033](../adr/ADR-0033-shared-client-architecture.md)) | Each third-party client |

## 13. Live documents

A page or a whiteboard is edited by several people at once (F-8). It is not an entry and does not
travel through §3: its content is a CRDT, merged by the editors, and the server's part is to keep
it, order it and decide who may touch it.

A page reaches a device through the initial synchronisation and the change log, judged by its
hub's read permission, whether or not the hub uses the Wiki (`KNOWLEDGE`): a note is read offline.
A page is not in the vocabulary written offline (§4.4), so a note is written online, through the
page operations or its live document, and a client without a connection says that the note waits
for one.

* **The store** (migration 0251): per document a head (`realtime_document`: the last place given,
  the place the newest snapshot covers), an append-only log of updates (`realtime_update`, each at
  most 1 MiB, with its author) and snapshots (`realtime_snapshot`, at most 16 MiB). The server never
  merges an update; it reads only what one covers - per editor the clock ranges of its content and
  of its deletions, from the update's headers (`core/application/service/realtime` `Coverage`, a reader of
  the editors' update encoding version one, no CRDT library). An update the editors could not read
  is refused (`realtime.update_unreadable`), since stored it would break every opener. Two writers are ordered by the head's row lock; every insert rings the change
  stream's doorbell (migration 0022), so a connection on another process catches up.
* **The connection** is `GET /api/v1/realtime/documents/{kind}/{documentId}`, a WebSocket in the
  editors' sync and awareness framing. The server sends the newest snapshot as sync step two, every
  update after it, and - to a writer - an empty state vector, since it keeps none. The writer
  derives the server's vector from the snapshot and updates it just received and answers with the
  difference: its offline edits and its delete set, not its whole state (SY-F). An update appended
  by another writer meanwhile only lowers that vector, so a writer may send more, never less;
  duplicates are harmless to the editors and compaction bounds the log. Three messages are this framing's own: `100` a writer's snapshot (the place
  it covers, then the state), `101` the server asking for one, after 500 updates past the last, and
  `102` the server's end of a hand-out, to a reader and a writer alike, with the last place given.
  The place asked for is what the connection holds: every update up to it handed out on that
  connection or written by its writer, so another writer's update still on its way stays after the
  snapshot instead of being hidden by one that never held it. A snapshot for a place the
  connection was not asked for is not stored (`presentation/realtime` `askSnapshot`), and neither is
  one that does not cover the held snapshot and the updates up to its place, content and deletions
  alike (`realtime.snapshot_incomplete`; more is a writer's words not yet sent): an opener reads
  the snapshot and only what follows, so a buggy or hostile writer's snapshot would hide the rest.
  The connection stays, its updates still land, the next request asks again, and the refusal is
  counted (`hubtask_realtime_document_backlog_total{outcome="incomplete"}`, A-24). Checked against
  real editors' updates (`Coverage_test.go`, fixtures from `packages/editor/scripts/coverage-fixtures.mjs`).
* **Authorisation** is the realtime service's (`core/application/service/realtime`): a document's
  kind names the place it sits at (a `Locator`), and reading needs READ there, writing WRITE_ITEMS,
  with the token scopes `items:read` and `items:write`. A document whose kind's module is off at its
  hub is refused (`module.off`) as the module's operations are. Asked when the connection opens and
  again, without a record, before every catch-up: access ended or the module switched off while
  connected closes it with `4403`. The
  credential the connection was admitted with is asked again every thirty seconds: a session
  revoked, signed out or expired since, a disabled account, or a credential that now names another
  person closes it with `4401` and the code of the refusal - the client renews its pair then, as
  for a refused call, so its reconnect carries a fresh bearer, and a pair it cannot renew ends the
  session; a view as somebody (UC-ID-29) closes at its end. **A byte budget** bounds what is
  written: a connection's updates and snapshots refill at 2 MiB a minute after a burst of one
  snapshot and one update, and a workspace's connections on one process share 16 MiB a minute after
  64 MiB (`presentation/realtime/Budget.go`, per process like the REST rate limit). The message past
  either is not stored; the connection closes with `4429` and `realtime.too_fast:<seconds>`, and the
  client reconnects no sooner, its words kept in the document meanwhile. The change stream asks the same at its next round after thirty seconds, and an agent's MCP
  stream every thirty seconds; both end with the comment `credential`. A session, access token or
  OAuth grant revoked, an account's status or a workspace's status changed rings
  `hubtask_credential` (migration 0353, `tenant/account` or `tenant`), and every process asks the
  credential of its held connections of that account or workspace at once; the thirty seconds stay
  the bound when the listener is down. A
  connection catches up when its own document's log moves (migration 0317 rings
  `hubtask_document` with the document's key); any other change of the workspace - a grant taken
  among them - asks the reader's access again at most every five seconds, and every thirty
  seconds a connection catches up regardless, should a wake-up have been lost. A
  kind no step registered answers not found. A browser's bearer may arrive as the subprotocol
  `hubtask.bearer.<token>` on the upgrade and nowhere else.
* **Bounds** (rule 7): a write that takes ten seconds, or ninety seconds without a message, ends the
  connection; a ping every thirty seconds keeps a live one; the connections count against the
  change stream's caps.
* **Awareness** - a cursor, a selection, a name - is relayed to the document's other connections in
  the same process and, through `AwarenessBus`, to those on the other processes as notifications
  on `hubtask_awareness`. The bus keeps the newest message of each connection and sends all of a
  process's every 100 ms in one transaction (system scope, through the transaction wrapper),
  packed several to a notification under 7,900 bytes; a message that would not fit alone stays in
  its process. It relays only while another relaying process has announced itself
  (`origin/hello` on the same channel, every five seconds, at start and on hearing a new peer;
  forgotten after fifteen), so a single process opens no transaction for a cursor - at most ten
  per second per process otherwise, whatever the number of connections. It is never stored. No
  sticky routing is needed behind a load balancer. Each message is counted in
  `hubtask_realtime_awareness_relayed_total{outcome}` (`sent`, `local` without a peer,
  `too_large`, `failed`); A-22 tells the operator when failures persist.
* **The browser client** is `packages/editor`: a Yjs document per page bound to the block editor,
  its connection in this framing (a reader sends no update; a writer answers `101` with a `100`)
  and a reconnect with a doubling wait up to thirty seconds. The socket comes from the sync engine
  (`liveSocket`), which adds the bearer as the subprotocol. A writer's editor starts once the
  server's state has arrived and seeds an empty document from the page's Markdown body; the
  editor saves that body beside the document a moment after the typing stops. A reader is not
  connected and reads the body as last saved.
* **A whiteboard** (kind `whiteboard`) is the same connection over a Yjs document of the board's
  objects (`packages/whiteboard`): each object a map of its own, keyed by its identifier, ordered
  by a number per object, and naming the account that put it there (`by`; never in the saved
  scene, so an object seeded from one names nobody). A writer seeds an empty document from the
  board's saved scene, a large one in parts of at most 256 KiB under a `seeding` mark; a reader is
  connected read-only and, before the document holds anything, draws the scene as last saved. One
  writer saves the scene beside the document, without `If-Match` (`packages/whiteboard`
  `saver.ts`): among the writers present, one that announces the highest scene version it writes
  (`writes`), and among those the one with the lowest client identifier of the document. The others
  save only when they leave with unsaved changes. The saver waits for a pause of 1.2 seconds up to a
  scene of 1 MiB, rising evenly to 10 seconds at 4 MiB, and no change waits longer than 10 seconds;
  a saver whose saves fail twice in a row announces `saves: false`, and the next writer saves. The
  document holds beside the objects the session's state (`facilitation`: the votes, the timer,
  private mode), the board's background (`board`: `background`, `DOTS`, `LINES` or `NONE`, and
  `background_color`, `DEFAULT`, `AMBER`, `BLUE`, `GREEN` or `VIOLET`; no undo step; of two changes
  of one key made at once one wins, the same on every device) and, on an object private mode covers,
  its maker (`covered`). The saver saves the background and the colour with the scene: what it
  compares holds them, and its save names each where the document holds it; the board draws the
  document's, else the one last read. A board's awareness
  carries, beside the cursor and the selection, `account`, `name`, `writes`, `saves`, the view's
  centre (`view`), *Bring everyone to me* (`summon`), a *Reveal* (`reveal`), a version brought back
  (`restore`), the frame presented (`presenting`) and the presenter's `trail`. The server owns
  each connection's client identifiers, at most 32 a connection, and stamps every state from its
  owner: `account`, and `writes` only for an owner that may write, capped at the scene version it
  saves. A state relayed by another connection is replaced by its owner's own last state, so what
  a state says - who calls everyone, who revealed, who saves - is its owner's word. Only a live
  owner's removal of its own identifier goes out; any other removal is dropped, here or for an
  identifier owned on another process, since its clock would hide the owner's later states. A
  connection that ends without its own removal is announced by nobody: every client drops its
  state at its own awareness timeout (30 s). The server keeps each owned identifier's last state,
  stamped: at most 32 states of at most 16 KiB a connection, about 512 KiB, beside the 16 MiB a
  message may hold. An identifier whose connection ended stays its account's for ninety seconds,
  the read deadline, so the same client's reconnect finds it free; another account's claim of it
  is dropped and that client is not told. The owner table is per process: across processes the
  stamp holds - a state carries the account of the connection that sent it as its own - but one
  identifier is not unique, so two accounts claiming it on two processes replace each other's
  presence.
  Offline, an open board keeps being drawn on and merges when the connection is back.
* **Unsent words are kept on the device.** A writer's local changes of a page or a board that the
  server is not known to hold are kept as they were recorded in the account's own store
  (collection `live_unsent`, one of the device's own collections: emptying a stale copy keeps it,
  sign-out deletes it with the store): those made while no answered connection carried them, and,
  once a connection drops, those it carried; consecutive changes are merged into records of at
  most 64 KiB. A change sent is not yet a change stored, so they
  stay kept until a hand-out holds them: their words within its state vector, their deletions
  within what it handed out, since a vector says nothing of deletions. The server sends no word
  that it stored a live change, so what a connection carried is held in memory for as long as it
  lasts, merged in runs of at most 64 KiB. A board's seed of its saved scene is no
  writer's change: it is sent, never kept or counted, since the server holds that scene. A document opened again applies them
  before it connects and sends them in its answer to the server's vector - whole where the
  difference fits in 1 MiB, else the records that follow on what the server holds, in order, then
  what else it lacks. Where what else it lacks passes the bound nothing is sent, since no part
  would leave the server a document it can apply. A single change past the bound is refused
  (`realtime.update_too_large`, or `1009` past the read limit) and not retried: the editor stays
  `refused` until its *Try again* (`retry()`), and the page's status line and the board's title
  island say so, with *Try again* once the person made it smaller. Every hand-out ends with the server's `102`, a reader's too. The status line says how many
  changes wait, each change counted once across a reload and by a tab that takes the others'
  over. A tab still open whose records another tab took in still counts them too, and where it
  types on after that opening merged them with others its count can read high; the words are
  whole. Leaving the page while any wait asks first (`packages/editor` `UpdateKeeper`,
  `apps/webapp/src/lib/data/unsentdocs.ts`). Each tab keeps its records under its own merge client,
  so two tabs of one person on one document never replace each other's. A tab opened takes every
  other tab's records over: it keeps them under its own key, then forgets each key it took whole
  that still holds what it read, comparing and deleting in one step of the store
  (`Storage.deleteIf`; in the installed apps one statement of the shell), so a save of that key in
  between is never deleted, whether another tab, another window or a second process of the
  installed app made it. A tab still open whose
  key was forgotten holds its records in memory, and they are under the taker's key too; it
  writes its own key again at its next save. A tab answered sends what the other tabs keep and the server lacks, in parts under the
  bound, and leaves a record past the bound to the tab that holds it. A record another record holds
  whole is counted once, and any tab forgets a record once a hand-out holds it. A record kept by a
  release before this, which names no tab, is taken over like any other. A record sent twice is
  merged once. A document never opened again on that device leaves them there until the next
  sign-in or sign-out.
* **An entry's presence** (kind `entry`) is awareness alone: who has the entry open and who is
  writing a reply (UC-SVC-03 check 4). It is read with READ on the entry itself - a role reading
  only its own entries is judged on it - and never written: the service answers it read-only and
  refuses an update or a snapshot as `realtime.read_only`, so nothing of it is stored. Offline,
  nobody is shown.
* **Read offline.** A board's saved scene is an ordinary record of the change log and the walk
  (entity `whiteboard`, filed under its hub): making, drawing, renaming, trashing and restoring a
  board record it as it now stands. While the server is away the web app answers a hub's boards
  and a board from the copy - one never opened included -, never writable. A page's saved state - its Markdown body included - is an ordinary record of the
  change log and the walk (entity `page`, filed under its hub, so READ there decides who holds it):
  every write of a page, a trash and a restore with the pages that moved with it, record it. While
  the server is away the web app answers a hub's tree and a page from the copy, the page not
  writable: writing is the live document's, which needs the server.
  A page restricted to fewer of its hub's readers, or under one, is not every reader's: the walk
  leaves it out and every record of it is a `DELETE`, so devices drop it and read it from the
  server (domain-model.md §3.8).
* **Retention and erasure.** A snapshot covers the updates at or below its place - by range, no
  update row is rewritten - and marks the snapshot it replaces; `DOCUMENT_HISTORY` removes both
  thirty days after the covering snapshot was written ([data-retention.md](./data-retention.md) §3),
  held by a workspace hold. The document itself - the newest snapshot and the updates after it - is
  never aged out. An erased author leaves the update without a name (`ON DELETE SET NULL`); the
  owning kind erases its documents with itself: a page or a board removed - by its hub's purge, a
  workspace's or a replacing restore - takes its document in the same statement (a row trigger,
  migration 0281; `Documents.Erase` for a kind removed on its own). The archive carries all three
  tables ([tenant-export.md](./tenant-export.md) §6).

| # | Open point | Needed by |
|---|---|---|
| SY-E | Awareness across processes - closed: relayed on `hubtask_awareness` (see *Awareness* above) | - |
| SY-F | Reconnect traffic - closed on the client: the writer answers the server's empty vector with the difference to the state it was just handed (`packages/editor` `LiveDocument`). Measured by `live.test.ts` (*a reconnecting writer sends only what the server lacks*): a page of about 107 KB and 20 writers reconnecting, half with offline words, sent 107,090 bytes per reconnect before and under 200 after, so the log grows by the offline words. Compacting without a writer needs a server-side merge (a CRDT library in Go), which the owner's answer A rules out; the log is bounded instead: a writer that opens a document past 500 updates is asked at once, an update landing more than 2,500 past the snapshot is counted (`hubtask_realtime_document_backlog_total{outcome="overdue"}`, A-24), and at 5,000 the log refuses new updates (`realtime.compaction_overdue`, counted `refused`) and asks the writer again - its snapshot is its whole state, the refused words included, and lifts the refusal (`TestALogNobodyCompactsIsBounded`, `TestALogNobodyCompactsRefusesUpdatesUntilASnapshot`, `TestARefusedUpdateAsksTheWriterForItsSnapshot`) | a log measured to outgrow the 500-update compaction |

## 14. What a signed-in tab fetches ahead

The web app's screens and the parts they open are chunks of their own, fetched when first reached.
Offline that is too late, so once a signed-in tab is idle it fetches, one at a time, every screen's
and part's chunk the reader can open (`apps/webapp/src/lib/frame/precache.ts`):

* **For everybody signed in:** every screen and part but the administration area, once per tab.
* **For somebody who reaches the administration** (`STRUCTURE` or `READ_CONFIGURATION` on the
  workspace): that area's chunk too, as soon as the manifest says so - at its first read or after a
  role granted later in the session - once, after the first list. Somebody who cannot open it never
  fetches it; the area is online only anyway (§1).
* **Not at all** while the browser is offline or the connection asks to save data; a chunk that
  cannot be fetched then is fetched when its screen is reached.

The manifest the reach is read from (`/meta/capabilities`) is not kept by the browser's cache: it
stays `no-store`, and the tab re-reads it with the tag of the copy it holds in memory
([api-guidelines.md](./api-guidelines.md) §1, item 4); sign-out holds none (§9 rule 6).
