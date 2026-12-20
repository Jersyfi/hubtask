# Data Protection and EU Compliance Concept

Binding for all building blocks ([ADR-0018](../adr/ADR-0018-privacy-by-design.md)). Every data
category — table, class, purpose, retention, deletion path, recipients — is in the
[data catalogue](../privacy/data-catalog.md); the TOM description is [tom.md](../privacy/tom.md).

> **Not legal advice.** Legal bases, contracts and third-country transfers belong with a lawyer or a
> data protection officer. Open points are in §12.

---

## 1. Why this is an architecture topic

GDPR Art. 25 (**by design and by default**) is a requirement on the data model. Three properties
cannot be retrofitted without a data migration:

1. **Deletability** — every piece of personal data has a known deletion path across *all* storage locations (database, object storage, search index, events, job queue, audit, backups).
2. **Retention periods as data, not as code** — otherwise every change of period is a release.
3. **Data residency** — regionalising a grown system afterwards is a rebuild.

---

## 2. Roles under data protection law

| Mode of operation | Controller (Art. 4(7)) | Processor (Art. 28) | Consequence for the architecture |
|---|---|---|---|
| Self-hosting by a private person (the household exemption, Art. 2(2)(c), may apply) | The person | None | Full features, no telemetry, nothing flowing to the project |
| Self-hosting by a company, association, or public body | The operator | None (without third-party services) | Evidence: the data catalogue, deletion features, the audit, a TOM description |
| Managed operation (a hosted service) | The customer (tenant) | The provider | A DPA, a sub-processor list, data residency, acting on instructions, deletion at contract end |
| AI with a third-party provider | The operator or the customer | The AI provider, as a sub-processor | Opt-in, provider and region chosen, audited, default **off** |

**The project is never a controller** — it ships software. Hence **no telemetry, no phone-home**:
unconfigured, the application contacts nothing, not even for updates (PG-6).

---

## 3. Data categories and classification

Every field carries one of six classes (`shared.DataClass`, the only vocabulary); which field has
which is the [data catalogue](../privacy/data-catalog.md) (Art. 30).

| Class | Meaning | Effect in the system |
|---|---|---|
| `NON_PERSONAL` | Configuration, enum values, counters | No restriction |
| `PERSONAL_BASIC` | Name, email, avatar, locale, time zone | Export, deletion, anonymisation, never logged |
| `PERSONAL_CONTENT` | Titles, notes, comments, attachments, activity history | As above, plus: never in logs, metrics, audit `changes`, or error messages |
| `PERSONAL_TECHNICAL` | IP address, user agent, session and device characteristics | Stored truncated, short retention |
| `SPECIAL_CATEGORY_RISK` | The product collects no special category, but free text can contain health or similar data (Art. 9) — "reschedule MRI appointment, oncology" | Free text goes to no third party (AI provider, external search index) without explicit activation; operators are pointed at their impact assessment |
| `SECRET` | Passwords, tokens, keys | Only hashed or encrypted, never exported, never audited |

