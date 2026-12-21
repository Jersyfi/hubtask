# Open items — the contract

The contract of the concept [Open items](../README.md): each new or changed operation with its
`api/openapi.yaml` excerpt, the right it needs and where it is authorised, its gate, its problem
codes with their words in every locale the repository ships, the events it emits, the other doors,
the sync kinds and realtime messages with what an older peer does with each, and at the end the
compatibility list. Names and numbers come from the ledger, [`README.md`](./README.md). What the
ledger lacks or states otherwise is listed under "For the ledger" at the end.

Everything here was read on `main` at `05ba18b48`. Line numbers of `api/openapi.yaml` are that
commit's. Nothing was run.

## How to read this file

- Sections are numbered by stage (ledger C-2).
- **Every change is an addition** (ledger §3): a new operation, an optional field, an enum value, a
  query parameter, a feature key, a description. Nothing is renamed or removed. The compatibility
  list at the end proves it item by item.
- **Right** names the permission and the token scope the application layer asks (rule 2). Doors
  decide nothing.
- **Gate** names what must hold before the operation runs beyond its right: a step-up, a module
  option, a feature key, a mode. "None" means none beyond the right.
- **Locales.** The repository ships two, `locales/en.json` and `locales/de.json`. Every new problem
  code and every changed sentence below has both. The words are proposed here; the builder may
  shorten them in the step and writes the final words into both files.
- **Problem answers** follow `presentation/rest/Problem.go:55`: a validation refusal is `422`, a
  conflict `409`, a refusal of a right `403`.

---

## 1. Stage 1 — Supply chain and CI

No operation, field or code changes.

- **#1762.** A deferrable request whose bearer was refused moments before is refused in front of
  authentication by the same `503` with the remaining `Retry-After` that `TenantShedding` writes
  today (`analysis-s178.md` D-1.1). An interactive request of the same bearer is never refused by it
  (`presentation/rest/LoadShed.go:20-25`). The answer's shape does not change.
- **#1957.** Nothing changes in this concept: a bearer that fails authentication keeps the bucket
  of its own fingerprint (`presentation/rest/RateLimit.go:225-228`). Whether to add a bucket of
  failed bearers per address is the owner's point 37 (`security-performance.md` §1). If the owner
  chooses it, its refusal is the existing rate limit's `429` with `Retry-After`.
- **#1825.** The view query writes a phrase's backslashes doubled and refuses to write a line longer
  than its bound (`analysis-s178.md` D-1.5). The query syntax a client sends is unchanged; a query
  that read back wrongly reads back right.

---

## 2. Stage 2 — Files, erasure and privacy

### 2.1 A case that waits: `BLOCKED` and `refusal` (#1615)

**Operations touched.** `listDataSubjectRequests` (`GET /privacy/requests`, `api/openapi.yaml:
17523-17558`), `updateDataSubjectRequest` (`PATCH /privacy/requests/{requestId}`, `:17592-17626`),
`extendDataSubjectRequest` (`:17628-`), and every answer that carries `DataSubjectRequest`.

```yaml
    DataSubjectRequestStatus:
      type: string
      description: >
        `BLOCKED` is a case the job could not carry on: it waits with its `refusal` until an owner
        starts it again or it is rejected. It counts as open. Only the server moves a case into it;
        a client that names it is refused with `privacy.transition_refused`.
      enum: [RECEIVED, IN_PROGRESS, BLOCKED, COMPLETED, REJECTED]

    DataSubjectRequest:
      properties:
        # ... every existing property unchanged
        refusal:
          type: [object, "null"]
          description: >
            Why the case waits: present while the case is BLOCKED, and kept on a case rejected
            while it waited; absent otherwise. Starting the case again clears it. A message code
            and its parameters, which a client words; never a name or content.
          required: [code, params, at]
          properties:
            code:
              type: string
              description: >
                `privacy.erasure_blocked_by_rule`, `privacy.erasure_blocked_by_integration`,
                `memberships.last_owner`, `privacy.erasure_gave_up` or `privacy.export_gave_up`. A
                client words a code it does not know by the generic problem wording.
            params:
              type: object
              additionalProperties: { type: string, pattern: "^[0-9]+$" }
              description: >
                The code's parameters, as a problem carries them: each a count written as a
                string.
            at:
              type: string
              format: date-time
              description: When the case began to wait.
```

The shape is the one of `data.md` §2.2 and `application.md` §2.2: counts are integers in the
domain and in the database (`refusal_params` holds whole numbers) and strings on the wire, as every
problem parameter is (rule 8; `core/application/service/privacy/Erasure.go:156`, `:223`).

`updateDataSubjectRequest`'s description, today "The state machine is `RECEIVED → IN_PROGRESS →
COMPLETED | REJECTED`", gains the two moves of UC-PRV-01 check 3 as released: in progress to
waiting, by the job only, and waiting to in progress (*Start again*) or rejected. The sentence is
rewritten, not appended to (`docs/README.md`, "What a change removes").
`listDataSubjectRequests`' description says that a waiting case is open and listed by default.

**Right** (rule 2; `core/application/service/privacy/Requests.go`, unchanged in kind):
- list and read the reason: `MANAGE_MEMBERS`, token scope `privacy:read` (`:273-276`);
- *Start again* on an erasure: `DELETE_CONTAINER`, token scope `privacy:manage` (`:382-398`), as
  starting it the first time;
- reject a waiting case: `MANAGE_MEMBERS`, `privacy:manage`;
- an auditor reads `dsr.blocked` in the trail and holds neither permission.

**Gate.** None new. A case of `INSTALLATION` scope still needs `admin:tenants`
(`Requests.go:404-406`).

**Problem codes.**

- `privacy.erasure_gave_up` (new), parameter `attempts`: a case's `refusal`, set at the dead
  letter. Not an HTTP answer.
- `privacy.export_gave_up` (new), parameter `attempts`: the same for an access or portability
  case. Not an HTTP answer.
- `privacy.erasure_blocked_by_rule`, parameter `rules`: the job's refusal, now kept on the case.
  Not an HTTP answer.
- `privacy.erasure_blocked_by_integration`, parameters `connectors`, `hooks`, `agents`: the same,
  and the remainder's refusal. Not an HTTP answer.
- `memberships.last_owner`, no parameter: the same. Not an HTTP answer.
- `privacy.transition_refused`, parameters `from`, `to`: `status=BLOCKED` sent by a client, and a
  move from `BLOCKED` that an older pod meets. Answered with the status it has today.

Words of the new code:
- en: `"privacy.erasure_gave_up": "The erasure failed {attempts} times and was stopped. An owner can
  start it again."`
- de: `"privacy.erasure_gave_up": "Die Löschung ist {attempts}-mal fehlgeschlagen und wurde
  angehalten. Ein Eigentümer kann sie erneut starten."`

The existing codes keep their words (`locales/en.json:1806-1807`, `:1346`, `:1818`;
`de.json:2595-2596`, `:811`, `:2443`). Their status for `privacy.transition_refused` was not read;
it is the one the code returns today.

**Events** (ledger §4.3). Audit entries, in the workspace's trail, codes and counts only (rule 10):
- `dsr.blocked` (new), severity `WARNING`, written by the job in the transaction that blocks the
  case, with the code and the counts as `audit.Open` changes;
