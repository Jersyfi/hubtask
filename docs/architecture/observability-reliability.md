# Observability and Reliability

The goal: the system runs stably, degrades in a controlled way instead of crashing, loses no data,
and **always knows for itself what it is missing**. The decision is
[ADR-0016](../adr/ADR-0016-observability-reliability.md); jobs and scheduling are
[ADR-0008](../adr/ADR-0008-jobs-and-scheduling.md) (§15).

---

## 1. Principles

| Principle | Meaning |
|---|---|
| **Self-diagnosis before alerting** | The process knows the state of every dependency and makes it machine-readable (`/readyz`, `/meta/health`). The operator has to guess nothing. |
| **Degrade rather than die** | The failure of an optional dependency (S3, SMTP, AI, NATS) reduces functionality. It terminates no process and blocks no write path. |
| **No silent failure** | Every discarded operation produces a metric plus a log plus, where it matters to the business, a visible state on the object. "Failed and nobody knows" is a bug. |
| **Alert on symptoms** | Alerts hang off user impact (an SLO violation, a backlog), not off CPU utilisation. |
| **Restart is the normal case** | Every process may die at any time. State lives in PostgreSQL; jobs are idempotent and at-least-once. |
| **Observability is part of the Definition of Done** | A use case without a metric, a trace span and error classification is not finished (RT-12, §12). |

---

## 2. Service level objectives

Reference values for provider operation. In self-hosting the same metrics apply, without the error
budget process.

| SLO | Indicator | Target | Window |
|---|---|---|---|
| SLO-1 API availability | The share of requests without a `5xx` and without a timeout | ≥ 99.9% | 30 days rolling |
| SLO-2 Read latency | P95 `GET`/`:query` | < 200 ms | 30 days |
| SLO-3 Write latency | P95 mutating operations | < 300 ms | 30 days |
| SLO-4 Event delivery | Outbox lag P99 | < 30 s | 7 days |
| SLO-5 Reminder punctuality | The share of reminders within 60 s of their target time | ≥ 99% | 30 days |
| SLO-6 Webhook delivery | The share delivered (after retries, excluding 4xx recipient errors) | ≥ 99.5% | 7 days |
| SLO-7 Automation | The share of rule runs without an internal error | ≥ 99.5% | 7 days |
| SLO-8 Data loss | Confirmed writes that get lost | **0** | Always |
| RPO / RTO | Data loss and recovery after a total outage | RPO ≤ 5 min (PITR), RTO ≤ 60 min | Per incident |

**Error budget rule:** once 50% of an SLO's budget is consumed, stability work takes precedence over
new features until it recovers.

The RPO and RTO are targets; what a restore drill measures stays internal (§13.2).

---

## 3. Signals

### 3.1 Logs

Structured JSON through `log/slog`. Mandatory fields: `ts`, `level`, `msg`, `service`, `role`,
`version`, `component`, `request_id`, `trace_id`, `span_id`, `tenant_id`, `actor_type`, `use_case`,
`error_code`.

* **`component` is not `role`.** The role is the process, which may serve several
  (`role=api,worker`); the component is the loop (`rest`, `worker.runner`, …). Both are set where a
  unit of work begins, through the context seam the request ID travels in
  (`core/shared/correlation`), not at each call site.
* **`error_code` is a stable code, never a sentence**, so a query finds every instance of one
  failure.
* **No user content** (titles, notes, comments, attachment names), no tokens, no email addresses in
  clear text (hashed, or the account ID).
* Levels: `ERROR` only for states that require human action, otherwise `WARN`. Expected business
  errors (validation, `404`) are `INFO`.
* **Every 5xx is one line with its request ID.** A use case dispatched through the registry logs
  its own failure; for a route that calls its service directly (sync, SAML, SCIM, media, public
  forms, the stream) the REST middleware writes it — `route`, `status`, `error_code` and the
  cause — so a reference a user quotes always leads to a cause, and never to two lines.
  A call refused by load shedding (`capacity.shed`) is the exception: it is counted
  (`load_shed:*`, `load_shed_tenant`) and summarised, not logged per call — one `WARN` line per
  scope, workspace and minute with the count refused (`rest.ShedSummary`), so its request ID
  leads by time to that minute's line. A workspace's refusal (`load_shed_tenant`, an archive
  download) names the workspace as `tenant_id`; a class refusal (`load_shed:deferrable`,
  `load_shed:interactive`) is decided before sign-in, and its line names no workspace.

### 3.2 Metrics

OpenTelemetry → a Prometheus endpoint on the operations port (9090, never public). **Label
cardinality is bounded:** a label is a small closed set written by hand — an outcome, a reason, a
kind, a class — never an identifier (item, user, rule, object, recipient, key), an endpoint or host
a tenant configured, a message subject, or a raw path a client chose. `tenant_id` appears only if
the operator enables it (`HUBTASK_METRICS_TENANT_LABEL=true`).

### 3.3 Traces

