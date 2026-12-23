# Versioning & Release

Binding: **Semantic Versioning 2.0.0** (`MAJOR.MINOR.PATCH`). There is one product version for the
server and every first-party client ([ADR-0035](../adr/ADR-0035-one-product-version.md)).

---

## 1. What exactly gets versioned

| Artefact | Version | Rule |
|---|---|---|
| Product / git tag | `vX.Y.Z` | The single leading version, chosen by the maintainer (§3) |
| Container image | `ghcr.io/jersyfi/hubtask:vX.Y.Z`, plus `:latest` for a stable version or `:rc` for a pre-release | Signed by digest. `latest` never points at a release candidate; the per-commit `:main-<sha>` images are not releases |
| Helm chart | `version` = `appVersion` = product version | Set from the tag; a chart change is released with a product version. `oci://ghcr.io/jersyfi/charts/hubtask` |
| Web app bundle | none of its own | Built from the same commit and embedded in the binary ([ADR-0028](../adr/ADR-0028-embedded-web-ui.md)) |
| Tauri shells | `appVersion` = product version, plus a platform build counter per build: `X.Y.Z+N`, and Android's `versionCode` = `N` | `N` is `release.yml`'s run number, which only grows; build metadata orders nothing, so an app never takes its own release for a newer one. The stores require a monotonic counter (`CFBundleVersion`, `versionCode`); a store-only fix bumps the counter, never the product version ([support-matrix.md](./support-matrix.md) §7). Published as `hubtask-X.Y.Z-windows-x64-setup.exe`, `-linux-x86_64.AppImage`, `-linux-amd64.deb` and `-android-universal.apk`, each with its update signature (`.sig`), beside `latest.json` and one `SHA256SUMS` over every file of the release (§9) |
| Website (`hubtask.eu`) | unversioned | Continuously deployed; no compatibility surface |
| Workspace packages (`apps/*`, `packages/*`, `sdk/typescript`) and the Python SDK | `private: true` | Nothing is published to a registry; the `version` field is not a product statement |
| REST API | Path major `/api/v1`; `info.version` = product version | A breaking change ⇒ a new path major *and* a new product major |
| Event types | Suffix `.v1` per event | Additive fields need no new version |
| Backup archive format | `format_version` in `manifest.json`, independent of the product version | Changes only when an unaware reader would misread the file. Every major adds a golden archive (§7); a reader refuses an unknown version rather than importing part of it ([backup-restore.md](./backup-restore.md) §3) |
| MCP tools | The tool name is stable | Parameters may only be added |
| Go module | `module …/hubtask` (v0/v1); from v2 the path suffix `/v2` | Relevant only if the module is used as a library |
| DB migrations | Sequential numbers | Forward only; an applied migration is never changed (§4) |
| Translations | Follow the release | A missing translation never blocks a release |

**Before 1.0.0:** `0.MINOR.PATCH`; a minor may contain breaking changes, marked `BREAKING CHANGE`
in the release notes. With **1.0.0**, API v1 is promised stable.

---

## 2. What counts as a break

| Change | Classification |
|---|---|
| Removing or renaming a field, endpoint, or error code | MAJOR |
| Adding a required field, changing a type, semantics, or default | MAJOR |
| Removing an enum value from **requests** | MAJOR |
| Tightening a permission check | MAJOR (documented) |
| A migration that breaks older application versions | MAJOR |
| Removing a configuration variable | MAJOR |
| A new endpoint, a new optional field, a new enum value in **responses** | MINOR |
| A new `ItemType`, a new automation action, a new trigger | MINOR |
| A new language, a new adapter | MINOR |
| A bug fix without a contract change, performance, documentation | PATCH |
| A security fix without a contract change | PATCH (plus a security advisory) |

Clients ignore unknown fields. That is part of the contract, and the precondition for additive
changes staying MINOR.

---

## 3. Commits, branching, release

**Conventional Commits** for every commit and for the squash-merge title, in English:

```
feat(api)!: remove deprecated /tasks endpoint

BREAKING CHANGE: /tasks has been replaced by /items
```

Types: `feat`, `fix`, `perf`, `refactor`, `docs`, `test`, `build`, `ci`, `chore`, `revert`; the
scope names the area. The pull request title, which becomes the squash commit's, is checked by
`make gate-pr` in the `pr-description` job ([ci-cd.md](./ci-cd.md) §3.1) for pull requests opened
from 2026-10-08 on; the commits on a branch follow it by convention, and no job reads them.

**Branching:** trunk-based; `main` is always releasable. Work reaches `main` through short-lived
branches, squash-merged. A supported older major gets a `release/N.x` branch for cherry-picked
security and critical fixes. There are no feature flags: work lands in steps that each build and
pass the gates, and an optional surface is announced under `features` in `/meta/capabilities`
([api-guidelines.md](./api-guidelines.md) §1).

**Release:** `make release-tag VERSION_TO_TAG=X.Y.Z` runs `make verify` on a clean tree, creates
the signed tag `vX.Y.Z` and pushes it; `release.yml` builds the installed apps, and does the rest
after the `production` environment's approval ([deployment.md](./deployment.md) §7): the apps are
signed with the project's two keys there (§9).

A release that ships a security fix also publishes its advisory: the GitHub security advisory
with its CVE, and the CSAF 2.0 document (and any VEX statement) under `hubtask.eu/.well-known/csaf/`
([security.md](./security.md) §14.2) — written by `release.yml` and the website from the
advisory's file in `security/advisories/`, committed with the fix.

**The release record.** Every release attaches `release-record.json` (`tools/releaserecord`,
schema `hubtask-release-record/1`), signed keyless beside it: the tag, the commit, the image and
its digest, the pipeline run that built and checked it, the Go toolchain, the gates the tag ran
(§6), the SBOM's and the licence list's SHA-256, the advisories the release fixes, and the support
policy (§5) it was released under. It is what a provider who is a manufacturer, an authority or a
court asks of a release years after it shipped - the state of the art it was built to, what it
contained, what was known about it (Directive (EU) 2024/2853 on product liability; CRA Annex VII).
It names the evidence by hash and address and copies none of it; a GitHub release is never
deleted, so the record stays with its artefacts.

**The release notes.** Every release has a file `docs/releases/vX.Y.Z.md`, written before the tag
and merged to `main`: a summary a person can read of the release's major changes, and what an
upgrade needs. `release.yml` puts it at the top of the release page, above GitHub's generated
list of pull requests, and stops before it builds anything when the file is missing or empty;
`make release-tag` refuses the tag for the same reason. A release that fixes a publicly known
vulnerability names its CVE there. Releases before v0.10.2 have no such file.

The levels' release (UC-WRK-47 to UC-WRK-50, [ADR-0117](../adr/ADR-0117-levels-over-three-shapes-and-products-with-options.md))
names in its notes what an API client observes differently, each with its compatibility row
([`api-guidelines.md`](./api-guidelines.md) §8): an entry of type `TASK` may have a parent and
one of type `WORK_PACKAGE` may stand alone, as `type` keeps meaning the shape (a semantic
widening); the structure setting keeps its members keyed by the three shapes, filled from the
system levels, and gains `ladder[]`, and a write with the old members is refused
`structure.ladder_required` only once a place's ladder holds the workspace's own levels; posts,
notes, approvals and dashboards answer the products and options they now belong to; a *List* and
*Tasks* offer every layout; `item_types[].allowed_child_types` and `max_depth` no longer govern
placement; `switchBoard` sets no layout; an entry off its collection's board level stands in no
column (`bucket_id` null), and `dropItemOnColumn` refuses it with `board.no_columns`, which is
reachable only once a ladder marks another level as the board's (a changed semantics). It also says what waits for the following release: a new
installation has the release gate open (§4), an existing one opens it with the following release,
and until then the template gallery offers the reworked templates' previous versions with *The new
version arrives with the next update*. This release is no rolling update: by the owner's decision
of 2026-12-20 every pod of the release before stops before the first new pod serves, and once
boards are in use the only way back is the backup taken before the upgrade. Its notes' paragraph
on a pod of the release before names what such a pod does beside a new one or after a rollback: it
lists and edits a goal, sprint, release or dashboard trashed on a new pod, and counts a trashed
time record in its timesheets and budgets, because it reads no `deleted_at` on those five kinds
(0461); it answers a whiteboard without what this release added; its file clean-up deletes files
it does not know; a restore it runs drops this release's columns (backup-restore.md §8.4), so
administrators restore only once every pod runs the new release; and a new installation of this
release cannot run the release before it at all, because its floor starts at its newest migration
(§4).