- `dsr.started` again on *Start again* (`docs/audit/event-matrix.md:541` says "Every time");
- `dsr.erased` gains seven counts (#1545, §2.4 below).
No domain event and no installation event.

**Other doors.**
- *MCP.* The tools come from the descriptors. `ListDataSubjectRequests`' `status` enum
  (`Requests.go:741-745`) and `UpdateDataSubjectRequest`'s (`:816-819`) gain `BLOCKED`; the second
  keeps it for the reason its comment gives for `RECEIVED`: a refusal by name rather than a generic
  validation code.
- *hubctl.* The generated client carries the new enum value and field. An older `hubctl` meets an
  unknown enum value in a list; the web app and `hubctl` ship in the same release.
- *The background worker.* The privacy job blocks the case on the three refusals and returns
  `queue.Result{Refusal}`, so the queue neither retries nor dead-letters it. Any other error retries
  as today; at the dead letter, the queue's clean-up (`queue.Releaser`, `core/port/queue/Port.go:
  843-862`) blocks the case with `privacy.erasure_gave_up`.
- *The server's command line, automation.* Nothing.

**An older client.** It reads `BLOCKED` as a string it has no word for and does not offer *Start
again*. It ignores `refusal`. **An older server** in a rolling update never writes `BLOCKED`; it
leaves a waiting case out of its list and its overdue count, and refuses a move from it with
`privacy.transition_refused` (point 43).

### 2.2 `replaceCases` (#1515, after owner's point 12)

```yaml
  /admin/tenants/{tenantId}:replace-cases:
    parameters:
      - $ref: "#/components/parameters/AdminTenantId"
    post:
      tags: [admin]
      operationId: replaceCases
      x-hubtask-rest: generated
      summary: Write again the data subject cases of a rewound period
      description: >
        After a point-in-time recovery of the installation, once the legal holds of the rewound
        period are placed again and before the erasures are carried out again, the operator writes
        again the data subject cases this workspace received or moved after the recovery point,
        each as it stood at the end of the archive. A case the recovered workspace lacks is written
        with its own identifier, state, deadline and extension; a case it holds in an earlier state
        is moved to the later one; a completed restriction restricts its account again. A case the
        workspace contradicts, or could not have lost, is answered `CASE_MISMATCH` and left alone.
        Each case written writes `dsr.case_replaced` into the workspace's trail. A second run
        changes nothing. Demands `admin:tenants` and a fresh step-up, as `reapplyErasures` does.
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: "#/components/schemas/CaseReplaceRequest"
      responses:
        "200":
          description: What happened to each case
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/CaseReplaceResult"
        "4XX":
          $ref: "#/components/responses/Problem"

    CaseReplaceRequest:
      type: object
      description: >
        The data subject cases of this workspace that the rewind took or set back, as the cluster
        recovered to the end of the WAL archive holds them.
      required: [recovery_point, cases]
      properties:
        recovery_point:
          type: string
          format: date-time
          description: The moment the installation was recovered to.
        cases:
          type: array
          minItems: 1
          maxItems: 1000
          items:
            type: object
            required: [id, kind, status, scope, received_at, due_at]
            properties:
              id: { type: string, format: uuid }
              kind: { $ref: "#/components/schemas/DataSubjectRequestKind" }
              status: { $ref: "#/components/schemas/DataSubjectRequestStatus" }
              scope: { $ref: "#/components/schemas/DataSubjectRequestScope" }
              erasure_mode: { $ref: "#/components/schemas/ErasureMode" }
              subject_account_id: { type: [string, "null"], format: uuid }
              subject_email: { type: [string, "null"] }
              received_at: { type: string, format: date-time }
              due_at: { type: string, format: date-time }
              completed_at: { type: [string, "null"], format: date-time }
              handled_by: { type: [string, "null"], format: uuid }
              rejection_reason: { type: [string, "null"] }
              notes: { type: [string, "null"] }
              original_due_at: { type: [string, "null"], format: date-time }
              extension_reason: { $ref: "#/components/schemas/DataSubjectRequestExtensionReason" }
              informed_on: { type: [string, "null"], format: date }
              refusal:
                type: [object, "null"]
                description: As `DataSubjectRequest.refusal`, for a case that waited.

    CaseReplaceResult:
      type: object
      required: [cases]
      properties:
        cases:
          type: array
          items:
            type: object
            required: [id, outcome]
            properties:
              id: { type: string, format: uuid }
              outcome:
                type: string
                enum: [REPLACED, ALREADY_PRESENT, ADVANCED, RESTRICTION_REAPPLIED, SUBJECT_ABSENT,
                  CASE_MISMATCH]
                description: >
                  REPLACED when the recovered workspace lacked the case and it was written;
                  ALREADY_PRESENT when it holds the case in the same state; ADVANCED when it held
                  it in an earlier state and it was moved on; RESTRICTION_REAPPLIED when a completed
                  restriction restricted its account again; SUBJECT_ABSENT when the case names an
                  account the recovered workspace does not have - the case is written, nothing is
                  restricted; CASE_MISMATCH when the case contradicts what the workspace holds or
                  could not have been lost, `code` saying why.
              code:
                type: [string, "null"]
                description: The message code behind CASE_MISMATCH.
```

The outcomes are the ledger's (§3.2). `SUBJECT_ABSENT`'s meaning follows `reapplyErasures`'
(`api/openapi.yaml:32955-32980`); the analysis does not define it for a case that is not an erasure.
The item schema is inline, because the ledger names only the two schemas.

**Right.** `admin:tenants`, asked in `ReplaceCases` in the application layer, as `ReapplyErasures`
does (`core/application/service/privacy/ReapplyErasures.go:36`, `:356`). The operator acts in the
workspace's transaction (rule 3).

**Gate.** A fresh step-up, as `reapplyErasures` demands (decided 2026-12-20). It is meant to run
while traffic is closed (`backup-restore.md` §8.5); nothing enforces that, as for
`reapplyErasures`.

**Problem codes.**
- `privacy.erasure_record_mismatch` (existing, `locales/en.json:1811`) behind `CASE_MISMATCH`. Its
  words ("This case does not match what the recovered workspace holds, or could not have been lost
  by the recovery. It was left alone.") fit any case.
- A malformed case record: `privacy.erasure_record_invalid` (`en.json:1810`) says "An erasure case
  needs ...", which is false for another kind. The ledger names no code; see "For the ledger".

**Events.** `dsr.case_replaced` (new audit entry, ledger §4.3), one per case written, target the
case, code and identifiers only. A re-applied restriction writes the restriction's own entry as
the restriction does today (its action name was not read).

**Other doors.**
- *hubctl:* `hubctl admin tenant replace-cases <workspace> --recovery-point <time> --from-cluster
  <dsn>` (ledger §3.1), in `cmd/hubctl/ErasureReapply.go`'s shape: it reads the temporary cluster
  and calls the operation in batches of 1000. It also prints each workspace requested for deletion,
  or gone, after the point, from the two clusters' `tenant` tables; that report is the command's,
  not the operation's (`analysis-s2.md` §2.3 step 3).
- *MCP:* a descriptor in `ReapplyErasures`' shape. Whether the MCP server offers `admin:tenants`
  operations as tools was not traced.
- *Worker:* an `IN_PROGRESS` access or portability case is queued again (dedupe `dsr:<id>`).

**An older client or server.** A new operation; an older `hubctl` does not know it, an older
server answers `404` for the route.

### 2.3 Files that are claimed (#2030) — built with the file fix

Built on `main` by the file fix (#2035, merged 2026-12-20). No operation, field or code was added.
A placement of a file marked for deletion is refused with the existing `media.not_found`; a copy,
a board or a template that would place one names the file in the error's fields, and an image
cover answers it at `/cover/key`. Deleting by hand a file anything shows is refused with the
existing `media.still_referenced`, whose words were changed in both locales to name no holder:
- en: `"media.still_referenced": "Something in this workspace still shows or holds this file, so
  it is not deleted. It is removed once nothing shows or holds it any more."`
- de: `"media.still_referenced": "Etwas in diesem Arbeitsbereich zeigt oder enthält diese Datei
  noch, darum wird sie nicht gelöscht. Sie wird entfernt, sobald nichts sie mehr zeigt oder
  enthält."`

The words this section planned (an entry, a board or a page) are not built: a template, an
inventory object and a page's image cover hold files too. An atomic bulk whose claim is refused at
its commit answers 200 with the refusal on each operation, a shape the contract already has. One
instance-journal action is new, `media.references_counted`, with its words
`app.instance.action.media_references_counted`. The erasure keeps a file a kept entry or a
colleague's version holds; `dsr.erased` counts what was removed, as before.

### 2.4 The erasure's sign-in step (#1545)

No operation changes. The `dsr.erased` audit entry gains seven counts (ledger §4.3): second
factors, recovery codes, earlier passwords, provider links, sessions, app grants, and the
connections to other services: file store connections with their pending authorisations, and
pending calendar authorisations (`data.md` §2.3). Their keys are the builder's and
are added to the ledger in the step.

### 2.5 Pictures (#1903, #1904)

**Operation.** `confirmMediaUpload` (`api/openapi.yaml:24439-`) for the usages `AVATAR`, `DESK_LOGO`
and `WORKSPACE_LOGO`. Its description gains two sentences: a picture wider or higher than the
bound, or larger in pixels, is refused with `media.picture_too_large`; a picture whose size cannot
be read is refused as not a picture. The size is read once, at the confirmation, and never on a
download.

**Problem codes.**

- `media.picture_too_large` (new), parameters `max_side`, `max_pixels`: `422`.
- `media.avatar_not_an_image`, `media.logo_not_an_image` and
  `media.workspace_logo_not_an_image` (`core/domain/model/media/Object.go:277-304`), no parameter:
  `422`, now also for video and audio, and for a picture whose size the server cannot read. The
  bound fails closed: a size not read is never taken for a small one.

Words of the new code:
- en: `"media.picture_too_large": "A picture may be at most {max_side} pixels wide and high, and at
  most {max_pixels} pixels in all."`
- de: `"media.picture_too_large": "Ein Bild darf höchstens {max_side} Pixel breit und hoch sein und
  insgesamt höchstens {max_pixels} Pixel haben."`

The bound is 10,000 a side and 50 million pixels (point 44). **Right:** the upload's own, unchanged.
**Gate:** none. **Events:** none. **Doors:** every door that confirms an upload answers the same
code; the web app words it through `renderProblem`. **An older client** words an unknown code by
the generic problem wording.

### 2.6 The board's own copy of an office file (#1963, after owner's point 13)

`WhiteboardMediaPlacement.placed_media_id` (`api/openapi.yaml:47325-47331`) keeps its shape; its
description widens:

```yaml
        placed_media_id:
          type: string
          format: uuid
          readOnly: true
          description: >
            The file the board now holds: the upload named, or the board's own copy of an office
            file that a template of the workspace keeps or that the caller may only read. Objects
            put on the board name this one.
```

`attachWhiteboardMedia`'s description (`:27731-27736`) says the same. **Right:** `WRITE_ITEMS` on
the board's hub, unchanged; whether the caller may write the file's other holders is asked in
`AttachWhiteboardMedia` (rule 2). **An older client** keeps naming the original; its objects draw
it while the placer may read it elsewhere (`analysis-s2.md` §2.5). A full workspace refuses the
copy with the storage ceiling's existing code.

**Pages have the same gap and get the same rule.** `AttachPageMedia` admits a file the placer did
not upload when they read any page that holds it (`core/application/service/knowledge/
Media.go:83-91`), and `WopiHost.mayWrite` answers yes when the person writes any holding page
(`core/application/service/media/Wopi.go:418-450`). Where the placer may not write any holder of
an office file, the page receives its own copy. `attachPageMedia` (`api/openapi.yaml:26494-26522`)
answers `PageMediaAttachment`, which today echoes the `media_id` sent (`:47269-47273`); it gains
one optional, read-only member, as the board's placement has:

```yaml
    PageMediaAttachment:
      properties:
        # ... media_id unchanged
        placed_media_id:
          type: string
          format: uuid
          readOnly: true
          description: >
            The file the page now holds: the upload named, or the page's own copy of an office file
            the caller may only read. The page's body names this one.
```

The operation's description gains the same sentence. **An older client** ignores the member and
writes the original into the body; its readers then read the original only where they may read it
elsewhere, as for the board.

**The edit right is asked where the file was opened.** `startMediaEditing`
(`POST /media/{mediaId}:edit`, `api/openapi.yaml:24549-24570`) gains one optional query parameter:

```yaml
      parameters:
        - $ref: "#/components/parameters/MediaId"
        - name: holder
          in: query
          required: false
          description: >
            Where the person opened the file: `item:<id>`, `whiteboard:<id>` or `page:<id>`. Given,
            the right to change the file is asked at that holder alone, which must hold the file;
            absent, only at the place the file was first put, and the file opens read only where
            that place is not known.
          schema: { type: string, pattern: "^(item|whiteboard|page):[0-9a-f-]{36}$" }
```

**Right.** The write right at the named holder, asked in `WopiHost.mayWrite` (rule 2); the editing
token's grant records the holder, so a save asks there again. A holder that does not hold the file
is refused with the existing `media.edit_forbidden`. **An older server** ignores the query
parameter, because the door is delegated and reads none (`x-hubtask-rest: delegated`), and asks at
any holder as today. **An older client** sends none: the right is asked only at the place the file
was first put (`application.md` §2.6), so a file it opens from another place opens read only, until
the client is updated; the web app is updated at its next load after the release.

### 2.7 Documents only

#1956, #1959 and #1882 change no contract. #1962 changes nothing unless point 15 chooses to clear.

---

## 3. Stage 3 — The audit trail, the managed database, restore and the recovery doors

### 3.1 `hubtask workspace grant-owner` (#1616, after owner's point 16)

No route and no descriptor (ledger §3.1), in the shape of `RecoverWorkspace` and `IssueResetLink`.

**The command.**

```text
hubtask workspace grant-owner --workspace <short name> --email <address>
hubtask workspace grant-owner --workspace <short name> --sign-in <name>
```

`--sign-in` serves a member without an address (`analysis-s3.md` §2.4); UC-INS-03's new check 6
names only `--email`.

**Right.** The machine's system scope: an `ActorSystem` with `admin:tenants` for one workspace,
label `machine`, as `RecoverWorkspace` (`core/application/service/admin/RecoverWorkspace.go`). The
use case `GrantOwnerFromMachine` decides in the application layer, in the workspace's transaction,
after `Owners.LockOwners`: refused while an owner who counts exists.

**Gate.** Multi and single mode alike. Only an existing active member of that workspace.

**Problem codes and the command's words.**

- `admin.workspace_has_owner` (new), no parameter.
  - en: "This workspace still has an owner, so none is named from the machine. Nothing was
    changed."
  - de: "Dieser Arbeitsbereich hat noch einen Eigentümer, darum wird vom Rechner aus keiner
    benannt. Nichts wurde geändert."
- `admin.owner_cannot_act` (new), no parameter.
  - en: "Only an active member of the workspace can become its owner; this account is not one."
  - de: "Eigentümer kann nur ein aktives Mitglied des Arbeitsbereichs werden; dieses Konto ist
    keines."
- `admin.operator_unknown_account` (existing, `en.json:573`, `de.json:2182`), no parameter.
  - en: "There is no such account on this installation."
  - de: "Auf dieser Installation gibt es kein solches Konto."
- `cli.workspace_owner_granted` (new), parameters `workspace`, `account`.
  - en: "{workspace} has an owner again: the account {account}, recorded in its trail and the
    installation's journal as done from the machine."
  - de: "{workspace} hat wieder einen Eigentümer: das Konto {account}, in seinem Protokoll und im
    Journal der Installation als vom Rechner aus erledigt festgehalten."

`{account}` is the account's identifier, never its address. `admin.operator_unknown_account` says
"on this installation" where the account is looked for in one workspace; whether its words fit is
read at the step (ledger §8). `cli.workspace_usage` (`en.json:587`, `de.json:2196`) is extended:
- en: `"Usage: hubtask workspace resume --workspace <short name> | hubtask workspace cancel-deletion
  --workspace <short name> | hubtask workspace grant-owner --workspace <short name> --email
  <address> | --sign-in <name>"`
- de: `"Aufruf: hubtask workspace resume --workspace <Kurzname> | hubtask workspace cancel-deletion
  --workspace <Kurzname> | hubtask workspace grant-owner --workspace <Kurzname> --email <Adresse> |
  --sign-in <Name>"`

**Events.**
- `membership.granted` in the workspace's trail, actor `SYSTEM`, label `machine` (ledger §4.3).
- `instance.owner_granted` in the instance journal, with account and workspace identifiers, never
  the address.
- `de.hubtask.installation.workspace.owner_changed.v1` in multi mode (`Recorder.OwnersChanged`).

**Other doors.** None: no REST route, no MCP tool, no `hubctl` command.

### 3.2 `de.hubtask.installation.workspace.restored.v1` (#1583)

A new installation event, `api/events/installation/de.hubtask.installation.workspace.restored.v1.
json`, in the shape of `created.v1` (`api/events/installation/de.hubtask.installation.workspace.
created.v1.json`): the same envelope and the same `data.workspace` (`id`, `external_reference`,
`status`, `plan`, `version`). What differs:

```json
{
  "$id": "(created.v1's base address)/de.hubtask.installation.workspace.restored.v1.json",
  "title": "de.hubtask.installation.workspace.restored.v1",
  "description": "(the text below)",
  "properties": {
    "type": { "type": "string", "enum": ["de.hubtask.installation.workspace.restored.v1"] }
  }
}
```

The description: "A workspace's content was restored in place from an archive. An installation
event: it is pushed to the installation's subscriptions and read from `GET /admin/events`, never
offered to a workspace. Identifiers and states only, never content. The workspace keeps its address
and state, and its version rises. Fields may be added; removing or reinterpreting one requires a .v2
delivered alongside .v1 for at least two minor releases."

The type joins `core/domain/event/Installation.go:17-33` and `installationTypes`;
`test/contract/installation_events_test.go` holds the list to the files.

**When.** One per restore that wrote the workspace's row in place (`MERGE`, `REPLACE_TENANT`, a
`SELECTIVE` that took the row), written in the restore's closing transaction through
`platform.Recorder.RecordOnce` with the restore's identifier as the key. A restore into a new
workspace writes the existing `created.v1`. Single mode writes neither (`Recorder.On`). A
whole-installation restore writes none (concept §4.3, "Leaves out"; `multi-tenancy.md` §4.3).