OpenTelemetry, exported over OTLP/HTTP when `HUBTASK_TRACING_ENABLED` is set
([deployment.md](./deployment.md) §6.1). The W3C `traceparent` is adopted from incoming requests and
passed on to outbound calls, including across the outbox and the job queue (the `trace_id` is
persisted in the event or job), so *HTTP request → event → automation rule → webhook* is traceable
end to end. Sampling: 100% of errors, 100% of slow requests (> 1 s), otherwise
`HUBTASK_TRACING_SAMPLE_RATIO` (5% by default). An upstream decision to sample is honoured.

### 3.4 Business events

`activity_entry` and `rule_run` are observability users see — why a task moved, which rule fired
and what it did — and part of the product.

---

## 4. Metric catalogue (minimum scope)

The catalogue is `infrastructure/observability/Metrics.go`: every `hubtask_*` series with its type,
labels and purpose. The permitted label set is `allowedLabels` in `Metrics_test.go`, where adding a
label is a deliberate cardinality decision. What must hold for it:

* Every signal the SLOs (§2), alerts (§10) and dashboards (§11) read exists as a series: RED per
  route and per use case (`hubtask_usecase_total`, §4.1), the backlogs, the dependency and breaker
  states (`hubtask_dependency_up` is self-diagnosis as a time series), the build and migration
  version.
* **`hubtask_panics_recovered_total` must be permanently 0**, and dead-lettered jobs are always
  visible.
* A counter an alert reads is written even when its value is zero: a counter never written has no
  series, and an alert on it reads "no data" and is believed.
* **Not built:** the outbox backlog is a field of `/meta/health`, not a series, and A-05 alerts on
  the lag.

### 4.1 The `result` label

`result` is `ok`, or **the domain error category in lower case** (`core/domain/model/shared.Category`)
— one value per category, never a summary of several, derived by the code rather than translated:
a throttled request counted as `internal` would report a defect that did not happen. Coarser views
are a query, not a label:

```promql
# Our fault - the error budget of SLO-1
sum(rate(hubtask_usecase_total{result=~"internal|unavailable"}[5m])) by (use_case)
```

### 4.2 Database statements

Every statement a pool runs is measured by the driver's tracer (`infrastructure/postgres/QueryTracer.go`,
F-10): `hubtask_db_query_duration_seconds{pool, outcome}` with `outcome` `ok`, `error` or
`canceled` (a deadline or cancel, rule 7), and `hubtask_db_slow_queries_total{pool, query}` for a
statement of 250 ms or more. A failed statement is counted once more in
`hubtask_db_errors_total{pool, kind}`, `kind` read from the SQLSTATE class and the driver's own
errors (`postgres.ErrorKind`): `timeout` (a deadline or cancel, a statement or lock timeout),
`serialization` (a serialization failure or deadlock - retryable), `connection`, `constraint`,
`other`. `query` is the sqlc name from the statement's `-- name:` header, or
`dynamic` for the query compiler's SQL - a closed set compiled into the binary, never statement
text. Only the slow counter carries the name: a histogram per name would be thousands of series,
while the slow ones are the handful an operator asks about. The pools are named as their connection
gauge names them (the primary role, `background`).

---

## 5. The health model

Four levels, deliberately kept separate:

| Endpoint | Semantics | Who uses it |
|---|---|---|
| `/healthz` | The process is alive. **Checks no dependency** — otherwise a database outage kills every pod at once | Liveness probe |
| `/startupz` | Initialisation is complete. It does not compare the schema: a pod waiting for its migration would be restarted in a loop | Startup probe |
| `/readyz` | The process can serve traffic: every mandatory dependency answers (PostgreSQL is the only one), every migration this build embeds is applied (`migration:behind` otherwise; a newer schema is fine), and it is not shutting down. Answers a status code and a short reason only | Readiness probe, load balancer |
| `GET /api/v1/meta/health` (authenticated) | **Deep self-diagnosis**: per dependency the status, latency, last error and breaker state; per feature the degradation state; backlogs (outbox, queue, webhook retries); configuration warnings. **One route, two answers:** a credential holding `admin:tenants` reads all of it; anybody else needs `ops:read` and a workspace administrator's permission, and reads `status`, `version` and `degraded_features` only. The same full report is served unauthenticated at `/meta/health` on the operations listener, which answers `503` when the status is `down` | Operators, support, a status page, the client's health banner |

The report's `migration` is answered only when it was compared: `applied` is the database's
highest migration, `expected` this build's, and a missing one makes the status `down`
([deployment.md](./deployment.md) §5).

The report's shape is the `/meta/health` schema in `api/openapi.yaml`. Its `warnings` say what the
installation is missing, each a code with a severity, never free text (`Warnings` in
`infrastructure/environment/EnvConfig.go`).

With object storage the report also warns `config.storage_cors_missing` (bucket, origin,
`checked_at`, and `minutes`, the interval of the next check) while the bucket refuses the browser's upload from the interface's origin: asked in
the background at start and every 15 minutes, served from the last answer, never dialled by the
report itself ([deployment.md](./deployment.md) §6.1).

