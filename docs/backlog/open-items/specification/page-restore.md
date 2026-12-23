# Open items — a restore reaches the live document (#1819)

The single place of this design. The other files of the specification point here; the names and
numbers they carry are listed at the end, under "For the ledger". Everything below was read on
`main` at `05ba18b48`. Nothing was run. A statement marked **assumed** rests on the behaviour of
the editors' CRDT library or its editor binding, which are not installed in the tree this was read
in (`packages/editor/package.json:33,37` names them); each is tried first.

**In one paragraph.** Every door that replaces a page's text — a restore of a version, a draft
thrown away, an archive restored, a personal-data erasure — starts a new **generation** of the
page's live document in its own transaction. The earlier generation's rows stay as history and are
never handed out again. A client says, when it opens the connection, which generation its document
holds; the server refuses a stale one before it hands anything out. A new page generation owes a
**seed**: the server hands every writer the page's saved text, and the first seed stored becomes the
generation's snapshot, by one conditional statement. Every update, snapshot and save names the
generation it was written under and is stored only while that generation is the document's. The
whole of it waits until every server runs this release (the release gate).

**Two parts, released apart.** Part 1, *the server core*, makes a restore reach every open editor
and every later opener, and closes three defects beside it. Part 2, *drafts and kept words on the
device, and the erasure count*, hands back to a writer what the restart of Part 1 takes from the
screen. The owner can release them together or one after the other (§8, O-P). The corrections made
to this file in its last round, most of them in Part 2, have not been reviewed again.

---

# Part 1 — The server core

## 1. Today

### 1.1 The live document

- The server stores the editors' CRDT updates in order and never reads them
  (`core/domain/model/realtime/Document.go:4-13`). The head is `realtime_document(head_seq,
  snapshot_seq)` (`db/schema.sql:1643-1652`); an update row is at most 1 MiB
  (`db/schema.sql:1660`), a snapshot at most 16 MiB (`:1679`; `Document.go:57-58`).
- `Handler.Serve` opens the document before the upgrade (`presentation/realtime/Handler.go:
  147-156`); an error there is an HTTP answer, not a close code. `start` hands out the snapshot and
  the log after it, then sends a writer `SyncStep1` (`:355-380`); `c.last` starts at the snapshot's
  place or 0 (`:360`).
- The client applies every hand-out message to its document as it arrives
  (`packages/editor/src/live.ts:315-318`) and answers `SyncStep1` with the whole difference of its
  document, even when that is nothing (`:359-389`).
- `Documents.Append` checks size and readability and stores (`core/application/service/realtime/
  Documents.go:187-217`); `CheckUpdate` refuses only zero bytes (`Document.go:85-94`). The store
  inserts the head row on the first update, takes the next place and inserts the update
  (`infrastructure/postgres/RealtimeRepository.go:29-58`; `db/queries/Realtime.sql:4-19`).
- A writer answers `101` with its whole local state (`live.ts:339-347`); `Compact` checks only that
  it covers the log (`Documents.go:222-253`).
- A connection catches up when an update is inserted (trigger, `db/migrations/
  0303_realtime_document_wake.sql`) and every 30 seconds (`Handler.go:42,323-326`); `catchUp` sends
  `Since(c.last)` (`:495-512`). A deleted head rings nothing.
- Kept words: changes made while no answered connection carried them are kept in the account's own
  store and applied **before** connecting (`live.ts:144-157`; `apps/webapp/src/lib/data/
  unsentdocs.ts:13-21`). Since stage 5 each tab keeps its own records under a key of its own, and a
  change made while connected is carried in memory and kept once the connection drops (`stages/
  s5.md`, P-S5-22 and P-S5-23).
- The page editor seeds an empty document from the body it read at mount (`apps/webapp/src/lib/
  pages/PageEditor.svelte:684,710-729`; `packages/editor/src/editor.ts:611-616`, which seeds
  nothing for a blank body). Two writers opening an empty document at once both seed, and a page's
  sequence of blocks then holds the text twice.
- The editor saves the page's Markdown 1.5 s after the last change, captured at that change, with no
  `If-Match` (`PageEditor.svelte:229-235,253-266`; `apps/webapp/src/lib/data/pages.svelte.ts:
  68-73`); leaving saves the last text on the way out (`PageEditor.svelte:739-755`). A reader is not
  connected (`:694`).
- A board seeds an empty document from the scene it read at mount, in parts
  (`apps/webapp/src/lib/whiteboards/store/BoardStore.svelte.ts:752-761`); its objects are keyed by
  identifier, so two seeds do not double a board. It saves its scene without naming a version
  (`apps/webapp/src/lib/data/whiteboards.svelte.ts:60-63`), and its teardown saves what is unsaved
  (`BoardStore.svelte.ts:784`). `UpdateWhiteboard` locks the board
  (`core/application/service/whiteboard/Boards.go:416`) and is the only operation that writes an
  existing board's objects (the other updates, `:587` and `Place.go:135,210`, change its trash or
  place); a copy, a template and a read file make new boards (`api/openapi.yaml:27227-27262,
  27503`).

### 1.2 The doors that replace a page's text

- `RestorePageVersion.restore` locks the page (`core/application/service/knowledge/History.go:
  231`), writes title and body or, in a space with drafts, the draft, and a version
  (`:219-284`). REST, MCP, `hubctl` and the web app reach it through the catalogue. It touches no
  live document.
- `DiscardPageDraft.Execute` deletes the draft without locking the page
  (`core/application/service/knowledge/Drafts.go:269-290`) and touches no live document.
- The web app alone follows its own restore, its discard and a template's start by writing the text
  into its editor (`apps/webapp/src/views/PagesView.svelte:318-321,570-580,658-664`;
  `apps/webapp/src/views/PostView.svelte:96-104`; `PageEditor.svelte:268-276`). *Use a start* and a
  post's start PATCH the body themselves (`pages.change`, `pages.saveBody`).
- `UpdatePage` locks the page and writes the body or the draft
  (`core/application/service/knowledge/Pages.go:590-627`).
- The personal-data erasure strips the intake's first line from a page's body, draft and versions
  and erases its live document (`core/application/service/privacy/IntakeLines.go:140-171`; wired at
  `cmd/server/main.go:2032-2035,5427-5429`; UC-PRV-01 check 13).
- An archive restore writes table by table in batches, each committing on its own
  (`core/application/service/backup/Apply.go:618-648,1197-1239`); live documents come before pages,
  drafts and boards (`core/application/archive/Record.go:682,686,692,700,784,853`). `MERGE` runs in
  a living workspace (`docs/architecture/backup-restore.md:252-268`).
- No server operation restores a board version (`api/openapi.yaml:27753-27811`): a board's version
  comes back only in the client, through its live document (`apps/webapp/src/lib/whiteboards/
  restore.ts`). Boards have no gap of their own; an archive restore reaches them.

### 1.3 Three defects beside it

**R-1 — An archive restored with `MERGE` and *overwrite* locks a live document.**
`ImportRealtimeDocument` sets `head_seq` and `snapshot_seq` back to the archive's
(`db/queries/BackupImport.sql:2637-2650`); `ImportRealtimeUpdate` and `ImportRealtimeSnapshot` on a
collision change only `compacted_at` or `superseded_at`, keeping today's bytes (`:2662-2671,
2684-2693`). When the document grew since the archive — the usual case — its content stays today's
while the page's body becomes the archive's, and the next `Append` takes the archive's head + 1, a
place that holds a row: `InsertRealtimeUpdate` fails on the primary key (`Realtime.sql:16-19`). The
transaction rolls back, the connection ends with an internal error (`Handler.go:569-572`), and the
client reconnects for ever (`live.ts:298`). No writer can write the page live again.

**R-2 — An archive restored with `MERGE` and *skip* mixes two logs and locks the document.** The
importer decides each update row by its own key (`Apply.go:1305-1349`): a row of the archive whose
place the living log does not hold — past its head — is written, while the head stays. `Since`
hands it out to every opener (`Realtime.sql:31-36`), so the archive's words join today's document;
and the next `Append` takes head + 1, which that row holds, and fails as in R-1.

**R-3 — A writer connected during a personal-data erasure writes the erased line back.** `stripPage`
deletes the head and its log (`IntakeLines.go:170`, `RealtimeRepository.go:144-154`); nothing rings.
A connected writer keeps the unstripped text on screen. Its next keystroke re-creates the head
through `OpenRealtimeDocument` and stores its update; its body save 1.5 s later writes its whole
text, the *From: name <address>* line included, into the body and a version
(`pages.svelte.ts:68-73`). A later opener finds a document of that writer's updates only and seeds
from the body, which carries the line again. A device's kept words of the page are applied as well.
The erasure is undone. This is a privacy defect of its own, independent of #1819; Part 1 closes it
(§3.4) and proves it by its own test (T-PRV).

### 1.4 What the project has for changes an older binary reads wrongly

- An older pod refuses a request member it does not know (`presentation/rest/ContainerController.go:
  36-54`); a client writes a new member one release after the server accepts it
  (`docs/architecture/api-guidelines.md:522-536`), and the concept sends a new member only to a
  server that announces it (`docs/backlog/open-items/README.md` §1.2).
- The release gate: a write an older binary reads wrongly waits until the compatibility floor has
  reached the release's migration (`docs/architecture/versioning-release.md`, "The levels' release
  gate"; `core/port/persistence/Port.go:178-183`; `core/application/service/work/LadderGate.go:
  28-30,83-97`); the floor is read per call (`infrastructure/postgres/SchemaLedger.go:92-98`), and
  the next release's first migration raises it.
- A first-party client names its build on every request (`packages/sync-engine/src/
  FetchTransport.ts:35,422`; `presentation/rest/Build.go:13-45`); a tab of an older release loads
  the newer one at its next navigation (`apps/webapp/src/lib/frame/release.ts`).
- A `NOT VALID` constraint is validated in a `NO TRANSACTION` file of its own
  (`versioning-release.md:145`).

---

## 2. Why a generation

- **The client that restores writes into the live document** — the board's way — reaches only the
  web app's own restore. A script, MCP, `hubctl`, a discard through any door, an archive and an
  erasure have no writer to do it, and would need "the next writer applies", which needs a chosen
  writer, a lease and a replacing update computed on the earlier state.
- **The server applies a replacing update** cannot be built: the server holds no CRDT and cannot
  build one (`Document.go:8-13`).
- **A new generation** needs no CRDT on the server: an empty document is seeded from the page's
  saved text, the way a page written through the API starts today. Every write is held to the
  generation it was written under, so nothing written before the restore reaches the document
  after it. Merging the open editors' words into the restored text is not possible in this design:
  such a merge is a write under the earlier generation, which is exactly what the guard refuses.

---

## 3. The design

### 3.1 Data

Two migrations, numbered by the ledger: **0489** and **0495**. 0489 is the gate's migration.

```sql
-- 0489_realtime_document_generation.sql
-- A restore reaches the live document (UC-DOC-06, UC-DOC-15, UC-PRV-01): every door that replaces
-- a page's text starts a new generation of its live document. Rows at or below base_seq are
-- earlier generations' history, never handed out again; a page's new generation owes its seed
-- until a writer's seed is stored as its snapshot. Expand only: an older binary reads none of these
-- columns, and nothing writes a generation other than 0 until the compatibility floor reaches this
-- migration. The check is validated by 0495.
-- +goose Up
ALTER TABLE realtime_document
  ADD COLUMN IF NOT EXISTS generation       bigint      NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS base_seq         bigint      NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS seed_owed        boolean     NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS based_at         timestamptz,
  ADD COLUMN IF NOT EXISTS generation_cause text;

-- +goose StatementBegin
DO $$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint
                 WHERE conname = 'realtime_document_generation_check') THEN
    ALTER TABLE realtime_document ADD CONSTRAINT realtime_document_generation_check CHECK (
      generation BETWEEN 0 AND 9007199254740991
      AND base_seq BETWEEN 0 AND head_seq
      AND (NOT seed_owed OR head_seq = base_seq)
      AND (generation_cause IS NULL
           OR generation_cause IN ('restore', 'discard', 'import', 'erasure'))
    ) NOT VALID;
  END IF;
END $$;
-- +goose StatementEnd

-- A generation drawn for a row the archive import inserts; 0 is never drawn.
CREATE OR REPLACE FUNCTION hubtask_realtime_generation() RETURNS bigint LANGUAGE sql VOLATILE AS
$$ SELECT (floor(random() * 9007199254740990))::bigint + 1 $$;

-- A new generation and a stored seed ring the document's channel at commit, as an update does.
DROP TRIGGER IF EXISTS realtime_document_notify_generation ON realtime_document;
CREATE TRIGGER realtime_document_notify_generation
  AFTER UPDATE OF generation ON realtime_document
  FOR EACH ROW WHEN (NEW.generation IS DISTINCT FROM OLD.generation)
  EXECUTE FUNCTION hubtask_notify_document();
