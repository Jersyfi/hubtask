# The tenant export format

Binding for the archive `POST /admin/tenants/{tenantId}:export` produces. Complements
[backup-restore.md](./backup-restore.md) §3 and §9, [multi-tenancy.md](./multi-tenancy.md) §5/§6,
and [security.md](./security.md) T-20.

"No lock-in" is a promise about a *format*: somebody must be able to build an importer against this
document and the two files it names (§2) without reading Hubtask's source. Where a rule lives in
code, the code follows this document.

---

## 1. One format, not two

A tenant export **is a Hubtask archive** — the format a backup writes, so an export is also a
restorable backup ([backup-restore.md](./backup-restore.md) §9). Circumstance distinguishes them,
never shape:

| | Backup run | Tenant export |
|---|---|---|
| Mode | `FULL` or `INCREMENTAL` | Always `FULL` |
| Encryption | The target's configuration | **`NONE`** — the receiver reads it without this installation's keys; the owner's download alone may be encrypted to a passphrase the owner gives (below) |
| Media | `include_media` flag | Always included |
| Audit entries | `include_audit` flag | Always included — a workspace's trail is part of what it owns |
| Name at the target | `hubtask-backup-<tenant>-<UTC>-full\|incremental` | `hubtask-export-<tenant>-<UTC>` |
| Asked for by | The workspace (schedule or `POST /backups`) | The control plane (`admin:tenants`) |

The distinct prefix keeps an export out of the backup **generation pruning**, which deletes under
`hubtask-backup-<tenant>-`, and out of the **restore listing** of the workspace's own backups. An
export is still importable: a restore names its archive by path (`source_archive`), whatever the
prefix.