Hubtask creates no backup target or schedule by itself. While an active workspace has no enabled
backup target, or no successful backup in the last 7 days, the report warns
`backup.workspaces_without_backup` (`warn`, with the two counts and the days), counted across
workspaces through the `installation_backup_gaps` door with numbers only; the installation's own
targets and runs cover every workspace (UC-BAK-01 check 11).

---

## 6. Resilience patterns

| Pattern | Binding implementation |
|---|---|
| **Timeouts everywhere** | No `http.Client`, no database query, no job without a deadline (`noctx`, `contextcheck`). The client too: `FetchTransport` in the sync engine refuses a transfer without a positive timeout |
| **Context propagation** | `ctx` is passed through; a client abort ends the work (except for an already committed transaction) |
| **Retry with backoff + jitter** | Only for idempotent operations; exponential, capped, a maximum attempt count; never in the synchronous request path against third-party systems |
| **Circuit breaker** | Per external dependency (object storage, SMTP, AI per endpoint, each webhook target): open → an immediate error; half-open with a probe. The state is a metric and in `/meta/health` |
| **Bulkheads** | Separate connection and worker pools for API, worker and automation, so a runaway rule cannot starve the interactive path; under Kubernetes, separate deployments too |
| **Load shedding** | Above `HUBTASK_LOAD_SHED_INFLIGHT` requests in flight (per role), new *deferrable* requests (`rest.DeferrableRoutes`) are refused with `503` + `Retry-After`. A parked stream is not load (`rest.LongLivedRoutes`). Behind authentication, one workspace's deferrable calls in flight are capped at a quarter of the threshold (`rest.TenantShedding`, scope `load_shed_tenant`), so one workspace's flood cannot shed every other workspace's searches and exports. A bearer so refused is refused again in front of authentication until its `Retry-After` passes, counted under the same scope. A refusal is not logged per call: it is counted and summarised once a minute per scope and workspace (§3.1); a workspace archive download over its bound is counted as `load_shed:archive_download` |
| **Rate limits** | Internally too: automation throttles per rule and per tenant |
| **A queue instead of synchrony** | Everything external goes through the outbox or jobs; a hanging webhook recipient cannot delay an API response |
| **Idempotency** | `Idempotency-Key` outside, `job.dedupe_key` inside, `delivery_id` for webhooks: at-least-once becomes effectively exactly-once |
| **Poison pill protection** | After *n* failed attempts → dead letter with full context, a metric and admin visibility |
| **Optimistic locking** | A `version` per aggregate; a `409` with a machine-readable conflict instead of last-write-wins |
| **Panic recovery** | Middleware per request, a wrapper per job, and concurrency only through `SafeGo` (rule 5) with recover plus a metric |
| **Memory and resource protection** | `GOMEMLIMIT` at 90 % of the container's memory limit — the chart derives it from each role's limit, Compose documents it ([deployment.md](./deployment.md) §2.1); streaming instead of full buffering for uploads and exports; capped result sets. An OOM kill is an architecture defect |
| **Clock robustness** | The scheduler catches up boundedly after an outage and tolerates time jumps |

---

## 7. Controlled degradation