DROP TRIGGER IF EXISTS realtime_document_notify_generation_insert ON realtime_document;
CREATE TRIGGER realtime_document_notify_generation_insert
  AFTER INSERT ON realtime_document
  FOR EACH ROW WHEN (NEW.generation <> 0)
  EXECUTE FUNCTION hubtask_notify_document();
DROP TRIGGER IF EXISTS realtime_document_notify_seed ON realtime_document;
CREATE TRIGGER realtime_document_notify_seed
  AFTER UPDATE OF seed_owed ON realtime_document
  FOR EACH ROW WHEN (OLD.seed_owed AND NOT NEW.seed_owed)
  EXECUTE FUNCTION hubtask_notify_document();
-- +goose Down  (forward only, as every migration)
```

```sql
-- 0495_realtime_document_generation_valid.sql
-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE realtime_document VALIDATE CONSTRAINT realtime_document_generation_check;
-- +goose Down  (forward only)
```

No new column carries an inline check; every default is a constant, so no row is rewritten and the
table's lock is held only for the catalogue change. Every existing row is generation 0, base 0,
nothing owed, no cause, so 0495 finds nothing to refuse.

**What a generation is.** 0 is the generation of every row made before the gate opened. Once it is
open, every row starts at a generation drawn at random between 1 and 2^53 − 1 (the `RandomSource`
port in core, `hubtask_realtime_generation()` in the archive import): when a writer first opens a
page or board, when a door resets one, when an archive inserts one. The erasure no longer deletes a
row (§3.4); a row goes only with its page or board (`0267`) or with a `REPLACE_TENANT`'s emptying.
A row made anew starts at a fresh draw, so it repeats an earlier generation of the same document
only by a draw of the same number (one in 2^53; a draw equal to the current one is drawn again).

**Queries** (`db/queries/Realtime.sql`; every one under `current_tenant_id()`):

```sql
-- name: RealtimeHead :one                       (changed)
SELECT head_seq, snapshot_seq, generation, base_seq, seed_owed, generation_cause
FROM realtime_document
WHERE tenant_id = current_tenant_id() AND kind = sqlc.arg('kind')
  AND document_id = sqlc.arg('document_id');

