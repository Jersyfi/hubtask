# Retention and Lifecycle of Business Data

Configurable retention rules for completed tasks, trash, archive, comments, attachments, jumble,
notifications and the system's own records — the business view; [data-protection.md](./data-protection.md)
§5 is the data protection view. Decision: [ADR-0020](../adr/ADR-0020-retention-policies.md).

---

## 1. Why this is not a cron job

1. **Deletion is final**, so it needs a preview, a grace period, a warning, a way to object, and a log.
2. **Deletion collides with other commitments:** legal hold, data subject requests, offline clients that still know the object ([offline-sync.md](./offline-sync.md)), backups ([backup-restore.md](./backup-restore.md)).
3. **Retention is tenant-specific.** One tenant's tidying up is another's compliance violation.

Hence its own bounded context (`Lifecycle`) with rules as data, separate from
backup retention ([backup-restore.md](./backup-restore.md) §6): neither reads the other's tables,
and they are not to be merged into one engine.

---

## 2. The rule model

```json
{
  "scope": { "kind": "COLLECTION", "id": "…" },
  "data_kind": "COMPLETED_ITEM",
  "condition": "item.labels.exists(l, l == 'no-archive') == false",
  "retain_days": 365, "action": "ARCHIVE",
  "then_after_days": 730, "then_action": "TRASH",
  "grace_days": 14,
  "notify": { "before_days": 7, "recipients": ["ITEM_MEMBERS", "COLLECTION_ADMINS"] },
  "enabled": true,
  "justification": "Internal policy: keep cases for two years"
}
```

| Field | Meaning |
|---|---|
| `scope` | `TENANT`, `HUB`, `COLLECTION` — the narrower rule wins over the wider one |
| `data_kind` | See §3 |
| `condition` | Optional CEL on the automation engine's port and limits ([ADR-0009](../adr/ADR-0009-automation-rules-cel.md), [automation.md](./automation.md) §1.2), over only `item`, `now` and `tenant`. Compiled on write, evaluated per candidate; one that cannot be evaluated on a candidate **sets its rule aside for that pass** rather than defaulting either way: the rule announces and removes nothing, every other rule, phase two and the trash go on, and the rule shows `last_failure` (the code and when) until a pass evaluates it cleanly |
| `retain_days` | The period from the kind's anchor (§3) |
| `action` | `ARCHIVE`, `TRASH`, `ANONYMIZE`, `HARD_DELETE`, `EXPORT_THEN_DELETE`, `NOTIFY_ONLY` |
| `then_after_days` / `then_action` | A second stage (completed → archive after 1 year → delete after 2 more) |
| `grace_days` | Between announcement and execution |
| `notify` | Advance warning to those affected; can be switched off |

**Rules about rules** (enforced when a rule is written):

* **The anchor is the kind's, not the rule's.** A second stage counts from the column the first
  stage wrote — `ARCHIVE` leaves `archived_at`, `TRASH` leaves `deleted_at` — so an action that
  leaves no column cannot have a stage after it.
* **Bounds (§4 items 3–4):** a period below `min_days` is refused, not raised; no kind has a
  `max_days` by default.
* **A kind nothing removes is refused**, with a code saying so (§3, *Removed by*), and so is an
  action the kind cannot take.
* **The five-per-cent switch decides when the rule is written.** A rule whose first run would affect
  more than 5% of the holdings is stored as `NOTIFY_ONLY`, with a notice whose share comes from the
  same calculation a preview uses.
* **A warning must not arrive after the act:** a rule whose `notify.before_days` exceeds its grace
  is refused.

Rules live in `retention_rule`; `retention_policy` holds the operator's bounds per data kind.

---

## 3. Catalogue of data kinds

The code's copy, in the same order, is `core/domain/model/lifecycle/Catalogue.go`; a new kind goes
into both, needs no engine change, and needs something that removes it.