| Failed dependency | Behaviour | What the user sees |
|---|---|---|
| PostgreSQL | `/readyz` red, no traffic accepted, reconnection with backoff; **no** process exit | `503` with a message code, `Retry-After` |
| Object storage (S3-compatible) | Core features normal; upload/download disabled, `degraded_features` set | Attachments temporarily unavailable, tasks work |
| SMTP / push | Notifications stay in the queue and are caught up; no loss. An installation with no mail server at all sends no email by decision: each email is suppressed at once (`notifications.no_mail_server`), never retried into a dead letter. An address the server refuses for good (a 5xx at RCPT or DATA) fails at once and is marked (`mail_undeliverable`, 0367): later messages to it are suppressed (`notifications.undeliverable`) until the person chooses *Try mail again* on the profile; a changed address is tried at once | The reminder arrives late, with an in-app notice; without a mail server, the in-app notice alone |
| `LISTEN/NOTIFY` (the stream's wake-up) | Streams fall back to their idle poll interval; no record is lost or reordered | Changes arrive within seconds instead of immediately |
| The public address's WebSocket path (a proxy in front) | Each process serving the API opens a socket to `/api/v1/realtime/probe` through `HUBTASK_BASE_URL` every five minutes, in the background; two failed attempts in a row read `realtime_public` down (`health.realtime_unreachable`) with `live_editing` degraded, and A-40 tickets it after a quarter of an hour. Without a base URL the probe is `disabled` | Pages and whiteboards save but are not edited together; the administration and instance overviews name *live editing* |
| AI provider | AI suggestions and search by meaning disappear (`ai_suggestions`, `semantic_search`); every manual route remains, and search still finds the words typed. One breaker **per endpoint**, a provider being per tenant. `/meta/health` names no endpoint or model: `disabled` until this process has called a provider, then `ok`, `down`, or `degraded` with `ai.embedding_too_wide`; with no provider, `ok` and no degraded feature | The feature greyed out with a reason; with no provider at all no control (`/meta/capabilities`) |
| External search index (optional) | Fallback to PostgreSQL full-text search | Slower, slightly different search |
| NATS (optional) | The breaker opens, the outbox holds the events, and the publish jobs retry on the queue's ladder; delivery resumes when the bus returns, without a restart | No visible change |
| Webhook recipient | Retries over 24 h, then dead letter plus a subscription warning | A warning in the integration settings |
| OIDC provider | Existing sessions continue (tokens until expiry), local accounts work | New sign-in through that provider is not possible, with a clear message |

The rule: **no failure of an optional dependency may block the core write path.** RT-1 tests it
against a stopped container for each optional dependency (§12).

---

## 8. Data integrity and restart

* **The transaction boundary is the aggregate boundary.** The outbox entry is created in the same
  transaction as the business change: no event without a state change, and vice versa.
* **No external calls inside transactions.**
* **Migrations** are forward only and expand/contract, backwards compatible for at least one minor
  version ([versioning-release.md](./versioning-release.md) §4).
* **Backup and restore** are [backup-restore.md](./backup-restore.md)'s; a restore drill is a
  **release criterion**, verified by a consistency check (orphaned items, outbox backlog, migration
  state, tenant isolation).
* **Two safety nets for deletion:** trash for 30 days, then a hard delete; archiving is permanent
  and restorable. An operator error is not data loss.

---

## 9. Zero-downtime operation

* Rolling update, the migration Job before the rollout, graceful shutdown and schema drift between
  pods (A-13): [deployment.md](./deployment.md) §2.2, §5.
* Leader tasks (scheduler, outbox dispatcher) use advisory-lock leader election; if the leader
  fails, another takes over within a tick (§15).

---

## 10. Alert catalogue

Alerts are symptom-based, each with a runbook. **The rule files and the runbooks are the
catalogue**: condition, threshold and severity live in
[`deploy/observability/alerts/`](../../deploy/observability/alerts/), meaning and action in
[`deploy/observability/runbooks/`](../../deploy/observability/runbooks/). Every rule carries its
catalogue ID (A-01…A-42) as the label `alert_id` and its runbook as the annotation `runbook`;
thresholds are starting values an operator tunes in their own copy. What a copied file cannot know
of a release the chart records as series (`k8s/templates/prometheusrule-release.yaml`): its
namespace, `hubtask:release_namespace`, which scopes A-41 to the release's volumes (without it A-41
watches every volume rather than none), and A-42's budget, `hubtask:db_size_budget_bytes` from
`prometheusRules.databaseSizeBudget` (none recorded, A-42 stays silent).

**Which file an alert is in is a decision about who is paged** (§11):

* **self-hosting** (`prometheus-rules.yaml`) — where doing nothing loses data or leaves the
  installation broken; pinned in `test/observability`, so adding to it is deliberate.
* **tenant** (`prometheus-rules-tenant.yaml`) — the capacity signal a provider adds; without quotas
  it has no series.
* **provider** (`prometheus-rules-provider.yaml`) — the rest, for an operator with an on-call rota.
  A-01/A-02 are multiwindow burn rates over recorded `hubtask:slo1_error_ratio:*` series.
* **pitr** (`prometheus-rules-pitr.yaml`) — over the database operator's own series, loaded only
  where CloudNativePG runs; the chart renders it as a `PrometheusRule` where it owns the database.

An alert never fires for a feature that was never installed: A-20 carries no `absent()`, and the
never-ran case is a ticket in the pitr file. Besides the rules, `/meta/health`'s warnings are
visible without any Prometheus.

---

## 11. Dashboards and runbooks

Shipped under `deploy/observability/` — the dashboards (`overview`, `pipeline`, `tenant`, `slo`),
the four rule files of §10 and one runbook per alert (symptom, immediate action, diagnostic query,
escalation, follow-up) — and copied into the chart by `make chart-files` (`make gate-chart` checks
the copy for drift). `tenant.json` sits behind the tenant label of §3.2 and degrades rather than
empties.

A provider loads the self-hosting, tenant and provider files, a self-hoster only the first, and
whoever runs CloudNativePG the pitr file.

**`make gate-observability` enforces the catalogue:**

* **Any alert without a runbook does not ship**, checked both ways (an alert without its runbook, a
  runbook no alert points at); `make gate-selftest` proves the check. Every alert name a runbook
  mentions has to be one the rule files define, so the name on the page is the name in the text.
* `promtool check rules` checks every expression; `promtool test rules` drives every alert's
  condition from crafted series and matches its labels and annotations in full, one test file per
  rule file. The burn pair proves the negative too: an ended outage fires neither A-01 nor A-02. An
  expected annotation includes a YAML `>` block's trailing newline — copy it from promtool's "got"
  output.