**An older receiver** meets a CloudEvent type it does not know; the schemas say types may be added.
A receiver that keeps the event with the highest version keeps the restored state, because the
version only rises (`db/queries/BackupImport.sql`, `data.md` §3.6).

### 3.3 Other stage 3 items

- **#1534, #1513.** No contract change. The leader's audit pass records `audit.trail_removed` per
  workspace on every database (ledger §4.3); a month moved out of the default writes an instance
  journal record whose name is the builder's (ledger §4.3, §8).
- **#1902.** `account.address_notices_acknowledged` is written every time
  (`docs/audit/event-matrix.md:38`). No contract change.
- **#1134.** `IdentityProvider.offered_workspaces` (`api/openapi.yaml:31235`) stays: it is the
  computed count. Only the stored column goes (`data.md` §3.1).
- **#1396, #1507, #1407.** Words of use cases and of the web app; no contract change.

---

## 4. Stage 4 — The copy on the device and the offline queue

### 4.1 Three sync kinds (#1810)

**Operation.** `syncPush` (`POST /sync:push`, `api/openapi.yaml:10945-`). `SyncMutation.kind`
(`:45550-45558`) gains three values; its description gains one paragraph:

```yaml
        kind:
          type: string
          enum: [ITEM_CREATE, ITEM_PATCH, ITEM_DELETE, SET_ADD, SET_REMOVE, MOVE, COMMENT_ADD,
            REMINDER_CREATE, REMINDER_PATCH, REMINDER_DELETE,
            RECURRENCE_CREATE, RECURRENCE_PATCH, RECURRENCE_DELETE,
            TEMPLATE_APPLY,
            CONTAINER_CREATE, CONTAINER_PATCH, CONTAINER_DELETE,
            LABEL_CREATE, LABEL_PATCH, LABEL_DELETE,
            BUCKET_CREATE, BUCKET_PATCH, BUCKET_DELETE,
            ENTITY_UPSERT, ENTITY_PATCH, ENTITY_DELETE,
            PAGE_MOVE, WHITEBOARD_MOVE, CONTAINER_REORDER]
          description: |
            # ... the existing paragraphs unchanged, then:
            `PAGE_MOVE`, `WHITEBOARD_MOVE` and `CONTAINER_REORDER` name their subject by
            `entity_id` and carry the online move's body as `payload`: a page's `parent_id` and
            `after_id`, a board's `parent_page_id` and `after_id`, a hub's or collection's
            `before_container_id`. The latest move wins on the place's own clock; a move older
            than the place's is answered MERGED with the subject as it stands. A move the online
            use case refuses is REJECTED with its code. Moving a collection to another hub has no
            kind: it stays online. A server answers these kinds where
            `Capabilities.features.offline_moves` is true.
```