-- name: MaterializeRealtimeDocument :exec        (new: a writer's first opening)
INSERT INTO realtime_document (tenant_id, kind, document_id, generation, seed_owed,
                               created_at, updated_at)
VALUES (current_tenant_id(), sqlc.arg('kind'), sqlc.arg('document_id'), sqlc.arg('generation'),
        sqlc.arg('owed'), sqlc.arg('at'), sqlc.arg('at'))
ON CONFLICT (tenant_id, kind, document_id) DO NOTHING;

-- name: LatestRealtimeSnapshot :one              (changed: of the generation)
SELECT up_to_seq, state, created_at FROM realtime_snapshot
WHERE tenant_id = current_tenant_id() AND kind = sqlc.arg('kind')
  AND document_id = sqlc.arg('document_id') AND up_to_seq > sqlc.arg('base')
ORDER BY up_to_seq DESC LIMIT 1;

-- name: AdvanceHeldRealtimeHead :one             (new: the guarded form of AdvanceRealtimeHead)
UPDATE realtime_document SET head_seq = head_seq + 1, updated_at = sqlc.arg('at')
WHERE tenant_id = current_tenant_id() AND kind = sqlc.arg('kind')
  AND document_id = sqlc.arg('document_id')
  AND generation = sqlc.arg('held') AND NOT seed_owed
RETURNING head_seq;

-- name: SeedRealtimeDocument :one                (new: the generation's seed, once)
UPDATE realtime_document
SET head_seq = head_seq + 1, snapshot_seq = head_seq + 1, seed_owed = false,
    updated_at = sqlc.arg('at')
WHERE tenant_id = current_tenant_id() AND kind = sqlc.arg('kind')
  AND document_id = sqlc.arg('document_id')
  AND generation = sqlc.arg('held') AND seed_owed AND head_seq = base_seq
RETURNING head_seq;
-- followed in the same transaction by InsertRealtimeSnapshot (up_to_seq = the answer) and
-- SupersedeRealtimeSnapshots; no update row is written for the seed.

-- name: ResetRealtimeDocument :one               (new: a door's new generation)
INSERT INTO realtime_document (tenant_id, kind, document_id, generation, seed_owed, based_at,
                               generation_cause, created_at, updated_at)
VALUES (current_tenant_id(), sqlc.arg('kind'), sqlc.arg('document_id'), sqlc.arg('generation'),
        sqlc.arg('owed'), sqlc.arg('at'), sqlc.arg('cause'), sqlc.arg('at'), sqlc.arg('at'))
ON CONFLICT (tenant_id, kind, document_id) DO UPDATE SET
  generation = EXCLUDED.generation, base_seq = realtime_document.head_seq,
  seed_owed = EXCLUDED.seed_owed,
  based_at = CASE WHEN realtime_document.head_seq = realtime_document.base_seq
    THEN COALESCE(realtime_document.based_at, EXCLUDED.based_at) ELSE EXCLUDED.based_at END,
  generation_cause = EXCLUDED.generation_cause, updated_at = EXCLUDED.updated_at
WHERE realtime_document.generation <> EXCLUDED.generation
RETURNING base_seq;
-- followed by SupersedeRealtimeSnapshots (up_to_seq = base_seq + 1): every snapshot of the earlier
-- generations is superseded at the reset.

-- name: EraseRealtimeUpdates :exec               (new: the erasure's reset only)
DELETE FROM realtime_update
WHERE tenant_id = current_tenant_id() AND kind = sqlc.arg('kind')
  AND document_id = sqlc.arg('document_id') AND seq <= sqlc.arg('base');
-- and EraseRealtimeSnapshots, the same for realtime_snapshot with up_to_seq <= base.

-- name: AdvanceRealtimeSnapshot :execrows        (changed: the held generation)
UPDATE realtime_document SET snapshot_seq = sqlc.arg('up_to_seq'), updated_at = sqlc.arg('at')
WHERE tenant_id = current_tenant_id() AND kind = sqlc.arg('kind')
  AND document_id = sqlc.arg('document_id') AND generation = sqlc.arg('held')
  AND base_seq < sqlc.arg('up_to_seq') AND snapshot_seq < sqlc.arg('up_to_seq')
  AND head_seq >= sqlc.arg('up_to_seq');
```

`OpenRealtimeDocument` and `AdvanceRealtimeHead` are removed: the guarded statements at generation 0
serve the gate's closed side (C-165).

**Retention.** `CountExpiredRealtimeUpdates` and `DeleteExpiredRealtimeUpdates` (`Realtime.sql:
60-91`) count a document's rows as covered up to the greater of its newest snapshot older than the
cutoff and its `base_seq` where `based_at` is older than the cutoff:

```sql
  JOIN (
    SELECT kind, document_id, max(up_to) AS up_to_seq FROM (
      SELECT s.kind, s.document_id, s.up_to_seq AS up_to FROM realtime_snapshot s
      WHERE s.tenant_id = current_tenant_id() AND s.created_at < sqlc.arg('cutoff')
      UNION ALL
      SELECT d.kind, d.document_id, d.base_seq FROM realtime_document d
      WHERE d.tenant_id = current_tenant_id() AND d.based_at < sqlc.arg('cutoff')
    ) c GROUP BY kind, document_id
  ) covered ON …
```

A reset of a generation nothing was written in keeps `based_at`: it ends no history of its own, and
a page restored again and again with no writer between would otherwise keep the first generation's
rows for ever. So a page's earlier generation goes 30 days after its reset (`DOCUMENT_HISTORY`,
under the same holds), whether or not the new generation is ever compacted, because its seed is a
snapshot; its snapshots were superseded at the reset and go by the same 30 days. A board has no
seed: one reset repeatedly, with writes in between and never compacted, keeps all its ended rows
until 30 days after the last reset. Nothing goes earlier than 30 days after the reset that ended it.

**The archive** (`db/queries/BackupImport.sql`). The export writes the whole row, so the new
columns travel. Where the importer says the gate is open, `ImportRealtimeDocument` names
`base_seq`, `seed_owed` and `based_at` from the archive, `generation` from
`hubtask_realtime_generation()` and `generation_cause` as `import`, whatever began the archived
generation: the import is what ends the connections to the row before (§3.6). Where it is closed,
the row is of generation 0, with base 0, nothing owed, no date and no cause;
`TestARestoreWritesBackEveryColumnTheSchemaHolds` lists `generation` as left out with "a restore
starts a generation of its own". Which modes write these rows at all is §3.6.

### 3.2 Domain (`core/domain/model/realtime`)

- `Head` gains `Exists`, `Generation`, `BaseSeq`, `SeedOwed`, `Cause`.
  `Backlog() = Seq − max(SnapshotSeq, BaseSeq)`; `CompactionDue`, `Overdue` and `CheckAppend` are
  measured within the generation.
- `Stated` — what a client says its document holds when it opens: `None` (an empty document),
  `Known(n)` (a document handed out by the server at generation n), `Legacy` (a document filled
  while the gate was closed; counts as 0) or `Unannounced` (a client of an earlier release).
- `Head.Admits(Stated)`: `None` always; `Known(n)` when the row exists, its generation is n and no
  seed is owed; `Legacy` when the generation is 0, or when the row holds nothing, was never reset
  (`head_seq` 0, no cause) and the owner's text is blank — a page that never got an update,
  materialized by this very opening (C-166); `Unannounced` when the generation is 0.
- `Cause` — `restore`, `discard`, `import`, `erasure`.
- `CheckSeed(data)`: at least one byte, at most `MaxSnapshotBytes`. An empty page's seed is the
  CRDT's encoding of an empty document, the two bytes `00 00` (T-1).
- `IsEmptyUpdate(data)`: the encoding of "nothing", `00 00` (T-1). An equal document's answer is
  that only while nothing was ever deleted in it (P-S5-32).

### 3.3 Port (`core/application/repository/realtime/Port.go`)

| Method | Change | Query |
|---|---|---|
| `Head(ctx, ref)` | answers the new fields | `RealtimeHead` |
| `Materialize(ctx, ref, generation, owed, at)` | new | `MaterializeRealtimeDocument` |
| `Snapshot(ctx, ref, base)` | of the generation | `LatestRealtimeSnapshot` |
| `AppendHeld(ctx, ref, held, data, author, at) (seq, stored, err)` | new | `AdvanceHeldRealtimeHead`, `InsertRealtimeUpdate` |
| `Seed(ctx, ref, held, state, at) (seq, stored, err)` | new | `SeedRealtimeDocument`, `InsertRealtimeSnapshot`, `SupersedeRealtimeSnapshots` |
| `Reset(ctx, ref, generation, owed, cause, at) (base, reset, err)` | new | `ResetRealtimeDocument`, `SupersedeRealtimeSnapshots` |
| `EraseHistory(ctx, ref, base)` | new | `EraseRealtimeUpdates`, `EraseRealtimeSnapshots` |
| `StoreSnapshotHeld(ctx, ref, held, snapshot)` | new | `AdvanceRealtimeSnapshot` (changed) |

`AppendHeld` and `StoreSnapshotHeld` at generation 0 serve the gate's closed side, so `Append` and
`StoreSnapshot` are removed (C-165); `Erase` keeps its meaning for an erasure behind the gate and
for a page or board removed. Every new method gets a Testcontainers test and a cross-tenant negative
test.

### 3.4 Application

**The realtime service** (`core/application/service/realtime/Documents.go`) gains `Random
clock.RandomSource`, `Floor persistence.CompatibilityFloor` with `GateMigration` (0489, as
`LadderGate`), and an optional `Seeder` a kind's `Locator` implements: `SeedText(ctx, actor, id)
(string, error)`. The page's locator (`core/application/service/knowledge/Locator.go:23-53`)
answers the page's written text: the draft's body where a draft waits and `Pending()` holds
(`core/domain/model/knowledge/Draft.go:46`), else the body. A board has no seeder.

- **`Open(ctx, actor, ref, stated)`.** Gate closed: as today, `stated` unread. Gate open: it
  authorises as today. For a writer that announced itself, on a document with no row, it first
  runs `Materialize` in a write unit of work (generation drawn, `owed` = the kind has a seeder).
  Then, in the read-only unit of work, it reads the head; if `!head.Admits(stated)` it answers
  `Opened` with `Moved` true, the cause in `Head.Cause`, and hands out nothing. An `Unannounced`
  client of a document whose generation is not 0, or with no row, is answered `Writable: false` and
  handed the document, never `Moved` (P-S5-38). Otherwise it reads the generation's snapshot
  (`up_to_seq > base_seq`) and the updates after `max(snapshot, base)`, and answers `Head` (the
  generation is `Head.Generation`, the base `Head.BaseSeq`), `Generations` true, and, for a writer
  of a generation that owes its seed, `SeedOwed` with `SeedText` from the seeder, read in the same
  read-only unit of work after the read was authorised. It reads the head once more at the end and
  starts over where the generation moved or was seeded meanwhile: each statement of the unit of work
  sees what is committed when it runs (C-170). The read-only decision for an older client is here,
  not in the adapter (rule 2).
- **`Since(ctx, actor, ref, held, after) (Caught, error)`** reads the head after the updates, in the
  same unit of work: while it answers the generation the connection holds, every update is of it;
  any other is refused as moved, so a catch-up sees a new generation before it sends anything
  (C-170, C-178). At or below the base it answers the generation's newest snapshot, where there is
  one, and the updates after it.
- **`Append(ctx, actor, ref, held, data)`**: as today, plus an empty update is answered as stored
  and writes nothing; it calls `AppendHeld` on both sides of the gate, and `stored` false is
  `ErrConflict.WithDetail("realtime.generation_moved")` with the head's cause as a parameter.
- **`Seed(ctx, actor, ref, held, state)`**: authorises write, `CheckSeed`, `ReadCoverage` (an
  unreadable state is refused as today), then `Seed` in one unit of work; not stored is
  `realtime.generation_moved`.
- **`Compact(ctx, actor, ref, held, upTo, state)`**: `CheckSnapshot` against `max(SnapshotSeq,
  BaseSeq)`, coverage read from there, `StoreSnapshotHeld`; a moved generation is
  `realtime.generation_moved`.
- **`Reset(ctx, ref, cause)`** — for another use case, in that use case's unit of work, after it
  authorised a write of the same page or board and locked its row. Gate closed: nothing, but for
  `erasure`, which erases the document whole (C-167). Gate open:
  it draws a generation, `owed` = the kind has a seeder, calls the store's `Reset` (with the
  next number if it answered "not reset", C-167); for `erasure` it then calls `EraseHistory` with
  the answered base.
  It authorises nothing itself.
- **`Generation(ctx, ref) (Head, error)`** — the head, for a save, in the caller's unit of work.

**Knowledge** (`core/application/service/knowledge`) gets a port on `Space`, `LiveDocuments{
Reset(ctx, ref, cause); Generation(ctx, ref) }`, which the realtime service answers itself; one
service is wired in `cmd/server/main.go` for the connections and for every use case (C-171).

- `RestorePageVersion.restore` calls `Reset(page, restore)` after it wrote the page or the draft, in
  both paths (`History.go:244-283`), under the lock it already takes (`:231`).
- `DiscardPageDraft.Execute` first locks the page (`find(ctx, pageID, true)`), then deletes the
  draft and calls `Reset(page, discard)`. The lock orders a discard and a body save.
- `UpdatePage` takes the optional `live_generation` (integer, 0 to 2^53 − 1) and the caller-only
  fact `first_party`. Where the change writes the body or the draft's body, after `find(ctx, id,
  true)` (`Pages.go:600`) it reads `Generation`: with `live_generation`, the write is refused
  `409 realtime.generation_moved` unless the row exists with that generation and no seed is owed;
  without it, from a first-party client, it is refused the same way when the row's generation is not
  0; without it from anybody else — a script, MCP, `hubctl` — it is written as today. Nothing is
  written on a refusal.
- The `first_party` fact is set by the generated door when the request carries
  `X-Hubtask-Client-Build`: `client_build` joins the values of the existing extension
  `x-hubtask-rest-request` (`docs/architecture/api-guidelines.md:28-29`), which names what the
  request itself carries that the use case reads; `updatePage` and `updateWhiteboard` declare it.
  No hand-written door.

**Whiteboard** (`core/application/service/whiteboard/Boards.go`): `UpdateWhiteboard` takes the same
optional `live_generation` and `first_party`, under the same rule, where the change writes the
objects: after `find(ctx, id, true, false)` (`:416`) it reads the board's head and refuses
`409 realtime.generation_moved` a save naming another generation, and a first-party save naming
none on a board whose generation is not 0; a script's save is written as today. A rename, a
background or a colour alone is not held to it.

**Privacy** (`core/application/service/privacy/IntakeLines.go`): `stripPage` reads the page's texts
with the page locked, writes them, and calls `Reset(page, erasure)` in place of `Erase` — the
earlier generations' rows are deleted by `EraseHistory`, and the row stays with a new generation
that owes its seed. `Documents.Erase` is no longer called there. Gate closed: today's `Erase`.

**Archive** (`core/application/service/backup/Apply.go`): §3.6.

### 3.5 The connection

All of it travels inside `hubtask.v1`; an older peer ignores a message type it does not know
(`presentation/realtime/Protocol.go:62-66`; `live.ts:349-351`), trailing bytes after the fields it
reads, and an offered subprotocol it does not serve. No version is needed. `102` stays the
hand-out's end of #1950.

**The announcement.** No feature key announces `live_generation`. A client sends it only with a
generation it received in a `103`; a server sends `103` only once the gate is open; and the gate
opens only when every server that can run is at or above 0489, so every server it can reach takes
the member. `103` is the announcement the concept's rule asks for (README §1.2): a client never
sends the member to a server that has not said it takes it.

**The opening.** A client of this build offers, beside `hubtask.v1` and its bearer, one more
subprotocol naming what its document holds: `hubtask.generation.none` for an empty document,
`hubtask.generation.<n>` (decimal) for a document the server handed out at generation n,
`hubtask.generation.legacy` for a document filled while no generation was told. The server keeps
answering `hubtask.v1`; the handler reads the offered list from `Sec-WebSocket-Protocol` before the
upgrade and passes `stated` to `Open`. A client offering none of them is `Unannounced`.

**Messages and closes.**

| Name | Direction | Payload | When |
|---|---|---|---|
| `103 GENERATION` | server to client | varuint generation (below 2^53); varuint flags (bit 0: a seed is owed; bit 1: a text follows); where bit 1, the seed text, length-prefixed UTF-8, at most 1 MiB. Part 2 appends one field | the first message of every connection where the gate is open, a refused opening included |
| `104 SEED` | client to server | the seed state, length-prefixed, at most 32 MiB (T-2) | once, by a writer of a generation that owes its seed |
| `105 SEEDED` | server to the seeding client | none | its seed was stored |
| `106 SEED_TOO_LARGE` | client to server | varuint, the size of the state it did not send | a writer's seed state is above 32 MiB |
| close `4409` | server to a client that stated a generation | reason `realtime.generation_moved:<cause>` (Part 2 appends a field) | its generation is not the document's, at opening or later |
| close `4403` | server to an unannounced client | the same reason | its generation moved while it was connected; the client's handling stops it (`live.ts:288-291`) |

**The server, per connection** (`Handler.go`):

1. `Serve`: `Open(…, stated)`; accept; where the gate is open write `103`; if `opened.Moved`, close
   at once with `4409` — nothing else is handed out.
2. `start`: the snapshot and the log as today, with **`c.last` starting at `max(base,
   snapshot.up_to)`**; then `SyncStep1` to a writer. `c.held` is the head's generation, or
   `Unwritten` where the document has no row (C-176).
3. `receive`: a step 2 or update goes to `Append(held)`; `104` to `Seed(held)` — stored: its place
   is marked own and `105` is written; `100` to `Compact(held)`; `106` is counted
   (`hubtask_realtime_seeds_total{outcome="too_large"}`) once per connection and generation, and
   nothing else happens. `realtime.generation_moved` from any of them ends the connection: `4409`,
   or `4403` for an unannounced client.
4. `catchUp`: `Since` refuses a generation that is not `c.held`, which ends the connection before
   anything is sent; a reader of a document without a row takes its first generation up (C-177).
   The connection listens for the document's ring before it reads the document. Whenever `c.last` is
   at or below the base and the head's snapshot is past it (`snapshot_seq > base`) — the seed, or a
   compaction after it — the catch-up first sends the generation's newest snapshot as a step 2,
   moves `c.last` to its place, then sends the updates after it. A stored seed rings
   (`realtime_document_notify_seed`), so a waiting writer and a reader receive it within the ring's
   delay, on every process.
5. Nothing of a message's content is logged; closes are counted by code, seeds by outcome
   (`stored`, `refused`, `too_large`), resets by cause (rule 10). Every write uses `writeTimeout`.

**The client** (`packages/editor/src/live.ts`; the subprotocols are offered by the sync engine's
`liveSocket`, for four callers, P-S5-27):

1. **Before connecting** it loads what the device keeps of the document:
   - a **kept whole state** (`live_state`, the concept's kept live documents, #1796 and #1973): it
     is kept only with a generation a `103` named, so it always is a document the server handed out
     at generation n; the client applies it and states `Known(n)`;
   - its **kept unsent words** (`{generation, updates}`; a record written before this build holds
     updates only): applied on top as today. With no kept state, it states their generation, or
     `legacy` for a record without one.
   Without either it states its document's generation — only one the server handed out — `legacy`
   for a filled document without one, `none` for an empty one.
2. **`103`** comes first; the client sets its generation.
3. **`4409`** calls `onMoved` with the cause and counts no failure. The host builds a fresh document,
   which states `none`. A second `4409` within 10 seconds waits the doubling delay. The client
   deletes the kept whole state of the earlier generation — it holds other people's words of a text
   that no longer stands and is never offered. The kept unsent words of that generation are never
   sent: at the fresh document's hand-out they are deleted, and what it does not hold of them is told
   (`onLost`, C-180; Part 1 says `app.pages.live_moved_lost`, Part 2 hands their text back).
4. **A seed owed.** The client stays read-only and waits a moment drawn between 0 and 400 ms (the
   injected `schedule`). If the seed arrives meanwhile as a step 2, it takes it and seeds nothing.
   Otherwise, a document that already holds kept words of a page never written is sent whole as the
   seed; an empty one calls `onSeed(text)`, and the host seeds through `connection.seed(apply)`,
   which suppresses `#onUpdate` while `apply` runs and encodes the document's whole state. An empty
   text seeds the empty document's state. A state above 32 MiB is not sent: the client sends `106`,
   stays read-only, and the page's status line says `app.pages.status_too_large`. Otherwise it sends
   `104`. `onSynced` waits for `105` or the arrived seed.
5. **A seed is never carried across a connection.** On any close before `105` or the arrived seed —
   a `4409`, a refusal, a dropped network — the client discards the document it seeded, silently,
   with no announcement: the document held only the server's text or kept words, which stay in their
   record until a hand-out holds them (P-S5-24). Its next opening states `none`, or `legacy` where
   the device keeps such words (path row a43).
6. It never sends an empty answer to `SyncStep1`: one with no item, whose every deletion stood in
   what was handed out.
7. A body save and a board's scene save name its generation (`live_generation`). A board whose
   generation moved does not save on its teardown.
8. Where `103` never comes (gate closed, or an older server), every step is today's, and no whole
   state is kept.

**Exactly once.** A seed is stored only by `SeedRealtimeDocument`, whose `WHERE` holds `seed_owed`
and `head_seq = base_seq`: the first stored clears both in the same statement, so a second is
refused (`stored` false, `4409`). A client's own seed reaches the server only in a `104`: its
`#onUpdate` sends nothing while `apply` runs (step 4), and its answer to `SyncStep1` is computed
before it seeds. After the seed, every connection's document holds the stored seed's items, either
from the hand-out (the snapshot) or, for the seeder confirmed by `105`, from its own encoding of the
same state; an answer to `SyncStep1` or an update then carries only what the document holds beyond
them. A document holding a seed of its own that was not stored never reaches another connection,
because step 5 discards it; a kept whole state is only ever one the server handed out (step 1); and
`Admits` refuses `Known(g)` while g owes its seed, so even a client that broke step 5 is closed
before anything is stored. Two seeds can therefore never both be in the log.

### 3.6 Every door

| Door | What it does |
|---|---|
| The web app's *Restore*; REST `POST /pages/{id}/versions/{seq}:restore`; MCP; `hubctl` | `RestorePageVersion`, which resets with cause `restore` in its transaction |
| A restore in a space with drafts | the draft path of the same use case, the same reset |
| *Discard* the draft, every door | `DiscardPageDraft`: lock, delete, reset with cause `discard` |
| *Use a start*, a post's start | gate open: offered only while the editor is live; the start's body goes only into the editor (`replaceWith`), whose own save names the generation; the title and the mark go through `pages.change` without a body. Gate closed: as today |
| A body save of the page editor | names the generation; refused when it moved |
| A board's scene save (`saveScene`, the saver, a version brought back in the app) | names the generation; refused when it moved. A board whose generation moved does not save on its teardown |
| A script's, MCP's or `hubctl`'s write of a body or a board's objects | written as today. It is not a restore and starts no generation, else every scripted edit would end every writer's session; it cannot undo a restore, because while a page's seed is owed the seed is read from the body at opening, so a text written before the opening is the text the document starts from. One written after the text was handed out and before the seed is stored is overwritten by the writer's next save (P-S5-29) |
| A board's copy, a template's use, a read file | each makes a new board, with no live document yet |
| The personal-data erasure (case and `REQUESTER` expiry) | `stripPage`: lock, write the stripped texts, reset with cause `erasure`, delete the earlier generations' rows |
| Archive, `REPLACE_TENANT` and `NEW_TENANT` | every live document comes from the archive whole: the rows are emptied (`Apply.go:657-681`) or new, and each imported head gets a drawn generation. A connection that held an emptied row finds no row or another generation: closed `4409` cause `import` |
| Archive, `MERGE` and `SELECTIVE` | no `realtime_*` row is written, under any rule: an entity flag `RestoredWhole` limits the three live-document entities to the two whole modes. In the same batch transaction as every `page`, `page_draft` or `whiteboard` row it writes (inserted or overwritten), the importer calls `Reset(owner, import)` — after the owner is written, never before. A page then seeds from its new text; a board starts empty, its writers' saves of the earlier scene are refused, and they seed from the scene read from the server again |

The `MERGE` and `SELECTIVE` rule — no live-document rows — closes R-1 and R-2 for every restore job
this release's pods run, with the gate closed too. While the gate is closed a pod of the release
before may still claim a restore job (`docs/architecture/backup-restore.md:381-391`) and write the
rows the earlier way; such a job keeps R-1 and R-2. The resets of those modes wait for the gate.
What `MERGE` and `SELECTIVE` no longer bring back is the archive's live-document history; the text
comes back through the page's and the board's own rows (O-6).

### 3.7 Rolling update

- **Gate closed** — on an upgraded installation, from this release's rollout until the next
  release's first migration raises the floor to 0489 (a new installation of this release starts at
  its newest migration, so its gate is open from its first start, P-S5-28): no `103`, no reset, no
  generation drawn, a document's row made at generation 0 by its first update (C-165), `stated`
  unread, the older-client rules off, no whole state kept. Clients run today's path and never send
  `live_generation`. What changes already: a restore job this release's pods run writes no
  live-document rows under `MERGE` or `SELECTIVE`; the client's opening offers its subprotocol,
  which no server reads yet. R-3 stays until the gate opens.
- **Gate open** — every pod runs this release or later, because the floor refuses an older binary,
  so every pod guards every write by generation and accepts `live_generation` (no `422
  usecase.field_unknown`). A rollback can only go to a binary at or above 0489.
- **An older client against a newer server** — a tab of an earlier release, open since before this
  release rolled out. It offers no generation, so it writes only documents of generation 0: pages
  and boards that had a live document before the gate opened and were never reset since. Every page
  or board first opened live after the gate opened has a drawn generation, so on those — nearly
  every page edited after the gate — it opens read-only. When its document's generation moves it is
  closed `4403` and stops. Its saves on documents of another generation are refused (`first_party`,
  no `live_generation`). This is the one place where the concept's rule that an older client keeps
  working (README §1.2) does not hold; O-4 says what such a tab loses.
- **A newer client against an older server** — no `103` arrives; today's path; no new member sent.
- **The contract step** goes into `versioning-release.md`, "Scheduled contract steps": the next
  release's first migration raises the floor to at least 0489, held by a test in the style of
  `TestTheSlimEntrysContractStepsAreDueOnTime`.

---

## 4. What a writer experiences with Part 1 alone

When a page is restored, its draft thrown away, an archive restored over it or personal data erased
from it, and only Part 1 is built:

- **The restore holds.** Every open editor and every later opener ends on the new text; no replay,
  reconnect, compaction, kept device state or save brings the earlier text back.
- **Words are lost.** A writer's editor starts again from the new text, and these words of that
  writer go:
  1. what it typed after its last save went out — up to the last 1.5 s before the reset, and
     everything typed between the reset and the moment its editor learns of it (the ring's delay,
     at most 30 s if a ring is lost);
  2. what it typed into a page whose save was refused because its generation moved;
  3. what a device kept unsent for the page under an earlier generation (typed offline, or in a tab
     closed before it was answered, or in a page kept and written offline): the records are deleted
     at the first opening after the reset;
  4. on a board, the scene drawn since its last save.
  The words saved before the reset stay in the page's history; nothing else of them is kept.
- **Whether the person is told.** A writer with the page open is told once, with
  `app.pages.live_moved_lost` where its editor showed text it had not seen saved, else with the
  plain `live_moved_*` sentence. A device whose kept records are deleted at an opening says
  `app.pages.live_moved_lost` too. A writer who left the page in the moment before its editor
  learned of the reset — its teardown save refused — is told nothing.
- **What that leaves unmet.** Requirement 2, "no words are dropped silently: words a restore
  overrides are merged where that is well-defined or handed back to that person as a draft, and the
  person is told", is met only as far as the telling goes: the words are not handed back, and the
  writer who left in that moment is not told. Every other requirement — the restore never undone,
  no lock, exactly once, every door, old and new sides, the rules — is met by Part 1.

## 5. Sequences (Part 1)

S = the server, W = a writer's client of this build, R = the restore's caller. *Reset* = a new
generation g′ with its seed owed, written in the door's transaction, ringing at commit. "With Part
2" names what Part 2 adds for the person.

| Case | Who sends what | What the person sees |
|---|---|---|
| One writer connected | R to S: the restore; S writes body, version and reset, commits, rings. S at W's catch-up: head g′ is not W's g, close `4409` cause `restore`. W: fresh document; opens stating none. S: `103` (g′, owed, text); no snapshot, no log; `SyncStep1`. W: no answer; waits up to 400 ms; seeds; `104`. S: `Seed` stores the snapshot at base + 1, rings; `105`. W editable. | `app.pages.status_reopening`, then the restored text, and `app.pages.live_moved_restore`, or `app.pages.live_moved_lost` where unsaved text went. With Part 2: the draft banner instead of the loss |
| Several writers | Each as above until the wait. The first `104` stored wins, gets `105`, and its seed rings; every other connection at the base receives the seed snapshot by catch-up, and a writer still waiting takes it and seeds nothing. A `104` already sent meets `head_seq` past `base_seq`: close `4409`; the client discards its seed and opens again stating none, silently. | The same; a late seeder's wait is one round trip longer |
| No writer connected | Reset only. A reader reads the body, which is the restored text. The next writer to open gets `103` (owed, text) and seeds. | The restored text |
| A writer dropping mid-way | During the wait, or after its `104` and before `105`: it discards its document and opens again stating none, silently. If its seed was stored, it receives it as the snapshot; if not, the seed is still owed and it or another writer seeds. A save it captured before the restore and that lands after: names g, refused `409`, nothing written. | One announcement only. Its unsaved text of before the reset is lost and told (§4); with Part 2, in its draft |
| Two restores in a row | Reset to g1 (owed), then to g2 (owed; `base_seq` the same head if g1 was never seeded). A `104` under g1 meets `generation` g2: close `4409`; open again, `103` with the second restore's text. | The second restore's text |
| An older tab | Gate open, document reset: its catch-up ends it with `4403 realtime.generation_moved:restore`. Its save is refused `409`. A reconnect after a network drop opens read-only. | `app.pages.status_refused` (its own words); its save fails; see O-4 |
| An older server | No `103`. W runs today's path, its subprotocol unread, no `live_generation`; the web app's own restore writes into its editor as today. | Today's behaviour |
| A kept device state | W opens with a kept whole state or kept words of generation g, stating g. S: `103` (head g′), then `4409` before handing anything out. W: the kept state and the kept words of g are deleted; a fresh document opens stating none. A record without a generation states legacy and is admitted by a generation-0 document or by a page that never got an update. | The current text and `app.pages.live_moved_lost`. With Part 2: the draft banner |
| Kept words of a page never written | A device kept words (its own seed and typing) for a page that never got an update, before the gate opened. After it opens, W states legacy; S materializes the row and admits legacy on a row that holds nothing; `103` owed; W's document holds the kept words, so it seeds with its whole state. | Its words, as the page's text |
| A compaction in flight | S asked `101` under g; the reset; W answers `100` under g. `Compact(held g)`: the guarded statement matches no row; close `4409`. Not stored. | As for one writer |
| An archive import, `MERGE` over an open page | In the batch writing that page: the page or draft is overwritten, then the reset (cause `import`); commit rings; W closed `4409`; opens again; seeds from the archive's text. | `app.pages.live_moved_import`; the archive's text |
| An archive import, `MERGE` over an open board | The batch overwrites the scene and resets; W closed `4409`. Its teardown does not save; a save already in flight names g and is refused. It reads the scene from the server again and seeds from it. | `app.whiteboards.status_reopening`; the archive's scene; its unsaved drawing lost and told. With Part 2: its draft |
| An archive import, `REPLACE_TENANT` | The live documents are emptied and come from the archive with drawn generations; W's next write or catch-up finds no row or another generation, `4409`; sign-ins end (`backup-restore.md` §8.3). | Signed out; on return the archive's pages |
| An erasure | `stripPage` locks the page, writes the stripped texts, resets (cause `erasure`), deletes the earlier generations' rows. W closed `4409`. | `app.pages.live_moved_erasure`; the stripped text |
| Leaving right after a restore | W's teardown save names g and is refused; the component is gone. | Nothing; the words are lost. With Part 2: the draft at the next opening |
| A discard racing a save | Discard and save both lock the page. Save first: the draft takes the save's text, then the discard deletes it and resets; W is closed. Discard first: the save names g, refused `409`. | The published text; W's unsaved text lost and told. With Part 2: its draft |
| An empty body | Restore or discard to an empty text: the seed is owed with an empty text; the first writer seeds the empty document's state and is editable at `105`. | An empty page, writable |
| A body at the size bound | A 1 MiB body (`core/domain/model/knowledge/Page.go:34`): its seed is stored as the snapshot, bounded by 32 MiB (T-2). | The restored text |
| A seed above the bound | W's state is above 32 MiB: W sends `106`, not `104`; S counts it once; the seed stays owed and is read again from the body at every opening. | The page read-only with `app.pages.status_too_large`; writable again once a smaller text is written |

## 6. Words (Part 1)

The shipped locales are `en` and `de` (`locales/`). New keys:

- `realtime.generation_moved` — the problem and close reason; parameter `cause`.
  - en: `{cause, select, restore {This page was brought back to an earlier version meanwhile. It
    opens again as it now stands.} discard {The draft of this page was thrown away meanwhile. It
    opens again as published.} import {This page was restored from a backup meanwhile. It opens
    again as it now stands.} erasure {This page was changed meanwhile to remove personal data. It
    opens again as it now stands.} other {This page changed meanwhile. It opens again as it now
    stands.}}`
  - de: `{cause, select, restore {Diese Seite wurde inzwischen auf eine frühere Version
    zurückgesetzt. Sie öffnet sich neu, wie sie jetzt ist.} discard {Der Entwurf dieser Seite
    wurde inzwischen verworfen. Sie öffnet sich neu, wie sie veröffentlicht ist.} import {Diese
    Seite wurde inzwischen aus einer Sicherung wiederhergestellt. Sie öffnet sich neu, wie sie
    jetzt ist.} erasure {Diese Seite wurde inzwischen geändert, um personenbezogene Daten zu
    entfernen. Sie öffnet sich neu, wie sie jetzt ist.} other {Diese Seite hat sich inzwischen
    geändert. Sie öffnet sich neu, wie sie jetzt ist.}}`
- `app.pages.status_reopening` — en "Opening the page as it now stands…"; de "Die Seite öffnet sich
  neu, wie sie jetzt ist …".
- `app.whiteboards.status_reopening` — en "Opening the whiteboard as it now stands…"; de "Das
  Whiteboard öffnet sich neu, wie es jetzt ist …".
- `app.pages.live_moved_restore` — en "Someone brought this page back to an earlier version."; de
  "Jemand hat diese Seite auf eine frühere Version zurückgesetzt."
- `app.pages.live_moved_discard` — en "Someone threw the draft away; the page is as published."; de
  "Jemand hat den Entwurf verworfen; die Seite ist wie veröffentlicht."
- `app.pages.live_moved_import` — en "This page was restored from a backup."; de "Diese Seite wurde
  aus einer Sicherung wiederhergestellt."
- `app.pages.live_moved_erasure` — en "This page was changed to remove personal data. Text you had
  not saved yet was not kept."; de "Diese Seite wurde geändert, um personenbezogene Daten zu
  entfernen. Text, den du noch nicht gespeichert hattest, wurde nicht behalten."
- `app.pages.live_moved_lost` — en "This page changed while you were writing. Text you had not saved
  yet was not kept."; de "Diese Seite hat sich geändert, während du geschrieben hast. Text, den du
  noch nicht gespeichert hattest, wurde nicht behalten." Part 2 replaces it for every cause but the
  erasure.
- `app.pages.status_too_large` — the status line of a page whose seed is above the bound;
  parameters `size` and `max` in MiB. en "Too large to edit live: this page's live state is {size}
  MiB, more than {max} MiB. It stays readable; a shorter version, or splitting it into several
  pages, makes it writable again."; de "Zu groß zum gemeinsamen Bearbeiten: Der Live-Zustand dieser
  Seite ist {size} MiB groß, mehr als {max} MiB. Sie bleibt lesbar; eine kürzere Version oder das
  Aufteilen in mehrere Seiten macht sie wieder bearbeitbar." The page's screen state: the body
  read-only, the status line with these words, no reconnect loop. A board owes no seed and has no
  such state.

Kept as they are: `app.pages.status_refused` (an older tab), `app.pages.status_unsent`,
`app.pages.version_restored`, `app.pages.draft_discarded`, `realtime.snapshot_too_large` (a
compaction's refusal, unchanged).

**Focus and announcing.** While reopening, the body is read-only and keeps the caret's block in
view; the `live_moved_*` sentence is said once through the announcer; `status_too_large` is said
once when it first shows.

## 7. Use-case sentences (Part 1)

Each change is the owner's (O-2, O-P). Where Part 2 is built too, §16 gives the wording that
replaces these.

**UC-DOC-02, Goal.**
- Today: "Several people write one page at the same moment and each sees the others' words arrive,
  without one overwriting another, and an edit made offline merges when the device is back."
- Proposed: "Several people write one page at the same moment and each sees the others' words
  arrive, without one overwriting another, and an edit made offline merges when the device is back,
  unless the page was brought back to another text meanwhile."

**UC-DOC-02, How to check 3.**
- Today: "Words typed offline in an open page join it when the device is back."
- Proposed, Part 1 alone: "Words typed offline in an open page join it when the device is back;
  when the page was restored, its draft thrown away, restored from a backup or stripped of personal
  data meanwhile, they are not kept, and their writer is told."
- Proposed, Part 1 with the concept's point 9 (a kept page writable offline): "Words typed offline
  join the page when the device is back - in a page open when the connection went, and in one opened
  offline that this device kept from an earlier opening; when the page was restored, its draft
  thrown away, restored from a backup or stripped of personal data meanwhile, they are not kept,
  and their writer is told."
- Point 9 alone keeps its own sentence (README, point 9).

**UC-DOC-06, Goal.**
- Today: "Every page keeps its history, a person compares two of its versions and brings an older
  one back without losing anything written since."
- Proposed: "Every page keeps its history, a person compares two of its versions and brings an older
  one back without losing anything saved since; what a writer had on screen and not yet saved is
  not kept, and that writer is told."

**UC-DOC-06, How to check 4.**
- Today: "Bringing an older version back makes it the page's newest version and keeps every version
  in between."
- Proposed: "Bringing an older version back makes it the page's newest version and keeps every
  version in between; whoever has the page open continues from the version brought back, through
  every door."

**UC-DOC-15, How to check 3.**
- Today: "A writer publishes a draft - it becomes the page and a version of its history - or throws
  it away, the page staying as published; a page with nothing waiting is refused
  (`pages.nothing_to_publish`)."
- Proposed: "A writer publishes a draft - it becomes the page and a version of its history - or
  throws it away, the page staying as published and every open editor continuing from it; a page
  with nothing waiting is refused (`pages.nothing_to_publish`)."

**UC-PRV-01, How to check 13.**
- Today: "The intake's first line *From: name <address>* is also removed from a page that carries it
  - from its body, its draft and every version that opens with it, the rest of each text kept - and
  the page's live document is rebuilt from the stripped body, on the case and on `REQUESTER` expiry
  alike; a hold on the workspace keeps it all (decision: the owner's sixth answers 11)."
- Proposed: "The intake's first line *From: name <address>* is also removed from a page that carries
  it - from its body, its draft and every version that opens with it, the rest of each text kept -
  and the page's live document is rebuilt from the stripped body: whoever has the page open
  continues from it, no save or update written before the removal is stored after it, and what they
  had not saved is not kept; on the case and on `REQUESTER` expiry alike; a hold on the workspace
  keeps it all (decision: the owner's sixth answers 11)."

**UC-BAK-06, Where it ends** — a new item:
- Proposed: "A page or a whiteboard comes back with its text; the history of its live document comes
  back only with a replace or a new workspace."

UC-DOC-02 checks 1, 2 and 4, UC-DOC-15's Goal and its other checks, UC-BAK-05 and UC-BAK-06's checks
read true as they stand.

## 8. The owner's points (Part 1, and the parts)

**O-P — How the two parts are released.**
- (1) *Part 1 now, Part 2 as its own step with its own review.* A restore always reaches every open
  editor; R-1, R-2 and R-3 close. Until Part 2, a writer loses the text §4 lists, is told in every
  case but one (leaving in the moment before the editor learns), and requirement 2 stays unmet as §4
  says. The use-case sentences of §7 hold.
- (2) *Both together.* Nothing is lost that §15 does not name, and the person gets the words back
  as a draft. Part 2's last corrections are unreviewed; a defect found after release would sit in
  the device's store, where other people's words are.
- (3) *Defer both.* Today stays: a restore through a script, MCP, `hubctl`, a discard and an
  archive is undone by the next writer's save; R-1 and R-2 keep locking documents; R-3 keeps
  writing an erased line back.
- Recommendation: (1). The undone restore and R-3 (a privacy defect) are worse than a told loss of
  the last unsaved moment, and Part 2 is the part that needs another review.

**O-1 — The release gate.** The generation starts working in the release after this one.
- (1) *Gate* — nothing an older binary misreads is written; until the floor moves, restores keep
  today's gap and R-3 stays open; R-1 and R-2 close at once for every restore job this release's
  pods run (a job a pod of the release before claims keeps them).
- (2) *No gate* — live at once; during each rollout an older pod hands out an earlier generation's
  rows beside the new ones, stores an older client's updates into a new generation, and refuses
  newer clients' saves with `422`.
- Recommendation: (1).

**O-2 — Every restore, discard, archive restore and erasure ends the open editors' sessions.** The
writers' editors open again on the new text, the web app's own restore included, where today it
merges into the open editors. The alternatives are (1) *as designed* or (2) *no generation*, which
keeps today's gap; merging the open words into the new text is not an option of this design (§2).
Recommendation: (1). It changes the use-case sentences of §7.

**O-4 — Tabs of an earlier release.** This is the exception to the concept's rule that an older
client keeps working (README §1.2). After the gate opens, an older tab writes only pages and boards
that had a live document before the gate opened and were never reset since. Every page or board
first opened live after the gate opened has a drawn generation, so an older tab is read-only on
nearly every page or board edited since; when a generation moves under it, it is closed and stops;
its saves on such documents are refused; and its unsaved words are lost when it leaves, because its
kept-words count is 0 after the refusal and leaving asks nothing (`live.ts:391-401`,
`apps/webapp/src/lib/data/unsentdocs.ts:43-49`). Such a tab is one left open, without a navigation,
from before this release's rollout until after the next release's rollout opened the gate. An
installed app ships its web app in its binary, so it is such a client until it is updated
(P-S5-30).
- (1) *Accept.* The tab says `app.pages.status_refused` in its own words and loads the newer release
  at its next navigation (`apps/webapp/src/lib/frame/release.ts`).
- (2) *Keep the gate closed one more release.* Such a tab becomes rarer still; the fix and R-3's
  closing come a release later.
- (3) *Tell older tabs to reload.* Not possible with what an older tab ships: the server can only
  close its connection and refuse its saves, which it shows as `status_refused` and a failed save;
  no message makes it reload.
- Recommendation: (1).

**O-6 — `MERGE` and `SELECTIVE` bring back a page's and a board's text, not their live documents'
history.** (1) As designed — closes R-1 and R-2, and every restored text starts a fresh generation.
(2) Bring the archive's log into a new generation after today's head, numbering its places anew —
more import code for a history nobody reads. Recommendation: (1). It adds the sentence of §7 to
UC-BAK-06.

**An ADR** records why a generation and not an applied update (§2); its rule goes to
`docs/architecture/offline-sync.md` §13 and the erasure's to `docs/architecture/data-protection.md`
in the same pull request.

## 9. Tests (Part 1), each seen red first

**Server** (`presentation/realtime/Handler_test.go` with the service's fakes; Testcontainers in
`test/integration/live_restore_test.go`, new; the use cases' table tests):

| Requirement | Test | Red today because |
|---|---|---|
| A restore reaches open writers | *A restore while a writer is connected: its next update is not stored and it is closed `4409`* (Testcontainers, real use case and service) | the update is stored (`Documents.go:208`) |
| No replay | *An opening after a restore hands out `103` and nothing of the earlier generation; the first catch-up reads after the base* | `Open` reads from the snapshot, `catchUp` from 0 |
| No stale reconnect | *An opening that states an earlier generation gets `103` and is closed `4409` before anything else* | the opening states nothing |
| No compaction undoes it | *A snapshot sent under the earlier generation is not stored* | `Compact` checks coverage only |
| No body save undoes it | *A save naming the earlier generation is refused `409`; a first-party save without it on a reset page too; a script's is written* (REST door test) | saves are blind |
| No board save undoes it | *A board connected through a `MERGE` overwrite ends on the archive's scene: its in-flight save is refused and its teardown does not save* | `saveScene` names no version |
| Every door | *A discard, an erasure and an archive `MERGE` each start a generation; the doors' parity covers REST, MCP and `hubctl`* | no door touches the document |
| T-PRV, the erasure | *A writer connected through an intake-line erasure: its next update and its body save leave no address in the body, the versions or the live document* | R-3 |
| R-1 | *A `MERGE` overwrite of a page whose document grew since the archive: a writer appends afterwards and opens on the archive's text* | the primary-key collision |
| R-2 | *A `MERGE` skip writes no live-document row* | the archive's rows past the head |
| Order of the archive | *A writer connected through a `MERGE` overwrite ends on the archive's text, not on the text before* | — new |
| Exactly once | *Two seeds for one generation: one stored, the other closed `4409`; the stored seed is a snapshot at base + 1 and no update row* | two seeds are both stored |
| Exactly once across a drop | *W2's seed refused while its network is down; W2 reconnects stating `Known(g)`: refused before any hand-out; stating none: receives the seed, and nothing more is stored* | — new |
| The seed rings | *A second writer waiting on an owed seed receives the first writer's seed by catch-up and sends no `104`; a reader receives it within the ring* | nothing rings on a seed |
| Seed after compaction | *A connection at the base after the generation was seeded and compacted receives the newest snapshot first* | — new |
| No lock | *An empty restored body seeds and the editor becomes writable; a seed of 1 MiB of body is stored; `106` twice in one connection is counted once* | — new |
| Legacy on a fresh page | *An opening stating legacy on a page with no row is admitted and asked for the seed* | — new |
| The race | *A discard and a save interleaved: the discarded draft does not come back* | discard takes no lock |
| Older client | *An unannounced opening on a document of a drawn generation is read-only; on a move it is closed `4403`* | no announcement |
| Gate | *Gate closed: no `103`, no reset, `stated` unread* | — new |
| Retention | *An earlier generation's rows go 30 days after its reset without a new snapshot* | rows stay |
| Rules | cross-tenant negative tests for every new port method; `gate-architecture`; no log line or label carries a seed text | — |

**Client** (`packages/editor/test/live.test.ts`; `apps/webapp` unit tests):

| Requirement | Test | Red today because |
|---|---|---|
| States its generation | *A reconnect offers `hubtask.generation.<n>` for a document the server handed out; a kept whole state of n offers n; a fresh document `none`; a filled one without a generation `legacy`* | nothing is offered |
| Moved | *`4409` gives `onMoved` and a fresh document, no failure counted; the kept whole state and kept words of the earlier generation are deleted; a second `4409` within 10 s waits* | unknown code, retried with the document |
| Seed once | *A seed owed: no update and no empty answer sent; one `104` after the wait; read-only until `105`; a seed arriving first is taken and none sent* | the seed goes out as an update |
| Seed not carried | *A close of any kind before `105`: the seeded document is discarded and the next opening states none, with no announcement* | — new |
| Too large | *A seed state above 32 MiB is not sent; `106` is sent; the page is read-only with `status_too_large`* | — new |
| Empty body | *An empty seed text sends the empty document's state and turns writable at `105`* | a blank body seeds nothing |
| Kept words moved | *Kept words of g against `4409`: the records are deleted and `live_moved_lost` is said* | kept words are applied and sent |
| Saves | *The editor's save names its generation and reads the text when the timer fires; a `409` stops saving and says `live_moved_lost`* | `PageEditor.svelte:232-235` |
| Starts | *With the gate open, Use a start is offered only while the editor is live and writes the body only through it* | `PagesView.svelte:318-321` PATCHes the body |
| Board | *A board closed `4409` does not save on its teardown and reads its scene from the server before it seeds* | it saves on teardown and seeds from the scene read at mount |

**Walk** (`docs/evidence/README.md`): `pagehistory` — two writers type, a restore through `hubctl`,
both end on the restored text; then a discard; then an erasure on a page with an intake line. Not
committed; the tests above prove the checks.

## 10. Tried before Part 1 is built

All seven ran on 2026-12-23; the numbers are in `stages/s5.md`, *Measurements*. T-1, T-3, T-4, T-5
and T-7 came out as designed, T-2 with its third outcome, T-6 with a leak in the web app's keeper.
What the outcomes below did not foresee is P-S5-32 to P-S5-37 there.

- **T-1 The empty encodings.** Encode an empty document's state and the difference of two equal
  documents. *Both the two bytes `00 00`*: `IsEmptyUpdate` compares with them, and the empty seed is
  those bytes. *Other bytes*: the check compares with what was measured. *An empty state of zero
  bytes*: the client seeds an empty page with one empty paragraph instead, and the snapshot check
  holds.
- **T-2 The size of a seed** — the bound is the snapshot's, 16 MiB (`schema.sql:1679`;
  `Document.go:58`; the read limit `Handler.go:156`), because the seed is stored as a snapshot. The
  measurement: the whole state of a 1 MiB body (`Page.go:34`) built through the editor, in five
  shapes — prose; one-word paragraphs; 2,000 blocks of a handbook; dense links and marks; one large
  table. The same state is what a compaction of that page sends today, so the bound is already the
  page's bound.
  - *Every shape at most 12 MiB*: as designed; a test pins the largest shape below the bound.
  - *A shape between 12 and 16 MiB*: as designed; the counter `too_large` and its alert watch the
    margin.
  - *A shape above 16 MiB*: that page cannot be compacted today either. The snapshot bound rises to
    the measured largest state rounded up to the next power of two, in two migrations of this
    release — 0496 adds the wider check `NOT VALID` and drops the narrower one, which would refuse
    every state the wider is for and which no older binary's write needs, 0497 (`NO TRANSACTION`)
    validates it. `MaxSnapshotBytes` and the read limit follow. No door refuses a restore for
    size. *This one came true*: 26.55 MiB for a table of empty cells, so the bound is 32 MiB.
  - At run time a state above the bound (a shape nobody measured) is never sent: the client sends
    `106` with its size and shows `app.pages.status_too_large`; the server counts it once per
    connection and generation (`too_large`, alerted) and the connection stays open. The page stays
    readable, the seed stays owed and is read again from the body at every opening, so any later
    write of a smaller text — a restore, a script's write — makes it seedable. No other document is
    affected.
- **T-3 Seeding is synchronous.** Whether the editor's `setContent` writes into the document within
  the call. *Yes*: `seed(apply)` as designed. *No*: it keeps `#onUpdate` suppressed until the first
  document update after `apply`, with a 2-second deadline, then encodes.
- **T-4 Seeding a read-only editor.** Whether `setContent` applies with the editor not editable.
  *Yes*: as designed. *No*: the editor is made editable for the seed while the read-only overlay
  holds input until `105`.
- **T-5 The offered subprotocol.** That the server's accept answers `hubtask.v1` with
  `hubtask.generation.*` offered too, and that browsers send it with the bearer. *Not*: the client
  states its generation in its first message, and the server holds every hand-out until it arrives,
  with the handler's write deadline.
- **T-6 The restart.** Tear down and build editor, connection and document 50 times: no listener,
  socket or awareness state left, the caret back in its block. *A leak*: fixed before building on
  it.
- **T-7 Varuints.** That the client's decoder reads a varuint up to 2^53 − 1 exactly. *Not*: the
  generation is drawn below 2^31.

---

# Part 2 — Drafts and kept words on the device, and the erasure count

Part 2 builds on Part 1 and changes no server rule of it. It hands back what Part 1's restart takes
from a writer's screen, and it keeps that hand-back from holding erased or foreign words.

## 11. Today, on the device

- A session that ends without the person choosing it — an expiry, an administrator's revocation, a
  refused credential, the end a `REPLACE_TENANT` causes — calls `engine.release()`
  (`apps/webapp/src/lib/session.svelte.ts:663-672,714-731`), which keeps the account's store only
  while the sync queue owes changes and otherwise deletes it whole, the device's own collections
  included (`packages/sync-engine/src/SyncEngine.ts:1488-1496`). A page's and a board's live writes
  are never queued, so such an end deletes kept unsent words. Another account signing in deletes
  what a kept store held (`apps/webapp/src/lib/platform/browser.ts:152-158`).
- Every refused refresh answers one code, `auth.refresh_failed`, whatever the reason: unknown,
  reused, expired, revoked and disabled are the same bytes on purpose
  (`core/application/service/identity/Session.go:814-820`). The web app's end handler receives no
  code at all (`apps/webapp/src/lib/data/engine.ts:41`; `session.svelte.ts:663-672`). The client
  cannot tell an end that left the person's access from one that took it.
- The device's copy deletes a record and, for an entry or a board, what hangs off it
  (`packages/sync-engine/src/replica.ts:276-292`); a revoked root takes its subtree and passes over
  the device's own collections (`:300-330`). Kept unsent words of a page whose record goes stay.
- A restricted page is in no copy: the walk leaves it out and its records are deletions
  (`docs/architecture/offline-sync.md` §13; `core/application/service/knowledge/Locator.go:28-31`).
- **R-4 — Two tabs overwrite each other's kept words** (closed by stage 5, P-S5-22; read on `main`
  before it). Kept unsent words are one record per
  document, `<kind>:<id>` (`apps/webapp/src/lib/data/unsentdocs.ts:13-21`), and each save replaces
  it with the saving tab's own words. Two tabs of one account with words kept for the same page —
  offline, or closed before they were answered — leave only the last tab's words; the other's are
  gone without a word. Part 2 closes it by keeping every record per tab; it needs no gate.

## 12. The design (Part 2)

### 12.1 The draft

- **What it holds.** The text the editor showed (a page's Markdown, a board's scene), the page or
  board, its hub (`containerId`), the moment, the generation and the erasure count it was written
  under, and the tab key that wrote it.
- **When it is written.** A page: after every pause of 1.5 s in which the editor's text differs
  from what this editor last saw saved, *before* the save is sent; it is deleted when a save of
  exactly that text succeeds. A board: at most every 10 s, and only when its scene changed since the
  last mirror (T-6b measures a 4 MiB scene's write). On a moved generation (`4409`, a refused save,
  a moved kept record) the last text is written once more and kept, unless the erasure count moved
  (§12.3).
- **Where it is kept.** Collection `live_draft` in the account's own store, keyed
  `<kind>:<id>:<tab>`, named in `OWN_COLLECTIONS` (`packages/sync-engine/src/replica.ts:35`): a
  reload keeps it, and the emptying of the device's copy — after an archive restore, a cursor too
  old — keeps it. Where the browser refuses a store, it lives as long as the tab
  (`apps/webapp/src/lib/data/unsentkeeper.ts:13-17`).
- **Tab keys.** Each tab draws a key at load and keeps it in session storage, so a reload keeps it.
  A duplicated tab copies session storage, so at load each tab also takes the browser's lock named
  after its key, if free; a tab that finds the lock held by a live tab draws a new key. A tab writes
  and deletes only its own drafts; Part 1's kept unsent words take the same keys (R-4): an opening
  applies every tab's records of the document (the CRDT takes the same update twice without harm)
  and deletes every record its answer carried; a tab still open writes its own again at its next
  change.
- **When it is shown.** When the page opens on a generation other than the draft's, with the same
  erasure count, and its text differs both from the page's text as it now opens and from the text it
  was mirrored against. Every kept draft of the document on the device, from any tab, is listed,
  newest first. An opening at the same generation, once every tab's kept unsent words were applied,
  deletes every tab's drafts of that document at that generation: the live document holds what
  their mirrors did.
- **What a person can do** with each kept text: *Show* opens it read-only beside the page with
  *Copy text*; *Keep as a new page* makes a page beside this one with that text and the title
  `app.live.draft_kept_title` (an ordinary page create, in the history and the search); a board's
  *Keep as a new whiteboard* makes a board of the kept scene; *Discard* asks
  `app.live.draft_discard_confirm` first. The banner stays until each kept text is dealt with.
  Part 1's `app.pages.live_moved_lost` is no longer said where a draft is kept.
- **Leaving** asks first only for drafts a banner shows; a mirror of the current generation is not
  counted.
- **The bound.** A device holds at most one draft per document and tab key; a draft lives only from
  a moved generation, a refused save or a dead tab's mirror until the next opening of its document,
  an act of the person, or one of the removals of §12.2. Nothing bounds the number of documents a
  device keeps drafts for; the account menu lists every kept text under *Kept texts*
  (`app.live.drafts_waiting`), so a person can see and clear them without opening each page.

### 12.2 Kept whole states

The concept's kept live documents (#1796, #1973; `live_state`, not one of the device's own
collections) carry, beside the generation Part 1 gives them (§3.5 client step 1), the erasure count
the page's `103` named when the state was kept. A kept state is never shown as a draft: it holds
other people's words of a text that may no longer stand. When the generation moved, Part 1 deletes
it (§3.5 client step 3) and the person's own unsent words of it become the draft. When the erasure
count differs from the page's, it is deleted unseen together with those words. It leaves with its
document's record, a revoked root, the copy's emptying and the store, as the kept live documents'
own design says.

### 12.3 When a draft or kept record is removed

Drafts hold other people's words; kept unsent words hold the person's own. Both go:
- **with their document's record:** whenever the device's copy deletes a page's or a board's record
  (`replica.ts:276-285` — a page restricted against the person, moved out of reach, trashed and
  purged), it deletes that document's drafts and kept records, as it deletes a board's comments
  (`:287-292`);
- **with a revoked root:** the revocation path also deletes every draft and kept record whose
  `containerId` lies under the root, and every one whose key names a page or board the copy files
  under it (`:300-330`);
- **when the server refuses the document:** at each sign-in and after each revocation, the device
  reads each document it holds drafts or kept records for that is not in its copy (a restricted
  page); a `403` or `404` deletes them. The bound of §12.1 bounds these reads;
- **with the store:** at sign-out, and at every end of a session nobody chose (O-3);
- **with the erasure count** (§12.4).
Where anything was removed by a record's deletion, a revocation or the server's refusal, the person
is told `app.live.drafts_removed_access` beside the copy's own notice. Emptying the device's copy
removes none. UC-SYN-04 check 1 holds as written.

### 12.4 The erasure count

- **What and where.** `page.live_erasures` counts the personal-data erasures applied to the page.
  It is a number and holds nothing of the person or the text. It lives on the page row, which every
  door that brings a page back writes, so it outlives every head row: a head row deleted with its
  page (`0267`), emptied by `REPLACE_TENANT`, made anew by `Materialize` or a reset, never carried
  it. Only `stripPage` raises it, in its transaction. The archive carries it with the page;
  `ImportPage` writes the archive's value on an insert (`SELECTIVE`, `MERGE`, a page trashed,
  purged and brought back) and `GREATEST(current, archive)` on an overwrite, so a restore never
  lowers it. Only `REPLACE_TENANT` and `NEW_TENANT` write the archive's value whole, together with
  the archive's own page texts; whether those texts hold an erased line is the deletion journal's
  question ("Not known"), not the count's.
- **How it travels.** The page's locator answers it beside the place (`Place.Erasures`;
  `Locator.go:23-53` reads the page row already), so `Open`, `Since` and `Append` have it; a board
  answers 0. `103` appends it as one varuint after its last field. The `4409` reason appends
  `:<erasures>`, and the `409` of a save carries it as a parameter.
- **What the device does.** At every opening, `103` brings the count before anything is applied;
  every draft, kept record and kept whole state of the document whose count differs — or that has
  none while the page's is not 0 — is deleted and never shown. A `4409` or a refused save carrying
  a count other than a record's does the same. An opening that brings no count (a server without
  Part 2) shows no draft and deletes none.

```sql
-- C_page_live_erasures.sql
-- The personal-data erasures applied to a page (UC-PRV-01 check 13): a device deletes every kept
-- text of the page written under another count. On the page row, so no head row made anew resets
-- it. Expand only; validated by D.
-- +goose Up
ALTER TABLE page ADD COLUMN IF NOT EXISTS live_erasures integer NOT NULL DEFAULT 0;
-- +goose StatementBegin
DO $$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'page_live_erasures_check') THEN
    ALTER TABLE page ADD CONSTRAINT page_live_erasures_check CHECK (live_erasures >= 0) NOT VALID;
  END IF;
END $$;
-- +goose StatementEnd
-- +goose Down  (forward only)
```

```sql
-- D_page_live_erasures_valid.sql
-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE page VALIDATE CONSTRAINT page_live_erasures_check;
-- +goose Down  (forward only)
```

The page table is large; the column's default is a constant, so no row is rewritten, and the scan
runs in D without the ADD's lock. `TestARestoreWritesBackEveryColumnTheSchemaHolds` sees the column
named in `ImportPage`. Part 2's server pieces read the count only once the floor reaches C, as
Part 1 waits for 0489.

## 13. Sequences (Part 2)

| Case | What happens on the device | What the person sees |
|---|---|---|
| One writer connected, a restore | Its last text is mirrored before the `4409`'s restart and kept. | The restored text and the banner `app.live.draft_title` with its text |
| A kept device state | Records of g against `103` (g′, same count): their text goes to the draft; a kept whole state of g is deleted. | The current text and the banner; for a record without text, `app.live.draft_unplaced` |
| Leaving right after a restore | The mirror was written before the teardown save, which is refused; it stays. | The banner the next time the page opens on this device |
| Two tabs on one device | Each mirrors under its own key; a restore closes both; both keep their drafts; either tab lists both. | `app.live.draft_title` with a count of 2; each text acted on by itself |
| A duplicated tab | The copy finds its key's lock held and draws its own. | Nothing; its drafts are its own |
| A tab closed during a save | Its mirror stays under its dead key. The next opening at the same generation deletes it; at another generation it is shown. | Nothing, or the banner where it differs from the page |
| An erasure | The count rises; W is closed with it; its mirror, kept records and kept whole state carry the old count and are deleted. | `app.pages.live_moved_erasure`; no banner |
| A mirror from before an erasure, later a restore or a purge and `SELECTIVE` | The opening's `103` brings the page's count, kept on the page row; the mirror's differs and is deleted unseen. | The page as it stands; no banner |
| The page restricted against the person, or purged | The copy deletes the page's record, and its drafts and kept records with it; a restricted page not in the copy is found by the read at sign-in. | `app.live.drafts_removed_access` |
| A revocation of the hub | The hub's records go, and every draft and kept record filed under it. | `app.live.drafts_removed_access` beside the revocation's notice |
| A session ends nobody chose | The store goes with its drafts and kept words (O-3). | At the next sign-in, `app.live.drafts_removed_session` where any were removed |

## 14. Words (Part 2)

- `app.live.draft_title` — en "{count, plural, one {Your earlier text is kept on this device}
  other {# earlier texts are kept on this device}}"; de "{count, plural, one {Dein früherer Text ist
  auf diesem Gerät aufbewahrt} other {# frühere Texte sind auf diesem Gerät aufbewahrt}}".
- `app.live.draft_body` — en "The page changed while you were writing. What you had on screen and
  not yet saved is kept here."; de "Die Seite hat sich geändert, während du geschrieben hast. Was du
  auf dem Bildschirm hattest und noch nicht gespeichert war, ist hier aufbewahrt."
- `app.live.draft_from` — en "From {when}"; de "Von {when}".
- `app.live.draft_show` — en "Show"; de "Anzeigen".
- `app.live.draft_copy` — en "Copy text"; de "Text kopieren".
- `app.live.draft_keep_page` — en "Keep as a new page"; de "Als neue Seite behalten".
- `app.live.draft_keep_board` — en "Keep as a new whiteboard"; de "Als neues Whiteboard behalten".
- `app.live.draft_kept_title` — en "{title} (your earlier text)"; de "{title} (dein früherer Text)".
- `app.live.draft_discard` — en "Discard"; de "Verwerfen".
- `app.live.draft_discard_confirm` — en "Discard your earlier text? It cannot be brought back."; de
  "Deinen früheren Text verwerfen? Er lässt sich nicht zurückholen."
- `app.live.draft_unplaced` — en "Changes made on this device with an earlier version of Hubtask
  could not be placed on this page."; de "Änderungen, die auf diesem Gerät mit einer früheren
  Version von Hubtask gemacht wurden, ließen sich nicht in diese Seite übernehmen."
- `app.live.drafts_waiting` — en "Kept texts"; de "Aufbewahrte Texte".
- `app.live.drafts_removed_access` — en "Text you kept on this device for pages you can no longer
  open was removed."; de "Text, den du auf diesem Gerät für Seiten aufbewahrt hattest, die du nicht
  mehr öffnen kannst, wurde entfernt."
- `app.live.drafts_removed_session` — en "Your session ended. Text that was kept on this device and
  not yet saved was removed with it."; de "Deine Sitzung ist beendet. Text, der auf diesem Gerät
  aufbewahrt und noch nicht gespeichert war, wurde dabei entfernt."
- `app.live.drafts_kept_hint` — the sign-out dialog's added line: en "Text kept on this device and
  not yet saved is removed when you sign out or your session ends."; de "Text, der auf diesem Gerät
  aufbewahrt und noch nicht gespeichert ist, wird entfernt, wenn du dich abmeldest oder deine
  Sitzung endet."

**Focus and announcing.** The draft banner is a region named by `app.live.draft_title`, reached by
Tab after the page's title, each kept text a group with its moment (`app.live.draft_from`) and its
three buttons in reading order.

## 15. The owner's points (Part 2)

**O-3 — Every path where words leave a person's reach, with Part 2 built.**
1. **Every end of a session deletes the device's store**, and every draft and kept word with it: a
   sign-out always; every end nobody chose — an expiry, an administrator's revocation of the
   session, a refused credential, the end `REPLACE_TENANT` causes — whenever the sync queue owes no
   change, which is the usual case, because live writes are never queued
   (`session.svelte.ts:714-731`; `SyncEngine.ts:1488-1496`).
2. A browser that refuses a store keeps drafts as long as the tab.
3. A device that never opens the page again keeps its draft there and nowhere else, listed under
   *Kept texts*.
4. A tab that dies within 1.5 s of its last keystroke (10 s on a board), after the words were stored
   live and before the mirror was written: the words are in the earlier generation's log only, in no
   version and on no device, and go 30 days after the reset.
5. Words kept by a client older than this build, on a page reset before the device opened it again:
   the record holds updates without their base and no text; they cannot be drawn.
6. Losing a page, a board or a hub removes their drafts and kept records (§12.3), the person's own
   words in them included.
7. An erasure keeps no draft (O-5).
- **For 1.** The client cannot tell an end that left access from one that took it: every refused
  refresh is `auth.refresh_failed` and the end handler gets no code (§11). So what can be built is
  (a): every end nobody chose deletes drafts and kept words, and the product says so — in the
  sign-out dialog (`app.live.drafts_kept_hint`) and at the next sign-in where anything was removed
  (`app.live.drafts_removed_session`; the client counts them before it deletes). The alternative is
  (b): the server tells the client which kind of end it was, so that drafts survive an expiry and go
  at a revocation. Its cost: a refused refresh would tell whoever holds a token whether it was
  revoked, expired or unknown, which the refusal hides on purpose today
  (`Session.go:814-816`) — a change to what authentication reveals, and a security decision. An
  option that keeps another person's words on a device after the person's access ended is not
  offered. Recommendation: (a).
- **For 4:** (a) accept; (b) mirror on every change instead of after a pause — one store write per
  keystroke. Recommendation: (a).
- **For 5:** (a) say `app.live.draft_unplaced` and delete the record; (b) apply the updates into the
  new generation, where the CRDT places what it can, as fragments; (c) delete without a word.
  Recommendation: (a).
- **For 2, 3 and 6:** accept; 6 is the copy doing what UC-SYN-04 promises.

**O-5 — An erasure keeps no draft.** A draft of an erased page holds what was on screen, the erased
line included. The page's erasure count rises with the erasure and outlives every head row. The
promise: from the erasure on, no device shows or offers text of that page written before the
erasure: a connected writer's mirror, kept records and kept whole state are deleted when it is
closed; a device away deletes them at its next opening of the page, before anything is shown; a
lost record, a revocation or the end of a session deletes them as §12.3 says. Until one of these
happens, such a record stays in the device's store, never shown. (1) As designed; the person's
unsaved text of that page is not kept, and `app.pages.live_moved_erasure` says so. (2) Keep the
draft, the erased line in it, until the person discards it. Recommendation: (1).

## 16. Use-case sentences with Part 2

Built together with Part 1, these replace the proposals of §7 for the same sentences.

**UC-DOC-02, Goal.** Proposed: "Several people write one page at the same moment and each sees the
others' words arrive, without one overwriting another, and an edit made offline merges when the
device is back; when the page was brought back to another text meanwhile, the edit is kept on that
device and offered to its writer instead."

**UC-DOC-02, How to check 3.**
- Proposed, Parts 1 and 2: "Words typed offline in an open page join it when the device is back;
  when the page was restored, its draft thrown away or restored from a backup meanwhile, they are
  kept on that device and offered to their writer, and when personal data was erased from it, they
  are not kept."
- Proposed, Parts 1 and 2 with the concept's point 9 (the one sentence that holds for both): "Words
  typed offline join the page when the device is back - in a page open when the connection went,
  and in one opened offline that this device kept from an earlier opening; when the page was
  restored, its draft thrown away or restored from a backup meanwhile, they are kept on that device
  and offered to their writer, and when personal data was erased from it, they are not kept."

**UC-DOC-06, Goal.** Proposed: "Every page keeps its history, a person compares two of its versions
and brings an older one back without losing anything written since: what was saved stays in the
history, and what a writer had on screen and not yet saved is kept on that writer's device."

**UC-DOC-06, How to check 4.** Proposed: "Bringing an older version back makes it the page's newest
version and keeps every version in between; whoever has the page open continues from the version
brought back, through every door, and what they had not saved is offered back to them on their
device."

**UC-DOC-15, How to check 3.** Proposed: "A writer publishes a draft - it becomes the page and a
version of its history - or throws it away, the page staying as published and every open editor
continuing from it, what a writer had not saved offered back to them; a page with nothing waiting
is refused (`pages.nothing_to_publish`)."

**UC-PRV-01, How to check 13.** Proposed: "The intake's first line *From: name <address>* is also
removed from a page that carries it - from its body, its draft and every version that opens with
it, the rest of each text kept - and the page's live document is rebuilt from the stripped body:
whoever has the page open continues from it, no save or update written before the removal is stored
after it, what they had not saved is not kept, and no device shows or offers text of the page from
before the removal - a device that kept some deletes it when it next opens the page; on the case and
on `REQUESTER` expiry alike; a hold on the workspace keeps it all (decision: the owner's sixth
answers 11)."

UC-SYN-04 check 1 ("their devices receive a revocation for that root and remove everything under it
from the copy") reads true as it stands.

## 17. Tests (Part 2), each seen red first

| Requirement | Test | Red today because |
|---|---|---|
| Kept state | *A kept record of g against `4409`: its text becomes the draft, the record goes; a kept whole state of g goes unseen* | kept words are applied and sent |
| Leaving | *The teardown save refused: the draft stays and shows at the next opening* | no draft exists |
| Two tabs | *Two tabs with unsaved text and a restore: both texts are kept and listed; two tabs' kept unsent words both survive* | one record per document (R-4) |
| A duplicated tab | *A duplicated tab draws its own key* | — new |
| Leftovers | *A dead tab's draft at the current generation is deleted at the next opening; leaving asks nothing for it* | — new |
| The erasure count | *An erasure, then a purge and a `SELECTIVE` restore of the page: the count stays; an opening deletes a mirror and a kept whole state from before the erasure and shows no banner* | no count |
| The count on overwrite | *A `MERGE` overwrite from an archive taken before an erasure leaves the page's count where it was* | — new |
| Record deleted | *The copy deletes a page's record: its drafts and kept records go and the notice says so* | records stay |
| Revocation | *A revocation of the hub: its drafts and kept records go and the notice says so* | revocation passes over own collections |
| Restricted page | *A draft of a page not in the copy answered `403` at sign-in is deleted* | — new |
| Copy emptied | *The replica emptied: `live_draft` stays* | the collection is not the device's own |
| Session end | *An end nobody chose with drafts waiting: they go, and the next sign-in says `drafts_removed_session`* | nothing is said |
| Board | *A board closed `4409` keeps its scene as its draft; its mirror is written at most every 10 s* | — new |

Files: `packages/sync-engine/test/replica.test.ts`, `apps/webapp/src/lib/data/livedraft.test.ts`
(new), `apps/webapp/src/lib/data/unsentdocs.test.ts`,
`apps/webapp/src/lib/pages/PageEditor.test.ts`,
`apps/webapp/src/lib/whiteboards/store/BoardStore.test.ts`,
`core/application/service/privacy/IntakeLines_test.go`, `core/application/service/backup/
Apply_test.go`, `test/integration/live_restore_test.go`.

## 18. Tried before Part 2 is built

- **T-6b The board's mirror.** Write a 4 MiB scene into the store every 10 s for ten minutes: the
  time each write takes and the store's growth. *Under 50 ms and no growth*: as designed. *Above*:
  the board mirrors only the objects changed since its last save.
- **T-9 A deleted store opened again.** Whether a mirror write at a teardown that runs after the
  store was deleted (`unsentkeeper.ts:13-16`, `platform.lastAccount()`) recreates the account's
  store. *It does*: every mirror and kept-word write checks first that the session still stands.
- **T-10 The tab lock.** That the browser's lock named after a tab key is held by a live tab and
  free after it closes, in every browser the web app supports. *Not*: a duplicated tab is told
  apart by a load counter kept in session storage and the local store together.

---

## Not known

- R-1, R-2, R-3 and R-4 are read from the code, not reproduced.
- Whether a deleted store is recreated by a late write (T-9), and the tab lock (T-10).
- How an older tab renders a problem code it has no words for.
- Whether a restore job's deletion journal re-applies an intake-line erasure through `stripPage`
  after a `REPLACE_TENANT` to an archive from before it.

---

## For the ledger

**Names.** The defects found beside the restore are R-1 to R-4 (R-1 and R-2 the archive import,
R-3 the erasure, R-4 the two tabs). The whiteboard concept's decisions use D-01 and following;
nothing here is named D-.

### Part 1 — the server core

**Migrations** (numbers as the ledger assigns them):
- 0489 — `0489_realtime_document_generation.sql`: columns `generation`, `base_seq`, `seed_owed`,
  `based_at`, `generation_cause`; check `realtime_document_generation_check` `NOT VALID`; function
  `hubtask_realtime_generation()`; triggers `realtime_document_notify_generation`,
  `realtime_document_notify_generation_insert`, `realtime_document_notify_seed`. The release gate's
  migration.
- 0495 — `0495_realtime_document_generation_valid.sql`, `NO TRANSACTION`: validates the check.
- With T-2's third outcome, which came true: 0496 adds the wider snapshot check `NOT VALID` and
  drops the narrower one; 0497, `NO TRANSACTION`, validates it.
- In the next release: the floor raised to at least 0489 (scheduled contract step).

**Queries:** new `MaterializeRealtimeDocument`, `AdvanceHeldRealtimeHead`, `SeedRealtimeDocument`,
`ResetRealtimeDocument`, `EraseRealtimeUpdates`, `EraseRealtimeSnapshots`; changed `RealtimeHead`,
`LatestRealtimeSnapshot`, `AdvanceRealtimeSnapshot`, `CountExpiredRealtimeUpdates`,
`DeleteExpiredRealtimeUpdates`, `ImportRealtimeDocument`.

**Port methods** (`core/application/repository/realtime.Documents`): new `Materialize`,
`AppendHeld`, `Seed`, `Reset` (answers the base), `EraseHistory`, `StoreSnapshotHeld`; changed
`Head`, `Snapshot`.

**Service:** `realtime.Documents` — `Open(…, stated)`, `Since` answering the head, `Append(…,
held)`, `Seed`, `Compact(…, held)`, `Reset(ctx, ref, cause)`, `Generation`; interface `Seeder`;
fields `Random`, `Floor`, `GateMigration` (0489). Knowledge port `LiveDocuments{Reset, Generation}`.
Whiteboard: `UpdateWhiteboard`'s rule. Privacy: `StripIntakeLines` takes the reset. Backup: entity
flag `RestoredWhole`; the owner's reset in `state.write`.

**Domain:** `Head` fields; `Stated` with `None`, `Known`, `Legacy`, `Unannounced`; `Head.Admits`
(`Known` only with no seed owed); `Cause`; `CheckSeed`; `IsEmptyUpdate`.

**Contract** (`api/openapi.yaml`): `PageChange.live_generation` and
`WhiteboardChange.live_generation` (integer, optional, 0 to 9007199254740991); `updatePage` and
`updateWhiteboard` add `client_build` to `x-hubtask-rest-request` (the door generator learns the
value) and declare the `409`; `openRealtimeDocument`'s description names the offered subprotocols,
`103` to `106`, `4409` and `4403` with their reason. No feature key: `103` is the announcement
(§3.5).

**Problem code:** `realtime.generation_moved`, parameter `cause` (`restore`, `discard`, `import`,
`erasure`); `409` on a save; close reason `realtime.generation_moved:<cause>`.

**Messages and closes:** `103 GENERATION`, `104 SEED`, `105 SEEDED`, `106 SEED_TOO_LARGE` (counted
once per connection and generation); close `4409`; close `4403` with the new reason; subprotocols
`hubtask.generation.none`, `hubtask.generation.<n>`, `hubtask.generation.legacy`. `102` stays
#1950's end marker without epoch fields.

**Client:** `LiveDocumentOptions.onMoved(cause)`, `onSeed(text)`; `LiveDocument.seed(apply)`; a
seed never carried across a connection; kept record `{generation, updates}`; a kept whole state
(`live_state`) states its generation and is deleted when it moved; `pages.saveBody(page, body,
generation)` and `whiteboards.saveScene(…, generation)`; `PageEditor` restart and the too-large
state; `BoardStore` restart without a teardown save, reading its scene from the server; `PagesView`
and `PostView` starts through the live editor only.

**Locale keys** (en, de, §6): `realtime.generation_moved`, `app.pages.status_reopening`,
`app.whiteboards.status_reopening`, `app.pages.live_moved_restore`, `app.pages.live_moved_discard`,
`app.pages.live_moved_import`, `app.pages.live_moved_erasure`, `app.pages.live_moved_lost`,
`app.pages.status_too_large`.

**Metrics:** `hubtask_realtime_closes_total{code}`, `hubtask_realtime_seeds_total{outcome}`
(`stored`, `refused`, `too_large`; an alert on `too_large`),
`hubtask_realtime_resets_total{cause}`.

**Tests:** §9 — `test/integration/live_restore_test.go` (new), `presentation/realtime/
Handler_test.go`, `core/application/service/realtime/Documents_test.go`,
`core/application/service/knowledge/History_test.go`, `Drafts_test.go`, `Pages_test.go`,
`core/application/service/whiteboard/Boards_test.go`,
`core/application/service/privacy/IntakeLines_test.go`, `test/integration/intake_page_test.go`,
`core/application/service/backup/Apply_test.go`,
`test/integration/restore_merge_live_test.go` (new), `core/domain/model/realtime/Document_test.go`,
`packages/editor/test/live.test.ts`, `apps/webapp/src/lib/pages/PageEditor.test.ts`,
`apps/webapp/src/lib/whiteboards/store/BoardStore.test.ts`; walk `pagehistory`.

**Mockups — scenes and states:** `live-reopening` (page and board: `status_reopening`, the
announced sentence per cause, and `live_moved_lost`); `live-erasure` (the erasure's sentence);
`live-older-tab` (today's `status_refused` and a failed save); `live-too-large` (a page read-only
with `app.pages.status_too_large` in its status line).

**Steps for `build.md`** (one protocol brief before them):
1. Contract: `live_generation` on pages and boards, `client_build` in `x-hubtask-rest-request` and
   the door generator, `openRealtimeDocument`'s description, the problem code and its words;
   `make generate`.
2. Migrations 0489 and 0495; the queries; `make generate`. Red: the repository tests and their
   cross-tenant negatives.
3. Domain: `Head`, `Stated`, `Admits`, `Cause`, `CheckSeed`, `IsEmptyUpdate`. Red: table tests.
4. Service: `Open`, `Since`, `Append`, `Seed`, `Compact`, `Reset`, `Generation`, the gate, the
   page's `Seeder`. Red: `Documents_test.go`.
5. Doors: `RestorePageVersion`, `DiscardPageDraft` with its lock, `UpdatePage`'s and
   `UpdateWhiteboard`'s rule. Red: the discard race, the save tests, the board's save test.
6. The erasure: `stripPage` resets. Red: T-PRV.
7. The archive: `RestoredWhole`, the owner's reset in the batch, the import's generation. Red: R-1,
   R-2 and the order tests for a page and a board.
8. Retention by `based_at`. Red: the retention test.
9. The adapter: the opening's subprotocol, `103` first (a refused opening too), `c.last` at the
   base, the snapshot sent to a connection at the base, `104` to `106`, the closes, the catch-up's
   head first. Red: `Handler_test.go`, the seed's ring, exactly once across a drop.
10. The client: the opening's statement (kept whole states included), `4409`, the seed and its
    wait, a seed never carried, `106`, no empty answer, kept records with their generation. Red:
    `live.test.ts`. Before it: T-1, T-3, T-4, T-5, T-7.
11. The page editor and the board: restart, `live_moved_lost`, the too-large state, saves naming
    the generation, the starts through the live editor, the board's teardown and its scene read
    again. Red: the app's unit tests. Before it: T-6.
12. Measure T-2 and settle its outcome (0496 and 0497 only with its third outcome).
13. Documents: `offline-sync.md` §13, `data-protection.md` §4, `data-retention.md` §3,
    `backup-restore.md` §8, `versioning-release.md` (the scheduled step), the ADR; the use-case
    sentences of §7 as the owner decides them.
14. Walk `pagehistory`; checkpoint.

### Part 2 — drafts and kept words on the device, and the erasure count

**Migrations** (numbers requested from the ledger):
- C — `<m>_page_live_erasures.sql`: column `page.live_erasures`; check `page_live_erasures_check`
  `NOT VALID`. Part 2's gate migration.
- D — `<m+1>_page_live_erasures_valid.sql`, `NO TRANSACTION`: validates the check.

**Queries:** changed `ImportPage` (`live_erasures`: the archive's on insert, `GREATEST` on
overwrite); the strip's page write raises `live_erasures`; the page reads answer it to the locator.

**Service:** `realtime.Place.Erasures`; the page locator answers it; `stripPage` raises it.

**Contract:** `103` appends the erasure count; the close reason becomes
`realtime.generation_moved:<cause>:<erasures>`; the `409` gains the parameter `erasures`;
`openRealtimeDocument`'s description says so. `PageRead` is unchanged.

**Client:** `LiveDocumentOptions.onMoved(cause, erasures, text?)`, `onErasures(count)`; kept record
`{generation, erasures, updates, text, containerId}` keyed `<kind>:<id>:<tab>` and option
`describe()`; a kept whole state (`live_state`) carries `erasures` too; collection `live_draft`
(`<kind>:<id>:<tab>`) in `OWN_COLLECTIONS`; the tab key in session storage with its lock; the copy
deleting a document's drafts and kept records with its record and with a revoked root; the reads at
sign-in for documents not in the copy; the store's count of drafts before an involuntary end; the
draft banner, *Kept texts* in the account menu, the sign-out dialog's line.

**Locale keys** (en, de, §14): `app.live.draft_title`, `app.live.draft_body`,
`app.live.draft_from`, `app.live.draft_show`, `app.live.draft_copy`, `app.live.draft_keep_page`,
`app.live.draft_keep_board`, `app.live.draft_kept_title`, `app.live.draft_discard`,
`app.live.draft_discard_confirm`, `app.live.draft_unplaced`, `app.live.drafts_waiting`,
`app.live.drafts_removed_access`, `app.live.drafts_removed_session`, `app.live.drafts_kept_hint`.

**Tests:** §17.

**Mockups — scenes and states:** `live-draft` (the banner on a page, a note and a board, with one
kept text and with two from two tabs; *Show* open with *Copy text*; *Keep as a new page* done;
*Discard* asking); `live-unplaced` (`draft_unplaced`); `live-drafts-removed`
(`drafts_removed_access` beside the copy's notice; `drafts_removed_session` at the sign-in);
`live-kept-texts` (the account menu's list); `signout-kept-hint` (the sign-out dialog's line).

**Steps for `build.md`** (its own step after Part 1, with its own review):
1. Migrations C and D; `ImportPage`; the strip raising the count; the locator's `Erasures`; `103`,
   the close reason and the `409` carrying it. Red: the count's tests, the overwrite test.
2. Per-tab kept records (R-4), the tab key and its lock. Red: the two-tab and duplicated-tab tests.
   Before it: T-10.
3. `live_draft`: the mirror, the banner, its acts, leftovers dropped at the same generation, the
   erasure count's deletion of drafts, kept records and kept whole states. Red: the draft tests.
   Before it: T-6b, T-9.
4. Removal with the record, the revoked root, the reads at sign-in, the involuntary end and its
   words. Red: the removal tests.
5. Documents: `offline-sync.md` §13 and §9.6, `data-protection.md`; the use-case sentences of §16 as
   the owner decides them.
6. Walk `pagehistory` with the drafts; checkpoint.