* The dashboards: the shipped set is the one this section names, no two share a uid, `slo.json`
  has a row for every objective of §2, and every `tenant.json` panel reading `tenant_id` names the
  setting that fills it.

A `promtool` test invents its input, so it cannot prove that the database operator publishes the
series the pitr file reads. `scripts/pitr-drill.sh` (`make gate-pitr`, nightly) scrapes a real
CloudNativePG instance and fails on a name missing from the scrape.

---

## 12. Test evidence for reliability

| Test | Contents | When |
|---|---|---|
| RT-1 Dependency failure | The test container for S3, SMTP and AI (serving the provider's wire format, not a model) is stopped: the core stays writable, `degraded_features` is correct, recovery happens without a restart | PR |
| RT-2 Database outage and return | Pause PostgreSQL: no panic, `readyz` red, and after it returns operation resumes without a restart | PR |
| RT-3 Process death mid-job | `SIGKILL` during job processing: the lease expires, and the job takes effect exactly once | PR |
| RT-4 Duplicate delivery | An event delivered twice: no duplicate effect | PR |
| RT-5 Slow third-party system | A webhook target with 30 s latency: API latency unchanged, the breaker opens | PR |
| RT-6 Overload | Load beyond capacity: load shedding engages, P95 on the interactive paths stays within target, no OOM | Nightly (`make gate-load`) |
| RT-7 Automation loop | A rule pair A↔B: the causality bound stops it, the rule is disabled, the alert metric rises | PR |
| RT-8 Rolling update | A deployment with the N−1/N schema under load: no `5xx`, no data loss | Nightly |
| RT-9 Restore | A point-in-time recovery to a moment between two writes, then the consistency and isolation checks | Per release, in the cluster as a release hook and a weekly `CronJob`; the path itself nightly in `make gate-pitr` on kind with a real CloudNativePG operator and object store ([backup-restore.md](./backup-restore.md) §8.5) |
| RT-10 Clock jump / DST | The scheduler across a time change and after a 2 h outage: no double and no missed firing | PR |
| RT-11 Memory leak test | 1 h of sustained load: `GOMEMLIMIT` held, the goroutine count stable | Nightly |
| RT-12 Observability completeness | Every use case produces a metric plus a span; reconciled against the use case registry | PR (gate) |

Where each test runs is [ci-cd.md](./ci-cd.md) §3.2.

---

## 13. Operating profiles

| Aspect | Self-hosting | Provider |
|---|---|---|
| Instances | 1 process (all roles) + PostgreSQL | Separate deployments per role, ≥ 2 replicas |
| Backup | A documented `pg_dump` beside the Compose stack ([backup-restore.md](./backup-restore.md) §8.6) | PITR plus a verified restore |
| Alerting | The `/meta/health` warnings; optionally the self-hosting rule file | All rule files plus an on-call rota |
| Tracing | Off (default) | On, with sampling |
| Availability target | "Keeps running, restarts cleanly" | SLOs with an error budget |

The code is identical; only configuration and operating process differ.

### 13.1 Our own operation

The environments this project runs alert through **Prometheus and Alertmanager in the cluster
itself**, applied by `deploy/integration/bootstrap.sh` from
[`deploy/integration/monitoring.yaml`](../../deploy/integration/monitoring.yaml), which holds the
routing by `severity`, the SMTP delivery into a mail catcher and the retention.

* **What runs is what is tested.** The shipped rule files are mounted, not transcribed, and
  Prometheus is pinned to the version `make gate-observability` checks them with
  (`PROMTOOL_VERSION`).
* **The recipient is whoever works on the environment,** not a pager; a real installation replaces
  the smarthost with a mail server and the mailbox with a rota.
* **A dead man's switch.** `HubtaskAlertingPathAlive` fires permanently, delivered every twelve
  hours; every other alert's silence means nothing until it has arrived.
* The watchdog and the scrape check (`up{job="hubtask"} == 0`) carry no `alert_id`: they are this
  cluster watching itself, not the product's catalogue.
* A-12's backup half (`HubtaskBackupStale`) fires permanently on an environment that runs no
  application backups by decision; it is routed to a receiver that sends nothing rather than
  silenced by hand. Its recovery half - the WAL archive, the base backup, the recoverability
  point - routes like every other alert where the database is in production's shape.

### 13.2 Capacity

**Load figures are internal**, like the RPO and RTO a restore drill measures: recorded, published
only once the release tier has run on named hardware and the figures are stable. The rules of
measurement:

* **The figure a provider can price** is requests per second per vCPU at a held P95, and its decay
  with items per tenant.
* **A concurrent-user count is a derived figure** — throughput divided by a behaviour model — and
  appears only beside that model, never as a headline.
* **Two tiers.** A nightly relative regression guard compares a run against a stored baseline with
  an explicit noise band ("did this get significantly worse"); a full capacity ramp runs per release
  on named hardware (the integration server). A shared runner varies 10–30 % between runs
  ([ci-cd.md](./ci-cd.md) §7).
* **A number names the run that produced it; a number no run produced is written *not measured*,
  never estimated.**

What is measured so far is a laptop's over a toy dataset (5 000 items in 10 tenants, one process
serving every role): [RT-6's overload run](../archive/evidence/RT-6-2026-09-02.md) — 62.4 req/s per
vCPU at a held interactive P95 of 94 ms, shedding engaged with no interactive request refused — and
[the nightly baseline](../../test/load/baselines/steady-state.json), an interactive P95 of 16 ms at
200 req/s. Memory per process and storage per item are measured once, on a workstation, by the capacity
run below; on named hardware they, the connections a size needs and the items per tenant at which
any of these knees are *not measured*. The chart ships one `values.yaml` and no
per-size presets; its defaults agree with everything measured.

**How a cell gets filled.** The release tier of [`test/load/README.md`](../../test/load/README.md),
once per release on the integration server, written up under `docs/evidence/` with its JSON.
The decay with entries per workspace is the capacity run's (`make capacity`, F-10): 10⁶ and 10⁷
entries in a long tail, each read path that grows with a workspace held for the largest, a middle
and the smallest workspace. **10⁶ ran on the owner's workstation on 2026-10-31**
([evidence](../evidence/capacity-1000000-2026-10-31.md)): every path answered without a server
error; at 170 124 entries in the largest workspace a collection's page held P95 7 ms, the board
47 ms, a count over the hub 60 ms - and the hub's level 254 ms with eight concurrent readers while
its figures were counted on every read (about 75 ms of database time for one), 7 ms once a
collection's figure is kept between reads while it is unchanged (migration 0299; the first read
after a write counts that collection again). Read while two writers add entries at 40 a second
(P2, 2026-11-01), the hub's level held P95 66 ms at 134 reads a second in the largest workspace
and 21 ms or less in the others, the writes 20 to 23 ms. The database held
1.2 GB per 10⁶ entries, 70 % of it indexes; the server stayed at about 200 MB resident. The run
found and fixed a seed that grew with the square of a collection's entries (migration 0296),
whole-level scans behind a page and a create's rank, and JIT compilation in the tail. **10⁷ ran
on the owner's workstation on 2026-11-01** ([evidence](../evidence/capacity-10000000-2026-11-01.md)):
no server error. It found a generic plan behind a collection's page and a figure deadline that
kept nothing, both fixed and measured again by R2 at 8 ms P95. The board by completion and the
count over the hub read every entry they covered (430 and 974 ms P95 in the 1.2-million-entry
workspace); a board grouped by a field whose type names its values is now read per column and
the count from `wi_completion_idx` alone (migration 0325), measured again at 10 and 128 ms P95.
**The second round ran on 2026-11-05** ([evidence](../evidence/second-round-2026-11-05.md),
`test/load/PLAN.md` "Results of the second round"): at 10⁶ and 10⁷ every read path held P95
under 200 ms without a server error, the hub's level beside writers 11 to 13 ms and the writes 21
to 24 ms, the server at 209 MiB resident; in the 1.2-million-entry workspace the count over the hub
(P95 119 ms) and the web app's board (47 ms) no longer kept pace with eight callers at 400 a second
(71.8 and 199.1 answers a second). A device's first synchronisation of that workspace walked
2 451 pages, 1.2 GB, in 42 s, page P95 17 ms; its one-response snapshot ended at the 512 MiB
budget without a cursor, as §3.1 of offline-sync.md intends. Live delivery to 64 streams held
P95 302 ms; 30 writers on one live document ended equal once two faults were fixed (a socket cut
at the request timeout, a ping that stalled a busy connection). The CMDB views at the hub's ceiling
peaked at 796 MiB resident, over the 768 MiB `GOMEMLIMIT` of the run, and health and the service
map at P95 248 and 390 ms, over SLO-2. **The levels ran at 10⁶ on 2026-11-27**
([evidence](../evidence/levels-1000000-2026-11-27.md)): upgraded from migration 0450 over the
seeded rows, 0453 built its five indexes in 2.2 s, 0456 and 0457 validated in 0.3 and 0.2 s. In the
170 124-entry workspace a level's checks (`LevelInUse`, `LevelInLadder`, `ListLadders`,
`CountPartsBrokenByRank`) held P95 2.4 ms of database time with eight callers, within a millisecond of
an empty transaction; the option gate's read added 1.1 ms; a board's level changed inline over
4 726 entries in 279 ms P95, 21 ms inside SLO-3; one batch of 500 moved to another level in 60 ms;
the board on its level held P95 44 ms through the binary. A twelve-deep completion's roll-up and
the levels at 10⁷ are *not measured*. **The levels' views ran at 10⁶ on 2026-11-28**
([evidence](../evidence/levels-s2-1000000-2026-11-28.md), "After the fixes", three runs): in a
collection of 56 745 entries, eight callers through the binary, P95 end to end. A page of one level
held 22 to 29 ms; its statement took 13.8 to 23.5 ms under auto_explain's instrumentation and 5 to
7 ms by hand, against a budget of 15. `rollup` added 25 to 40 ms to the same page's 11 ms,
`DescendantFigures` 14.9 to 20.9 ms of it, within 40. Grouped by parent the page held 125 to
126 ms, its statement 29.4 to 41.8 ms; grouped by ancestor 294 to 297 ms, its statement 122.4 to
137.0 ms, against 150. In a hub of 2 000 collections the two groupings held 404 to 411 and 366 to
506 ms, their statements 33.4 to 42.4 and 124.1 to 138.8 ms. Measured once: `expand=progress` 28
ms against 23 without, grouped by labels 83 ms (statement 37.6 ms), grouped by due bucket 15 ms.
Migration 0459 rewrote the views of 800 containers and 200 workspaces in under 0.1 s. Every
statement held its database budget; end to end, both groupings across the wide hub did not, and
the grouping by ancestor met SLO-2 only with **an index of its own, built on 2026-11-29**
([evidence](../evidence/levels-s4-1000000-2026-11-29.md)): with `wi_by_level_path_idx` (migration
0465: the level and the path range, the type only included) it held 189 ms P95 end to end, its
statement 70.9 ms over 113 723 buffers, where without it the statement read 177 251 buffers and
the grouping held 561 ms beside another session's load. Over the wide hub it held 403 ms.
**The products' options ran at 10⁶ on 2026-11-29**
([evidence](../evidence/levels-s3-1000000-2026-11-29.md)): migration 0460 wrote the options of 200
workspaces and 2 199 hubs in 0.3 s; the products in use across 2 000 hubs (`hubs_using`) held P95
23 ms end to end, P99 1 121 ms. **All of it ran again at 10⁶ on 2026-12-03**, at the build's last
state, beside the machine's other load (load average about 10 on 14 vCPUs), P95 end to end: a page
of one level 33 ms, with progress 43, the epics 13, with `rollup` 53; grouped by parent 141, by
ancestor 199, by labels 204, by due bucket 27; across the wide hub by parent 279 and by ancestor
268; the board on its level 54; `hubs_using` 25, P99 991; an option's reach 4 to 6; no path
refused, no server error. **A grouped answer at its bounds, measured on 2026-12-03** (200 parents
of 200 stories, four custom number fields over every story and sub-task; `make capacity`,
`group_by_parent_200`): eight callers held P95 5 127 ms end to end without `rollup`, the grouping's
statement 572 ms; with four `rollup` figures 8 738 ms, `DescendantFigures` 479 ms a statement under
auto_explain, run once per key. **With every key in one statement**, measured the same day: P95
6 872 ms with `rollup`, its one statement 718 ms a call; 5 134 ms without, the grouping's statement
531 ms, whose plan is right and whose cost is the 40 000 rows it answers. At 50 rows a group: P95
474 ms (statement 196 ms), with `rollup` 1 579 ms (`DescendantFigures` 541 ms). All are over SLO-2
or the roll-up's 40 ms; the web app's list grouped by parent asks 50 a group with its figures
and reads a group's further rows on request. Not bounded.
The server's share there - the heads read with their progress, the rows, the
readable collections read over 2 000 collections - is *not measured* call by call. *Without
<level>* on an ancestor grouping's last page and the views at 10⁷ are *not measured*. A connector's reconciliation at volume is *not measured*. Every
ceiling the code enforces stands beside the largest size measured in
[support-matrix.md](./support-matrix.md) §9.