**Masking in the audit trail** is derived from the class by `audit.MaskingFor` ([audit.md](./audit.md)
§4, which also states the one exception, the actor's label).

---

## 4. Data subject rights as use cases

Data subject rights are use cases with an API, auditing and deadline monitoring in the **Privacy &
Compliance** context, not manual support processes.

| Right | Use case | Implementation |
|---|---|---|
| Access (Art. 15) | `CreateDataSubjectRequest(ACCESS)` | A job writes the person's data from *every* tenant they belong to as a Hubtask archive to a backup target, with media and metadata (purpose, recipients, deadline) |
| Rectification (Art. 16) | Ordinary write operations | Appears in the audit |
| Erasure (Art. 17) | `CreateDataSubjectRequest(ERASURE)` | **`ANONYMIZE`** (authorship remains as "former user", the tenant's content is kept) or **`FULL_DELETE`** (the person's own contributions too: entry, page and board comments, goal check-ins, portfolio updates, the drafts of pages they edited last and their replies under posts, each with its journal entry; a page or board comment or a post's reply others replied to loses its words and author and stays as a removed comment, so the replies keep their thread), chosen by the controller. Either mode deletes which posts the person has seen and confirmed, the reactions they gave (UC-DOC-18 check 6) and the hubs whose posts they follow (B-5). **A case that names no mode is carried out as `ANONYMIZE`** — it keeps what others depend on |
| Restriction (Art. 18) | `RestrictProcessing` | Account status `RESTRICTED`: readable, not processed, excluded from automation and AI |
| Portability (Art. 20) | `CreateDataSubjectRequest(PORTABILITY)` | JSON Lines + schema, not a PDF |
| Objection (Art. 21) | `WithdrawConsent`; a formal case as `CreateDataSubjectRequest(OBJECTION)` | Affects optional processing (AI, notification channels); the core features stay usable. Metering counts a workspace's totals and names nobody, so there is no person's share in it to object to |
| No automated individual decision-making (Art. 22) | — | AI results are only **suggestions** with provenance; automatic assignment has no legal effect, is overridable at any time and traceable in the audit |

**The case** is the `data_subject_request` table with a state machine
(`RECEIVED → IN_PROGRESS → COMPLETED | REJECTED`, and `IN_PROGRESS → BLOCKED → IN_PROGRESS |
REJECTED` for an erasure that cannot go on), the statutory deadline, an assignee, a reason on
rejection, the reason a case waits, and a deadline alert (`A-19`) — without one the right is missed
in practice. Rules:

* **The deadline is one calendar month from the day of receipt** (Art. 12(3); Reg. 1182/71 Art. 3):
  the day of receipt does not count, a month ending on a shorter month's last day is clamped, the
  deadline ends at the end of that day in the workspace's time zone, and it is never moved to the
  next working day, so the shown date is never later than the law's. Recording names the day of
  receipt; a case whose deadline has passed is recorded and shown overdue. A day of receipt is kept
  in `received_at`: the recording instant for a request received that day, the start of the day in
  the workspace's zone for one received earlier; the recording instant itself is the `dsr.recorded`
  entry's.
* **Moving a case to `IN_PROGRESS` starts the work**; the job completes the case. An erasure needs
  its mode and an export its target first; a case without them is refused at that step.
* **A case that cannot go on waits** (`BLOCKED`, shown as *waiting*). Only the job sets it, and
  only from `IN_PROGRESS`: when the erasure is refused because a rule or a switched-on integration
  acts as the person (`privacy.erasure_blocked_by_rule`, `privacy.erasure_blocked_by_integration`)
  or because the person is the workspace's only owner (`memberships.last_owner`), and when the queue
  gave up on it (`privacy.erasure_gave_up`, with the attempts made; an access or portability case's
  archive: `privacy.export_gave_up`). Nothing is erased; the case
  keeps the code, its counts and the moment (`refusal_code`, `refusal_params`, `refused_at`), the
  trail gets `dsr.blocked`, and the job is not retried. A waiting case counts as open: its deadline
  runs, it is listed, watched and may be extended. An owner starts it again on the same case
  (`DELETE_CONTAINER`), which clears the reason; an owner or administrator may reject it, which
  keeps the reason. It cannot be completed, and no client sets it. A waiting access or portability
  case is started again with `MANAGE_MEMBERS`, as it was started.
* **Permissions.** Recording, listing and refusing a case, and starting an export, need
  `MANAGE_MEMBERS`; starting an erasure needs `DELETE_CONTAINER` — it destroys work that belongs to
  the workspace as much as to the person.
* **`RESTRICTION` is a kind of request; `RESTRICTED` a state of an account**, which stands after the
  case closes. A restricted account still works; automatic processing stops, and
  `identity.AccountStatus.ProcessingAllowed` is the one predicate every such place asks.
  **Only an `ACTIVE` or `RESTRICTED` account is restricted or lifted**; an invited, disabled or
  anonymised one is refused (`privacy.restriction_status_refused`, 409, naming the status). The
  status is one column, and `RESTRICTED` may act and counts as a person: restricting an invitation
  or a disabled account would let it in, and lifting would make it active. An invited or disabled
  person's data is kept by an `ACCOUNT` legal hold instead ([data-retention.md](./data-retention.md)
  §4 item 1). An invitation restricted before this rule returns to `INVITED` when lifted, not
  `ACTIVE`, told by the unredeemed invitation it still holds; one restricted before its invitation
  mail went out holds none, and lifting makes it `ACTIVE`. An erasure ends an invitation nobody
  accepted: an account a hold keeps as an invitation is given no new one and cannot be accepted
  into one that may act. Restricting and lifting read the status they start from with the row
  locked, and ask whether a hold keeps the account only then.
* **The access copy is the archive filtered, and one section more.** It is the workspace's archive
  cut down to the rows that name the person (`subjectColumns` in
  `core/application/service/privacy/SubjectSource.go`), and it carries one file no workspace archive
  does: `kudos`, the kudos the person gave and received - who, on which entry, when - and none
  between two other people. Kudos stay out of every archive an administrator reads (UC-WRK-29
  check 6); the copy is the person's own, and one without them would answer Art. 15 short. No
  restore reads the section.
* **An erasure keeps a person's time and removes its words** (accepted.md B, 2026-10-30): their
  time records and weeks, capacities, absences and own cost rate stay under the account's
  identifier - the pseudonym once the account is anonymised or deleted - so the sums accounting,
  plans and costs read are kept, in both modes; the notes on their records and a rejection's reason
  on their weeks are cleared, and their running timer is removed. Nothing of the time is deleted.
* **A requester without an account is erased by address** (accepted.md B): a sender with no
  account here whose mail an account filed on their behalf is a `requester` record - address, name,
  first and last contact, the entries they wrote on - removed 24 months after the last contact
  (`REQUESTER`, [data-retention.md](./data-retention.md) §3). A case naming only an address erases
  the record and the address's mail receipts in both modes, and its jumble entries in a full
  deletion (the anonymisation keeps their text without the address); the entries filed for the
  person are the team's and stay, without the `From:` line the intake wrote above their notes and
  comments: it is removed through the ordinary edit and comment use cases, as the account that
  filed it (or, refused, the owner running the erasure), so the history, the devices and the trail
  follow; a comment holding nothing else is deleted. A page carrying the line - a copy of an
  entry's notes, say - loses it from its body, its draft and every version that opens with it,
  written directly since a version is history no use case edits; the body becomes the page's next
  version, so an editor holding the old one is refused, and its live document is erased so that
  the editor builds it again from the stripped body. Not closed: an editor open at that moment still
  holds the old document and can write it back, since nothing tells it the document was erased. A trashed page is stripped too; the Art. 15 copy carries no page, since only the
  line is the person's. `REQUESTER` expiry removes the line the same way, and a line nobody may
  edit any more is logged and left. A hold on the workspace keeps it
  all, recorded as kept, and the remainder erases it when the hold is released; no
  narrower hold reaches what an address sent. The same person's Art. 15 copy carries, beside
  the record and their jumble entries, the entries and comments whose `From:` line names the
  address exactly: their own mail, though an account filed it. Their mail receipts and
  satisfaction links are in no workspace archive (a 30-day log, a live credential), so the copy of
  an address carries them as sections of its own, as it does kudos: `mail_receipts` (the intake's
  log of mails from the address) and `rating_links` (each link's entry, life and answer - never its
  token). No restore reads either.
  The record's one other use is answering the person: a public reply on an entry filed for them is
  mailed to the address, one mail per address (UC-SVC-12); the queued job names the comment only,
  so an address erased while it waits is mailed nothing.
* **An installation-wide case is a loop, not a wider query**: one workspace at a time under its own
  tenant context, through the ordinary repositories; only the tenant identifiers from
  `subject_tenants()` cross the boundary ([multi-tenancy.md](./multi-tenancy.md) §2.1). It needs
  `admin:tenants` of whoever records and starts it; the job that carries it out acts for the started
  case and asks for no scope. In each workspace the person is found by their account there, read in
  that workspace's own transaction. It writes one archive, named by the case: a zip whose members
  are the per-workspace archives (backup-restore.md §9). Every workspace it touches gets its own
  audit entry. No repository method takes a
  tenant as an argument; a gate keeps that true.

### 4.1 Three decisions of 2026-09-30

**Decided** (milestone PH;
[`UC-PRV-01`](../usecases/privacy/UC-PRV-01-answer-a-data-subject-request-in-time.md),
[`UC-PRV-03`](../usecases/privacy/UC-PRV-03-erase-a-person-on-request.md),
[`UC-PRV-05`](../usecases/privacy/UC-PRV-05-withdraw-consent-to-optional-processing.md)); the
extension, the legal hold's reach, what a restriction keeps the kept data out of and the AI position
are built.

* **A deadline is extended once (Art. 12(3)).** An open case before its original deadline may be
  extended once, to at most three months after receipt, naming the reason (`COMPLEXITY` or
  `NUMBER_OF_REQUESTS`) and the date the person was informed, without which it is refused. Hubtask
  records that the controller told the person; it does not write to them. The watch and the register
  read the extended date, both dates stay visible, and the extension is audited
  (`dsr.extended`, with the reason and both dates, never the notes); an installation-wide case is
  extended by the operator and recorded in every workspace it touches.
  * **The bound is a calendar period in the workspace's own zone** (Reg. 1182/71 Art. 3(2)(c)):
    the day of receipt plus three months, or that month's last day where it has no such day —
    received 30 November, the last day is 28 February (29 in a leap year), never 2 March. The new
    deadline is later than the current one. Both inputs are days: the new deadline is the last
    second of the named day in the workspace's zone, and the informed day lies between the day of
    receipt and today there. A zone this installation cannot load counts as UTC; a zone changed
    since receipt counts as it is today. Receipt is `received_at` as recorded.
  * **Every workspace records it in its own trail.** In the extension's own transaction, one job
    per workspace the person's address is a member of (the case's own excepted) is queued; each
    writes `dsr.extended` there, naming the operator, in the same transaction that completes the
    job — so a retried run stores one entry. Active, suspended and pending-deletion workspaces all
    get theirs, a deleted one none; a case without an address names nobody elsewhere and queues
    nothing.