The release notes are the changelog; there is no `CHANGELOG.md`. There is no version field in the
code: the version is burned in through `-ldflags` and reported by `/meta/health`.

---

## 4. Database migrations (forward only, expand / contract)

**Migrations are forward only.** An applied migration is never edited. Recovery is a restore: a
`goose Down` section, where one exists, raises an exception.

Rolling updates run the old and the new version at once, so every schema change follows
expand/contract:

1. **Expand** (release *n*): a new column or table, additive and nullable, backfilled by a
   migration of its own in resumable batches (the rules below); the code writes both old **and**
   new.
2. **Migrate** (release *n*): the code reads new, falling back to old.
3. **Contract** (release *n+1* or later): remove the old column once every instance runs the new
   code.

Rules:

* No blocking locks: `CREATE INDEX CONCURRENTLY`, `NOT VALID` constraints with a later `VALIDATE` in a `NO TRANSACTION` file - in the transaction that added it, the ADD's lock is held through the scan. A new column carries no inline `CHECK` or `REFERENCES` (it is checked against every row under the ALTER's lock; measured on postgres:16), and a transaction that alters a table updates no rows of one - its backfill is a file of its own (0336). `test/architecture` holds every migration after the last release to it on the tables that release created.
* An interrupted `CREATE INDEX CONCURRENTLY` leaves an invalid index its retry's `IF NOT EXISTS` would keep. Before the pending files, the migrator drops every invalid index a `NO TRANSACTION` file builds and runs that build again; one still invalid after the run fails it with the index's name. An invalid index no file builds is logged and left; any index invalid for an hour raises A-28 (`hubtask_db_invalid_indexes`, sampled by the scheduler leader).
* A new index on a partitioned table (`audit_log`) is created `ON ONLY` the parent in a transactional file. After the pending files the migrator builds it `CONCURRENTLY` on every partition it does not reach and attaches it, so the parent's index turns valid without a write held; a share an interrupted build left invalid is dropped and built again on the next run. A partition created later takes the index with it.
* A backfill in a migration walks in batches, one transaction each, in a `NO TRANSACTION` file,
  and records where it stopped in `migration_cursor` in the transaction of each batch, deleting its
  row at the end: a run killed between batches resumes after the last batch it committed
  (0219, 0235; `TestAnInterruptedBackfillResumesWhereItStopped`). The first backfill that needs the
  ledger creates it (`CREATE TABLE IF NOT EXISTS`).
* No destructive step in the same release as the code change that stops using the object.
* The schema stays backwards compatible with the previous minor, which makes a rollback possible;
  `make gate-upgrade` (CI job `upgrade`) runs the last release's binary and client on this build's
  schema, during the migration and after a rollback
  ([deployment.md](./deployment.md) §5).
* A migration assumes nothing but the schema it names: a lower number can merge after a higher one
  is applied, and the migrator applies it late (`goose` with missing migrations allowed). A number
  already taken on `main` or on another open branch is not reused.
* The migration runs as the database owner; the application connects as `hubtask_app`, without
  `SUPERUSER` or `BYPASSRLS` ([multi-tenancy.md](./multi-tenancy.md) §2.1).