### 13.3 Partitioning of the entries

**`work_item` is not partitioned up to 10⁷ entries in one database, and nothing is built for it
before a run shows the need.** Every read path of 13.2 walks an index that leads with the
workspace, so its cost grows with the entries of the workspace read, not with the table: at 10⁶
the largest workspace (170 124 entries) answered as the smallest within a millisecond on every
path except those that count the workspace, and those are bounded by its own size. Hash
partitioning by workspace would make each partition's indexes shallower by a level at most, and it
would put every statement that names no workspace - the retention walk, the job claims across
workspaces - over every partition. What it would buy is maintenance: a vacuum and a reindex per
partition rather than per table. At 1.2 GB per 10⁶ entries, 10⁷ is a table of about 12 GB, which
autovacuum and `REINDEX CONCURRENTLY` handle unpartitioned.

**When it is reconsidered:** a capacity run whose breach is traced to the table's size rather than
a workspace's - autovacuum of `work_item` not finishing between its runs, index bloat a
`REINDEX CONCURRENTLY` cannot keep up with - or `work_item` past about 50 GB on one installation.

**What is already in place for it** (ADR-0024): `work_item_tenant_id_uq` on `(tenant_id, id)`,
every foreign key that names an entry (34 of 34) composite on it, and every unique index on the
table leading with `tenant_id`. A partitioned table's keys must hold the partition key, and these
do. **The expand steps, when needed:** a partitioned shadow table `work_item_p` by
`HASH (tenant_id)` with the primary key `(tenant_id, id)`; a trigger mirroring writes into it, as
`work_item_side_rows` mirrored the slim entry until its drop (versioning-release.md §4); a resumable copy job in
batches per workspace; readers moved release by release; the foreign keys re-pointed at
`work_item_p (tenant_id, id)` as `NOT VALID` and validated; the rename in the release after the
last reader moved. No step rewrites the table under a lock.