| `data_kind` | Time anchor | Default | Removed by | Note |
|---|---|---|---|---|
| `COMPLETED_ITEM` | `completed_at` | off | The sweep | Tasks, work packages, activities |
| `OPEN_ITEM_STALE` | `updated_at` | off | Nothing — a rule is refused | Only `NOTIFY_ONLY` is ever offered: deleting open work automatically is dangerous |
| `TRASH` | `deleted_at` | 30 days | The sweep | Lower bound 7 days. No marking phase. Entries, hubs and collections, and pages and boards trashed on their own (accepted.md B): a page goes with its versions, comments, references, pictures and files (`page_media`), its articles and its live document; a post (a page with a date, `post`, E-15) goes with who has seen it (`post_read`), who confirmed it (`post_confirmation`) and its discussion (`post_reply`, `post_reaction`) - kept as long as the post, never a period of their own, erased with the person who read, confirmed or reacted (a reply is blanked as a page comment is); who follows a hub's posts (`post_follow`) goes with the hub or the person, a board with its versions, comments, media rows and live document; a page goes only once no page is left under it, journalled and tombstoned like an entry. A hold on the workspace, the hub, or an account that created, edited or commented on it keeps it, and so does a restricted contributor. Pages and boards are read-only offline, so the offline window does not hold them back. Goals, dashboards, sprints, releases and time records trashed on their own go the same way, journalled and tombstoned: a goal with its check-ins and its links to entries, a dashboard with its digests, a sprint with its ended memberships; a hold on the workspace or the hub keeps each, one on its collection a sprint, and one on its entry's hub or collection or on its person a time record, as does a restriction on that person. Their trash already told the devices, so their removal tells none again. Time records are written offline, yet the offline window does not hold them back either: a device's change or deletion names a record, which is read only outside the trash, so one pushed after the trash or the removal is refused and kept as a draft, and a record a device sets is the server's new row, never one the trash holds. Emptying the trash takes a time record only of the person who empties it, as a record is written by its person alone (T-04), and a dashboard not shared with its place - private, or shared with groups - only of its owner, as nobody else sees it; another person's waits for the period |
| `ARCHIVED_ITEM` | `archived_at` | off | The sweep | Permanent; deletion only by an explicit rule |
| `COMMENT` | `created_at` | off | Nothing — a rule is refused | Comments often outlive the case's relevance |
| `ATTACHMENT` | `created_at` | off | Nothing — a rule is refused | Deleting the attachment would leave the item in place |
| `JUMBLE_ENTRY` | `created_at` | 90 days | The sweep | Entries **never converted**; one that became a work item is its provenance (`origin_jumble_id`) and never due. No marking phase. A tenant-wide legal hold stops the sweep |
| `NOTIFICATION` | `created_at` | 90 days | The sweep | No marking phase |
| `AI_SUGGESTION` | `created_at` | 30 days | The sweep | Accepted and dismissed suggestions age out too. No marking phase; a tenant-wide legal hold stops the sweep |
| `ACTIVITY_ENTRY` | `occurred_at` | Follows the item | With the item | Item history |
| `RULE_RUN` | `started_at` | 30 days | The leader, as month partitions | Automation log |
| `WEBHOOK_DELIVERY` | `created_at` | 30 days | The sweep | A pending attempt a living `webhook.deliver` job still names is never due; a hold on the workspace keeps the log. No lower bound |
| `MAIL_RECEIPT` | `created_at` (the arrival, `received_at`) | 30 days | The sweep | The mail intake's log (ADR-0094): when a message arrived, from whom, what it became and why. A hold on the workspace keeps it. No lower bound |
| `DOCUMENT_HISTORY` | `compacted_at` (an update a snapshot covers, from that snapshot's `created_at` - compacted by range, never marked row by row; a snapshot's `superseded_at`; the `based_at` of a document started anew) | 30 days | The sweep | A live document's history behind its snapshot (offline-sync.md §13): the updates a writer's snapshot merged, the snapshots a newer one replaced, and everything a document held before it was last started anew, counted from then. The document as it stands - its newest snapshot and the updates after it, or after the new start - is never touched. A hold on the workspace keeps it. No lower bound |
| `AGENT_LEDGER` | `at` | 13 months (397 days) | The sweep | The agents' ledger (`agent_action`, UC-AGT-02): what each act was, its class, decision and code, never its input. 397 days is also the lower bound - the account of what an agent did is not shortened. A hold on the workspace keeps it |
| `AGENT_REQUEST` | `created_at` | 90 days | The sweep | An agent's held acts with their input (`agent_request`); one nobody decided by then goes too, and the ledger keeps that it was held. A hold on the workspace keeps them. No lower bound |
| `AGENT_JOB` | `ended_at` | 90 days | The sweep | A shipped agent's jobs (`agent_job`, UC-AGT-07): target, outcome code, proposals and tokens; a running job never. A hold on the workspace keeps them. No lower bound |
| `TIMER` | `ended_at` (a fired timer's `fired_at`, a stopped one's last change) | 30 days | The sweep | Durable timers that fired or were stopped (`durable_timer`, domain-model.md §3.7): what each meant its purpose recorded (the SLA's breach, the approval's escalation). A live timer never; one whose subject was purged fires once into nothing and goes with the others. A hold on the workspace keeps them. No lower bound |
| `CONNECTOR_RUN` | `created_at` (`started_at`) | 90 days | The sweep | A connector's runs with their decisions (`cmdb_run`) and their resolved held items (`cmdb_hold`, by cascade). Each connector's newest run and a run with an item still held for review stay whatever their age. A hold on the workspace keeps them. No lower bound |
| `PAGE_VERSION` | `created_at` | 90 days | The sweep | A page's versions (`page_version`, UC-DOC-06) thinned out: one past the period that is neither named nor the newest of its day (UTC) goes; named versions and each day's last stay as long as the page. A hold on the workspace or the page's hub, or on an author, keeps a version, and so does a restricted author. No lower bound |
| `WHITEBOARD_HISTORY` | `created_at` (an unnamed version; a resolved thread's `resolved_at`) | 90 days for the versions; the threads off | The sweep | A whiteboard's history (`whiteboard_version`, `whiteboard_comment`; UC-CNV-06, UC-CNV-09): the versions thinned like a page's after ninety days and the threads kept unless the workspace writes a rule, which names the whole workspace (`lifecycle.scope_workspace_only` refuses a hub's) and `HARD_DELETE`. Past the period an unnamed version goes unless it is the newest of its day (UTC; accepted.md, third answers 1); a rule that only announces or is switched off removes nothing, and a resolved thread goes with its replies; a named version and an open thread stay. A hold on the workspace stops it, one on the board's hub or an author keeps what it covers, and so does a restricted author. No marking phase: nobody takes a version out of its period, they name it |
| `REQUESTER` | `last_contact_at` | 24 months (730 days) | The sweep | A requester without an account (`requester`, `requester_contact`): an address that wrote in by mail and was filed on an account's behalf, its name, its first and last contact and the entries it wrote on. The entries are the team's and keep their own periods. A hold on the workspace keeps it; the erasure path is a case by address ([data-protection.md](./data-protection.md) §4). Before a requester goes, the intake's "From:" lines naming it are removed through the ordinary edits; one that cannot be changed now (nobody may edit it, or its collection is archived or trashed) keeps that requester for the next pass, so the record of where the address still is never goes before the line. A pass reads past kept requesters, oldest first, within the read budget of §5, and counts them as held, so a batch of them neither hides the ones behind it nor brings the job straight back. No lower bound |
| `OUTBOX_EVENT` | `occurred_at` | 7 days | The sweep; whole months fall as partitions | ([ADR-0007](../adr/ADR-0007-events-outbox-cloudevents.md)). An event nobody has consumed is never due. A polling trigger's cursor older than this is refused, not restarted ([automation.md](./automation.md) §3.2) |
| `SESSION` | `last_seen_at` | 30 days | The sweep | No marking phase |
| `DEVICE` | `last_seen_at` | 30 days | The sweep | A silent device's session is revoked before its row goes ([offline-sync.md](./offline-sync.md) §6). No marking phase |
| `SYNC_LOG` | `occurred_at` | 90 days, the offline window | The leader (change log months) and the sweep (operation log, tombstones) | One clock, `HUBTASK_TOMBSTONE_WINDOW`, which is also the **lower bound** ([offline-sync.md](./offline-sync.md) §7). No marking phase |
| `IDEMPOTENCY_KEY` | `created_at` | 1 day | The sweep | A request's stored answer for its replay ([api-guidelines.md](./api-guidelines.md) §5); the day is also the **lower bound**. No marking phase, no hold |
| `AUDIT` | `occurred_at` | 400 days | The leader, as month partitions ([audit.md](./audit.md) §3) | Pseudonymisation instead of deletion ([audit.md](./audit.md) §6). A month goes whole once it ended more than the longest audit period any workspace has ago, and each workspace that had entries in it gets an entry with the month and its count. **A hold on one workspace keeps the whole month for every workspace in it until the hold ends**: a month is one partition for every workspace, and a hold prevails over a period (§4); `hubtask_audit_partitions_held` counts such months. Entries in the default partition are moved into their month first, one month an hour, and go with it. `hubtask_audit_default_partition_aged_rows` counts the default's entries past the period, each workspace's as that workspace: those not yet moved, and those of a workspace that no longer exists, which keep their month there until an operator handles it (RB-A34). A database whose owner is neither superuser nor `BYPASSRLS` cannot see a gone workspace's entries, so neither the count nor the move finds them there |
| `MEDIA_ORPHAN` | `created_at` | 7 days | Nothing — the media reconciliation's own graces ([data-protection.md](./data-protection.md) §5) | Unreferenced objects |
| `DELETED_ACCOUNT_RESIDUE` | `deleted_at` | 30 days | Nothing yet | Residual data after account deletion |