* **A legal hold wins over an erasure, exactly as far as it reaches (Art. 17(3)(e), Art. 18).** The
  erasure runs for everything no hold covers; what a hold covers is kept and *restricted* — out of
  automation and AI, but still in backups, the workspace export and the person's own Art. 15 copy,
  since restriction allows storage (Art. 18(2)) and a move must not lose what the hold keeps — and
  the case closes as partly completed, naming what was kept, under which hold and why (Art. 12(4)).
  Releasing the hold seeds the recorded remainder's erasure. An `ACCOUNT` hold covers the account
  and everything the person contributed to the workspace; it stops their erasure and deletion, not
  their sign-in: the account keeps its password and passkeys.
  * **What acts as the person.** A full deletion is refused while a workspace rule runs as them
    (`privacy.erasure_blocked_by_rule`) and while a switched-on inventory connector or forge hook
    runs as them, or an agent of theirs is not retired (`privacy.erasure_blocked_by_integration`,
    with how many of each): none of these has a foreign key that would refuse it, and each would
    fail on every run afterwards. They are handed over or switched off first; an agent is handed
    over or retired, since a drafted or suspended one can be put live again on its owner's behalf.
    What is switched off - a connector or hook switched off, an agent retired - is moved to the
    workspace's oldest owner grant held by somebody else (`run_as`, `owner_id`), stays off, and the
    erasure's `dsr.erased` entry counts what moved and names the new owner; with nobody to take it
    the deletion is refused the same way. Foreign keys over `(tenant_id, run_as)` and
    `(tenant_id, owner_id)` (migrations 0376 and 0377) refuse any deletion that would leave one
    naming nobody.
  * **What each step keeps.** A row on an entry is kept when a hold covers the entry: the workspace,
    its hub or collection, the entry or one above it, or the account that created it - so the
    person's comments (in a full deletion), their assignments and the entries they created under it.
    An `ACCOUNT` hold keeps that account's own rows: the entries it created with their fields, its
    comments, its attached files, the account. The intake, matched by address, is kept only by a
    hold on the workspace. Credentials, notifications, unattached uploads and what AI drafted for the
    person alone (a rule drafted from their sentence, entries proposed from their pasted text, the
    answer to their question, the words a job still holds) go in every case, as do the arrangements
    in their name alone - the dashboard digests mailed to them, the dashboards only they see, the
    approval delegations by and to them: no hold reaches them. So do the connections that act for
    the person on another server: their file store connections and the pending file store and
    calendar authorisations. An account that ends - anonymised or deleted - also loses every other
    way in: the second factor, the recovery codes, the earlier passwords, the provider links and the
    passkeys go, the open sessions and the app grants are revoked, and `dsr.erased` counts each. An
    account a hold keeps keeps those, so the person still signs in. Several holds over one row: the
    oldest names it. One function decides it, and the erasure and its preview both call it.
  * **The account.** Only a hold on the person or on the workspace keeps the account itself - as it
    is, `RESTRICTED`, signing in, without a pseudonym. An invited or disabled account stays in its
    status - it neither signs in nor counts because of the hold - and its processing is restricted
    through the kept record, as an anonymised one's is. Under any other hold it is anonymised and
    pseudonymised exactly as without one, and the kept rows stay attributed to the former user; a
    full deletion that kept a row anonymises the account instead of removing it, and the rest
    removes it. Such a kept account's restriction cannot be lifted while the case keeps it.
  * **The record.** A partly completed case is `COMPLETED` and carries, per hold, what was kept
    (`erasure_kept`: counts, never content) and the legal basis, Art. 17(3)(e). The rows are written
    in the erasure's own transaction, under the case's row lock and the shared hold lock that every
    deletion takes before reading the holds; placing and lifting a hold take it exclusively. The
    `dsr.erased` entry is written in that transaction too, before the case is completed, so no case
    is completed without it; its `media` counts the files marked for removal, whose bytes go after
    the commit.
  * **The rest.** Lifting a hold queues, in its own transaction, one job per case it kept part of;
    the job runs the same erasure against the holds in force, records what moved and writes
    `dsr.remainder_erased`. It is not stopped by the restriction its own erasure set. A full
    deletion whose kept person has come to run a rule, or whom a switched-on integration has come to
    act as, waits, saying so, without a retry; so does a rest whose person has become the
    workspace's only owner. The retention pass seeds every remainder nothing seeded - a release by
    an older binary, a restore that changed the holds. A kept entry moved out of its hold's reach
    goes with the next run of the rest, not at the move.
  * **Out of automation and AI.** What a hold keeps is restricted, and so is its person: the account
    kept `RESTRICTED`, the invited or disabled account kept in its status, or - under a narrower
    hold - the anonymised account whose case still has a part not erased, with all of that former user's contributions until the last kept part is
    erased. No rule runs as or about such a person and none puts them on an entry
    ([automation.md](./automation.md) §2.0); the AI exclusion keeps out what they wrote and what is
    assigned to them, whatever the workspace's AI position and however many work there
    ([ai-first.md](./ai-first.md) §2). Backups, the workspace export and the person's own copy keep
    it - no export is filtered.