**The passphrase mode** is the owner's choice on the direct download (`POST
/backups:download-workspace`, UC-BAK-07 check 7): every member but the manifest is AES-256-GCM in
the stream format of [backup-restore.md](./backup-restore.md) §4, under a key derived from the
passphrase with Argon2id; the manifest's `encryption` is `{"mode": "AES256_GCM", "key_id":
"passphrase", "kdf": "argon2id", "salt", "passes", "memory_kib", "parallelism", "key_length"}`
(the salt base64). It still needs none of this installation's keys - the passphrase opens it
anywhere - and it is stored nowhere, so without it the archive is unreadable. A restore names it as
`decryption_passphrase`.

The export works for `ACTIVE`, `SUSPENDED` and `PENDING_DELETION` workspaces alike — the suspended
and the leaving are exactly who needs it (multi-tenancy.md §5).

## 2. The documented surface

Three files together are the contract an importer builds against:

1. **This document** — the container, the manifest, the record line, the ordering rules, the media
   addressing, and the verification procedure.
2. **`db/schema.sql`** — the field dictionary. A record's `data` carries the columns of the entity's
   table (§5) under their column names; the manifest's `schema_version` names the migration state
   the archive was written under.
3. **`docs/privacy/data-catalog.md`** — which of those fields are personal data.

## 3. The container

An archive is a directory of objects under one name (the *prefix*) at a storage target:

```
hubtask-export-<tenant-uuid>-<YYYYMMDD>T<HHMMSS>Z/
├── manifest.json           what the archive is (§4); plain JSON, never encrypted
├── data/<entity>.jsonl     one file per entity (§6), one record per line (§5), UTF-8
├── media/<xx>/<sha256>     file bytes, content-addressed (§7); <xx> = first two hex digits
└── checksums.txt           SHA-256 per member — written LAST, the commit point (§8)
```

Rules an importer may rely on:

* **`checksums.txt` is the commit point.** An archive without it is incomplete — still being
  written, or a run that died — and must not be read as an archive.
* Every other member is listed in `checksums.txt` as `<sha256-lower-hex>  <path>` (two spaces), one
  line per member, the digest over the member's bytes as stored. A tenant export is never
  encrypted, so those are the plaintext; at an encrypted backup target they are the ciphertext, and
  the manifest's `encryption` says which.
* An entity with no rows still has its `data/<entity>.jsonl` — empty, listed in the manifest with a
  count of 0. A missing data file is a defect, except `data/audit.jsonl`, which a backup may
  exclude; a tenant export always writes it.

## 4. The manifest

`manifest.json` is an indented JSON object. Fields, all at the top level:

| Field | Type | Meaning |
|---|---|---|
| `format_version` | int | This document describes **version 1**. Readers must refuse a version above the one they know. |
| `archive_id` | uuid | The archive's own identity; for an export, also the export job's subject in the audit trail. |
| `schema_version` | string | The database migration state the writer ran under (§2). |
| `product_version` | string | The Hubtask build that wrote the archive. |
| `mode` | string | `FULL` for every tenant export. (An `INCREMENTAL` backup names its `parent_id`/`parent_prefix`.) |
| `scope` | object | `{"kind": "TENANT", "id": "<tenant-uuid>"}` — whose data this is. |
| `period` | object | `{"to": <RFC 3339>}` — the snapshot moment; `from` appears only on incrementals. |
| `snapshot_at` | RFC 3339 | The consistent read moment: every data file describes the database at this one instant (one `REPEATABLE READ` snapshot). |
| `encryption` | object | `{"mode": "NONE"}` for every tenant export but a download encrypted to a passphrase (§1). |
| `counts` | object | Entity name → number of records in its data file — **what a verifier compares against the line counts and the source database**. |
| `media_count` | int | How many objects sit under `media/`. |
| `media_bytes` | int | Their summed size. Media are counted, never listed. |
| `whole` | array | The entity names whose file is always the complete set (meaningful for incrementals). |
| `files` | array | One entry per data member: `{"path", "bytes", "sha256", "records"}`; the digest equals the one in `checksums.txt`. |

The manifest carries **no user content** — counts by entity, never names — because it is the one
member never encrypted in any archive, so a target listing can be read without keys.

## 5. The record line

Each line of a `data/<entity>.jsonl` file is one JSON object:

| Field | Type | Meaning |
|---|---|---|
| `id` | string | The row's identity: the entity's key columns (§6), joined with `/` when there are several. Never contains the tenant — the archive's scope carries it once. |
| `op` | string | `UPSERT` — the row as it stood at the snapshot. (`DELETE` markers exist only in incremental backups.) |
| `updated_at` | RFC 3339 | When the row last changed. Always present; a table with no change stamp gives the archive's `snapshot_at`. |
| `data` | object | **The row's columns, under their column names, minus `tenant_id`** (`db/schema.sql` at the manifest's `schema_version`) and minus the columns §11 names as left out. Values as JSON: text as strings, numerics as numbers, `timestamptz` as RFC 3339 strings, `jsonb` embedded as-is, arrays as arrays, `NULL` as `null`. |
| `blobs` | array | Only on `media_objects` records whose bytes are in the archive: `[{"sha256": "<64 lower hex>", "bytes": <int>}]` — the reference into `media/` (§7). |

A line is at most 4 MiB. A record whose bytes were already gone at export time is still written,
with no `blobs` entry, so an importer knows the attachment existed and that its content is gone.

## 6. The entities

The data files, **in the order they appear and must be applied**: a row's parents come before it,
with the three exceptions below the table. *Identity* is the `id` field's composition;
*references* are the fields in `data` that point at another entity's `id` (an importer that
re-mints identities must rewrite exactly these).

| # | Entity | Table | Identity | References (field → entity) |
|---|---|---|---|---|
| 1 | `tenants` | `tenant` | `id` | — (the workspace itself: slug, display name, defaults, settings) |
| 2 | `accounts` | `account` | `id` | — (people and service accounts, with the directory's `external_id` where one provisioned them, migration 0263; credentials are **not** among the fields, §9) |
| 3 | `webauthn_credentials` | `webauthn_credential` | `id` | `account_id`→accounts (a person's passkeys; an export carries their name and dates, not the credential, §9) |
| 4 | `account_groups` | `account_group` | `id` | — (with the directory's `external_id`) |
| 5 | `account_group_members` | `account_group_member` | `group_id/account_id` | `group_id`→account_groups, `account_id`→accounts |
| 6 | `memberships` | `membership` | `id` | `account_id`→accounts, `group_id`→account_groups |
| 7 | `containers` | `container` | `id` | `parent_id`→containers (hubs first — a parent precedes its children within the file). `private` marks a private hub; an archive without it restores the hub shared, as it was |
| 8 | `buckets` | `bucket` | `id` | `collection_id`→containers |
| 9 | `labels` | `label` | `id` | `collection_id`→containers |
| 10 | `custom_field_definitions` | `custom_field_definition` | `id` | `collection_id`→containers |
| 11 | `entry_types` | `entry_type` | `id` | — (the workspace's own entry types and its rows for the system types it changed, migration 0216; a work item names one by `key` in `entry_type`, so they precede the work items; a duplicate skips a key the workspace holds) |
| 12 | `work_items` | `work_item` | `id` | `entry_type`→entry_types (by key), `collection_id`→containers, `parent_id`→work_items, `bucket_id`→buckets, `assignee_id`→accounts, `cover_media_id`→media_objects, `recurrence_rule_id`→recurrence_rules, `origin_jumble_id`→jumble_entries |
| 13 | `item_labels` | `item_label` | `item_id/label_id` | `item_id`→work_items, `label_id`→labels |
| 14 | `item_members` | `item_member` | `item_id/account_id` | `item_id`→work_items, `account_id`→accounts |
| 15 | `comments` | `comment` | `id` | `item_id`→work_items, `parent_comment_id`→comments |
| 16 | `activity_entries` | `activity_entry` | `id` | `item_id`→work_items |
| 17 | `media_objects` | `media_object` | `id` | — (`blobs` points into `media/`, §7) |
| 153 | `workspace_pictures` | `workspace_picture` | `picture` | `media_id`→media_objects (the workspace's logo for light, its logo for dark and its symbol, migration 0449; one whose medium is not restored is skipped; what the header shows travels in the tenant's `settings`) |
| 18 | `item_attachments` | `item_attachment` | `item_id/media_id` | `item_id`→work_items, `media_id`→media_objects |
| 19 | `recurrence_rules` | `recurrence_rule` | `id` | `source_item_id`→work_items |
| 20 | `reminders` | `reminder` | `id` | `item_id`→work_items |
| 21 | `saved_views` | `saved_view` | `id` | — |
| 22 | `templates` | `template` | `id` | — |
| 23 | `jumble_entries` | `jumble_entry` | `id` | — |
| 24 | `auto_assign_policies` | `auto_assign_policy` | `id` | — |
| 25 | `automation_rules` | `automation_rule` | `id` | `run_as`→accounts |
| 26 | `webhook_subscriptions` | `webhook_subscription` | `id` | — |
| 27 | `calendar_feeds` | `calendar_feed` | `id` | `account_id`→accounts, `view_id`→saved_views (the feed's token is not among the fields, §9) |
| 28 | `notification_preferences` | `notification_preference` | `account_id/category/channel` | `account_id`→accounts |
| 29 | `retention_policies` | `retention_policy` | `data_kind` | — |
| 30 | `consent_records` | `consent_record` | `id` | `account_id`→accounts |
| 31 | `legal_holds` | `legal_hold` | `id` | — |
| 32 | `private_hub_accesses` | `private_hub_access` | `id` | `hub_id`→containers, `opened_by`→accounts (an access whose hub is not restored is skipped) |
| 152 | `private_hub_access_acknowledgements` | `private_hub_access_acknowledgement` | `access_id/account_id` | `access_id`→private_hub_accesses, `account_id`→accounts (a member's confirmation that they read the notice of an access, migration 0448; one whose access or account is not restored is skipped) |
| 33 | `container_milestones` | `container_milestone` | `container_id` | `container_id`→containers (when a collection or hub was last finished; a milestone whose container is not restored is skipped) |
| 34 | `set_elements` | `set_element` | `item_id/set_name/element_id` | `item_id`→work_items |
| 35 | `structure_presets` | `structure_preset` | `id` | `owner_id`→accounts (the workspace's presets and each person's own; an own preset whose account is not restored is skipped) |
| 36 | `setting_values` | `setting_value` | `id` | — (the settings catalogue's entries of the workspace, its hubs, collections and people, the module switches among them; `scope_id` names the workspace, a container or an account by `level`, and a workspace's own entries follow the workspace written into) |
| 128 | `workflows` | `workflow` | `id` | `published_by`→accounts (the workspace's workflows, migration 0223; a scheme names one by `key`, so they precede the schemes; a duplicate skips a key the workspace holds) |
| 129 | `workflow_schemes` | `workflow_scheme` | `container_id/entry_type` | `container_id`→containers (which workflow a hub or collection runs for an entry type; `workflow_key` names one of `workflows` by key) |
| 37 | `link_types` | `link_type` | `id` | — (the workspace's own link types, migration 0220; the six shipped ones have no row; a link names one by `key`, so they precede the links; a duplicate skips a key the workspace holds) |
| 38 | `entry_links` | `entry_link` | `id` | `source_id`→work_items, `target_id`→work_items, `created_by`→accounts (`link_type` names a shipped type or one of `link_types` by key, held by the generated `own_type`, which is null for a shipped type; a waiting link carries its `dependency_kind` and `lag_days`, migration 0251) |
| 39 | `custom_roles` | `custom_role` | `id` | — (the workspace's own roles from the permission catalogue, migration 0226; restored right after `memberships`, before their grants; the seven built-in roles have no row) |
| 40 | `custom_role_grants` | `custom_role_grant` | `id` | `account_id`→accounts, `group_id`→account_groups, `role_id`→custom_roles (`scope_id` names the workspace's container as a membership's does) |
| 41 | `config_revisions` | `config_revision` | `version` | — (the configuration document's versions, migration 0228, a hub's with its `hub_id` since 0230; written once, so a version the workspace holds is kept) |
| 42 | `config_proposals` | `config_proposal` | `id` | — (agents' plans kept for a person, and how each was decided) |
| 43 | `config_templates` | `config_template` | `id` | — (the workspace's template versions; one the workspace holds by identity or by key and version is kept) |
| 44 | `config_template_uses` | `config_template_use` | `template_key` | — (the template version a workspace took, the base of a three-way upgrade) |
| 45 | `realtime_documents` | `realtime_document` | `document_id/kind` | — (a live document's head, migration 0237; `document_id` names what its `kind` belongs to - a page, a whiteboard - without a foreign key) |
| 46 | `realtime_updates` | `realtime_update` | `document_id/kind/seq` | `author_id`→accounts (`document_id` and `kind` name the head in `realtime_documents` by its key; the editor's CRDT updates as sent, `data` as hex; what retention removed after a snapshot is not there) |
| 47 | `realtime_snapshots` | `realtime_snapshot` | `document_id/kind/up_to_seq` | — (`document_id` and `kind` name the head in `realtime_documents` by its key; a writer's merged state up to an update, `state` as hex) |
| 48 | `pages` | `page` | `id` | `hub_id`→containers, `parent_id`→pages, `owner_id`→accounts (a hub's pages, migration 0238; `body` is Markdown with `hubtask:` references; the search document and the references are rebuilt on import; `parent_id` may point forward, a moved page coming before a newer parent, and the schema checks it at the commit) |
| 49 | `page_versions` | `page_version` | `page_id/seq` | `page_id`→pages, `author_id`→accounts (a page's history, one row per editing session) |
| 50 | `page_comments` | `page_comment` | `id` | `page_id`→pages, `parent_id`→page_comments, `author_id`→accounts |
| 51 | `whiteboards` | `whiteboard` | `id` | `hub_id`→containers, `parent_page_id`→pages (a hub's boards, migration 0240, their place in the content tree with `order_key`, migration 0390; `scene` is the board's objects as JSON in the contract's shape, a card naming its entry, page or board by identifier; where the board points and the words it is found by are rebuilt on import) |
| 52 | `whiteboard_versions` | `whiteboard_version` | `whiteboard_id`, `seq` | `whiteboard_id`→whiteboards, `author_id`→accounts (cleared when absent) (a board's history, migration 0241: one version per drawing session, its scene as JSON in the contract's shape) |
| 53 | `whiteboard_media` | `whiteboard_media` | `whiteboard_id`, `media_id` | `whiteboard_id`→whiteboards, `media_id`→media_objects (the pictures and files placed on a board, migration 0242) |
| 54 | `cmdb_classes` | `cmdb_class` | `id` | — (the workspace's own configuration item classes, migration 0243; attributes, identifier rules and required relations as JSON) |
| 55 | `cmdb_relation_types` | `cmdb_relation_type` | `id` | — (the workspace's own relation types between CIs, with their impact and class pairs) |
| 56 | `cmdb_sources` | `cmdb_source` | `id` | — (the sources CIs come from, their rank, classes and a file source's mapping) |
| 57 | `cmdb_cis` | `cmdb_ci` | `id` | `hub_id`→containers, `owner_account_id`→accounts and `owner_group_id`→account_groups (cleared when absent) (a hub's configuration items: typed attributes, provenance per attribute, lifecycle and compliance fields; `location_ci_id` and `merged_into` name CIs without a foreign key) |
| 58 | `cmdb_ci_identifiers` | `cmdb_ci_identifier` | `ci_id`, `name` | `ci_id`→cmdb_cis (the identifier index the reconciliation looks up, and each source's own key) |
| 59 | `cmdb_relations` | `cmdb_relation` | `id` | `source_ci_id`, `target_ci_id`→cmdb_cis (relations between a hub's CIs with their source and first and last seen) |
| 60 | `cmdb_runs` | `cmdb_run` | `id` | `hub_id`→containers (the reconciliation's runs with their decisions) |
| 61 | `cmdb_holds` | `cmdb_hold` | `id` | `run_id`→cmdb_runs (items held for review, the item as reported) |
| 62 | `cmdb_duplicates` | `cmdb_duplicate` | `id` | `hub_id`→containers (duplicates opened to merge, with their survivor once resolved) |
| 63 | `cmdb_connectors` | `cmdb_connector` | `id` | `hub_id`→containers, `collection_id`→containers (cleared when absent), `run_as`→accounts (a hub's connectors with their settings, schedule, cursor and last run, migration 0245; the sealed credential is a backup's only) |
| 64 | `cmdb_alerts` | `cmdb_alert` | `id` | `connector_id`→cmdb_connectors (the alerts an intake took in, bound to a CI and an entry by identifier, without a foreign key) |
| 65 | `business_calendars` | `business_calendar` | `id` | — (the workspace's business calendars: weekly working spans, holidays and a zone under a key, migration 0247) |
| 66 | `sla_policies` | `sla_policy` | `id` | — (the workspace's SLA policies: goals with targets per priority, pause statuses and a warning share; `calendar_key` names one of `business_calendars` by key) |
| 67 | `entry_slas` | `entry_sla` | `id` | `item_id`→work_items (what became of each goal on an entry: target, at risk, met, breached; the clock is a timer, not archived) |
| 68 | `reply_templates` | `reply_template` | `id` | — (the workspace's canned replies under a key, with their placeholders, migration 0249) |
| 69 | `satisfaction_ratings` | `satisfaction_rating` | `id` | `item_id`→work_items (how satisfied the requester was with a resolved request, one score from 1 to 5, migration 0250) |
| 70 | `entry_schedules` | `entry_schedule` | `entry_id` | `entry_id`→work_items (whether the scheduler may move an entry, and whether it is a milestone, migration 0251) |
| 71 | `plan_baselines` | `plan_baseline` | `id` | `plan_id`→containers, `taken_by`→accounts (a hub's or a collection's agreed plan under a name, migration 0251) |
| 72 | `plan_baseline_entries` | `plan_baseline_entry` | `baseline_id`, `entry_id` | `baseline_id`→plan_baselines, `entry_id`→work_items (one entry's start and due as the baseline holds them) |
| 73 | `sprints` | `sprint` | `id` | `collection_id`→containers, `created_by`→accounts (a collection's time box with its goal, commitment and result, migration 0252) |
| 74 | `sprint_entries` | `sprint_entry` | `sprint_id`, `entry_id` | `sprint_id`→sprints, `entry_id`→work_items (an entry's membership in a sprint and what became of it at the close) |
| 75 | `entry_estimates` | `entry_estimate` | `entry_id` | `entry_id`→work_items, `updated_by`→accounts (how big an entry is in points, hours or a T-shirt size) |
| 76 | `time_work_types` | `time_work_type` | `id` | — (the workspace's kinds of work, by key, migration 0253) |
| 77 | `time_records` | `time_record` | `id` | `account_id`→accounts, `entry_id`→work_items, cleared when withheld (a person's time on one day; no foreign key on the entry, so approved time outlives a purged entry) |
| 78 | `time_timers` | `time_timer` | `id` | `account_id`→accounts, `entry_id`→work_items, cleared when withheld (a person's running clock) |
| 79 | `timesheets` | `timesheet` | `id` | `account_id`→accounts, `decided_by`→accounts (a person's week from Monday, handed in, approved or sent back) |
| 80 | `time_policies` | `time_policy` | `id` | `updated_by`→accounts (the workspace's locked period and visibility of other people's time; not duplicated) |
| 81 | `time_capacities` | `time_capacity` | `id` | `account_id`→accounts, `updated_by`→accounts (a person's minutes per weekday from a day on, migration 0254) |
| 82 | `time_absences` | `time_absence` | `id` | `account_id`→accounts, `created_by`→accounts (a span a person is away, by a kind and never a reason) |
| 83 | `time_cost_rates` | `time_cost_rate` | `id` | `account_id`→accounts, cleared when withheld, `plan_id`→containers, `updated_by`→accounts (an hour's cost of a person or a role, or a hub's or collection's billing rate, with its validity) |
| 84 | `time_budgets` | `time_budget` | `id` | `plan_id`→containers, `updated_by`→accounts (a hub's or collection's budget in minutes and money; not duplicated) |
| 85 | `goal_periods` | `goal_period` | `id` | `created_by`, `closed_by`→accounts (a cycle goals are set for, closed with grades; migration 0255) |
| 86 | `goals` | `goal` | `id` | `period_id`→goal_periods, `hub_id`→containers, `owner_id`, `created_by`, `updated_by`→accounts (an objective with its key results; `parent_id` names another goal of the file) |
| 87 | `goal_entries` | `goal_entry` | `goal_id`, `entry_id` | `goal_id`→goals, `entry_id`→work_items (an entry linked to a goal) |
| 88 | `goal_check_ins` | `goal_check_in` | `id` | `goal_id`→goals, `author_id`→accounts (a status, a confidence, a note and the values reported) |
| 89 | `portfolios` | `portfolio` | `id` | `owner_id`, `created_by`, `updated_by`→accounts (`parent_id` names another portfolio of the file) |
| 90 | `portfolio_items` | `portfolio_item` | `portfolio_id`, `container_id` | `portfolio_id`→portfolios, `container_id`→containers (a project of a portfolio with its dates and health) |
| 91 | `portfolio_updates` | `portfolio_update` | `id` | `portfolio_id`→portfolios, `author_id`→accounts (a status update) |
| 92 | `dashboards` | `dashboard` | `id` | `hub_id`→containers, `owner_id`, `updated_by`→accounts (widgets as their queries; no number is stored) |
| 93 | `dashboard_digests` | `dashboard_digest` | `id` | `dashboard_id`→dashboards, `account_id`→accounts (a person's digest of a dashboard by mail: cadence, weekday, hour, zone and next moment; no number is stored; migration 0256) |
| 94 | `agent_models` | `agent_model` | `id` | `consent_by`→accounts (a model registered for agents: source, model, region, the provider's retention, the consent and its revision; migration 0258) |
| 95 | `agents` | `agent` | `id` | `account_id`, `owner_id`, `approved_by`, `suspended_by`, `created_by`→accounts, `model_id`→agent models (purpose, kind, risk class, scopes, policy, budget, lifecycle) |
| 96 | `agent_halts` | `agent_halt` | `id` | `set_by`→accounts (the workspace's kill switch for every agent) |
| 97 | `agent_requests` | `agent_request` | `id` | `agent_id`→agents, `decided_by`→accounts (an act held for a person's approval, with its input) |
| 98 | `agent_actions` | `agent_action` | `id` | `agent_id`→agents (the ledger: use case, class, decision, code, tokens; never an input or an answer) |
| 99 | `agent_eval_cases` | `agent_eval_case` | `id` | `agent_id`→agents, `created_by`→accounts (a golden case: words and the expected answer) |
| 100 | `agent_eval_runs` | `agent_eval_run` | `id` | `agent_id`→agents, `run_by`→accounts (an evaluation's counts on a model revision) |
| 101 | `ai_provenance` | `ai_provenance` | `id` | `accepted_by`→accounts (an accepted AI value's mark: object, field names, suggestion, agent, model, prompt, who accepted when - AI-2) |
| 102 | `agent_jobs` | `agent_job` | `id` | `agent_id`→agents, `started_by`→accounts (a shipped agent's job on an entry or a hub: how it ended, what it proposed, the tokens; never what it read or the model answered; migration 0259) |
| 103 | `page_restrictions` | `page_restriction` | `page_id/account_id` | `page_id`→pages, `account_id`→accounts, `granted_by`→accounts (cleared when absent) (the people a restricted page names, migration 0268; `page.restricted` says a page is restricted, so a restriction whose people are gone stays closed) |
| 104 | `page_shares` | `page_share` | `page_id/account_id` | `page_id`→pages, `account_id`→accounts, `granted_by`→accounts (cleared when absent) (a page shared read-only with one person beside its hub, UC-DOC-08) |
| 105 | `personal_spaces` | `personal_space` | `account_id` | `account_id`→accounts, `hub_id`→containers (the private hub that is a person's own notes, UC-DOC-07) |
| 106 | `page_public_links` | `page_public_link` | `page_id` | `page_id`→pages, `created_by`→accounts (a page opened read-only by a link, UC-DOC-08; the token's hash leaves in a backup only, §9, and an import of an export skips the link) |
| 107 | `page_articles` | `page_article` | `page_id/collection_id` | `page_id`→pages, `collection_id`→containers, `published_by`→accounts (cleared when absent) (a page published to a service's portal with its count of openings, UC-DOC-13) |
| 108 | `page_article_ratings` | `page_article_rating` | `page_id/collection_id/account_id` | `page_id`→pages, `collection_id`→containers, `account_id`→accounts (a requester's "was this helpful?") |
| 109 | `page_media` | `page_media` | `page_id/media_id` | `page_id`→pages, `media_id`→media_objects (the pictures and files a page holds, migration 0272, UC-DOC-14) |
| 110 | `whiteboard_comments` | `whiteboard_comment` | `id` | `whiteboard_id`→whiteboards, `parent_id`→whiteboard_comments, `author_id`→accounts (cleared when absent) (comments pinned to a board's objects and places, migration 0273, UC-CNV-09; `element_id` names an object of the scene) |
| 111 | `cmdb_affected` | `cmdb_affected` | `id` | `item_id`→work_items, `ci_id`→cmdb_cis (the CIs an entry names as affected, migration 0274, UC-AST-09) |
| 112 | `cmdb_campaigns` | `cmdb_campaign` | `id` | `hub_id`→containers (certification campaigns of a hub's CIs, UC-AST-10) |
| 113 | `cmdb_attestations` | `cmdb_attestation` | `campaign_id/ci_id` | `campaign_id`→cmdb_campaigns, `ci_id`→cmdb_cis (one CI asked in a campaign, its owner then and the verdict) |
| 114 | `cmdb_ci_groups` | `cmdb_ci_group` | `id` | `hub_id`→containers, `service_id`→cmdb_cis (cleared when absent) (a hub's CI groups by filter, UC-AST-11) |
| 115 | `cmdb_assets` | `cmdb_asset` | `ci_id` | `ci_id`→cmdb_cis, `hub_id`→containers, `contract_id`/`stockroom_id`→cmdb_cis, `assigned_to`→accounts, `request_id`→work_items (each cleared when absent) (a CI's asset record and its disposal, UC-AST-12) |
| 116 | `cmdb_software_aliases` | `cmdb_software_alias` | `id` | — (the workspace's software aliases, UC-AST-13) |
| 117 | `approvals` | `approval` | `id` | `item_id`→work_items, `requested_by`→accounts (a step waiting for people's yes: its levels as they opened with the people counted then, the level deciding, its state; migration 0275) |
| 118 | `approval_decisions` | `approval_decision` | `id` | `approval_id`→approvals, `approver_id`→accounts, `on_behalf_of`→accounts (one answer at one level with its reason and the entry's version, the approval's trail) |
| 119 | `approval_delegations` | `approval_delegation` | `account_id` | `account_id`→accounts, `delegate_id`→accounts (who decides a person's approvals while they are away, from when until when) |
| 120 | `hub_business_calendars` | `hub_business_calendar` | `id` | `hub_id`→containers (a hub's own version of a workspace calendar under its `key`, which names one of `business_calendars`: working spans, holidays and a zone, migration 0277) |
| 121 | `config_hub_template_uses` | `config_hub_template_use` | `hub_id`, `template_key` | `hub_id`→containers (the hub template part a hub took and that part then, the base of the hub's three-way upgrade, migration 0278) |
| 122 | `releases` | `release` | `id` | `hub_id`→containers, `notes_page_id`→pages, `created_by`→accounts (a version a hub ships, its day, and once out the page its notes went to, migration 0279) |
| 123 | `release_entries` | `release_entry` | `release_id`, `entry_id` | `release_id`→releases, `entry_id`→work_items (an entry in a release; one release per entry) |
| 124 | `code_hooks` | `code_hook` | `id` | `hub_id`→containers, `run_as`→accounts (a forge's hook into a hub, migration 0282; its secret is derived from the installation key and the salt and is no column, so a restore on another installation draws it again) |
| 125 | `code_links` | `code_link` | `id` | `item_id`→work_items, `hub_id`→containers, `hook_id`→code_hooks (an entry's commit, branch or pull request as its forge last told it) |
| 130 | `requesters` | `requester` | `id` | — (a requester without an account, migration 0290) |
| 131 | `requester_contacts` | `requester_contact` | `requester_id/item_id` | `requester_id`→requesters, `item_id`→work_items (an entry a requester wrote on) |
| 132 | `page_labels` | `page_label` | `page_id/label` | `page_id`→pages (the labels a page carries, migration 0304, UC-DOC-01 check 9) |
| 135 | `page_drafts` | `page_draft` | `page_id` | `page_id`→pages, `updated_by`→accounts (what waits on a page to be published in a space with drafts, migration 0313, UC-DOC-15) |
| 136 | `sample_entries` | `sample_entry` | `item_id` | `item_id`→work_items, `hub_id`→containers (the mark of a template's sample entry, migration 0314, configuration.md §6) |
| 137 | `config_drafts` | `config_draft` | `section`, `key` | `saved_by`→accounts (a draft of a type, an SLA policy or a role saved beside the block in force, migration 0315, ui.md A4) |
| 138 | `template_pages` | `template_page` | `page_id` | `page_id`→pages, `hub_id`→containers (the mark of a page a template brought to a hub's space, migration 0316, configuration.md §6) |
| 139 | `portfolio_public_links` | `portfolio_public_link` | `portfolio_id` | `portfolio_id`→portfolios, `created_by`→accounts (a portfolio's roadmap opened read-only by a link, UC-GOL-03 check 15, migration 0329; the token's hash leaves in a backup only, §9, and an import of an export skips the link) |
| 126 | `file_links` | `file_link` | `id` | `item_id`→work_items, `added_by`→accounts (an entry's file or folder in a file store by its address, migration 0283; the file itself stays in its store) |
| 127 | `requester_organisations` | `requester_organisation` | `id` | none (a portal's organisation: its key, name, mail domains and whether its members see each other's requests, migration 0294) |
| 133 | `public_forms` | `public_form` | `collection_id` | `collection_id`→containers, `created_by`→accounts (a collection's public form, UC-SVC-13; the token's hash leaves in a backup only, §9, and an import of an export skips the link) |
| 134 | `entry_olas` | `entry_ola` | `id` | `item_id`→work_items (what became of each goal of an assignee group's OLA on an entry, migration 0310; the group is named, not referenced, and the clock is a timer, not archived) |
| 140 | `entry_status_changes` | `entry_status_change` | `item_id/seq` | `item_id`→work_items (when an entry entered each status, `status` and `entered_at`, migration 0381; an importer draws `seq` anew - it only orders an entry's rows - and Hubtask's restore writes them after the entries, replacing the row its write of each entry dated from the restore's moment; an entry an archive carries no history for - an archive from before this file - keeps that row, and its history starts at the restore) |
| 141 | `sample_objects` | `sample_object` | `key` | — (the mark of the workspace's sample content, `kind` and `object_id` naming a row of the table the kind says, and the `version` it was made at, migration 0384, user-experience.md §3.6; nothing is remapped, and a DUPLICATE skips it, since a copy would mark the originals) |
| 142 | `account_stars` | `account_star` | `account_id` | `account_id`→accounts (a person's stars in their order, migration 0389, UC-WRK-37; each member names a row of the table its kind says and is not remapped, so a DUPLICATE skips it) |
| 143 | `posts` | `post` | `page_id` | `page_id`→pages, `hub_id`→containers (a page with a date: when it goes out, for whom, featured, discussed, confirmed; migration 0401, UC-DOC-17) |
| 144 | `post_reads` | `post_read` | `page_id/account_id` | `page_id`→posts, `account_id`→accounts (who has seen a post, UC-DOC-18) |
| 145 | `post_confirmations` | `post_confirmation` | `page_id/account_id` | `page_id`→posts, `account_id`→accounts (who confirmed reading it, UC-DOC-18) |
| 146 | `post_replies` | `post_reply` | `id` | `page_id`→posts, `parent_id`→post_replies, `author_id`→accounts (the discussion under a post, one level deep) |
| 147 | `post_reactions` | `post_reaction` | `reply_id/account_id/reaction` | `reply_id`→post_replies, `account_id`→accounts |
| 148 | `post_follows` | `post_follow` | `hub_id/account_id` | `hub_id`→containers, `account_id`→accounts (who follows a hub's posts, migration 0404) |
| 149 | `cmdb_asset_moves` | `cmdb_asset_move` | `id` | `ci_id`→cmdb_assets, `hub_id`→containers, `assigned_to`→accounts, `stockroom_id`→cmdb_cis (each cleared when absent) (each step of an asset's life with its moment and who moved it, migration 0430, UC-AST-12) |
| 150 | `cmdb_ci_media` | `cmdb_ci_media` | `ci_id/media_id` | `ci_id`→cmdb_cis, `media_id`→media_objects (the files an inventory object holds, migration 0434, UC-AST-01) |
| 151 | `cmdb_ci_history` | `cmdb_ci_history` | `id` | `ci_id`→cmdb_cis (an inventory object's own history: who did what and when, migration 0435, UC-AST-01) |
| 152 | `whiteboard_templates` | `whiteboard_template` | `id` | — (a workspace's own whiteboard templates, migration 0468, UC-CNV-12: a name, a description and `scene`, the objects as JSON in the contract's shape) |
| 153 | `whiteboard_template_media` | `whiteboard_template_media` | `template_id`, `media_id` | `template_id`→whiteboard_templates, `media_id`→media_objects (the pictures and files placed on a template, migration 0468) |
| 54 | `audit` | `audit_log` | `seq` | — (last, and read-only on import: an insert into the middle of a hash chain is a rewrite, not a restore) |

Cross-references between two rows of the same file (a collection's hub, a subtask's parent, a
reply's comment) are ordered within the file: the referenced row comes first.

**Some fields name their target by key, not by identity** - an entry's type, a link's own type, a
scheme's workflow, a policy's or a hub's calendar, a live document's head. They are no references
in the sense above: an importer that re-mints identities carries them unchanged, and the target
keeps its key in the copy or is one the destination already holds under that key. Hubtask's own
restore declares them apart from the references for that reason (`archive.Entity.ByKey`), and an
integration test holds both lists to the foreign keys the schema has.

**Three references point forward.** In `work_items`, `cover_media_id` (#17), `recurrence_rule_id`
(#19) and `origin_jumble_id` (#23) name rows of later files; an importer that enforces them sets
them after the later file is applied. `work_items` also carries `recurrence_source_id`, a reference
to another `work_items` row without a foreign key. Of the three, only `cover_media_id` is a foreign
key in Hubtask's own schema, and its restore applies `media_objects`, which references nothing,
before `work_items` instead (and empties a replaced workspace in the reverse of that order). Hubtask's
restore writes the live documents (`realtime_*`) last and leaves out one whose page or board is not
there: no foreign key says so, and without its owner nothing would ever remove it.

## 7. Media

File bytes are stored **content-addressed** at
`media/<first two hex digits of its SHA-256>/<full SHA-256, lower hex>`; the fan-out keeps
directories small.

* A `media_objects` record whose bytes are in the archive carries a `blobs` entry naming the
  digest and size; the digest **is** the path. It is the live system's own content checksum, never
  recomputed at export time.
* Objects are deduplicated: two attachments with the same bytes are one object. The manifest counts
  objects, not references.
* A record without `blobs` is an attachment whose content was already gone (or never sealed) at
  export time.

## 8. Verifying an archive

A verifier — human or importer — checks, in this order:

1. **Completeness**: `checksums.txt` exists. Without it, stop: the archive is not committed.
2. **Integrity**: every member listed in `checksums.txt` exists and its SHA-256 matches; no data
   member exists that is unlisted.
3. **Consistency**: `manifest.json`'s `files[].sha256` agree with `checksums.txt`; each data
   file's line count equals its `files[].records` and the manifest's `counts[<entity>]`.
4. **Media**: every `blobs` digest resolves to an object under `media/`, the object's SHA-256
   equals its own path, and its size equals `blobs[].bytes`; `media_count`/`media_bytes` match
   what is actually there.
5. **Scope** (T-20): every record belongs to the workspace the manifest's `scope` names. No record
   carries a `tenant_id`, so the archive has exactly one workspace by construction, and the writer
   reaches rows only through the row-level-security path the API uses. A test writes an archive in
   a two-tenant installation and searches the bytes for the other tenant's identifiers.

## 9. What is deliberately absent

An export contains a workspace's **data**, never its **credentials or live machinery** (the
reasoning is backup-restore.md §8.4):

* **Credentials, whole and half**: access tokens, sessions and refresh chains, sign-in attempts,
  second-factor enrolments and recovery codes, password history, pending sign-ins and provider
  flows, OAuth clients/grants/codes, sign-in provider configurations and linked external
  identities, the workspace's host names, calendar feed token hashes, the jumble intake credential,
  device registrations, the digests of the CMDB's alert deliveries that refuse a replay
  (`cmdb_intake_seen`) and of the forge deliveries that refuse a repeat (`code_delivery_seen`). A copy of a credential is a credential.
* **Live plumbing**: the outbox and event consumptions, notification rows, webhook deliveries,
  rule runs and occurrences, durable timers (migration 0236; a clock towards the source system's
  future), idempotency keys, the synchronisation's change log, operation log,
  field clocks and tombstones, usage records.
* **Projections rebuilt from the archive**: the typed custom field values (`entry_field_value`,
  migration 0218), which the restore's own write of each entry's `custom_fields` rebuilds - the
  definitions precede the work items, so every value finds the definition it was written under;
  and the references texts hold (`entry_reference`, migration 0220), which the restore's write of
  each entry's notes and each comment rebuilds; and the slim entry's side tables
  (`work_item_announcement`, `work_item_flow`, `work_item_retention`, migration 0234), which the
  entry's record carries under the keys of the entry's former columns and the restore writes back
  with each entry.
* **Kept figures** (`collection_figure`, `collection_figure_touch`, `collection_figure_stamp`,
  migration 0299): counts kept between reads and the record of when they stop answering; a
  restore's write of each entry records its change, and the first read counts again.
* **AI machinery**: the AI provider configuration (with its sealed key), the workspace's choice of AI
  source (choosing an offered model is a consent a restore must not resume), suggestions, pending AI
  requests, and embedding vectors (derived from content that is in the export). The workspace's own
  narrowing of which sources it may use is a restriction, and travels with the workspace's settings.
* **The compliance machinery's own state**: data subject requests, privacy incidents, the deletion
  journal, audit anchors and pseudonyms, backup targets and schedules, backup/restore/import/
  retention run bookkeeping, retention rules. Cases and attestations belong to the installation
  that handled them.
* **The product's own shape**: the system capability profiles.
* **Who acknowledged whom**: kudos are the business of the person who gave them and the person who
  received them (UC-WRK-29 check 6), and an export or a backup is an administrator's to read. The
  copy a person gets of their own data carries the kudos they gave and received as a section,
  `data/kudos.jsonl` (`item_id`, `given_by`, `given_to`, `given_at`;
  [data-protection.md](./data-protection.md) §4).

The list is `ExcludedTables()` in `core/application/archive/Record.go`; a test holds every table under
row level security to being either an entity of §6 or on that list.

Where an included table mixes data with a credential, the export **redacts the column**: the field
is absent from the record, not null. The redacted fields, exhaustively:

| Entity | Absent fields |
|---|---|
| `accounts` | `password_hash`, `redemption_token_hash` |
| `automation_rules` | `inbound_token_hash` |
| `webhook_subscriptions` | `secret_enc`, `secret_key_id`, `previous_secret_enc`, `previous_secret_key_id`, `previous_secret_until` — a chat room's Matrix token or incoming webhook address is its `secret_enc` ([automation.md](./automation.md) §3.4), so a room leaves by its format, server, room and language alone |
| `calendar_feeds` | `token_hash` |
| `page_public_links` | `token_hash` |
| `public_forms` | `token_hash` |
| `portfolio_public_links` | `token_hash` |
| `cmdb_connectors` | `credential_enc`, `credential_key_id` |
| `webauthn_credentials` | `credential_id`, `public_key`, `user_handle` — the passkey leaves by name and dates, and an import skips it ([identity.md](./identity.md) §23.5) |

A *backup* keeps these columns: it is encrypted at the operator's own target, and a restore is
expected to keep sign-ins working. The export is handed outwards.

## 10. Importing

* **Into a Hubtask installation**: a restore naming the archive's path as `source_archive` with mode
  `NEW_TENANT` (backup-restore.md §8) — the provider-migration path. The new installation's
  operator runs it, and it is accepted because no workspace there bears the manifest's identifier;
  the operator's listing at the target shows the export (backup-restore.md §8.1). The people sign in
  again and make new tokens: an export carries no credential (§9). A managed account
  ([identity.md](./identity.md) §13) arrives with its sign-in name and without a password, and has
  no mailbox to set one through: its way in is a new start password from an owner or
  administrator of the new workspace (identity.md §13; decided, not built).
* **Into anything else**: apply the data files in §6's order; treat `id` as the row identity and
  the references as foreign keys; fetch media by digest. An importer that only wants the content
  can stop after `work_items`, `comments` and `media/`.

## 11. Versioning

* `format_version` is currently **1**, shared with the backup archive
  ([versioning-release.md](./versioning-release.md)): additive fields do not bump it, a change a
  version-1 reader would misread does.
* A file version 1 gained later (§6: `private_hub_accesses`, `private_hub_access_acknowledgements`, `container_milestones`, `structure_presets`, `workspace_pictures`) is additive
  too: every archive written since carries it, and one written before reads as holding none of its
  rows.
* A section is a file one archive carries beyond §6's entities, named in its manifest like any
  member and read by no restore. Only the copy a person gets of their own data has one, `kudos`
  (§9).
* A field a writer stops writing is additive in the other direction: a reader tolerates it in an
  older archive and takes nothing from it. `accounts` no longer carries `ai_consent`, a column
  nothing reads or writes - the person's AI objection is a `consent_records` row
  ([data-protection.md](./data-protection.md) §4.1), and an always-false flag beside it read as a
  consent nobody gave. An import ignores it in an archive written before; the column leaves the
  schema in a later contract migration.
* Readers refuse a `format_version` above what they know, and accept everything from the minimum
  readable version (currently 1) up.
* This document is versioned with the repository; the manifest's `product_version` and
  `schema_version` say which state of it applied when an archive was written.

## 12. What exit law asks, and what exists

**Not legal advice:** the obligations are the reading the research of 2026-10 records
([foundation-law-standards-2026-10.md](../backlog/suite/research/foundation-law-standards-2026-10.md)
§1.2, §1.6, §1.8). Each binds the **operator** of a shared installation — a provider is the data
processing service of the Data Act, the ICT third-party provider of DORA, the processor of the
GDPR — and Hubtask supplies what the operator needs to meet it.

| Law | What it asks of the operator | What Hubtask supplies | Not Hubtask's |
|---|---|---|---|
| GDPR Art. 20 | A person's own data, machine-readable | The data subject export, JSON Lines with the schema ([data-protection.md](./data-protection.md) §4) | — |
| Data Act Art. 23–26 (since 2025-09-12) | All exportable data and digital assets of a customer, in a structured, commonly used, machine-readable format, with information on what is exported and how | This format: the whole workspace — its structure, entries, comments, files, people and groups, roles, custom field definitions, templates, views, rules and the trail — documented here and readable without Hubtask (§2), unencrypted unless the owner chooses a passphrase for the download (§1), credentials left out (§9) | The notice period (at most two months), the transition (30 days), the retrieval window (at least 30 days): contract terms |
| Data Act Art. 29 (zero charges from 2027-01-12) | Switching without charges | The export costs nothing in the software; nothing gates it behind a plan or an entitlement | The provider's prices |
| Data Act Art. 30 (SaaS) | Open interfaces, compatibility with open specifications | The public OpenAPI contract, this versioned format (§11) | — |
| DORA Art. 28(8), Art. 30 | An exit strategy; return of the data on termination | The same export; and, as the last exit, the same software self-hosted ([UC-BAK-07](../usecases/backup/UC-BAK-07-take-the-workspace-to-another-installation.md)) | The exit plan, the transition period |

**The import exists**, for a Hubtask installation: a restore of the archive as a new workspace
(§10, UC-BAK-07, `test/integration/restore_foreign_test.go`). The export is the control plane's act
in a shared installation; a workspace serves itself through its own backups to its own targets
(UC-BAK-01 … 03, the same format, backup-restore.md §9) where the operator allows workspace targets
(`HUBTASK_BACKUP_TENANT_TARGETS`, backup-restore.md §2), and in a single-workspace installation its
owner is the operator.

**The owner's own way out** needs neither the operator nor a target: `POST
/backups:download-workspace` streams this archive, the export's own, as one ZIP file (members
stored, the archive's paths as their names) to the workspace's owner with a fresh proof, stored
nowhere on the way; once in 24 hours (`tenant.archive_downloaded_at`, left out of the archive),
within the export quota, audited as `tenant.exported` with `download` as its target, and a failed
transfer gives its window back (UC-BAK-07 check 7). The archive is read inside one snapshot on one
pool connection while the client reads, so a client that takes nothing for two minutes ends the
transfer (each write's deadline, renewed while it reads), and six hours end any. Unpacked onto a target, it restores as §10 says.

**The rule for what comes:** a new kind of workspace data — a type, a field, a link, a form, a
workflow, a page, a whiteboard, a record, a time entry, a goal — joins §6 in the step that builds
it, with its references and its order; configuration is data and is never on the exclusion list of
§9. The test of §9 already holds every table under row level security to one of the two.

**Not yet** — named gaps, each owned by a step of [the suite plan](../backlog/suite/README.md):

* An import from other tools' exports exists for an issue tracker's projects with their
  configuration, history and attachments ([UC-IMP-04](../usecases/importer/UC-IMP-04-move-over-from-an-issue-tracker.md))
  and for a wiki space's pages with their attachments ([UC-IMP-05](../usecases/importer/UC-IMP-05-move-a-wiki-space-into-a-hub.md)),
  from its XML export with their history and comments too ([UC-IMP-06](../usecases/importer/UC-IMP-06-move-a-wiki-space-with-its-history.md)),
  through the same archive records (backup-restore.md §9). Not yet: a tracker's screens.