---

## 4. Limits and precedence

Evaluated in this order; the first that applies wins:

1. **Legal hold** on a tenant, a container or an item → no deletion, no anonymisation. A hold on a
   container reaches everything below it; on an item, the item and what hangs off it, nothing
   beside it. Placed and lifted through `/legal-holds`, each end with a reason and an author;
   lifting is audited. A hold is never deleted — it gains an end, so an auditor can tell "never a
   hold" from "somebody lifted it". An entry it keeps back carries the rule, the action and
   `blocked_by: legal_hold`, with no date. A comment has no trash: deleted under a hold, it reads as
   deleted to everybody but keeps its text until the last hold covering it is lifted, and the sweep
   clears it then. A deleted template, which has no trash either, stays the same way until its
   last hold is lifted, and the sweep removes the row then; without a hold, deleting it removes the
   row at once. What reaches a template is a hold on the workspace or on the hub or collection it is
   defined on — it sits on no entry and names no author, so neither an entry hold nor an account
   hold does. A workspace's whiteboard template removed under a hold is kept the same way,
   unreadable and no longer offered, and the sweep removes it with its files' placements once the
   hold ends; only a hold on the workspace reaches it, because it belongs to no hub.

   **A hold also stops the workspace's own deletion and a destructive restore**: while any hold in
   the workspace is in force, a deletion request is refused, a workspace already pending deletion
   stays pending until the last hold is lifted, and `REPLACE_TENANT` is refused; a restore into a
   living workspace — a replace, a merge, a selective restore — keeps the workspace's hold records,
   never the archive's, while a restore as a new workspace takes the archive's along
   ([data-protection.md](./data-protection.md) §5, [backup-restore.md](./backup-restore.md) §8.2).
   A restore into a living workspace also leaves an account's restriction as it is (item 2).

   **A hold on an `ACCOUNT`** covers that person's account and what they contributed: an entry they
   created, commented on or attached a file to goes only with their data, so every deletion path
   reads the contributors of what it removes while such a hold stands. What a hold names must exist
   in the workspace (`lifecycle.hold_target_not_found`). A purge judges every entry it removes, and
   emptying the trash keeps back a parent or a container while anything below it stays (item 6).
   An erasure under a hold:
   [data-protection.md §4.1](./data-protection.md#41-three-decisions-of-2026-09-30).
2. **A restriction of processing** (GDPR Art. 18) → the object is neither deleted nor changed. The
   **account** carries it (status `RESTRICTED`), not an open case
   ([data-protection.md](./data-protection.md) §4). Only an active account is restricted: an
   invited or disabled person's data is kept by an account hold (item 1) instead, and an account an
   erasure keeps under a hold is restricted through the kept record whatever its status. It reaches what an account hold reaches (item 1):
   the account and what its person contributed. It binds the automatic runs — the rules, their
   preview and the automatic trash purge — which read it once per pass, with the holds, through the
   read automation and the AI exclusion share. A kept entry carries `blocked_by: restriction`, a kept
   deletion in the trash `held_by: restriction`, and the run counts it under `restriction`. A person
   emptying the trash or purging an entry is not stopped: a restriction is not a lock
   ([UC-PRV-04](../usecases/privacy/UC-PRV-04-restrict-the-processing-of-a-persons-data.md)).
3. **Lower bounds per data kind** (`min_days`) → no accidental immediate deletion; trash at least 7
   days. A kind outside the entries with a default period — `MAIL_RECEIPT`, `DOCUMENT_HISTORY`,
   `AGENT_*`, `PAGE_VERSION`, `REQUESTER`, the jumble and the webhook deliveries — is swept at the
   workspace's `TENANT`-scope rule where one exists, raised to the bound; a rule that only announces
   or is switched off removes nothing, and without a rule the default above holds. Such a rule's
   preview counts nothing and never calls it broad: the counting is of entries, and the bound is
   what guards these kinds.
4. **Upper bounds per data kind** (`max_days`, where the operator set one) → exceeding it requires a
   `justification` and writes an audit entry.
5. **The minimum tombstone period** → an object disappears for good only once every known offline
   device could learn of the deletion ([offline-sync.md](./offline-sync.md) §7).
6. **Referential safeguards** → **a parent is kept back for any descendant that is not going in the
   same pass**, whatever its period — a child still present is held by a legal hold, a `:retain`, a
   restriction or a rule that has not reached it, and its parent is its context. The engine observes
   "not going in this pass", not a comparison of periods; the parent goes on the pass after its last
   child.

---

## 5. Execution

* A job per tenant (`retention.sweep`), then rescheduling itself every interval
  (`HUBTASK_RETENTION_INTERVAL`, an hour by default; [multi-tenancy.md](./multi-tenancy.md) §2.1);
  throttled, 1,000 objects per transaction by default. Nothing enumerates tenants, so a write in the
  workspace seeds it: trashing an entry or a container (at once), provisioning the workspace, and
  every session opened (one interval out — the enqueue keeps the earlier of a waiting run and the
  request's, so a sign-in never pulls the sweep forward). A workspace nobody has signed into and in
  which nothing was trashed has no sweep yet; it has no session to age out either, and its first
  sign-in or trash seeds it.
* **Two-phase:** phase 1 marks and notifies (`work_item_retention.pending_until`); phase 2 executes after the
  grace period. In between, anyone with permission can take the object out by editing, moving, or
  `:retain`.
* **A pass reads past what it cannot act on.** An object a legal hold keeps, one a rule's condition
  excludes, one a narrower rule keeps longer, an announcement, a parent waiting for a retained child:
  each stays where the next read finds it, oldest first. Each phase therefore reads on, page by page
  in its one transaction, until it holds a batch it can act on, the objects end, or it has judged
  its **read budget** (ten batches, 10,000 objects by default); it acts on at most one batch. The
  rule sweep's reads - phase one per kind, a chain's second stage per rule, phase two - each keep
  their place (`retention_cursor`: a moment and an identifier, no content), so the next pass
  continues where the last stopped and comes back after the short wait while a read stopped at its
  budget. Every due object is reached within ceil(N / budget) passes, N being what lies ahead of it;
  a read that reaches the end forgets its place, and the next cycle starts at the beginning after
  the interval. A page's entries are read in one statement when a condition names `item`. The
  bound: the deadline (`HUBTASK_JOB_TIMEOUT`, 60 s) has to hold every read's budget of one pass.
  Measured with 100,000 objects ahead of the due one, a read's budget takes 0.6–1.0 s, both for
  objects held and for objects a condition naming `item` excludes. A page's cost still grows with
  the workspace (11–15 ms per 1,000 objects at 10,000, 64–104 ms at 100,000; 0.4–0.5 s at
  1,000,000), because no index serves the read's order yet: each page sorts the read's whole set,
  and an index on the order alone is not used while the read skips marked entries through its
  left join (`test/integration/retention_plan_test.go`). The trash's own pass reads past a hold and the offline window too,
  in one pass and without a place: it judges no condition, about 800,000 rows per deadline.
* **No marking phase where it would announce nothing actionable:** a kind with a trash (the trash is
  its own grace period), kinds nobody can take out of a period (jumble entries, notifications,
  suggestions) and machine records (sessions, devices, sync log) — §3 says which.
* **Preview without effect:** `POST /retention-policies/{id}:preview` returns the count of
  everything due and sample objects. The samples are the oldest due objects, held ones among them -
  not everything due, and not only what the next pass will act on.
* **Completeness:** a hard delete covers every storage location in the data catalogue (row, media,
  search index, vectors, derived counters); a test checks for orphans after a run.
* **Log:** one `retention_run` per run (scope, duration, result, rule); a summary in the audit,
  never every object. A rule set aside because its condition could not be evaluated (§2) is a log
  line with the rule and the code, and its `last_failure` is written in a transaction of its own
  beside the pass, so a pass that rolls back afterwards keeps it.
* **Stopped passes alert:** a data kind whose passes completed during the week and not once in 48
  hours raises A-27 (`hubtask_retention_run_duration_seconds_count`, written per completed pass).
* **Finished jobs** go seven days after they ended, in every terminal state, dead letters included
  (the data catalogue's period; a payload names people by identifier). The `job` table has no
  tenant, so the scheduler's leader removes them installation-wide, on the first tick of each hour,
  at most 10,000 per run, oldest first; `hubtask_job_purged_total{state}` counts them.
* **Partitioned kinds:** a month of `activity_entry`, `outbox_event`, `rule_run` or `change_log`
  aged out for every tenant is dropped as one partition by the leader, with evidence in the instance
  journal; tenant sweeps delete rows inside newer months. A month of `audit_log` is dropped the same
  way, hourly, and never row by row: no sweep touches the trail (`AUDIT` in §3).
* **Metrics:** listed in [observability-reliability.md](./observability-reliability.md).

---

## 6. Visibility for users

* An object in its grace period carries `retention: { action, effective_at, policy_id, can_retain }`
  in the API.
* `GET /retention-policies?container_id=…&effective=true` answers "which rules apply here?" and
  where each came from; each carries `in_force`. A rule switched off in a collection lets the wider
  rule through — "off here" means "the wider rule applies", not "nothing does".
* `EXPORT_THEN_DELETE` writes the archive to the configured backup target as an ordinary backup run
  with trigger `PRE_DELETE` — one archive per target per pass, scoped to the tenant
  ([backup-restore.md](./backup-restore.md) §3). A rule that cannot write its archive **stops**.

**The advance warning** goes through the notification path (preference honoured, a record written
whether or not it is sent, delivery a job):

* **It goes out when the entry is marked**, not `notify.before_days` later; `before_days` bounds how
  late a warning may be, which marking satisfies by construction.
* **An entry something holds back is not warned about.** It is not going; it carries `blocked_by`.
* **`RETENTION` is its own notification category**, so a reminder preference cannot silence it.
* **Recipients:** the entry's members, and for `COLLECTION_ADMINS` and `TENANT_ADMINS` the
  administrator roles along the entry's whole path (a hub role administers its collections).
  Somebody who qualifies twice is told once.

---

## 7. Evidence

| Test | Contents |
|---|---|
| RE-1 | A rule with `retain_days` deletes exactly the objects past the period and no others (time boundaries ±1 day, the tenant's time zone, DST) |
| RE-2 | A legal hold and a restriction of processing reliably prevent deletion |
| RE-3 | Lower bounds cannot be undercut, upper bounds enforce a `justification` |
| RE-4 | Grace period: a marked object can be taken out and is then not deleted |
| RE-5 | A hard delete leaves no orphans in media, the search index, vectors, or counters |
| RE-6 | The minimum tombstone period holds; a device offline for 60 days does not resurrect a deleted object — SY-5 of [offline-sync.md](./offline-sync.md) §11: a full sync does not bring it back, a push naming it is `sync.gone`, a cursor past the window is `cursor_too_old` |
| RE-7 | The first activation of a broadly matching rule warns rather than deletes |
| RE-8 | Cross-tenant: one tenant's rule never affects another tenant's objects |
| RE-9 | A chained rule (completed → archive → deletion) passes correctly through every stage |

---

## 8. Retired

Retired — the rule-model rules are now in §2.

---

## 9. Open points

| # | Point | Needed by |
|---|---|---|
| R-4 | `retention.sweep` is seeded only by trashing an entry or a container. A workspace that never trashes anything is never swept, so its sessions, devices, notifications, jumble entries, suggestions and configured rules do not age out. Every write that creates due work (a rule, a session, a jumble entry) should seed it | Before `1.0.0` |

Closed points cited elsewhere: R-1 (the advance warning) → §6; R-2 (a parent waits for every
descendant) → §4 item 6; R-3 (what an `ACCOUNT` hold stops) → [data-protection.md](./data-protection.md) §4.1.