`SyncMutationResult.server_state` (`:45651`) gains a description:

```yaml
        server_state:
          type: [object, "null"]
          additionalProperties: true
          description: >
            The subject as the server holds it, on APPLIED and MERGED, and on a move's REJECTED
            where the caller still reads the subject, so the device's copy returns to where it
            stands.
```

**Payloads**, as the online inputs name them (read in the descriptors):

- `PAGE_MOVE`: `entity_id` the page; `payload` `{ parent_id?, after_id? }`; the online use case
  `MovePage` (`core/application/service/knowledge/Pages.go:737-850`).
- `WHITEBOARD_MOVE`: `entity_id` the board; `payload` `{ parent_page_id?, after_id? }`;
  `MoveWhiteboard` (`core/application/service/whiteboard/Place.go:105-`).
- `CONTAINER_REORDER`: `entity_id` the hub or collection; `payload` `{ before_container_id? }`;
  `ReorderContainer` (`core/application/service/work/ReorderContainer.go:38-`).

A payload field outside these is `sync.field_unknown`, as `Move.go:44-51` refuses one.

**Right** (rule 2). The online use case's, asked as the pushing person under the device's reading
(`appshared.ContextWithReadings`): `WRITE_ITEMS` for a page or a board, `STRUCTURE` for a reorder.
Every `server_state` of a move, on `MERGED` and on `REJECTED`, is the output of `GetPage`,
`GetWhiteboard` or `GetContainer` invoked through the catalogue as the pushing person, which
authorises the read, as the entry's `MOVE` reads `GetWorkItem` first
(`core/application/service/sync/Move.go:52-62`).

**Gate.** The feature key below, on the client's side. The server applies the kinds whenever it
knows them.

**Problem codes.** All existing, answered as `REJECTED` with the online code: `pages.parent_cycle`
(`en.json:12278`) and the other online move refusals, `sync.field_unknown` (`en.json:1952`), and
`sync.kind_unknown` from an older server. A missing target is never `sync.gone`, which would delete
the subject on the device (`analysis-s4.md` §2.2).

**Events.** The online use cases write their audit entries and domain events as today. The change
record of each online move is recorded with its field (`parent_id`, a reorder `order_key`), so the
clock is stamped; the wire record stays the whole-object `UPSERT` an older client applies.