* **AI: the workspace decides whether a person may keep their own content out.** Consent to AI
  processing stays the workspace's ([ADR-0072](../adr/ADR-0072-ai-at-the-installation-level.md));
  beside it the workspace takes one of two positions:
  * **Each person may keep their content out** (the default): what they authored goes into no
    prompt, their name becomes a neutral placeholder, and AI actions are not offered to them. The
    switch appears only where the workspace has AI on and more than one person.
  * **AI is part of the work for everybody**: on a basis not resting on each person's agreement
    (employment contract, works agreement, legal obligation) the workspace switches the opt-out off
    and must name that basis. People see the basis and whom to ask instead of a switch; a recorded
    withdrawal stops taking effect, and they are told so once. A formal Art. 21 objection stays
    possible as a data subject request.

  The installation and a plan may lock this **only towards the person** — never at *AI for
  everybody*, because only the controller can name a legal basis ([P-07](../vision/principles.md#p-07-the-stricter-level-wins-and-says-who-decided),
  [P-14](../vision/principles.md#p-14-ai-is-optional-and-nobody-consents-in-anothers-place)).
  Administrators see who objected in the consent register, and nowhere else.
  * **The key and the position.** `ai.person_opt_out` is the third key of the instance level's
    `ai` area: `OFFERED` with or without a lock, `NOT_OFFERED` refused there
    (`ai.opt_out_workspace_only`). The workspace's position, its basis (`EMPLOYMENT_CONTRACT`,
    `WORKS_AGREEMENT`, `LEGAL_OBLIGATION`), whom to ask and since when live in its archived
    settings; a `NOT_OFFERED` stored before a lock was placed does not stand.
  * **The objection is the consent record.** *Keep my content out of AI* records a withdrawal of
    `ai_processing`; switching it off records the person agreeing again (`dsr.consent_given`), their
    own act only. The newest record decides. Alone in a workspace, or with AI off, nothing is shown
    and a withdrawal keeps nothing out.
  * **What "authored" means.** The entries a person created (title and notes), their comments,
    what they captured into the jumble or mailed into it and the words they asked a template with.
    A jumble entry an account submitted - a capture, an API call, a tool, a rule - records that
    account (`jumble_entry.created_by`); one from a mail or a webhook records none and is theirs by
    its sender address alone, as before. Structure the
    workspace named - collections, labels, columns - is the workspace's. How the exclusion is
    applied is [ai-first.md](./ai-first.md) §2.
  * **Nothing names who objected.** A question whose material is entirely kept out is answered as
    one with nothing to work with; a mixed one goes ahead with what remains and says nothing about
    who was left out. The person themselves is offered no AI action.
  * **Told once.** When the position becomes `NOT_OFFERED`, each person whose withdrawal stood sees
    a notice on their next visit, until they acknowledge it on the server
    (`ai_objection_notice`); a second switch tells them again. In the web app rather than by mail,
    so that an account without an address is told as surely as one with.

---

## 5. Deletion concept and storage limitation

Every storage location of every data category is in the [data catalogue](../privacy/data-catalog.md)
with its retention and deletion path, verified by PG-2 and PG-7 against overlooked derived data
(risk R-09). The rules the catalogue does not state:

| Storage location | Rule |
|---|---|
| Primary tables | A cascading `DELETE` or an anonymising `UPDATE` |
| Search index (`tsvector`, optionally pgvector/external) | With the row, or by a reindex |
| `outbox_event` | Event payloads hold only references and `NON_PERSONAL` fields |
| `automation_rule` | Its `name` is the only free text. Deleting a rule is soft, so its runs stay accountable; `rule_run` bounds how long they are kept |
| `job` (an inbound webhook's payload) | An `INBOUND_WEBHOOK` body travels in the queue row as `payload`, bounded well below the request limit; it reaches no log, metric, trace, audit entry or job resource, and the queue's retention removes it |
| `rule_occurrence` | Goes with the rule or the entry, whichever goes first; holds no content and no person; not restored from an archive |
| `retention_rule` | Holds no content; not in a backup archive ([backup-restore.md](./backup-restore.md) §8.4). An entry's announcement (its `work_item_retention` row) goes with the entry |
| `retention_cursor` | Where each read of the retention sweep stopped: a phase, a kind or a rule, a moment and an entry's identifier - no content. Goes with the tenant and with its rule; not in a backup archive |
| `audit_log` | **Not** individually deletable, so it holds no content ([audit.md](./audit.md) §4); an erasure is answered by a pseudonym ([audit.md](./audit.md) §6) |
| `change_log` | Each record mirrors its row as it then was. A deletion removes the entity's earlier records in the same transaction and writes a tombstone without content, so a device behind the cursor pulls only the deletion; a comment taken back does the same and keeps only the record without its words. An edit keeps the earlier records for the log's period ([offline-sync.md](./offline-sync.md) §7) |
| Operational logs | Without content and without clear-text identifiers |
| AI providers | A zero-retention agreement is a selection criterion; otherwise the provider is not approved ([ai-providers.md](../privacy/ai-providers.md)) |

**Backups: 35 days.** The operator's system backups and the PITR window are kept 35 days (thirty a
privacy policy can state, plus five so a monthly cycle cannot overrun it). A deletion reaches the
backups when the period has elapsed; data subjects are told. The storage enforces it: the cluster's
`retentionPolicy` ([`k8s/templates/cnpg-cluster.yaml`](../../k8s/templates/cnpg-cluster.yaml)) and
the backup bucket's Object Lock retention are both 35 days. Three rules follow:

* The system backup plan keeps **no** monthly or yearly generation.
* A point-in-time restore places the legal holds of the rewound period again — read from the end
  of the WAL archive, or, where that is unusable, from the newest workspace archive that includes
  the audit trail — then carries out its data subject erasures again, from the end of the WAL
  archive, before traffic is admitted; a hold released in that period stays in force until its
  owner releases it again
  ([backup-restore.md](./backup-restore.md) §7, §8.5).
* Where the system backup is a `pg_dump` ([backup-restore.md §8.6](./backup-restore.md#86-the-minimal-path-a-dump-and-what-it-does-not-give)),
  the operator's own rotation must keep 35 days.

It does **not** bind a tenant's own archive backups. With the 30-day tenant grace period, a deleted
workspace is gone from everything the operator holds within 65 days of the request, unless a legal
hold stands:

* **A hold stops a workspace's deletion.** While any hold in the workspace is in force, a deletion
  request is refused, and a workspace already pending deletion stays pending until the last hold is
  lifted ([multi-tenancy.md](./multi-tenancy.md) §5).
* **A hold stops a destructive restore.** `REPLACE_TENANT` is refused while a hold is in force; one
  that runs keeps the workspace's own hold records rather than the archive's, so no hold is dropped
  or revived ([backup-restore.md](./backup-restore.md) §8.2).

Both refusals name the workspace as a whole, never which hold stands (P-01). A workspace pending
deletion takes no new hold, since its people are shut out and none could lift it; one that has a
hold anyway - from before this rule, or an older binary during an update - stays pending, its grace
job coming back daily, and leaves that state through the operator's *Cancel deletion*.

**Media reconciliation** runs per tenant, seeded by an upload's staging and rescheduling itself
([multi-tenancy.md](./multi-tenancy.md) §2.1). One pass:

1. **Recount and mark**, batch by batch: the pass walks the workspace's files in ascending id,
   a fixed number at a time (`RecountBatch`), and each batch is one transaction that locks its
   rows in that order, recounts their references (the counter can drift) and marks what nothing
   points at among them. A placement waits for one batch at most, never for the pass. Every
   claim and release of a file goes through one helper (`mediarepo`: `ClaimInOrder`, `Replace`,
   `Release`); in a transaction it holds them until just before the commit and then takes all of
   them, from every use case the transaction joins, in ascending id order. A savepoint takes its
   own in that order before it is released, so the order holds per transaction and per savepoint:
   a transaction whose savepoint and own work both claim takes two ordered groups and can meet a
   deadlock, which the database ends by refusing one transaction, no file lost. No code that runs
   under a savepoint claims a file today; no test holds that, because what a savepoint runs is
   chosen at run time (a timer's or an alert's handler). An import run's end alone releases its one
   file at once, since it marks the file next. `test/architecture/media_claims_test.go` holds that
   nothing else in `core/` claims or moves a count, that nothing outside `core/` but the media
   repository calls the repository's claim and release or runs the statements that do, and which
   statements write a file's count: besides the media repository's, a backup import's row
   (`ImportMediaObject`), written with the archive's count. The budget (`TestMediaPassAtScale`, `make capacity`):
   one batch holds its rows at most 1 s, so no placement waits longer, well under the API's lock
   wait of 15 s; a whole pass over 100,000 files and 10,000 pages, every kind of source among them,
   takes at most 10 s, a sixth of the job's deadline; it takes about 5 s. The pass has no resume
   point: a workspace whose walk does not end within the job's deadline of 60 s never reaches the
   take, as the single recount before the batches never did either - at the measured pace, a
   workspace of some 1.3 million files. Each source is asked per file through an index, an intake
   entry's files and a page's image cover by reading them once per statement (migrations 0478 to
   0480). Every placement claims its object in the
   transaction that writes the reference, refuses a marked one and clears the stamp, so a recount
   beside it cannot mark it, in this batch or a later one; a person's *Delete* of a file anything names is refused. Every read
   path refuses a marked object. A marked object something still names comes back in its batch, before the recount, if
   it was marked after the moment every server counts boards, pages and templates - the first
   `media.references_counted` record of the second release in the instance journal, which each
   release's first recount writes. One marked before it may be a person's *Delete* and stays
   marked; the pass logs how many such objects the workspace has when it first sees them and
   whenever that number changes. An object one of the workspace's pictures
   names is held by the database itself: whatever an update writes, it keeps a count of at least
   its pictures, no stamp and no mark (migration 0449), so a release that does not count those
   pictures cannot take one.
2. **Remove the bytes** of marked objects nothing names, outside any transaction
   ([observability-reliability.md](./observability-reliability.md) §8); an object whose bytes will
   not go keeps its row for the next pass.
3. **Drop the rows still marked and write the deletion journal entry and the tombstone for each
   that went**, in one transaction, so a restore never brings back a file decided gone
   ([backup-restore.md](./backup-restore.md) §7). A failure here is counted as failed; the next
   pass takes the same rows.

What names an object is one list of thirteen sources: an entry's attachment and cover, an intake
entry's attachments, a person's picture, a desk's logo, the workspace's pictures, a board's, a
template's, a page's and an inventory object's files, an earlier version of a file, an import's
file while its run waits or runs, and a page's image cover. The recount, the take, the revival, a
*Delete* and an erasure's own file removal ask all thirteen (`test/architecture/media_reference_sources_test.go`);
an erasure keeps the person's own picture out of the list, because it clears it. An erasure asks
twice: once to decide, and again once every placement holding one of its files has committed,
marking what goes before its bytes, so a file placed in between keeps its row and its bytes. Each
marked file is then asked once more under its row's lock before its bytes go, and again before its
row goes; a file a pass revived in between keeps both, and only a row that went is journalled.
Setting a page's image cover places its file on the page as attaching a picture does (the page
holds it and claims it), so a cover never names a file marked for deletion and a revival never
brings one back; the cover stays a source for the covers set before.

Graces ([deployment.md](./deployment.md)): a confirmed object is an orphan only after pointing at
nothing for `HUBTASK_MEDIA_UNREFERENCED_GRACE` (1 hour, never zero; the recount stamps when a row
reached zero and clears it when a reference appears); an unconfirmed staged upload is abandoned after
`HUBTASK_MEDIA_STAGING_GRACE` (1 day); a marked object's bytes wait `HUBTASK_MEDIA_ORPHAN_GRACE`
(1 hour), so an operator can recover a mistaken removal.

**The retention engine** — rules as data, scoped to the workspace, a hub or a collection, with
bounds per data kind — is [data-retention.md](./data-retention.md); its defaults (§3 there) are the
shortest defensible periods (Art. 25(2)).

---

## 6. Data residency and third-country transfers

| Aspect | Implementation |
|---|---|
| Standard operation | All data in **one** region; the model forces no distribution. Self-hosting is data-local by construction |
| Provider operation | Planned, not built: the region as a tenant property, the shard routing of [multi-tenancy.md](./multi-tenancy.md) §2 leading to regional cells (an EU-only cell) |
| Outbound connections | Enumerated and each individually switchable ([data-catalog.md](../privacy/data-catalog.md) §6); **no** hidden one |
| AI providers | Opt-in per tenant, default off; a local model (Ollama) is recommended for privacy-sensitive installations; with a third-party provider, provider, region, model and purpose are audited |
| Third countries (Art. 44 ff.) | A provider declared `THIRD_COUNTRY` is refused at configuration unless the operator set `HUBTASK_AI_ALLOW_THIRD_COUNTRY_TRANSFER=true`. Adequacy, standard contractual clauses and the transfer impact assessment are the operator's ([ai-providers.md](../privacy/ai-providers.md)) |
| Webhook targets | An egress allowlist is mandatory in provider operation; target hosts are audited per tenant |

---

## 7. Other EU legal acts with architectural relevance

| Legal act | Relevance | Architectural provision |
|---|---|---|
| **NIS2** (Dir. 2022/2555) | Regulated operators must demonstrate security measures and reporting paths | Audit trail, access review, MFA enforcement, gate reports, the incident process ([security.md](./security.md) §14) |
| **Cyber Resilience Act** (Reg. 2024/2847; reporting since 2026-09-11, fully from 2027-12-11) | The project is no manufacturer: Apache-2.0, not monetised, donations buy nothing ([ADR-0080](../adr/ADR-0080-hubtask-is-apache-2-0.md)); it acts as an open-source steward would. A provider selling Hubtask or a distribution of it is a manufacturer itself | Coordinated disclosure, the Art. 14 reporting runbook and what the project supplies to a manufacturer ([security.md](./security.md) §14.1–§14.4); an SBOM per release, signed artefacts, a published support period, secure-by-default settings |
| **EU AI Act** (Reg. 2024/1689) | Supporting suggestions, not a high-risk system; Art. 50 transparency applies where an AI talks to a person directly | AI output marked as a suggestion with provenance, model and provider disclosed, the feature switchable, no automated decision with legal effect, no AI deciding about people, AI use audited ([ai-first.md](./ai-first.md) §2.1) |
| **eIDAS / ePrivacy** | Cookies and tracking concern the frontend | Bearer tokens, not tracking cookies; no client sets a non-essential cookie without consent |
| **Data Act** (Reg. 2023/2854) | Switching and portability for data processing services | A complete tenant export in a documented format ([tenant-export.md](./tenant-export.md)), importers, no lock-in formats |
| **European Accessibility Act** | Concerns the frontend | WCAG 2.2 AA ([`design-system.md` §10](../design/design-system.md#10-accessibility)). The operator's accessibility statement is a legal link on the screens before sign-in, set among the installation's defaults; the health report names a multi-tenant installation without one. The project's own is under *About Hubtask* |

---

## 8. Technical and organisational measures (Art. 32)

The TOM description every operator needs is [`docs/privacy/tom.md`](../privacy/tom.md), derived
from [security.md](./security.md).

**Breach notification (Art. 33/34):** the audit trail and access logs evidence the affected
tenants, data categories and period within 72 hours
([`RB-GDPR-33`](../privacy/RB-GDPR-33-personal-data-breach.md), [tom.md](../privacy/tom.md) §8).

---

## 9. Privacy by default — the concrete settings

| Setting | Default |
|---|---|
| AI processing | Off |
| A person's objection to AI for their own content | Offered; a workspace may withdraw the offer only on a named legal basis (§4.1) |
| External search index | Off (PostgreSQL full text is data-local) |
| Telemetry / usage statistics sent to the project | Does not exist |
| Metering (usage figures for billing) | Off; when enabled, aggregates only, no content. The daily counts are recorded always — the AI budget's because a limit needs them, entries, storage and people as numbers that name nobody; switching metering on is what offers them for billing ([multi-tenancy.md](./multi-tenancy.md) §4.3) |
| Public sharing links | Off, expiring, revocable, not indexable |
| Avatar retrieval from third-party services (Gravatar and similar) | Off (it leaks IP addresses to third parties) |
| An image library for page covers (UC-DOC-16 check 5) | Off (`knowledge.cover_images`); when a workspace chooses one, the search words and the chosen picture's identifier leave the installation from the server, never from the reader's browser, and are not kept; the picture becomes an upload of the page with its maker's name |
| A document server (UC-MED-06) | None; when a workspace's administration enters one, the file's bytes, its name and size, and the identifiers of its creator and of the person editing go to that server under a token for one person and one file, two hours long, never stored; a save comes back as a new version of the file, who saved it kept with it |
| Full IP addresses in logs | No, truncated |
| Email notifications containing task content | Title and link only, no full text; switchable |
| Chat room notifications (UC-INT-12) | Title and link only, never a note or a comment; only where an administrator subscribed the room |
| Code from a forge (UC-INT-13) | Inbound only: a commit's subject, a branch's name, a pull request's title, address and the forge's account name are kept on the entry; a description and a full message are read for keys and not kept; nothing is sent to the forge |
| Files in a store (UC-INT-14) | A file's address and name are kept on the entry and erased with it; the file stays in its store and is never fetched; the person who linked it is a subject of the access export |
| A calendar push (UC-INT-16) | The person's own feed written into their own calendar at Microsoft or Google: each dated entry's title, moment and link leave to the provider the person chose, nothing else; the provider account's address and the sealed grant are kept until they disconnect, never archived nor in the access export, which the person reads on *Your settings → Calendars* |
| A file store connection (UC-INT-17) | The person's own sign-in to their own Nextcloud or Microsoft's OneDrive and SharePoint: the store's address and the person's login there, and the sealed app password or refresh token, kept until they disconnect, never archived nor in the access export, which the person reads on *Your settings → File stores*; folder names pass through to the person's screen and are not kept, a picked file's name and address become a file link (UC-INT-14) |
| A Matrix bot (UC-INT-18) | A hub's Matrix account in one room: the homeserver, the room, the account's name and its sealed token, kept until it is removed, not archived; what the room says is read and let go, a captured title becomes an entry; an answer leaves to the room with an entry's status, title and link, never its notes |
| A Slack, Teams or Mattermost bot (UC-INT-19) | A hub's app in one channel: the channel's identifier, the bot's own identifier on its platform and the app's sealed credentials, kept until it is removed, not archived; what a delivery says is read and let go, a captured title becomes an entry; an answer leaves to the platform with an entry's status, title and link, never its notes |
| Visibility of profile data to other tenant members | Minimal (display name, avatar) |
| Retention | The shortest defensible periods (§5) |

---

## 10. Integration into development and CI

A task assesses the personal data it creates (class, legal basis, retention, deletion
path, recipients); it is done with the catalogue entry and the audit declaration. **Gates**, all in
`test/privacy/`:

| ID | Check |
|---|---|
| PG-1 | Every field with personal content has a classification; unclassified fields fail the build |
| PG-2 | Deletion test: after erasure of a person, **no** storage location (database, object storage, search index, outbox, rule runs, deliveries) still holds personal data — apart from the permitted audit metadata |
| PG-3 | Export completeness test: the access export contains every field classified as personal (catalogue reconciled against the export schema) |
| PG-4 | `PERSONAL_CONTENT` does not appear in logs, metrics, traces, audit `changes`, or error responses |
| PG-5 | The retention job deletes after expiry and logs it; periods outside the bounds are rejected |
| PG-6 | With no configuration, **no** outbound connection occurs |
| PG-7 | The data catalogue is consistent with the schema (every table/column with personal content is recorded) — a generated reconciliation |
| PG-8 | Third-country AI without explicit confirmation is refused |

PG-1, -3, -4, -5, -6 and -8 run in `make gate-privacy` (in `make verify` and every pull request; no
database). PG-2 (the real erasure) and PG-7 need a migrated database and run in
`make gate-privacy-full` — every pull request's data job and the nightly on arm64.
`make gate-selftest` proves each goes red against a deliberate violation; without a container
runtime the PG-2 and PG-7 probes report skipped, not passed. **PG-6 reads the source**, not the
network: every outbound call must name a target that arrived as configuration or as data
([ADR-0015](../adr/ADR-0015-security-baseline.md)).

---

## 11. Deliberately not included

| Not included | Reason |
|---|---|
| End-to-end encryption | Incompatible with search, automation, and AI ([security.md](./security.md) §15) |
| Finished legal documents (privacy policy, DPA) | A lawyer's work; the project supplies template skeletons and the technical details |
| Certifications | Organisational; the architecture creates the evidence |
| Automatic determination of the legal basis | The controller's assessment, not the software's |

---

## 12. Open points

| # | Point | Needed by |
|---|---|---|
| P-1 | Legal review of the data catalogue, the DPA template, and the privacy policy for a hosted service | Before commercial operation |
| P-2 | Data protection impact assessment (Art. 35) for a hosted service — whether it is required and how far it goes | Before `1.0.0` |
| P-7 | Whether a data protection officer must be appointed for a hosted service | Before commercial operation |