---

## 14. Open points

| # | Point | Needed by |
|---|---|---|
| O-3 | Derive a public status page from `/meta/health` | After `1.0.0` |

---

## 15. Jobs and the scheduler

The rule of [ADR-0008](../adr/ADR-0008-jobs-and-scheduling.md): background work runs on a job queue
in PostgreSQL, and nothing else is required to run it.

* **The queue** is the `job` table. Workers claim batches with `SELECT … FOR UPDATE SKIP LOCKED`,
  so any number of `worker` processes claim disjoint work; a job can be written in the same
  transaction as the business change that causes it.
* **A worker runs up to `HUBTASK_QUEUE_CONCURRENCY` jobs at once** (4), each in a slot of its own:
  a round claims no more jobs than there are free slots, so a job that runs to its timeout delays
  no other, and a shutdown claims nothing more and waits for the running jobs' own deadlines.
  The composition root keeps it three below the background pool's size.
* **A claim is a lease**: `HUBTASK_JOB_TIMEOUT` plus 30 seconds. A job outliving its lease is
  claimed again, so every job is **idempotent** and effects are guarded by `dedupe_key`.
  A long-running handler (`queue.LongRunning`: backup run and restore, workspace and audit
  export, import) runs under `HUBTASK_LONG_JOB_TIMEOUT` (6 h) instead, and the worker extends its
  lease every third of a lease while it works; a lease another worker took over cancels the pass.