**Scheduled contract steps.** A drop waits until no binary that can still run names the object, so
a step that moves its writers lands one release before the drop:

* *The slim entry* (F-10, migrations 0234/0235; done). v0.10.0 read the side tables
  `work_item_retention` and `work_item_flow` and still wrote the eight columns, which the trigger
  `work_item_side_rows` mirrored. v0.10.1 moved every writer and reader: the retention marking,
  block and clearings, the due date, the due announcements' claim - an
  `INSERT … ON CONFLICT (tenant_id, item_id) DO UPDATE … WHERE` the stamp is still empty, on the
  entry's row locked `FOR UPDATE SKIP LOCKED` - and next moment, the backup's import and export
  (the archive's record keeps the eight keys), and the flow moments, which a trigger keeps on
  `work_item_flow` itself (0443). Its first migration, 0442, builds `wi_due_open_idx` on the entry
  for the claims. For the v0.10.0 pods still rolling out, 0443 had the mirror carry only the
  columns a statement changed and made the entry's announcement and retention columns follow their
  side rows (`work_item_columns_follow`). In v0.10.2, migration 0445 drops all of it: the
  mirror, both follow triggers, their functions and `work_item_mirror_side_rows`, the eight
  columns, `wi_due_announce_idx`, `work_item_retention_idx`, and the generated `search_vector`
  with `wi_search_idx` (the search reads `search_document`, 0019); the flow moments' trigger stays
  without its branches for the columns, and the compatibility floor rises to 0442
  (`TestTheSlimEntrysDropLeavesNothingThatNamesTheColumns`). An archive written before 0445 still
  restores: its `search_vector` key is ignored. `make release-tag` counts the releases (pre-releases
  aside) that shipped migration 0235 and runs `TestTheSlimEntrysContractStepsAreDueOnTime` with
  that count, which refuses the release after the suite's while a query names the columns
  (`TestNoNewQueryNamesTheSlimEntrysMirroredColumns`) and the one after that while no later
  migration drops `work_item_side_rows`.

* *The installation events' numbering key* (done). Released sharing the migrator's advisory lock
  8_010_002, so every installation event written while a migration ran waited for the whole run.
  The suite's release, v0.10.0, numbered under its own 8_010_004 and then under 8_010_002, so that
  it still waited for a pod of the release before, which took 8_010_002 alone. The drop was due in
  v0.10.1 and landed in v0.10.2: `LockPlatformEventNumberingOfTheReleaseBefore` and the exception
  in `TestEveryFixedAdvisoryLockKeyHasOneHolder` are gone, and an event write no longer waits for a
  migration (`TestTheNumberingWaitsForItsOwnKeyAlone`). A v0.10.1 pod still takes 8_010_004 first,
  so the two releases side by side still number in commit order. No schema object changed, so the
  floor stayed.

* *The levels' release gate* (UC-WRK-47, UC-WRK-48; due in the release after the levels). The
  levels' release (migrations 0451-0458, the file `*_level.sql` naming the gate) writes a level of
  the workspace's own, a `TASK` level under a `TASK` level, a standalone `WORK_PACKAGE` level and a
  parent in another place only once the floor has reached 0451; until then those writes are refused
  `levels.release_incomplete`, because a binary of the release before reads such a row wrongly.
  Likewise a person's product lists (`products_seen`, `nav_products`, `nav_products_hidden`) store
  `INSIGHT` only once the gate is open: a binary of the release before re-validates those lists
  whole on every preference write and would refuse them. The
  following release's first migration runs the levels release's backfills again - each
  idempotent - and raises the floor to at least 0451: it reads what `schema_compatibility_floor()`
  answers and replaces it only where that is lower, because a new installation of the levels
  release starts with its floor at its newest migration; its upgrade test covers such a new
  installation too. From then on no binary below the levels release starts. A later release drops `wi_board_bucket_idx` and `wi_board_status_idx` once no binary
  reads the board by `parent_id IS NULL`.

**A new installation starts at its newest migration.** On a database with no migration before the
run, no older binary can exist, so `cmd/migrate up` replaces the floor with the newest migration it
applied, with 0344's statement, never lowering it (`TestANewInstallationStartsAtItsNewestMigration`).
Its first run marks it, with the table `hubtask_new_installation`, before the first migration and
drops the mark once the floor is raised, so a run repeated after a failed first one still raises it
(`TestANewInstallationInterruptedOnItsFirstRunStillStartsAtItsNewest`). A tenant row cannot tell a
new installation: row level security hides it from a migrator without `BYPASSRLS`.
A gate like the levels' is open there from the first start. An existing installation keeps the floor
its migrations set (`TestAnUpgradeKeepsTheFloorItsMigrationsSet`).

**A contract step raises the compatibility floor.** The migration that drops what an older binary
names also replaces `schema_compatibility_floor()` (migration 0344) with the number of the first
migration of the release that stopped naming it — never with a lower one. A binary whose newest
migration is below the floor is `migration:too_old`: not ready, and it refuses to start
(`config.binary_older_than_schema`), instead of passing readiness and failing every write on a
dropped column ([deployment.md](./deployment.md) §5).

---

## 5. Support and upgrade policy

None of this is a commitment: Hubtask is provided as is ([licensing-editions.md](./licensing-editions.md)),
fixes are best effort, and the project may be archived at any time. The rows are what the project
*aims* for.

**Every release line has a published support period** — the time it receives security fixes —
stated in [`SECURITY.md`](../../SECURITY.md) and in the release notes of the release that starts
or ends it. It is an intention, not a warranty; what it is for is that a provider who sells Hubtask
and is a manufacturer under the Cyber Resilience Act can plan its own, longer period on top of it
([security.md](./security.md) §14).

| Line | Support period |
|---|---|
| A `0.x` minor | Until the next minor is released; fixes go into its latest patch |
| The current major (from `1.0.0`) | Its latest minor, for as long as it is current |
| The previous major | 12 months after the next major is released, on its `release/N.x` branch (§3) |

A changed period is announced in the release notes and in `SECURITY.md` before it takes effect,
never shortened backwards for a line already released. **No release is withdrawn:** a tag, its
signed image, its SBOM and its advisories stay published after the line's support ends, so a
security update remains available as long as the registry keeps it.

| Point | Aim |
|---|---|
| Supported versions | The lines of the table above |
| Upgrade path | From any version of the previous major; across two majors with an intermediate step, which the migrator holds: it refuses a database whose newest migration is older than `db.UpgradeFrom` (`migrate.upgrade_path_skipped`) before it applies anything |
| Downgrade | Not supported (restore from backup) |
| Deprecation | At least two minor releases of notice: release notes, `Deprecation`/`Sunset` headers, the capability manifest |
| Security updates | A patch on every supported major; an advisory with CVSS |
| Pre-releases | `X.Y.Z-rc.N` with the image tag `:rc`, marked as a pre-release on GitHub; never for production |
| Client maturity | `experimental` → `preview` → `stable`, stated per release in the release notes, never in the application ([ADR-0107](../adr/ADR-0107-the-application-does-not-state-its-maturity-stage.md)); not a runtime capability, so not in `/meta/capabilities` |

---

## 6. Quality gates in the release (CI gates)

A tag is cut from a commit on `main`, every commit on `main` passed the whole pull request pipeline
unfiltered, and `release.yml` runs `make verify` again on the tag. The jobs and what each runs are
[ci-cd.md](./ci-cd.md) §3; a release requires:

| Gate | Condition | Where |
|---|---|---|
| Tests | Unit green with coverage `core/domain` ≥ 85 %, `core/application` ≥ 75 %; integration green against a real PostgreSQL; contract tests (`make gate-contract`) | `unit`, `integration` |
| Compatibility check | OpenAPI diff against the last tag; a breaking change without `!`/`BREAKING CHANGE` fails ([ci-cd.md](./ci-cd.md) §3) | `api-compat` |
| Structure | Layer and import rules, use case parity across REST, MCP and automation, the i18n check, RT-12, SG-13, no `go` statement outside `core/shared/concurrency`; `make generate` without a diff; `golangci-lint`, `go vet` | `architecture`, `quick` |
| Security | SG-1…SG-12 ([security.md](./security.md) §13), `govulncheck`; fuzzing and the image scan nightly; SBOM and signature per release | `security`, `secrets`, `nightly.yml`, `release.yml` |
| Reliability | RT-1…RT-5, RT-7, RT-10, RT-12 per pull request; RT-6, RT-8, RT-11 nightly; RT-9 (restore drill) per release ([observability-reliability.md](./observability-reliability.md) §12); no `hubtask_panics_recovered_total > 0` | `resilience`, `nightly.yml`, the chart's drill |
| Data guarantees | AT-1, AT-4; PG-1…PG-8 ([data-protection.md](./data-protection.md) §10); BK-1, BK-4 (the golden archives of every supported major import), BK-5; RE-1…RE-9; SY-1…SY-12 with `hubctl sync-conformance` and the engine's conformance run | `security`, `data`, `e2e`, `engine-session` |
| Migration check | The migrations apply to an existing database; a rolling update with the N−1/N schema under load (RT-8) | `integration`, `nightly.yml` |

`make gate-selftest` proves that each configured rule turns the build red when it is broken.

---

## 7. How a major is finished

Three movements, in this order, for `1.0.0` and every major after it
([ADR-0035](../adr/ADR-0035-one-product-version.md) §5):

1. **Parallel development.** The client track runs one milestone window behind the core, against
   settled contracts. An incomplete client is normal; a client that does not build is a defect.
2. **Convergence.** A milestone of its own: the clients meet the capability matrix
   ([ADR-0032](../adr/ADR-0032-client-capability-matrix.md)), the maturity stage goes to `stable`,
   the **scope window closes** (after it, defects only, unless an exception has its own ADR), and
   everything with external lead time — store review above all — is set in motion.
3. **Stabilisation.** The major's prerequisites are demonstrated; only defects are fixed. Before
   the major is tagged, a **golden archive** written by it is committed under
   `test/backup/golden/v<format-version>/` (none if the format did not change; none is ever
   removed), and BK-4 imports every directory there. Regenerating one is a deliberate act at a
   release (`HUBTASK_WRITE_GOLDEN=1`), never what a test does when it disagrees. `db.UpgradeFrom`
   is set to the newest migration the previous major's first release carried, so a database two
   majors behind is refused rather than migrated past its intermediate step (§5).

**A major is released when the server, the clients and the website are finished together, from one
commit.** No client ships later under the same version.

The milestones of the current major are in [roadmap.md](../roadmap.md).

---

There is no §8: ADR-0025 cites one for what §2 says ([Errata](../adr/README.md#errata)).

## 9. The installed apps' keys

Two keys sign what a release offers of the installed apps (F7 Decision 10,
[ADR-0084](../adr/ADR-0084-the-first-majors-shells-cost-nothing-to-ship.md)): the **APK signing
key**, which Android checks before it installs an update over an installed app, and the **update
key**, whose signatures the desktop updater checks
([ADR-0097](../adr/ADR-0097-android-stays-current-by-a-notice.md)). The Android app's notice reads
the same manifest without checking it: it installs nothing, opens the release's own page rather
than an address from the manifest, and Android checks the APK's key itself. Both are the project's; the
owner creates each once, on a machine of their own, and nobody else holds them.

| Key | Recorded |
|---|---|
| APK signing certificate, SHA-256 | `D8:24:E1:C4:EE:3E:D8:AD:80:5C:20:D2:AA:66:A0:6C:A6:52:FF:C0:2F:31:6F:67:5A:7C:44:3C:56:55:D2:B1` |
| Update public key | `RWSITl2G4Mtfh1kBs3mdpJ4Jhoo5IkZRdDHLklafJzEhTEjTlbNUh7bB` |
| Update key ID | `875FCBE0865D4E88` |

**How the desktop updater reads a release.** Tauri's updater checks a package's signature, not
the manifest's, so its endpoint is `update.json`: the newest release's manifest (`latest.json`) as
the one download, with `latest.json.sig` as its signature, in the updater's single-download
format. The app (`apps/webapp/src-tauri/src/update.rs`) fetches the manifest through it — checked
under the update key and for the version the key signed into it — reads the package for its system
from the manifest, downloads and checks that too, and only then offers *Install and restart*. A
signature that does not hold refuses the manifest or the package, and the app says which. The
`.deb` is updated by the system's package manager, so the app names the newer release and opens its
download instead. `releases/latest` never answers a pre-release, so a release candidate is offered
to nobody.

`release.yml` reads the first two rows (`apps/webapp/build/release-apps.js`): it publishes no APK
whose certificate is not the recorded one, and no app or `latest.json` whose signature does not
hold under the recorded update key, and none whose shell (`tauri.conf.json`) names another key
than the recorded one. While a row says `pending`, a release stops before it publishes anything.
The download page shows the same values (milestone `0.9.5`).

**Creating them, once.**

1. The APK key, in a PKCS #12 store under the alias `hubtask`, valid for a hundred years (an
   Android app keeps its key for life unless it is rotated); the store's password is the key's:

   ```bash
   keytool -genkeypair -keystore hubtask-apk.p12 -storetype PKCS12 -alias hubtask \
     -keyalg RSA -keysize 4096 -validity 36500 -dname "CN=Hubtask"
   keytool -list -v -keystore hubtask-apk.p12 -alias hubtask     # the SHA256 line
   ```

2. The update key, with a password:

   ```bash
   pnpm --filter @hubtask/webapp exec tauri signer generate -w hubtask-update.key
   base64 -d < hubtask-update.key.pub                           # the key ID, then the key (RW…)
   ```

3. Four secrets of the environment `production` — environment secrets, so only the job behind
   the approval reads them ([ci-cd.md](./ci-cd.md) §6): `ANDROID_KEYSTORE_BASE64`
   (`base64 < hubtask-apk.p12`), `ANDROID_KEYSTORE_PASSWORD`, `TAURI_SIGNING_PRIVATE_KEY` (the
   content of `hubtask-update.key`) and `TAURI_SIGNING_PRIVATE_KEY_PASSWORD`.
4. The table above, in a pull request: the certificate's SHA-256, the public key and its ID. In
   the same pull request `plugins.updater.pubkey` in `apps/webapp/src-tauri/tauri.conf.json`
   becomes the content of `hubtask-update.key.pub` (the base64 the signer writes).
5. Both files and both passwords in the owner's password manager, one entry per key holding its
   files, its password and its public values; each file is read back and compared before the copy
   on the machine that made it is deleted. The manager keeps its copies off that machine, so losing
   the machine loses no key; its recovery kit is kept offline, because losing the manager's account
   would lose both keys (the owner's decision of 2026-10-31, in place of two offline media).

**What a lost or leaked key costs.**

| Key | Lost | Leaked |
|---|---|---|
| APK signing key | No installed Android app takes an update again: Android refuses an APK signed with another key. Each person uninstalls the app — which deletes its encrypted copy, and with it every change not yet synchronised — and installs the APK of a new key; the release notes and the download page say so. The installed app keeps working until then | The next APK rotates to a new key with a lineage the old key signs (`apksigner rotate`, APK Signature Scheme v3), so installed apps accept it; the release notes say which releases the leaked key signed |
| Update key | Installed desktop apps refuse every newer update, and the Android notice names none: each person downloads the next release by hand, and that release carries a new public key | A new key: the next release is signed one last time with the old key and carries the new public key, so installed apps move over; the old key is never used again |
