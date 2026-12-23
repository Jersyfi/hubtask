# Backup and Restore

Backup is a **feature of the application**: targets, schedules and retention are configurable, and
restores run from the archives listed at a target
([ADR-0019](../adr/ADR-0019-backup-targets.md)).

---

## 1. Two kinds of backup

| | **System backup** | **Data backup (logical)** |
|---|---|---|
| Scope | The complete database plus object storage | One tenant, one hub, or one collection |
| Format | PITR from the WAL archive, or a `pg_dump`, plus a media mirror | A Hubtask archive (§3): JSON Lines + manifest + media |
| Purpose | Total loss, server migration, ransomware | Operator error, tenant migration, export, archiving |
| Entitled | The operator (instance administrator) | Tenant `OWNER`, for their own tenant |
| Across versions | No (bound to the PostgreSQL version) | Yes (the schema version is in the manifest; migration happens on import) |
| Selective restore | No | Yes, down to item level |
| Who performs it | The database operator (CloudNativePG) or the operator by hand — never Hubtask (§8.5, §8.6) | Hubtask, through the API and jobs |
| In self-hosting | Recommended (§8.6) | The standard |

---

## 2. Backup targets

The target is a port (`core/port/backupstorage/Port.go`) with interchangeable adapters
(`infrastructure/backupstorage`); none is preferred. A kind with no adapter is refused with
`backup.kind_unsupported`; an adapter ships when it passes the conformance suite (BK-1).

| Adapter | Built | Protocol / notes |
|---|---|---|
| `local` | yes | A directory in the backup volume (`HUBTASK_BACKUP_LOCAL_PATH`, the self-hosting default). A target's path is **relative** to that volume and cannot leave it: whoever configures a target administers the instance, not the machine |
| `s3` | yes | Any S3-compatible endpoint; server-side encryption and object lock usable. Uploaded in parts, so the process holds one part, not an archive |
| `sftp` | yes | An in-house SFTP v3 client over `golang.org/x/crypto/ssh` ([security.md](./security.md) §11), password or key. The host key is **configuration** — the server's public key or its SHA-256 fingerprint; a target naming neither is refused. No trust on first use, no way to switch the check off |
| `webdav` | yes | Nextcloud, ownCloud, generic WebDAV. Listed by recursing `PROPFIND` at depth one (Apache refuses infinite depth by default) |

Not built: `ftps`; `ftp` (only with explicit confirmation, a warning and an audit entry); `smb`;
`azure_blob`, `gcs`; `rclone` (B-1); `http_put`. Several targets in parallel (3-2-1) each have their
own schedule and retention.

**The target configuration is a narrow exception to the SSRF rule** of [security.md](./security.md):

* **Who may create a target:** the owner's right in the role matrix; in single mode the owner *is*
  the instance administrator. In provider operation a tenant may have its own targets only when the
  operator sets `HUBTASK_BACKUP_TENANT_TARGETS=true` (off by default), with an egress allowlist on
  top; otherwise `backup.tenant_targets_disabled`.
* **The installation's own targets** (`tenant_id` NULL) are the operator's
  (`/admin/backup-targets`, `hubctl admin target`, *Backup targets* in the instance area): behind
  `admin:tenants` and the operator register, configured and removed only after a fresh step-up
  ([identity.md](./identity.md) §16.3), journalled in the instance journal without the credential.
  Only a session with no tenant set reaches them (migration 0157); no workspace lists, names or
  writes to one. Their one use is the workspace export ([multi-tenancy.md](./multi-tenancy.md) §5),
  whose own opener tries the workspace's target and then the installation's; the data subject
  export, the audit archive, anchoring and schedules keep the workspace's targets only. They exist
  in single-tenant operation too, where the owner is the operator and the workspace's own targets
  stay the usual place.
* **Every call to a target** goes through `GuardedClient` (SFTP through its resolver and dial-time
  control): metadata endpoints, RFC 1918 ranges and loopback are refused unless the operator sets
  `HUBTASK_HTTP_ALLOW_PRIVATE_NETWORKS`, and no redirect is followed (BK-9).
* **Creating or changing a target is audited** (`backup.target_changed`: kind, configuration,
  encryption mode, never the credential). **Removing one** touches nothing at the target
  (`backup.target_removed`).
* **Credentials are sealed** ([security.md](./security.md) §8), bound to their row, and read back by
  exactly one repository method; no statement feeding a response selects the column.

---

## 3. The archive format

The container, manifest, naming, commit point, media addressing and verification are
[tenant-export.md](./tenant-export.md) §1, §3–§8. What a backup adds:

* **JSON Lines, not an SQL dump**: an import runs the same upward migrations as for domain objects,
  so an old archive stays readable.
* **Incremental** on `updated_at`/`seq` against a parent archive; deletions travel as tombstones, or
  deleted objects would come back. A medium lives in the archive of the chain that first referenced
  it; a restore searches the chain newest first.
* **Encrypted** (§4) before it leaves the process, all but the manifest. The manifest is not signed:
  `checksums.txt` catches corruption, the authenticated cipher an attacker.
* **Verifiable in place:** `POST /backups/{id}:verify` checks an archive at the target without
  restoring it.
* **Streamed, not staged**: memory and disk stay flat; a resumed run finds what is already at the
  target with one `List`.

**Golden archives**, one per format version, live under `test/backup/golden/` and are imported by
BK-4; one is added at a major release ([versioning-release.md](./versioning-release.md) §1, §7).

---

## 4. Encryption

* **Client-side encryption is the standard**: AES-256-GCM under a key **derived from the
  installation's master key with HKDF-SHA256, bound by a random salt** each archive is given when
  it is written and its manifest carries (`encryption.archive_salt`). No two archives share a key,
  so no two targets do; nobody remembers a second secret; and a target re-created after the
  database is lost still opens the archives at its location: the salt and the master key's ID are
  read from the manifest, not from the database. The key is not in the archive. Server-side
  encryption at the target may be added; it replaces nothing. An archive written before archives
  carried a salt keeps its key bound to the target that wrote it, and opens only through that
  target's row.
* **What to keep for a loss of the database**: the master key ring (`HUBTASK_ENCRYPTION_KEYS`, every
  key with its ID as it was when the archives were written) and the target's credentials. Given
  both, a new installation lists the archives at the target and restores one as a new workspace
  (§8.2). Without the key an archive names, a restore is refused before anything is read
  (`backup.archive_key_unknown`, naming the key).
* **A target takes no passphrase**: `encryption_passphrase` on a target is refused
  (`backup.encryption_passphrase_not_available`) rather than ignored.