* **Failures** retry with exponential backoff and full jitter, up to `HUBTASK_JOB_MAX_ATTEMPTS`;
  then the job goes to the dead letter with the code of its last failure, visible in the API and
  alerted as A-07. A duty kept as one row (`queue.Perpetual`: a mailbox poll, a connector or
  directory pull, a workspace's sweeps) never dies of a transient failure: its last attempt on an
  unavailable dependency, a rate limit or an untyped transport error is its next round at the
  backoff's ceiling, attempts cleared; only a permanent answer or a defect dead-letters it.
* **The scheduler** runs in exactly one active process: the `scheduler` role elects a leader with
  `pg_try_advisory_lock`, acts every `HUBTASK_SCHEDULER_TICK_INTERVAL`, and distributes the work
  itself as jobs. A standby takes over within a tick of the leader's lock being released.
* **The mailbox watch** holds the connected IMAP mailboxes open (IDLE, RFC 2177), each shard of
  the workspaces in exactly one `worker` process, by an advisory lock of its own beside the scheduler's: each mailbox in a
  long-lived hold under `concurrency.Go`, renewed every 25 minutes, retried with a backoff from
  5 seconds to 5 minutes (each pause at a random point in its upper half), a server without IDLE
  asked again after an hour, at most 1000 mailboxes per shard. A tick's sign-ins start
  50 ms apart, so 1000 mailboxes take 50 seconds rather than one burst a provider throttles. A
  lock that cannot be asked (a database failover) keeps the holds; only a lock known lost, or one
  unknown for longer than a hold, lets them go. An arrival pulls the mailbox's `mail.mailbox_poll` forward by its dedupe key;
  the job's read every minute stays, so a failed hold, a lost lock or a stopped worker cost the
  delay and nothing else. The mailboxes to hold are the open `mail.mailbox_poll` jobs' keys, read
  from the job table, which has no tenant boundary; each mailbox is then loaded in its own
  workspace. The workspaces can be split into shards (`HUBTASK_MAILBOX_WATCH_SHARDS`, by a hash
  of the workspace), each under an advisory lock of its own - shard 0 keeps the one lock there was,
  so a rolling update never has two leaders of it - and a worker leads at most
  `HUBTASK_MAILBOX_WATCH_SHARDS_PER_WORKER` of them, so the connections spread over the workers and
  one worker's stop costs only its shards' seconds until another with a seat free takes them.
  `hubtask_mailbox_watches_held{shard}`, `hubtask_mailbox_watch_holds_total{outcome}` and
  `hubtask_mailbox_watch_shards` beside `hubtask_mailbox_watch_shards_led` measure it (A-38).
* **Nothing enumerates tenants.** Every per-tenant duty is seeded by its own tenant's write and
  reschedules itself while work remains ([multi-tenancy.md](./multi-tenancy.md) §2.1).
* **Recurrence** is RFC 5545 RRULE through `rrule-go`, read in a stored IANA time zone, and only on
  the server. Occurrences are materialised for a rolling window (90 days by default). Overlapping
  passes lock disjoint series, and the watermark moves under a compare-and-set, so an occurrence is
  never created twice.
* The `queue` port allows a broker adapter later; the queue depth and occurrence lag are metrics
  (§4).