**An older client** never sends the kinds. **An older server** never answers the feature key, so a
new client does not queue a move and says today's sentence (`app.nav.move_offline`). In a rolling
update a push that reaches an older pod after a newer one answered the key gets `REJECTED`
`sync.kind_unknown` per mutation (`core/application/service/sync/PushChanges.go:247-250`); the
device lists it as refused. A "held" state for that window is not built (concept §4.4, "Leaves
out").

### 4.2 `Capabilities.features.offline_moves` (#1810)

The keys are open (`additionalProperties: { type: boolean }`, `api/openapi.yaml:46196-46252`). The
description of `features` gains one sentence beside `sign_in_rules` and `search_filter`, the two
that describe a version (`:46219-46223`):

```yaml
            `offline_moves`, a property of this version as well, says that `POST /sync:push` applies
            `PAGE_MOVE`, `WHITEBOARD_MOVE` and `CONTAINER_REORDER`; a client queues an offline move
            only where it is true.
```

### 4.3 The stale timer stop (#1794)

No contract change. A queued stop of `time_timer` whose moment lies before the running timer's
start, or that finds none running, is answered `MERGED` and changes nothing; online stops are
unchanged. The client unmarks its prediction on `MERGED` as for any other kind.

### 4.4 Words of an existing code

`sync.capture_lost` is raised by the sync engine (`packages/sync-engine/src/SyncEngine.ts:974`) and
has no words in either locale today (P-37). Its first words:
- en: `"sync.capture_lost": "The captured file is no longer on this device, so it cannot be
  uploaded. Capture it again."`
- de: `"sync.capture_lost": "Die aufgenommene Datei ist nicht mehr auf diesem Gerät und kann nicht
  hochgeladen werden. Nimm sie noch einmal auf."`

`sync.needs_connection` (`en.json:1910`, `de.json:2527`) is now also the answer to an offline
change of an entry the copy does not hold (#1894); its words fit and stay.

### 4.5 The device's store and the realtime connection

No wire change in this stage: the device's filing is the client's (`data.md` §4.2). The kept live
documents and their collection `live_state` are built at the end of stage 5 (`build.md` §5e) and
add no wire of their own: a kept state states its document's generation when it opens, as Part 1
of the page-restore proposal's opening does (`page-restore.md` §3.5), and waits with that part.

---

## 5. Stage 5 — Live documents and the sync engine

### 5.1 `idempotency.key_reused` for another account's key (#2011)

No contract change. A request whose `Idempotency-Key` another account of the workspace reserved is
refused with the existing `idempotency.key_reused` (`409`), never answered with the other account's
stored answer. Its words fit (`en.json:656`, `de.json:1459`). Every operation that takes the
`IdempotencyKey` parameter (`api/openapi.yaml:28296-`) is touched; none changes shape.

`idempotency.in_progress` (`en.json:657`, `de.json:1460`) is unchanged on the server; the web app's
import passes it with its own words (#2016, `clients.md` §5).

### 5.2 `openRealtimeDocument` and the realtime messages (#1950, #1958, #1972)

The connection stays `hubtask.v1` (`presentation/realtime/Handler.go:26`). Both sides ignore a
message type they do not speak: the server (`presentation/realtime/Protocol.go:62-66`) and the
client (`packages/editor/src/live.ts:349-351`). The server's own types start at 100
(`Protocol.go:19-26`: 100 compact, 101 compaction due). Every change below is therefore an
addition inside `hubtask.v1`, and no version is raised.

**The description** of `openRealtimeDocument` (`api/openapi.yaml:24822-24871`) gains one paragraph
after its second; no parameter changes:

```yaml
        Beyond the editors' protocol the server speaks a message of its own, `102`, a
        variable-length unsigned integer naming it, then the last place handed out: it goes to
        every connection after the snapshot, the log and the catch-up, and marks the end of the
        hand-out. The server owns each connection's awareness client identifiers, at most 32 a
        connection: it stamps `account` on every awareness state, and keeps `writes` only from a
        connection that may write, capped at the scene version it saves.
```

With Part 1 of the page-restore proposal (the concept's point 73) the description also names the
offered subprotocols, the messages `103` to `106` and the closes `4409` and `4403` with their
reason, and with Part 2 the erasure count `103` and the reason append; how a restore reaches the
open writers is `page-restore.md` §3.5, §4 and §12.4.

**The messages** (ledger §4.4):

- `102 HANDED_OUT` (#1950). Payload: one varuint, the last place handed out. From the server to
  every connection. *An older client* ignores it; a reader behaves as today. *An older server*
  never sends it; a reader's hand-out has no end, as today.
- `103` to `106`, the close `4409` and the reason `4403` gains are the page-restore proposal's
  (`page-restore.md` §3.5, §12.4).

**Awareness** (#1972, #1987), relayed unchanged in framing:
- the relay keeps an owner table per document, at most 32 client identifiers per connection;
- it stamps `account` on every state and deletes `writes` from a connection that may not write;
  `writes` is capped at the scene version the server saves (point 39);
- clients add `restore.version`, the version brought back (#1987).

An older client reads the stamped states as it reads them today. An older server relays byte for
byte. In a rolling update a bus message from an older process passes unstamped
(`analysis-s5.md` §2.A, P4).

**Writing in parts** (#1958). A writer answers the server's vector in parts, each an ordinary update
under the 1 MiB bound (`core/domain/model/realtime/Document.go:57`). An older server stores parts
as it stores updates (`Handler.go:427`). A single change past the bound is refused by the close
`1008` with `realtime.update_too_large`, as today (`Handler.go:567-568`), and a new client stops
reconnecting on it. How the merge library (`yjs` `^13.6.33`, `packages/editor/package.json:37`)
can cut a difference into parts is tried: the package is installed; `encodeStateAsUpdate` filters
the structs by the target vector and writes the whole delete set into every part
(`stages/s5.md` P-S5-5). It is tried before it is built (build.md §5, the editor's step), with
the design for each outcome:
- *The library encodes the difference for one writer's identifier at a time* (a target vector that
  names every other identifier at its current clock): each part is one identifier's changes, and a
  part over the bound falls to the next outcome.
- *It cannot cut one identifier's changes*: the client sends the person's unsent updates as it
  recorded them, one by one, instead of merging them first (`live.ts:154-155` merges them today).
  Each recorded update was under the bound when it was made; one that was not is the single change
  past the bound above.

**The page's body save and the board's scene save** (#1819). `PageChange.live_generation`,
`WhiteboardChange.live_generation`, the value `client_build` of the existing extension
`x-hubtask-rest-request` that `updatePage` and `updateWhiteboard` declare, and the saves' `409` are
Part 1 of the page-restore proposal (`page-restore.md` §3.4 and "For the ledger"); Part 2 adds the
parameter `erasures` to the `409`. No feature key guards them: the client sends the member only
after the server's `103`, which comes only once every server runs that release (§3.5, §3.7).

**Right** (rule 2). The relay's `writes` follows `c.writable`, the service's answer at
`Documents.Open`.

**Problem codes.** Existing: `realtime.update_too_large` (`en.json:16856`, `de.json:16856`) and
`realtime.awareness_invalid` (`en.json:16843`, `de.json:16843`) for a malformed awareness update.
Their words fit. Part 1's new code `realtime.generation_moved` has its words in `page-restore.md`
§6.

**Events.** None new. The restore's audit entry stays the restore's.

**Other doors.** With Part 1 of the page-restore proposal, `restorePageVersion` (REST,
`api/openapi.yaml:25653-`), its MCP tool and `hubctl page version-restore`, a discard through any
door, an archive restore and an erasure each reach the live document (`page-restore.md` §3.6). A
script's `PATCH /pages/{id}` of a body starts no generation there, and that it does not reach an
open live document stays a `finding` (build.md §5 step 16).

### 5.3 `ReferenceTarget.unavailable_reason` (#1964)

`ReferenceTarget` (`api/openapi.yaml:35665-35702`) has no such member today; it is new and optional
(D-07):

```yaml
        unavailable_reason:
          type: string
          enum: [TRASHED]
          description: >
            Present where `available` is false and the reader may read the place the object was
            trashed from: it is in the trash. Absent for an object the reader may not see or that is
            not there.
```

`resolveReferences`' description (`:20199-20210`) gains one sentence saying the same.

**Right.** READ on the trashed place by `trashEntryPath`'s rules, and a restricted page's admission,
asked in `ResolveReferences` (rule 2). A reader who may not see the object keeps today's answer
(UC-PLN-01 check 4).

**Gate.** None. **Codes.** None. **Events.** None. **Doors.** `hubctl link resolve`
(`x-hubtask-cli: "link resolve"`) and the MCP tool carry the member. **An older client** ignores it
and says "Not available to you". **An older server** omits it.

### 5.4 `WhiteboardVersion.before_restore_of` and `WhiteboardVersionName` (#1965)

```yaml
    WhiteboardVersion:
      properties:
        # ... every existing property unchanged
        before_restore_of:
          type: [integer, "null"]
          minimum: 1
          readOnly: true
          description: >
            The version brought back right after this one was kept; null for every other version. A
            marked version is never folded into and never thinned.

    WhiteboardVersionName:
      type: object
      description: >
        PageVersionName's name, and the marker of a version kept before a restore. Without the
        mark, an absent name takes the name away, as before the mark existed.
      properties:
        name: { type: string, maxLength: 120, description: "Empty takes the name away." }
        before_restore_of:
          type: integer
          minimum: 1
          description: The version of the same board brought back right after this one was kept.
```

`nameWhiteboardVersion` (`api/openapi.yaml:27808-27835`) takes `WhiteboardVersionName` in place of
`PageVersionName` as its request body. `PageVersionName` is unchanged and still the body of the
page's naming. The body change is additive for a caller: every body valid before is valid now and
means what it meant (a body without `name` takes the name away; only one with the marker and no
`name` leaves it, which no earlier body could send). The
answer stays `PageVersionNamed`; the marker is read through `listWhiteboardVersions` and
`readWhiteboardVersion`, which answer `WhiteboardVersion`. The database stores `0` for "none"
(`data.md` §5.3); the answer gives `null`.

**Right.** `WRITE_ITEMS` on the hub, in `NameWhiteboardVersion`, unchanged. A `before_restore_of`
that names no version of the same board is refused with the operation's existing not-found code
(D-08).

**Doors.** `hubctl whiteboard version-name` (`x-hubtask-cli`) is generated from the body; whether
the generated command carries the new member was not checked (D-08's open item).

**Gate.** `Capabilities.features.whiteboard_restore_marker`, one key that says this server takes
`before_restore_of`. A new client sends the member only where the key is true (api-guidelines.md
§1 item 4); elsewhere it names the kept version as today.

**An older client** names the kept version as today; the name still blocks the fold. **An older
server** refuses the member: the generated door decodes with `DisallowUnknownFields`
(`presentation/rest/ContainerController.go:36-45`, `Doors.gen.go:518`), and every use case refuses
an undeclared input with `422 usecase.field_unknown` (`core/application/usecase/Input.go:284-300`).
It never announces the key, so a new client does not send the member to it. In a rolling update a
request that reaches an old pod after a new pod answered the key gets that `422`; the client then
names the kept version as today, so the old pod's retention cannot thin it either.

### 5.5 `GET /containers?expand=viewer` (#1974)

`listContainers` (`api/openapi.yaml:21214-21235`) gains the shared `Expand` parameter
(`:28283-28295`) and the house mechanism that turns its words into the use case's inputs,
`x-hubtask-rest-expand` (`tools/doors/rest.go:110-111`; `listWorkItems` uses it at
`api/openapi.yaml:21871`). A word the door does not name is refused by name, as the shared
parameter's description says. Each hub row gains an optional member:

```yaml
  /containers:
    get:
      operationId: listContainers
      x-hubtask-rest: generated
      x-hubtask-rest-expand: { viewer: expand_viewer }
      description: >
        # ... the existing text, then:
        `expand=viewer` answers, on each hub row, the caller's view of that hub: their role there,
        the modules they see on and how many pages there they own whose verification ran out. Rows
        of collections carry none.
      parameters:
        # ... the five existing parameters unchanged
        - $ref: "#/components/parameters/Expand"

    Container:
      properties:
        # ... every existing property unchanged
        viewer:
          type: object
          description: >
            Only with `expand=viewer`, and only on a hub: the caller's view of the hub.
          required: [role, modules_on, pages_to_review]
          properties:
            role:
              anyOf: [{ $ref: "#/components/schemas/MembershipRole" }, { type: "null" }]
              description: >
                The caller's role at the hub as the access service decides it; null where the
                caller reads it without a role of their own there.
            modules_on:
              type: array
              items: { $ref: "#/components/schemas/Module" }
            pages_to_review:
              type: integer
              minimum: 0
              description: >
                Pages of the hub the caller owns whose verification ran out; 0 without the Wiki.
```

The ledger calls it the "hub row" (§3.2); the rows are `Container` (`api/openapi.yaml:38757-`). The
shape of `role` was not fixed by the analysis.

**Right.** The hub list's own: the caller sees only hubs they may read. Role and modules come from
the existing authoriser and module service; the count from one grouped read (`data.md` §5.4), in
the application layer (rule 2).

**Gate.** None. **Codes.** None new. **Events.** None.

**Doors.** `hubctl container ls` (`x-hubtask-cli`) gains the generated parameter; its columns
(`x-hubtask-cli-columns`) are unchanged.

The use case `ListContainers` declares the boolean input `expand_viewer`.

**An older client** does not ask and reads per hub as today. **An older server** does not declare
the parameter: its generated door passes on only the query parameters it lists for the operation
(`presentation/rest/Doors.gen.go:379`, `listContainers` lists `cursor`, `include_archived`,
`parent_id`, `size`, `type`), so `expand` is dropped, not refused (read, not run), and the answer
comes without `viewer`. A new client falls back to the reads per hub when the member is absent. No
feature key is needed, because nothing is refused.

### 5.6 Other stage 5 items

#2009, #2010, #2016, #1873, #1980, #2015, #2021, #2028, #1987, #1991, #2006 and #2017 are client
changes; #2006's retry uses the existing `version_conflict`. No contract change.

---

## 6. Stage 6 — The design system, accessibility, the phone, messages and the tour

### 6.1 `SavedView.position` (#1811)

```yaml
    SavedView:
      properties:
        # ... every existing property unchanged
        position:
          type: [integer, "null"]
          minimum: 1
          maximum: 1000
          description: >
            Where the view stands among the shared views of its place in the view bar, lowest first;
            null for a view never moved, which stands after the placed ones by creation.

    SavedViewUpdate:
      properties:
        # ... every existing property unchanged
        position:
          type: integer
          minimum: 1
          maximum: 1000
          description: >
            Where the view moves among the shared views of its place. The server places the place's
            other shared views around it in the same write.
```

The ledger names the request schema `SavedViewPatch`; the contract's is `SavedViewUpdate`
(`api/openapi.yaml:40098-`). `position` is not added to `SavedView.required`. Whether
`createSavedView` takes it too was not decided by the analysis; it is not added here.

**Operation.** `updateSavedView` (`PATCH /views/{viewId}`, `:7247-7274`), `If-Match` as today.

**Right.** `STRUCTURE` on the view's place, token scope `views` write, asked in `ChangeSavedView`
(rule 2), as a non-owner's change is asked today (`core/application/service/work/ChangeSavedView.go:
160-185`). A personal view's place in the bar is the step's brief's (`analysis-s6.md` D10).

**Gate.** `Capabilities.features.saved_view_order`, one key that says this server takes
`position`; a new client offers the move only where it is true. **Problem codes.** Existing: the
schema's bound answers the validation refusal; `version_conflict` for a stale `If-Match`. A code
for a position on a view that is not shared is not in the ledger; see "For the ledger".

**Events.** The view's existing update audit entry. **Doors.** The web app's view bar and the tab's
move menu (point 63); MCP through the `UpdateSavedView` descriptor, which gains the field.

**Sync.** Saved views do not go through the offline queue: the web app's `mutationFor` answers no
kind for `/views` (`apps/webapp/src/lib/data/replica.ts:1233-1236`). A move offline is refused with
`sync.needs_connection` where the person made it, and no sync kind is added.

**An older client** neither sends nor reads `position` and lists by its own order. **An older
server** refuses the member with `422 usecase.field_unknown` (`core/application/usecase/
Input.go:284-300`; the door at `Doors.gen.go:885`) and never announces the key, so a new client
does not send it there. In a rolling update a move that reaches an old pod after a new pod answered
the key gets that `422`; the view bar keeps the order it shows and offers the move again after the
next capabilities read.

### 6.2 `CommentCreated` names the people mentioned (#1970)

`de.hubtask.work.comment.created.v1` (`api/events/de.hubtask.work.comment.created.v1.json`) gains
one optional member of `data`:

```json
"mentioned_account_ids": {
  "type": "array",
  "items": { "type": "string", "format": "uuid" },
  "description": "(the text below)"
}
```

The description: "The people the comment names, by account. Identifiers only. A person named who
may not read the entry is not told."

The schema says fields may be added. The member's name is this file's; see "For the ledger". For a
rewrite only the newly named are told (UC-CNV-09 check 2); a rewrite emits
`de.hubtask.work.comment.updated.v1`, which the ledger does not name.

**Right.** Each mentioned account is checked by the work context's read authorisation for the entry
before a notification record is written (rule 2, `analysis-s6.md` D8). Today's reach check is not
enough for that: `RecordNotifications` drops only a recipient a private hub hides
(`core/application/service/notification/RecordNotifications.go:119-138`), and
`access.Service.Hidden` answers only the private hub's question; "a path the actor simply holds
no role on is not hidden" (`core/application/service/access/PrivateHub.go:116-121`). So a
mentioned guest or requester without READ on a shared hub's entry would pass it. The read check
is built for mentions.

**Consumers.** Notification and automation. An older dispatcher ignores the member, so mentioned
people are not told while old pods dispatch. A webhook subscriber receives the identifiers, as it
receives `author_id`.

### 6.3 Comments follow the hub's option (#1979)

No contract change. The server refuses a board comment where *Comments* is off with
`module.option_off` (`en.json:12081`, `de.json:12081`) today; the web app now offers nothing there.

---

## 7. Stage 7 — Search, import and the inventory's speed

### 7.1 `Whiteboard.shown_under_page_id` (#2008)

```yaml
    Whiteboard:
      properties:
        # ... every existing property unchanged
        shown_under_page_id:
          type: [string, "null"]
          format: uuid
          readOnly: true
          description: >
            The page this reader sees the board under in the content tree: its parent page where
            they may read it, else the nearest page above it they may read; null at the top of the
            space. `parent_page_id` keeps naming the real parent.
```

Answered by `listWhiteboards` (`GET /hubs/{hubId}/whiteboards`, `api/openapi.yaml:27187-`) and
`readWhiteboard` (`GET /whiteboards/{whiteboardId}`, `:27302-`), whose answer `WhiteboardRead`
includes `Whiteboard`.

**Right.** The reader's own, computed per reader in `ListWhiteboards` and the read through
`Contents.ReadableAncestors` (rule 2). The field names only pages the reader may read.

**Gate.** None. **Codes.** None. **Events.** None.

**Doors.** `hubctl whiteboard ls` gains the field. Offline the device answers from the workspace's
documents, which carry no reader's view, so the board stands at the top (point 66).

**An older client** ignores the field (tolerant reader). **An older server** omits it, and the
client places the board by `parent_page_id`, as today.

### 7.2 `whiteboards.convert_too_large` says bytes (#2012)

Its words change in both locales (`en.json:18136`, `de.json:18136`), like its three siblings
(`en.json:18127`, `:12860`, `:889`):
- en: `"whiteboards.convert_too_large": "This file, or a part of it, comes to more than {maximum}
  bytes once unpacked, so it is not read."`
- de: `"whiteboards.convert_too_large": "Diese Datei oder ein Teil davon ergibt entpackt mehr als
  {maximum} Bytes; sie wird nicht gelesen."`

The web app keeps its own wording (`apps/webapp/src/lib/problem.ts:85`); `hubctl` prints the
catalogue's (`cmd/hubctl/Problem.go:86-87`).

### 7.3 Other stage 7 items

- **#1982.** No contract change: the contract's import kinds (`api/openapi.yaml:44899`) already
  list all ten; the database catches up (`data.md` §7.1).
- **#1998.** The *Contents* screen calls the existing `POST /search:all` with `kinds:
  [WHITEBOARD]` and `hub_id`. No contract change.
- **#2023, #1983, #1984, #2013, #2000.** No contract change.
- **#1795.** If the measurement shows the answer's size dominates, the three inventory views gain an
  additive `limit` and cursor (`analysis-s178.md` D-7.7), a contract change with its own brief and
  ledger entries. Nothing is written here before the measurement.

---

## 8. Stage 8 — Convergence

Nothing in this stage.

---

## The compatibility list

Every existing field, operation, schema, enum and code the concept touches, and why nothing is
renamed or removed.

**Operations**

- `listDataSubjectRequests`, `updateDataSubjectRequest`, `extendDataSubjectRequest`: no parameter,
  body or answer member removed; the status enum gains a value; descriptions widen.
- `reapplyErasures`: unchanged; `replaceCases` beside it is new.
- `confirmMediaUpload`: shape unchanged; one more refusal code; three existing codes also answer a
  picture whose size cannot be read.
- `attachWhiteboardMedia`: shape unchanged; descriptions widen.
- `attachPageMedia`: request unchanged; one optional, read-only answer member.
- `startMediaEditing`: one optional query parameter, which an older server ignores.
- `updatePage`, `updateWhiteboard`: with point 73, `PageChange` and `WhiteboardChange` each gain
  one optional member, sent only after the server's `103` (`page-restore.md` §3.5).
- `syncPush`: request and answer unchanged in shape; the kind enum gains three values; one
  description widens.
- `getCapabilities`: `features` is an open map; three keys added: `offline_moves`,
  `whiteboard_restore_marker`, `saved_view_order`.
- `openRealtimeDocument`: no parameter changes; one paragraph added; the protocol stays
  `hubtask.v1`.
- `resolveReferences`: one optional answer member; one sentence added.
- `listWhiteboardVersions`, `readWhiteboardVersion`: one optional answer member.
- `nameWhiteboardVersion`: its request body moves from `PageVersionName` to
  `WhiteboardVersionName`, which holds `name` with the same type and bound and one optional member.
  Every body valid before stays valid. Its answer, `PageVersionNamed`, is unchanged. The new member
  is sent only where `features.whiteboard_restore_marker` is true, because an older server refuses
  it with `422 usecase.field_unknown`.
- `listContainers`: the shared `Expand` parameter with one word; one optional member on hub rows.
  An older server drops the parameter.
- `updateSavedView`, `getSavedView`, `listSavedViews`: one optional member; sent only where
  `features.saved_view_order` is true, for the same reason.
- `listWhiteboards`, `readWhiteboard`: one optional, read-only member.
- `restorePageVersion`: unchanged; with point 73 it also reaches the live document.

**Schemas and fields**

- `DataSubjectRequestStatus`: `RECEIVED`, `IN_PROGRESS`, `COMPLETED`, `REJECTED` stay; `BLOCKED`
  added.
- `DataSubjectRequest`: every member stays; `refusal` added, not required.
- `WhiteboardMediaPlacement.placed_media_id`: type, format and `readOnly` stay; its description
  widens.
- `SyncMutation.kind`: the 26 values stay; three added.
- `SyncMutationResult.server_state`: type stays; description added.
- `Capabilities.features`: unchanged schema; three keys documented.
- `PageMediaAttachment`: `media_id` stays; `placed_media_id` added, read-only.
- `PageChange`, `WhiteboardChange`: every member stays; with point 73 `live_generation` added, not
  required.
- `ReferenceTarget`: every member stays; `unavailable_reason` added.
- `WhiteboardVersion`: every member and the `required` list stay; `before_restore_of` added.
- `PageVersionName`, `PageVersionNamed`: unchanged.
- `Container`: every member stays; `viewer` added, not required.
- `SavedView`: every member and the `required` list stay; `position` added.
- `SavedViewUpdate`: every member stays; `position` added.
- `Whiteboard`: every member and the `required` list stay; `shown_under_page_id` added.
- `IdentityProvider.offered_workspaces` (`api/openapi.yaml:31235`): stays, the computed count; only
  the database column of that name is dropped (`data.md` §3.1), which no contract field maps to.

**Events**

- `de.hubtask.installation.workspace.created.v1`: unchanged; now also written for a restore into a
  new workspace.
- `de.hubtask.installation.workspace.restored.v1`: new.
- `de.hubtask.work.comment.created.v1`: every member stays; one optional member added.
- Audit actions: `dsr.blocked`, `dsr.case_replaced` new; `dsr.started`, `dsr.erased`,
  `account.address_notices_acknowledged`, `membership.granted`, `audit.trail_removed` keep their
  names; `dsr.erased` gains seven counts. The instance journal gains `instance.owner_granted` and
  the move's record.

**Realtime and sync**

- Realtime messages 0, 1, 100 and 101 keep their numbers and payloads; 102 is added. Close codes
  `1008`, `4403`, `4404` and `4429` keep their meanings. With point 73, 103 to 106 and the close
  `4409` are added, and `4403` gains a reason (`page-restore.md` §3.5).
- Awareness states keep their members; `account` and `restore.version` are added and `writes` is
  dropped only where the connection may not write.

**Problem codes**

- Added: `privacy.erasure_gave_up`, `media.picture_too_large`, `admin.workspace_has_owner`,
  `admin.owner_cannot_act`; with point 73 `realtime.generation_moved`.
- Words changed, meaning kept: `sync.capture_lost` (first words), `whiteboards.convert_too_large`
  (names bytes), `media.still_referenced` (names a board and a page, and no longer advises a
  removal no door offers).
- Used in a new place, words unchanged: `privacy.erasure_blocked_by_rule`,
  `privacy.erasure_blocked_by_integration`, `memberships.last_owner`, `privacy.transition_refused`,
  `media.not_found`, `media.edit_forbidden`, `media.avatar_not_an_image`,
  `media.logo_not_an_image`, `media.workspace_logo_not_an_image`, `admin.operator_unknown_account`,
  `sync.field_unknown`, `sync.needs_connection`, `pages.parent_cycle`, `realtime.update_too_large`,
  `realtime.awareness_invalid`, `idempotency.key_reused`, `idempotency.in_progress`,
  `module.option_off`, `privacy.erasure_record_mismatch`, `usecase.field_unknown` (from an older
  pod in a rolling update).
- Removed or renamed: none.

**Proposed by an analysis and not taken.** No analysis proposes renaming or removing a field. The
removals of this concept are in the database (`offered_workspaces`, `move_provider_offer`,
`doors_write`) and in the web app (`app.whiteboards.undone`, ledger §4.5), none of them a contract
field. `TrailUnreadable` stays in the code for one release (ledger C-10).

---

## For the ledger

The complete list of what the ledger (`README.md`, `specification/README.md`, `build.md`,
`clients.md`) must say or change because of this file.

**Operations, schemas and fields (ledger §3.1, §3.2).**
1. `SavedViewPatch` does not exist; the request schema is `SavedViewUpdate`
   (`api/openapi.yaml:40098`). Ledger §3.2's `SavedViewPatch.position` becomes
   `SavedViewUpdate.position`.
2. `ReferenceTarget.unavailable_reason` is a new optional member with the one value `TRASHED`, not
   an enum value added to an existing member (D-07, plan item 1).
3. `SyncPushResult.server_state` (ledger §3.2) is `SyncMutationResult.server_state`
   (`api/openapi.yaml:45644`); its description also covers `MERGED`, read through the catalogue as
   the person.
4. New, stage 2 (#1963): `PageMediaAttachment.placed_media_id` (uuid, read-only) and
   `startMediaEditing`'s optional query parameter `holder`.
5. New, stage 5, with point 73 (#1819): `PageChange.live_generation`,
   `WhiteboardChange.live_generation` (`page-restore.md`, "For the ledger").
6. Changed, stage 5 (#1974): `listContainers` takes the shared `Expand` parameter with
   `x-hubtask-rest-expand: { viewer: expand_viewer }`, not a parameter of its own; the use case
   input is `expand_viewer`. The hub row is `Container`; `viewer.role`'s shape (a `MembershipRole`
   or null) is this file's.
7. `DataSubjectRequest.refusal`: present on `BLOCKED` and kept on a case rejected from `BLOCKED`;
   `params` are counts as strings on the wire.
8. `CaseReplaceRequest`'s item is inline; the ledger names no schema for one case.
9. `mentioned_account_ids` is this file's name for `CommentCreated`'s new member; a rewrite's newly
   named people travel in `de.hubtask.work.comment.updated.v1`, which the ledger does not name.
10. `--sign-in <name>` for `grant-owner` is the analysis's; UC-INS-03's new check names `--email`
    only.

**Feature keys under `features` (ledger §3.2).** 11. Beside `offline_moves`:
`whiteboard_restore_marker` (stage 5, #1965), `saved_view_order` (stage 6, #1811). Each guards a
request member that an older server refuses with `422 usecase.field_unknown`; the README's sentence
"both sides ignore what they do not know" is false for request bodies and is rewritten: an older
server ignores an unknown realtime message, an unknown answer member and an undeclared query
parameter, and refuses an unknown request member.

**Realtime (ledger §4.4).** 12. `102 HANDED_OUT` carries one varuint, the last place handed out.
13. Every other realtime message, close and client option of #1819 is the page-restore proposal's
(`page-restore.md`, "For the ledger").

**Problem codes (ledger §3.3).** 14. New with point 73: `realtime.generation_moved`
(`page-restore.md` §6). 15. Words changed: `media.still_referenced` (stage 2; the ledger lists it as
used unchanged). 16. Used in a new place: `media.edit_forbidden` for a `holder` that does not hold
the file; `media.avatar_not_an_image`, `media.logo_not_an_image`,
`media.workspace_logo_not_an_image` for a picture whose size cannot be read; `usecase.field_unknown`
from an older pod. 17. A code for an invalid case record in `replaceCases`:
`privacy.erasure_record_invalid` speaks of an erasure case only; a new code is needed or the
existing words widen. 18. A code for `position` on a view that is not shared, if the brief of #1811
refuses one.

**Removed from the plan (ledger §4.7, §9).** 19. #1957's "address bucket charged for a bearer that
fails authentication" and its test (`RateLimit_test`, "failed bearer charged to the address") are
withdrawn; owner's point 37 decides (`security-performance.md` §1).

**Audit (ledger §4.3).** 20. `dsr.erased` gains seven counts; their keys are not named yet.

**Premises corrected (ledger §5.1).** 21. "An older server ignores an unknown member" (§5.4, §6.1
before this change) is false for request bodies: `DisallowUnknownFields`
(`presentation/rest/ContainerController.go:36-45`) and `core/application/usecase/
Input.go:284-300`. 22. Saved views do not go through the offline queue (`replica.ts:1233-1236`).
23. Today's reach check for notifications answers only a private hub's question
(`PrivateHub.go:116-121`), so mentions need the entry's read check.

**Tried before it is built (build.md §5).** 24. Whether `yjs` 13.6 can cut a difference by writer
identifier; with either outcome designed in §5.2.

**Unknown.** 25. `hubctl` for #1965 and the MCP exposure of `replaceCases` (not traced).

**What `clients.md` must now say** (from this file, `data.md` and `application.md`).
26. §4: `#upsert` writes `containerId` as a container or `null`; the filing sweep deletes only
    records whose key is absent; `settle` adopts an answer only into a record the copy still holds.
27. §5, the realtime client: `102` turns the hand-out's end true; the kept live documents state
    their generation at opening (`page-restore.md` §3.5) and wait with Part 1 of point 73.
28. §5, `PageEditor`, `pages.saveBody` and the board's saves with point 73: `page-restore.md` §3.5,
    the client's steps; the draft with Part 2, §12.
29. §2, #1963: the page's attach reads `placed_media_id` and writes that file into the body; the
    editing door sends `holder` for the place the file was opened from.
30. §5 and §6: `before_restore_of` only with `features.whiteboard_restore_marker`; the view bar's
    move only with `features.saved_view_order`; each with its `422` fallback.

**Use cases.** 31. No sentence of a use case changes from this file.