* **The owner's download may be encrypted to a passphrase** (UC-BAK-07 check 7,
  [tenant-export.md](./tenant-export.md) §1): the members under a key derived with Argon2id
  (RFC 9106's second set, `infrastructure/crypto.Passphrase`), whose salt and cost the manifest
  carries with `kdf: argon2id` and `key_id: passphrase`. A restore of it takes `decryption_passphrase`:
  sealed under the master key and bound to its run (`restore_run.passphrase_enc`, migration 0327),
  held only while the run goes - the job reads the archive later, in another process - and emptied
  by the statement that ends the run, whatever its outcome. Without it the restore is refused
  (`backup.archive_passphrase_required`), with a wrong one too (`backup.archive_passphrase_wrong`),
  and one given for an archive not encrypted to one (`backup.archive_passphrase_unused`).
* The master key can be rotated; old archives stay readable (the key ID is in the manifest). An
  archive is never rewritten, so a re-seal cannot move it: the key census counts the archives still
  kept under each key ([security.md](./security.md) §8.1), and a key stays in the ring until the
  last of them has expired.
* An unencrypted target (`encryption_mode: NONE`) requires `insecure_acknowledged` and carries the
  warning `backup.target_unencrypted` for as long as it exists.

---

## 5. Schedule and execution

Schedules are RRULE-based, like recurring tasks:

```json
{
  "target_id": "…",
  "scope": { "kind": "TENANT", "id": "…" },
  "schedule": "FREQ=DAILY;BYHOUR=3;BYMINUTE=0",
  "timezone": "Europe/Berlin",
  "mode": "INCREMENTAL", "full_every": "FREQ=WEEKLY;BYDAY=SU",
  "retention": { "keep_last": 7, "keep_daily": 14, "keep_weekly": 8, "keep_monthly": 12, "keep_yearly": 3, "min_keep": 3 },
  "include_media": true, "include_audit": true, "trial_restore": true,
  "notify_on": ["FAILURE", "FIRST_SUCCESS_AFTER_FAILURE"]
}
```

**Schedule rules:**

* **The rule counts from when the schedule was created**, in its own zone — not from "now", which
  would drift a weekly backup to whatever weekday a pod restarted on.
* **`full_every` selects among the schedule's occurrences** by calendar day in the schedule's zone
  (the daily run on a Sunday is the full one); it produces none of its own.
* A tenant's schedules are fired by that tenant's own poller, seeded by the write that created one
  ([multi-tenancy.md](./multi-tenancy.md) §2.1); an instance-wide schedule by the leader under the
  installation scope, which reaches only rows without a tenant.

**`trial_restore`** — the job that wrote a `FULL` archive follows it with an `INSPECT` restore:
every member read, checksum verified and decrypted, the difference report kept on the run, which is
marked verified. A failed trial **fails the run** (`backup.trial_restore_failed`, with the reader's
code and the member), and `notify_on` covers it. An incremental is read back with its chain at the
next full one. On by default for a new schedule; older schedules keep it off until changed. The
trial proves an archive can be *read*; the quarterly `NEW_TENANT` drill that a workspace can be
*stood up* from it (§10).

**Execution** is an ordinary job (the `worker` role) with progress, cancellation, resumption after
process death, and one run per target at a time, reading through a replica or throttled, on a
bulkhead pool apart from the API path.

* **The lock is the insert** (`… WHERE NOT EXISTS (… status = 'RUNNING' AND id <> …)`): a resumed
  run continues its own row (BK-7); a second run is answered "no", not an error.
* **Consistency:** one `REPEATABLE READ` snapshot writes the data files and resolves the media
  locations; it ends then, and the bytes are fetched by those locations after it
  (`archive.Writer.Begin` inside, `Pending.Finish` outside). A medium removed from the object store
  in between fails the run with `backup.archive_media_missing`, as one missing inside it would.
* The run is **detached** from the runner's transaction; its completion is written in a short
  transaction of its own, safe because the run is repeatable.

---

## 6. Retention of backups

Separate from business-data retention ([data-retention.md](./data-retention.md)); neither reads
the other's tables.

1. **The generation principle** (`keep_last`, `keep_daily`, `keep_weekly`, `keep_monthly`, `keep_yearly`).
2. **`min_keep`** as a floor: retention may never leave **no** backup. If a run fails, old archives are not deleted.

Rules:

* **Only Hubtask's own archives expire**, recognised by the manifest and the prefix
  `hubtask-backup-<tenant>-`; nothing else at the target is touched (a tenant export is never
  pruned). Deletion is audited.
* **What is at the target is read from the manifests, not the database.** `checksums.txt` is removed
  first, so an interrupted deletion reads as unfinished, not as sound.
* **An archive another kept archive needs is kept** — a parent's loss would destroy every
  incremental after it.
* **A run with no schedule behind it deletes nothing**: a manual backup before something risky must
  not delete its neighbours.
* Under object lock/WORM, a non-deletable archive is reported as a notice, not retried endlessly.

---

## 7. Backup and data protection

An erasure takes effect at once in the primary system, but last week's archive still holds the
data:

* **The deletion journal.** Deletions are recorded in `deletion_journal`; a restore reapplies those
  between the archive and now, and keeps out with them every record whose identity rests on what
  they kept out (a join row, an attachment), so no restored row references an object deliberately
  not created. A reference the record merely uses and may lose — an entry's cover image — is
  cleared instead: the entry comes back without its cover. A live document, which holds the text of
  its page or board, is written last and only where that page or board stands after the restore.
* **Backup retention bounds deletion**: 35 days for the operator's system backups and PITR window
  ([data-protection.md](./data-protection.md) §5). A tenant's own archive backups are the tenant's to
  plan, starting from §6's generation defaults.
* **A point-in-time restore is the one restore the journal does not cover** — the journal lives in
  the rewound database; §8.5 step 5 places the legal holds again and re-applies the erasures.
* `include_audit` weighs evidence against longer persistence of personal metadata.
* One route hands an archive to a caller: the owner's download of the whole workspace
  (`POST /backups:download-workspace`, `hubctl backup download --out <file>`; UC-BAK-07 check 7),
  once in 24 hours, audited as `tenant.exported` with `download` as its target. `hubctl` keeps the
  file only once its ZIP directory reads, so a cut transfer leaves nothing behind. The web app writes
  it to a place the person picks as it arrives where the browser has a save picker, and keeps it
  only when it ends with the ZIP's end record (`zipComplete`); a browser without one holds the whole
  file in the tab's memory and hands it over only under the same test. MCP has no door
  for it: a tool's answer is a message, not a stream of a whole workspace. Each download holds a
  pool connection and its snapshot while the data files stream (the media follow after it ends),
  so one process streams at most
  `HUBTASK_BACKUP_CONCURRENT_DOWNLOADS` (2) at once and refuses the next with `503` and
  `Retry-After` before the proof or the day's window is spent; a snapshot held for hours raises A-25.
* An archive at a target is the operator's responsibility. A third-country target is a transfer
  under GDPR Chapter V; target setup says so and records the region.

---

## 8. Restore

### 8.1 Browsing the target

`GET /backup-targets/{id}/backups` lists the archives **from the manifests at the target**, with no
state in the database, so a restore works with only the target credentials; it also tells a damaged
archive from one still being written. The only database access is the target's own row and sealed
credential. At a shared target the archive's name is the filter, so no tenant learns of another's;
asking for another tenant's archives outright is refused, not answered with an empty list. The
operator's listing — a credential carrying `admin:tenants` — also shows, for a `NEW_TENANT`
restore, archives whose manifest names a workspace this installation does not hold (§8.2); never one
of a workspace it does. Whether a workspace exists is read in that workspace's own scope, one read
per workspace named.

### 8.2 Modes

| Mode | Effect | Typical occasion |
|---|---|---|
| `INSPECT` | Read the archive, show a content overview and the difference against the current state; changes nothing | "What if" |
| `SELECTIVE` | Pull selected containers/items back into the existing tenant | An accidentally deleted collection |
| `MERGE` | Import the archive, handling existing objects by rule (`skip`, `overwrite`, `duplicate`) | Merging, partial loss |
| `REPLACE_TENANT` | Reset the tenant entirely to the archive state | A serious error, ransomware |
| `NEW_TENANT` | Import the archive as a new tenant | Migration, a test copy, forensics |
| `INSTANCE` | Import a system backup | Total loss — refused, see below |

**Who may use which mode.** `NEW_TENANT` creates a workspace and `INSTANCE` crosses all of them, so
both are the installation operator's and a workspace's screens offer neither: the API asks for the
`admin:tenants` scope on top of the role below (`access.insufficient_scope` without it), and the
authentication withholds that scope from anybody the operator register does not name. The role is
still asked because the archive is read through the caller's own workspace's target. `INSPECT`,
`SELECTIVE` and `MERGE` need `STRUCTURE`, as does `NEW_TENANT`; the destructive modes
`DELETE_CONTAINER`. A mode that writes into a living tenant writes only into the caller's own
(BK-10).

**Mode rules:**

* **Destructive is `REPLACE_TENANT` and `INSTANCE`** — not `MERGE` with `overwrite`, which replaces
  only the objects the archive names; a replace also removes what it does *not* name. Only the
  destructive modes ask for the typed workspace name and a step-up (§8.3).
* **A legal hold stops a destructive mode.** `REPLACE_TENANT` is refused while any hold in the
  workspace is in force; one that runs keeps the workspace's own hold records and never takes the
  archive's, so a hold is neither dropped nor revived
  ([data-protection.md](./data-protection.md) §5). `MERGE` and `SELECTIVE` leave the hold records
  alone under every conflict rule; only `NEW_TENANT` writes the archive's, so a new workspace keeps
  the obligations it arrives with; the report counts the holds it did not take as
  `legal_hold_kept`. The refusal is asked when the restore is requested and again by the job in the
  transaction that would empty the workspace; a rehearsal stays possible. A restore into a living
  workspace also leaves a `RESTRICTED` account as it is: the replace keeps its row, and an
  overwrite passes it by ([data-retention.md](./data-retention.md) §4 item 2).
* **`NEW_TENANT`** imports beside the living data — the cheap look before a destructive mode. The use
  case mints the tenant identifier; the caller never names it. The copy keeps names and calendar
  UIDs: every unique index is per tenant.
* **An archive is restored only from its own workspace**, in every mode, with one exception: the
  operator's `NEW_TENANT` accepts an archive whose manifest names a workspace that does not exist on
  this installation — another installation's export, the provider-migration path
  ([tenant-export.md](./tenant-export.md) §10). An archive of another workspace that does exist here
  stays refused, so BK-10 holds unchanged between this installation's workspaces; both refusals
  answer `backup.restore_archive_scope_mismatch`. An encrypted archive from another installation
  stays out of reach (§4, #1075): it is refused before anything is read, with
  `backup.restore_foreign_archive_encrypted`, not left to fail as a decryption error.
* **A live document's log comes back only with a whole workspace**, by `REPLACE_TENANT` and
  `NEW_TENANT`. Its rows are places in one order, and the archive's among those written since are
  neither document, so `MERGE` and `SELECTIVE` write none of them; the report counts them as
  `excluded_entity`. The text comes back with its page or board.
* **`duplicate` applies to content, not to context.** Accounts, media and webhook subscriptions fall
  back to `skip`, and the report says so. A copy gets a **derived** identity, so a resumed restore
  produces the same identifiers and the copies point at each other. A reference is remapped only
  to a row the workspace held before the restore; one to a row the restore wrote new, or left
  alone, keeps pointing at it - in a resumed attempt too, which reads whether the earlier one wrote
  the copy.
* **A field that names its target by key is carried, never remapped** - an entry's type, a link's
  own type, a scheme's workflow, a policy's or a hub's calendar, a live document's head
  ([tenant-export.md](./tenant-export.md) §6). The target with that key is either copied keeping
  it or one the workspace already holds, which its own rule keeps from being copied. A target the
  journal says was deleted keeps out what names it, as an identity reference does (§7).
* **A copy also changes what the schema insists is unique.** Each entity declares the columns a copy
  may not carry unchanged; an integration test compares that with the unique indexes. Today:
  * **A name is suffixed** at the top of the duplicated tree where it is not free:
    `Errands (restored 2026-09-24 a1b2c3)`, six characters derived from the run, so the same archive
    restored twice still lands and a resumed restore produces the same name.
  * **A calendar UID is dropped** (`wi_calendar_uid_uq`): the copy is not the entry the client made.
  * **A tenant-wide custom field definition is not copied** (`skip`): `work_item.custom_fields` is
    keyed by it. One inside a collection moves with the collection.
  * **A row unique within what it belongs to is copied only with it** (`skip` otherwise): a link
    (`entry_link_uq`) whose ends both stayed the originals, an approval's decision
    (`approval_decision_once`) whose approval was not copied, a hub's calendar
    (`hub_business_calendar_key_uq`) whose hub was not - each would be the same row twice. A key
    the workspace holds (`entry_type`, `link_type`, `workflow`, `business_calendar`, the system
    type's `entry_type_system_uq`) is never copied; what names it names the living one.
  * **What is not duplicable declares nothing to settle**: an agent and its model fall back to
    `skip` as a whole.
* **`SELECTIVE`'s closure comes from the archive's reference graph**; containers need a pass of
  their own, because a sub-collection can be written before its hub.
* **`INSTANCE` is refused**: no archive this build writes has an instance-wide scope. The scope
  check answers `backup.restore_instance_is_the_operators`, whose message points at §8.5.

### 8.3 The procedure

1. **Pre-check:** checksums, schema/product version, decryptability, scope, estimated duration.
2. **Dry run with a report:** new/overwritten/skipped objects, conflicts. `dry_run` is true by
   default. A client offers the real run only after showing the rehearsal's report, and composes it
   from the rehearsed request (`dry_run: false`), so what was reviewed is what runs.
3. **Confirmation for destructive modes:** the tenant name typed (`confirmation`) **and** a step-up
   ([identity.md](./identity.md) §16) sent as `step_up_token`. An unwired verifier refuses rather
   than permits.
4. **A safety copy of the current state** before a destructive mode (`create_safety_backup`, on by
   default). Nowhere to write it **stops the restore**. Its identifier is recorded on the run *before*
   the destructive mode runs, so the way back is findable even if the run fails.
5. **Execution as a job with progress**; a cancellation rolls back at most the batch in flight. Each
   batch commits its rows and the progress marker in one transaction, so a replacement worker
   continues rather than re-deciding. One restore at a time per workspace
   (`backup.restore_in_progress`). A child arriving before its parent is deferred and written in
   rounds once the entity's stream is exhausted; what a round that settled nothing leaves without a
   parent is withheld as `orphaned`, and the progress marker stops before the first deferred row
   until it settles.
6. **Follow-up:** apply the deletion journal (§7); the search index needs no pass (a trigger indexes
   each row as it lands); fire **no** automation (§8.4); write the report to the audit. A restore
   into an existing workspace (`REPLACE_TENANT`, `MERGE`, `SELECTIVE`) advances its `sync_epoch` in
   the transaction recording its success, so devices resynchronise
   ([offline-sync.md](./offline-sync.md) §3.1); a dry run and a `NEW_TENANT` restore advance nothing.

**A queued offline edit wins over the restored value.** A `REPLACE_TENANT` restore takes every
field clock with it (`field_clock`), and a device answered `sync.cursor_too_old` keeps its queue.
A field the server never stamped loses to any reading ([offline-sync.md](./offline-sync.md) §4.2),
so each edit a device queued before the restore and pushes after it lands over the restored value,
however old its reading. Refusing such an edit or showing it as a conflict would be a new merge
rule; none is built.

**Every column comes back or is left out by name.** The export writes the whole row; each import
statement names the columns it writes (`db/queries/BackupImport.sql`), and a column it does not
name would be dropped without a word. `TestARestoreWritesBackEveryColumnTheSchemaHolds` compares
every restored table's columns in `db/schema.sql` with its import statement; a column left out is
listed there with its reason - the installation's own state of the workspace (deletion clock,
`sync_epoch`, plan, an operator's password opening), and values a trigger or a recount rebuilds.

**A destructive restore ends sign-ins.** The archive carries no session or token tables (§8.4), so
the credential that started a `REPLACE_TENANT` is refused part-way through following its own job;
read `restore_run` for the result instead.

### 8.4 What deliberately does *not* happen during a restore

* **No automation rules fire.** Restored changes produce events with `replay: true`; the dispatcher
  withholds them from the rule engine, and a subscriber added later is never handed a replay.
* **No past reminders are caught up**; they become `LAPSED` (nobody cancelled them).
* **No timer is copied; the clocks are armed again** from what the archive carries, once the rows
  are written and in the workspace they landed in (`durable_timer` names its subject per purpose,
  which no remap follows). A running SLA or OLA goal runs to the due moment its record names, at
  once when that has passed, so it breaches through the timer pass; a paused one keeps the working
  time its record says it had spent (none, for a record paused before 0341 kept it); a pending
  approval's level counts from when it began, and a page's review runs to its verification date.
  A reminder whose moment has passed - an approval's halfway or due notice, a review date - is not
  sent late. A goal whose policy, calendar or entry is gone stays as it stands.
* **The workspace keeps its address and state** in a restore in place: its short name, its status
  and its deletion marks stay the live ones, and its version rises above both the live and the
  archived one. A restore in place starts only in an active workspace, because authentication
  refuses a suspended one or one pending deletion before any use case runs; whoever wants to
  restore such a workspace resumes it or cancels the deletion first.
* **No webhooks are re-delivered**; the archive's outbox is not imported.
* **No tokens, sessions or sign-in providers are restored** — `identity_provider`, `auth_pending`
  and the session and token tables are not in the archive. Users sign in again; PATs are recreated.
  This is shown before the restore.
* **The audit trail is in the archive and not written back**: inserting last month's entries into a
  live hash chain is a rewrite, not a restore ([audit.md](./audit.md) §3).
* **Retention rules are not in the archive**: `EXPORT_THEN_DELETE` names an egress a restore does not
  recreate.
* **A restore during a rollout loses what the release before does not know.** A workspace
  administrator starts a restore (§8.3), and any worker claims its job, a pod of the release before
  included. An import lists the columns its binary knows, so such a pod drops the rest. In the
  levels' rollout, with its release gate still closed, that is an entry type's `level_key`, the
  trash columns of goals, dashboards, sprints, releases and time records (0461, 0464: a trashed goal
  comes back live), a jumble entry's `target_page_id`, the workspace's pictures
  (`workspace_picture`, 0449) and the acknowledged emergency-access notices
  (`private_hub_access_acknowledgement`, 0448), so members are asked again; an entry's `level` and
  `part_of_id` and the `level` rows only once the gate has opened, and a board's `background` and
  `background_color` (0474, 0475). Such a pod does not touch the workspace's whiteboard templates
  (`whiteboard_template`, 0468): they keep their state from before the restore, and the archive's
  are not brought in. A replace's `DELETE FROM media_object` cascades into
  `whiteboard_template_media` and empties the templates' file links, so nothing holds those files
  and the media reconciliation later removes them. Nothing refuses such a
  restore, and the operator has no switch to hold one. The levels' release is no rolling update
  (`docs/releases/v0.11.0.md`, *Upgrading*): every pod of the release before stops first, and
  administrators restore only once every pod runs the new release.

### 8.5 The operator procedure: point-in-time recovery

The **operator's** recovery of the whole installation from the continuous WAL archive (§1's system
backup, [ADR-0046](../adr/ADR-0046-production-on-a-platform-namespace.md)); the alerts that watch
the archive are in [RB-A12](../../deploy/observability/runbooks/RB-A12-backup-stale.md).

**Hubtask does not perform this restore** — an application cannot restore the database it needs to
run. CloudNativePG performs it from the archive the `Cluster` writes
([`k8s/templates/cnpg-cluster.yaml`](../../k8s/templates/cnpg-cluster.yaml)), with the platform's
volume snapshots as a second net; Hubtask contributes the drill and the checks. **A person alone
can carry out the procedure.**

#### The procedure

1. **Decide the moment** before the damage, from the audit trail or the incident timeline;
   everything after it is discarded. Nobody can automate this step.
2. **Stop writing** — scale the workloads to zero, or the database ends up with two histories.
3. **Bootstrap a new cluster from the archive**: `bootstrap.recovery` names the external cluster,
   `recoveryTarget.targetTime` the moment. Never over the live one — the archive is the only copy of
   the history being replayed.
4. **Check what came back before admitting traffic**, with the drill's checks (`cmd/restore-drill`
   against a target time): the markers, the schema version, index and constraint validity, row
   level security forced on every tenant table, the application role still unable to bypass it.
5. **Re-place the legal holds, then re-apply the erasures the rewind undid**: recover a second,
   temporary cluster to the end of the archive — the moment of the loss, as `cmd/restore-drill` does
   for RT-9 — and place again every `legal_hold` row the recovered database lacks, with its original
   id, scope, reason and placer, each recorded as `lifecycle.hold_replaced`. Where the end of the
   archive is unusable, the source is the newest workspace archive that includes the audit trail,
   read for `lifecycle.hold_placed`, and the gap is reported per workspace. Then the data subject
   erasures completed after the recovery point are carried out again from the same temporary
   cluster, both before traffic is admitted (§7). The holds go first, so no re-run erasure removes
   what one of them keeps. The other removals of the rewound period (a trash emptied, a retention
   pass, an operator's deletion) are not re-run: the recovery point is chosen before the damage, and
   retention deletes again on its next pass. A hold released after the recovery
   point stays in force — the safe side — and its owner is told to release it again
   ([data-protection.md](./data-protection.md) §5).
6. **Point the application at the recovered cluster** and scale back up; forward-only migrations
   take the recovered schema the rest of the way.
7. **Write down what happened** for the incident record. RPO and RTO figures stay internal.

#### Step 5's holds, by hand

The holds are placed through the application, not into the database: each one keeps its trail
entry and its workspace's transaction (rule 3). So for step 5 the application already runs against
the recovered cluster — step 6's pointing, with the ingress still closed — and the operator works
with `hubctl` and a credential that holds `admin:tenants`.

1. **Recover the temporary cluster** like step 3, from the same archive and under another name, with
   no `recoveryTarget`: CloudNativePG then replays to the end of the archive. It is read only; it is
   removed after step 5.
2. **Per workspace**, read its holds there and place the missing ones in the recovered cluster:

   ```bash
   export PGPASSWORD=…    # the temporary cluster's app role; never in the connection string
   hubctl admin tenant replace-holds <workspace> --recovery-point <step 1's moment> \
     --from-cluster "postgres://hubtask_app@<temporary>-rw.<namespace>.svc:5432/<database>"
   ```

   `hubctl` reads through a read-only session under the workspace's own scope, and its statement
   names the workspace, so even the cluster's superuser reads one workspace only. The answer lists
   each hold: `PLACED` or already `PRESENT`, whether what it names exists in the recovered
   workspace, and whether it was released in the rewound period — that owner is told to release it
   again. A second run changes nothing.
3. **Where the end of the archive is unusable**, the source is the workspace's newest archive that
   includes the audit trail (`hubctl backup ls <target>`), read by the server, which holds
   the archive's key:

   ```bash
   hubctl admin tenant replace-holds <workspace> --recovery-point <step 1's moment> \
     --from-archive <archive path> --target <target>
   ```

   It places the holds the archive's copy of the workspace carries and those its trail records as
   placed or placed again, and prints, per workspace, when the archive was taken — a hold placed
   between then and the loss is not in it, and goes into the incident record as the gap — whether
   the archive included the trail, and how many records named too little to place.

The workspaces are those the recovered installation lists (`hubctl admin tenant ls`); a workspace
created after the recovery point is not among them, and its holds went with it.

#### Step 5's cases, by hand

After the holds and before the erasures, for every workspace the recovered installation lists
(`hubctl admin tenant ls`), from the same temporary cluster and with a credential that holds
`admin:tenants` and can prove itself afresh (an erasure case in progress is queued again and
deletes for good, so the operation takes a step-up, [identity.md](./identity.md) §16.3):

```bash
export PGPASSWORD=…    # the temporary cluster's app role
hubctl admin tenant replace-cases <workspace> --recovery-point <step 1's moment> \
  --from-cluster "postgres://hubtask_app@<temporary>-rw.<namespace>.svc:5432/<database>"
```

`hubctl` sends the cases in batches of 1,000, and the server spends one proof on each batch. A
signed-in session is asked to prove itself once per batch. A personal access token cannot prove
itself: mint one proof per batch with `hubctl step-up` where you are signed in, and pass them in
`HUBTASK_STEP_UP`, separated by spaces, within the minutes each lives. With fewer proofs than
batches the command sends nothing and says how many it needs. A batch that fails ends the run:
`hubctl` names the batch and how many went through, and prints the answers of those that did. A
second run is safe, because the server answers a case it already holds as `ALREADY_PRESENT`
(an erasure as `ALREADY_COMPLETED`), and it needs fresh proofs, one per batch again.

`hubctl` reads the workspace's data subject cases received, completed or set waiting after the
recovery point, or named by a case's trail entry after it, under the workspace's own scope. An
erasure completed after the point is left out: the erasures' step below writes and completes it.
Where the workspace's own deletion was requested or carried out after the point, or the temporary
cluster no longer holds the workspace, `hubctl` says so; the recovery brought the workspace back as
it was, and the operator decides about it and notes it in the incident record.

The server writes each case in the workspace's transaction and `dsr.case_replaced` into its trail.
A case it lacks must have been received after the recovery point; a case it holds must be the same
case (kind, scope, subject) and moves only forwards. The answer lists each case:

| Outcome | Meaning |
|---|---|
| `REPLACED` | The case was written with its own identifier, state, deadline, extension and reason for waiting. |
| `ALREADY_PRESENT` | The workspace holds the case in the same state. A second run changes nothing. |
| `ADVANCED` | The workspace held the case in an earlier state; it was moved on. |
| `RESTRICTION_REAPPLIED` | A completed restriction restricted its account again. |
| `SUBJECT_ABSENT` | The case names an account the recovered workspace does not have. It is written; nothing is restricted or queued. |
| `CASE_MISMATCH` | The case contradicts what the workspace holds or could not have been lost (`privacy.erasure_record_mismatch`), or it is an erasure completed after the point (`privacy.erasure_left_to_reapply`). It was left alone. |

An access, portability or erasure case in progress is queued again under the case's own key; an
erasure queued so runs as an erasure does, under the holds in force.

#### Step 5's erasures, by hand

After the holds and the cases, per workspace, from the same temporary cluster and with a credential that holds
`admin:tenants` and can prove itself afresh (the operation deletes for good, so it takes a step-up,
[identity.md](./identity.md) §16.3):

```bash
export PGPASSWORD=…    # the temporary cluster's app role
hubctl admin tenant reapply-erasures <workspace> --recovery-point <step 1's moment> \
  --from-cluster "postgres://hubtask_app@<temporary>-rw.<namespace>.svc:5432/<database>"
```

The erasures travel in batches as the cases do, each behind its own proof (see above).

`hubctl` reads the workspace's erasure cases completed after the recovery point, under the
workspace's own scope and with the workspace named in its statement. A full deletion's case no
longer names the person once the account went. The reader takes the one account the erasure
removed at the moment of the case's `dsr.erased` entry. Where none or several match, it sends
nothing and reports the case (`SUBJECT_UNRESOLVED`, `SUBJECT_AMBIGUOUS`). The operator then names
the subject from the incident record and sends the case with `--from <file>`.

The server believes the cases only as far as the recovered workspace cannot contradict them:

- A case it holds must be the same erasure (kind, mode, subject), still open.
- A case it lacks must have been received after the recovery point.
- Every case must have been completed between the recovery point and now.

Anything else is answered `CASE_MISMATCH` and left alone.

Each erasure runs as an erasure does, under the holds in force. A case the workspace lacks is
written again with its own identifier. Each case is completed at its own moment, and
`dsr.erasure_reapplied` goes into the trail. The answer lists each case:

| Outcome | Meaning |
|---|---|
| `REAPPLIED` | The erasure was carried out again. |
| `ALREADY_COMPLETED` | The case was already completed. A second run changes nothing, and the rewound job of a case that was open finishing first is the same answer. |
| `SUBJECT_ABSENT` | There is nothing to erase: the account was created after the point, or the case was about an address the recovered workspace no longer names anywhere. A case by address whose requester record, receipts, jumble entries or intake lines came back with the rewind is `REAPPLIED`: they are erased again. |
| `ERASURE_BLOCKED` | The erasure itself refused, with its code. For example, an automation still runs as the person because its re-pointing was rewound too. The case stays open for its owner. |
| `CASE_REJECTED` | The recovered workspace holds the case as rejected. A person decides. |

**Where the end of the archive is unusable**, the erasures cannot be carried out again from an
archive. An archive carries neither the cases, nor the pseudonyms, nor the deletion journal, and its
trail's `dsr.erased` names the case but never the person. The workspace's administrator lists those
entries after the recovery point, and records and carries out the cases again. The operator notes
the workspace in the incident record.

#### What proves it in advance

**RT-9, per release (a hook) and weekly (a `CronJob`):** `hubtask-restore-drill` writes two marker
rows with a recorded moment between them, recovers a temporary cluster to that moment, expects the
first marker and not the second, runs step 4's checks, measures RPO and RTO, and removes the
temporary cluster whatever happened. A pass updates the record A-20 watches (§10); a failed drill
does **not** fail the release. **In CI**, `make gate-pitr` runs the same on a kind cluster with the
CloudNativePG operator and an S3-compatible store — it proves the path, not the numbers.

### 8.6 The minimal path: a dump, and what it does not give

On the two-container Compose stack the system backup is a dump, with the media beside it (the
database references objects it does not contain). Two scripts beside `compose.yaml` do it, and
`make gate-compose` runs both against a seeded stack (`scripts/compose-restore-drill.sh`): onto a
fresh machine and onto the running stack, asserting that a session from before still works, an
attachment downloads byte for byte, a write after the backup is gone and the drill record is read.

**What to keep**, all three, the first two on another machine:

1. **The backup directory** `./backup.sh` writes: `database.dump` (`pg_dump -Fc`, taken first),
   `media.tar` (the `media` volume, taken after, so every file the dump names is in it) and
   `release` (the `HUBTASK_VERSION` that wrote them).

   ```bash
   ./backup.sh /srv/backups/hubtask-$(date -u +%Y%m%dT%H%M%SZ)
   ```

   With `HUBTASK_STORAGE_KIND=s3` the media are in the bucket: copy it with the bucket's own tools.
2. **`.env`**, stored apart from the dump. It holds `HUBTASK_SECRET_KEY` - a new one ends every
   session and token - and the keyring, `HUBTASK_ENCRYPTION_KEYS` with every
   `HUBTASK_ENCRYPTION_KEY_<ID>`: with a new keyring every sealed secret is unreadable after the
   restore - mailbox tokens, AI keys, backup-target credentials, webhook secrets (§4). Apart,
   because a dump and the keys that open it in one place are one theft away from both.
3. A compose line added by hand, such as a second key of the keyring.

**Restoring**, on the same machine or a new one with Docker, `compose.yaml`, `.env` and the
backup directory:

```bash
./restore.sh /srv/backups/hubtask-20261101T020000Z
```

In this order: `app` and `migrate` are stopped, so nothing writes into a half-restored schema; the
database as it stands, if there is one, is dumped into the `upgrade-dumps` volume as
`…-before-restore.dump`, so a restore is never the last copy; the database is dropped and created
empty, so no object of a later release is left beside the restored ones (a `pg_restore --clean`
leaves them, and the next upgrade's migration then fails on them); the roles the first migration
creates are created if the cluster lacks them, as a new machine's does; the dump is restored; the
media are put back owned by the image's non-root user (65532), which reclaims files it no longer
needs; the stack starts, `migrate` bringing the schema up to the release `.env` names and granting
`hubtask_app` its login again; and once `/readyz` answers, the drill record A-20 reads is written.
Afterwards read `/meta/health` on the operations port, sign in and open one attachment.

A restore by hand, without `restore.sh`, goes into a database created empty as well. A database
that still holds the table `hubtask_new_installation` - left by a first run of `migrate` that
failed - has it dropped first (`DROP TABLE IF EXISTS hubtask_new_installation`): the migrator takes
that mark for a new installation and raises the compatibility floor to its newest migration
(`versioning-release.md` §4), which would close the restored installation to the binaries of the
release before. `restore.sh` creates the database empty, so no mark is left there.

A backup of a later release than `.env` names does not start: the older binary refuses a schema
past its compatibility floor (`config.binary_older_than_schema`, deployment.md §5). Set
`HUBTASK_VERSION` to the backup's `release` or later.

Before an upgrade the stack takes one itself: the `upgrade-dump` service dumps the database before
`migrate` runs a release it has not run yet, into the `upgrade-dumps` volume, keeping the last three
(`HUBTASK_UPGRADE_DUMPS_KEPT`). A dump that fails stops the upgrade. It covers the database only, not
the media, and lies on the same host - a way back from a failed upgrade, not a backup:

```bash
docker compose run --rm --entrypoint ls upgrade-dump -1t /dumps     # newest first
# set HUBTASK_VERSION in .env back to the release the file names, then:
./restore.sh --upgrade-dump hubtask-20261101T020000Z-before-v1.1.0.dump
```

That restores the database alone and leaves the media as they are - a file uploaded after the dump
is an orphan the reconciliation removes.

A dump gives a consistent snapshot of the whole installation, restorable onto the same PostgreSQL
major version — not what §8.5 gives:

* **No point in time but the ones you took**: the RPO of ≤ 5 minutes in
  [observability-reliability.md §2](./observability-reliability.md#2-service-level-objectives) needs
  continuous WAL archiving.
* **No protection against a deletion you copy** — a dump written over the previous one is a backup
  of the damage. Object lock on the target prevents that (B-3).
* **Nothing has restored it until you do.** The drill metric stays absent until a restore wrote
  it, so **A-20 neither fires nor reassures** for backups nobody restored. `restore.sh` writes the
  record into the `restore-drill` volume, where `HUBTASK_RESTORE_DRILL_RECORD_FILE` points by
  default, once the restored stack is ready: restoring a backup onto a second machine now and then
  is the drill. A restore made another way records it by hand (the container's root is read-only;
  a volume is not):

  ```bash
  date -u +%s > last_success_unix
  docker compose cp last_success_unix app:/var/lib/hubtask/restore-drill/last_success_unix
  ```

  A record path the process cannot read, or one in a directory no volume mounts, is warned at
  start (`config.restore_drill_record_unreadable`, A-14) instead of reading as no drill for good.

* **Tenant archives are a different promise**: they hold one workspace's content, not the
  installation's database.

For one person's own installation, a nightly dump to a second machine plus the tenant archives is
defensible — a day of writes and an untested archive short of §8.5.

---

## 9. Import and export of existing systems

**Importers write archive records, and the restore applies them** — one ingestion path.
`POST /imports` names a file uploaded with `usage: IMPORT` and the hub the collections land under -
or, with `collection_id`, a collection of that hub the entries land in; a converter per kind
(`infrastructure/importer`) turns it into `archive.Record`s in memory, and the applier lands them in
`MERGE` mode with `skip`.

| Kind | Source |
|---|---|
| CSV | A CSV file. The collection is named after the file (`errands.csv` → *errands*); a `collection` column overrides it per row |
| Trello | A board export |
| Google Tasks | Google Takeout's `Tasks.json` |
| Microsoft To Do | The Graph API's JSON, **fetched by the person** (`hubctl import todo` shows the requests) — a live connection would need a token this product would have to hold. Windows zone names are mapped by CLDR's `windowsZones`; a row with an unknown zone is refused, not guessed |
| Jira (`JIRA`) | The issue search's JSON with `names`, `schema` and `changelog` expanded, or a ZIP of such answers with the attachments under `attachments/<attachment id>/` (UC-IMP-04). Each project a collection with its configuration: issue types as entry types, the statuses with their categories as a workflow (`imported_<project key>`, every status reachable from any) bound to the collection, custom fields of a kind the product has plus priority, components, versions, key, assignee and reporter as the collection's fields, the change log as `item.history_imported` steps, comments, links (`blocks`, `duplicates`, workspace link types; an epic of the same project the parent of its issues, their sub-tasks the activities below, an epic in another project what its issue implements), attachments with their bytes. A ZIP's workflow search answer (`values` with `transitions`) makes the transitions the workflow's steps and a board's configuration (`columnConfig`) orders its statuses and becomes a `KANBAN` view of the collection by status; the sprint field becomes the collection's sprints with each issue's membership and outcome, story points the entries' estimates (UC-IMP-07). Into a collection the workflow is not carried and no imported sprint is active |
| Confluence (`CONFLUENCE`) | A space's HTML export as a ZIP (UC-IMP-05): the pages in their breadcrumb's tree under the hub, the content as Markdown, a link between pages a `hubtask:page/` reference; it lands pages only and takes no `collection_id` (`imports.kind_takes_no_collection`); a page's attachments become its files. A ZIP holding `entities.xml` is the space's XML export (UC-IMP-06): each page's earlier versions as its history, its comments and replies with the author named in the text, the newest version of each attachment |
| Markdown (`MARKDOWN`) | A ZIP of Markdown files (UC-IMP-05 check 6): each file a page, its folders the tree (a folder's page is the file of its name beside it, its `index.md` or `README.md`), a link to another file a page reference, a picture in the ZIP the page's file; it lands pages only |
| HTML (`HTML`) | One HTML file or a ZIP of them, a notes app's HTML export included (UC-IMP-05 check 7): as `MARKDOWN`, each file's body read into Markdown in the wiki's grammar, its title its `<title>` |
| DOCX (`DOCX`) | One word-processor document or a ZIP of them (UC-IMP-05 check 7): as `MARKDOWN`, each document's headings (by style name), paragraphs, lists, tables, emphasis, outside links and pictures read from its `word/document.xml` with the standard library only |

Rules:

* **Identities are derived** from the hub - or the target collection - and the source's own identity
  (a CSV's digest, a board's identifier), so importing the same source into the same place twice is
  a no-op.
* **Into a collection**, the file's own collection is that one: no container is written, a board's
  lists are its columns, and a file that keeps several lists (a CSV's `collection` column, Google
  Tasks' or Microsoft To Do's lists) keeps them apart by a label each on the top-level entries. A
  column or label is met by the name the collection's unique index compares (`lower(imm_unaccent)`),
  in the file and in the collection, rather than written as a second one; what lands ranks after
  what was there. It asks `STRUCTURE` on the collection, since it may add columns and labels, and is
  read where it landed. Its job is `import.into_collection`, a kind of its own, so that a process of
  a release without it never claims one; a collection that left the hub before the job ran fails
  the run with `imports.not_in_hub`.
* **Each entry is held to its place's ladder** before the archive is written: one deeper than
  twelve stands beside its parent under the parent's own parent, one on a level its place leaves
  out takes the default level there, and each is named by its row (`imports.row_relevelled`, the
  level in `fields`); one no level takes is refused (`imports.row_level_refused`) with the work
  under it.
* **Into a collection, each entry is held to its type's form** before the archive is written
  (UC-IMP-04 check 8): through the `IMPORT` channel, as the importing person, by
  `FormGate.HoldImported`. A refused entry is taken out whole - with the work under it
  (`imports.row_parent_refused`) and every record naming it, an attachment's object only it used
  included - and reported by its row: `imports.row_form_refused` with the form's keys it left
  short, or `imports.row_channel_closed`. No default or preset is filled in: what the source left
  empty stays empty. A type the import brings has an empty form, and an import that creates its
  collections is not held at all - holding another tool's history to rules it never knew would
  refuse what the source accepted. A form that cannot be asked retries the job.
* **A different file whose collection meets a name the hub already holds** is refused with
  `imports.collection_exists` and lands nothing; the applier answers a unique index as a conflict
  (`containers.name_taken`, `backup.row_conflicts`), a row naming what neither the archive nor
  the workspace holds as `backup.row_dangles`, and a row holding what no column takes - a check it
  fails, a column it leaves empty, a value of the wrong shape - as `backup.row_refused` - never as
  a database error the queue would retry. The converters keep a title or a name to one line and
  take the zero byte out of every text, so that a stray one in a file does not refuse its row.
* **A ZIP is bounded by what it yields, not what it declares**: 256 MiB a member and 1 GiB in all,
  beyond which it is `imports.archive_unreadable`; attachments travel into the in-memory archive by
  digest and the applier stores them as a restore does, one object per content.
* The run (`import_run`) carries the report and the refused rows, with their codes and form keys; the file is deleted when
  the job ends - a job the queue gives up on closes its run `FAILED` as `imports.run_abandoned`; the `sync_epoch` advances as after a `MERGE` restore, the rows landing without
  change log entries.
* **A dry run** (`dry_run: true`) is the same job up to the apply, which decides every record in
  read-only transactions as a restore's dry run does: its report and refused rows are what the
  import would do, and it writes nothing but its own run. The file is kept, so that the import that
  follows names the same `media_id`; a file never imported is the media sweep's, as any object
  nothing references (data-protection.md §5). The epoch does not move.

**Exports are archives too.** A tenant export ([tenant-export.md](./tenant-export.md)) and a data
subject export ([data-protection.md](./data-protection.md) §4, prefix `hubtask-dsr-`) are Hubtask
archives written unencrypted to a backup target — restorable, and no second format exists. An
installation-wide case's export is one zip, `hubtask-dsr-<case>-<time>.zip`, whose members are the
per-workspace archives unchanged under `<tenant id>/`: a wrapper, not a format.

---

## 10. Self-diagnosis and alerts

`backup.target_*` is a warning **a target carries about itself**, in the resource's `warnings`
array; `config.backup_*` is about **the installation**.

| Signal | Meaning |
|---|---|
| `backup.target_unencrypted` (on the resource) | This target stores archives unencrypted |
| `backup.target_plaintext_protocol` (on the resource) | This target is reached over a connection anybody on the wire can read — judged by the configured scheme for every URL-addressed kind, and by the name for `ftp` |
| `config.backup_not_configured` | No enabled target that an enabled schedule writes to |
| `config.backup_unencrypted` | A target without encryption |
| `config.backup_single_target` | Only one target a schedule writes to — a pointer to 3-2-1 |
| `config.backup_coverage_unchecked` | The targets could not be counted (yet) — never read as "configured" |
| `disk.low` | The local media or backup volume has under 15 % free (`warn`) or under 5 % (`critical`), measured per report; on a Compose host the database's volume usually shares that filesystem. Where object storage holds the media, only the backup volume is measured |
| A-12 | No successful backup within the target's own schedule - its cadence (`hubtask_backup_cadence_seconds`, the gap between its last scheduled run and the next owed) plus six hours, or 24 hours for a target no schedule has run for - **per target**, so a healthy target cannot hide a broken one and a weekly off-site copy is not late every day; the metric is absent, not zero, for a target that never had one ([RB-A12](../../deploy/observability/runbooks/RB-A12-backup-stale.md)) |
| A-20 | The system restore drill (§8.5) is older than 90 days — a ticket, not a page. Read from `HUBTASK_RESTORE_DRILL_RECORD_FILE`; the tenant-level `NEW_TENANT` trial does not write it. No `absent()` rule, because a Compose installation records nothing; where the chart owns the database, `HubtaskRestoreDrillNeverRan` fires on the absence ([RB-A20](../../deploy/observability/runbooks/RB-A20-restore-drill-stale.md)) |

The `config.backup_*` codes are emitted for a **single-tenant installation** only: there its
workspaces' targets are its backups. A target is a workspace's row behind row level security, so the
count is taken per workspace in the background — at start, and again when a report finds it older
than 15 minutes — and counts enabled targets an enabled schedule writes to. In
provider operation the installation is backed up by its operator at the database level (§1, §8.6),
one workspace's target says nothing about another's, and A-12 watches each target.

**The tenant-level drill is the client:**

```bash
hubctl backup run --target "$TARGET" --follow --wait 30m
hubctl backup verify "$RUN" --follow
hubctl restore inspect --target "$TARGET" --archive "$ARCHIVE"
hubctl restore run --target "$TARGET" --archive "$ARCHIVE" --mode NEW_TENANT --apply
```

The last line is the operator's (§8.2): it runs on a credential that carries `admin:tenants`,
minted by somebody the operator register names — in a private installation with an empty register,
the workspace's owner. `scripts/hubctl-e2e.sh` runs exactly that against the reference Compose stack
on every pull request, checks that the workspace administrator's own credential is refused for the
last line, and compares the restored and the source workspace's entry counts.

---

## 11. Evidence

| Test | Contents |
|---|---|
| BK-1 | A round trip per adapter (local, s3, sftp, webdav) against a test container: back up, list, verify, restore |
| BK-2 | An encrypted archive is unreadable without the key; with a rotated key, the old archive stays readable |
| BK-3 | An incremental chain over 10 runs including deletions reproduces the source state exactly |
| BK-4 | An archive from an older schema version imports correctly (golden archives, one per format version) |
| BK-5 | A restore triggers no automation, sends no webhooks or emails, and restores no tokens |
| BK-6 | The deletion journal prevents deleted objects from returning |
| BK-7 | Process death during a backup and during a restore: resumption without duplicates |
| BK-8 | Retention deletes according to the generation plan, `min_keep` is never undercut, and other files at the target stay untouched |
| BK-9 | A target configuration pointing at an internal address is blocked by `GuardedClient` unless explicitly released |
| BK-10 | Cross-tenant: tenant A cannot list, verify, or restore an archive belonging to B, a workspace of this installation; only the operator's `NEW_TENANT` lists and restores an archive of a workspace this installation does not hold (§8.2) |
| BK-11 | A `FULL` run with `trial_restore` reads its archive back and carries the report; one damaged before the trial fails with `backup.trial_restore_failed`; an older schedule keeps it off |

---

## 12. Open points

| # | Point | Needed by |
|---|---|---|
| B-1 | Whether `rclone` goes into the image (size, and its GPL-3.0 licence alongside Apache-2.0) | Before an `rclone` adapter |

**Object lock (B-3).** Required for the system backup target, recommended for a tenant's own. The
credential that writes backups must not be able to delete them or shorten their retention. For the
system backup the lock retention **equals** 35 days: longer and the plan's own cleanup fails against
the lock, shorter and [data-protection.md](./data-protection.md) §5 is not kept by the storage. A
tenant enabling it owes itself the same arithmetic.

Closed points: B-2 (system backups are the operator's) is §1 and §8.5; B-4 (the trial restore) §5;
B-5 (the `sync_epoch`) §8.3 step 6.
