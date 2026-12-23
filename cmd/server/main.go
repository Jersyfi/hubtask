// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Command server starts Hubtask in one or more roles (ADR-0014).
//
// What is already binding here and must not be watered down:
//   - Fail closed: if a required setting is missing, the process does not start.
//   - Separate health levels; /healthz never checks dependencies.
//   - Graceful shutdown: deregister from /readyz first, allow a grace period for the
//     load balancer, only then drain in-flight requests.
//   - Operations endpoints on a dedicated, non-public port.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/Jersyfi/hubtask/core/application/catalogue"
	adminrepo "github.com/Jersyfi/hubtask/core/application/repository/admin"
	auditrepo "github.com/Jersyfi/hubtask/core/application/repository/audit"
	backuprepo "github.com/Jersyfi/hubtask/core/application/repository/backup"
	idempotencyrepo "github.com/Jersyfi/hubtask/core/application/repository/idempotency"
	importrepo "github.com/Jersyfi/hubtask/core/application/repository/importer"
	streamsrepo "github.com/Jersyfi/hubtask/core/application/repository/streams"
	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	adminservice "github.com/Jersyfi/hubtask/core/application/service/admin"
	agentservice "github.com/Jersyfi/hubtask/core/application/service/agent"
	auditservice "github.com/Jersyfi/hubtask/core/application/service/audit"
	automationservice "github.com/Jersyfi/hubtask/core/application/service/automation"
	backupservice "github.com/Jersyfi/hubtask/core/application/service/backup"
	calendarservice "github.com/Jersyfi/hubtask/core/application/service/calendar"
	calendarpushservice "github.com/Jersyfi/hubtask/core/application/service/calendarpush"
	chatbotservice "github.com/Jersyfi/hubtask/core/application/service/chatbot"
	cmdbservice "github.com/Jersyfi/hubtask/core/application/service/cmdb"
	configservice "github.com/Jersyfi/hubtask/core/application/service/config"
	filelinkservice "github.com/Jersyfi/hubtask/core/application/service/filelink"
	filestoreservice "github.com/Jersyfi/hubtask/core/application/service/filestore"
	forgeservice "github.com/Jersyfi/hubtask/core/application/service/forge"
	glanceservice "github.com/Jersyfi/hubtask/core/application/service/glance"
	goalservice "github.com/Jersyfi/hubtask/core/application/service/goal"
	"github.com/Jersyfi/hubtask/core/application/service/idempotency"
	"github.com/Jersyfi/hubtask/core/application/service/identity"
	importservice "github.com/Jersyfi/hubtask/core/application/service/importer"
	integrationservice "github.com/Jersyfi/hubtask/core/application/service/integration"
	jobservice "github.com/Jersyfi/hubtask/core/application/service/job"
	jumbleservice "github.com/Jersyfi/hubtask/core/application/service/jumble"
	knowledgeservice "github.com/Jersyfi/hubtask/core/application/service/knowledge"
	levelservice "github.com/Jersyfi/hubtask/core/application/service/level"
	"github.com/Jersyfi/hubtask/core/application/service/lifecycle"
	mailservice "github.com/Jersyfi/hubtask/core/application/service/mail"
	mediaservice "github.com/Jersyfi/hubtask/core/application/service/media"
	"github.com/Jersyfi/hubtask/core/application/service/meta"
	"github.com/Jersyfi/hubtask/core/application/service/notification"
	planningservice "github.com/Jersyfi/hubtask/core/application/service/planning"
	platformservice "github.com/Jersyfi/hubtask/core/application/service/platform"
	privacyservice "github.com/Jersyfi/hubtask/core/application/service/privacy"
	quotaservice "github.com/Jersyfi/hubtask/core/application/service/quota"
	realtimeservice "github.com/Jersyfi/hubtask/core/application/service/realtime"
	sealingservice "github.com/Jersyfi/hubtask/core/application/service/sealing"
	searchservice "github.com/Jersyfi/hubtask/core/application/service/search"
	servicedeskservice "github.com/Jersyfi/hubtask/core/application/service/servicedesk"
	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
	suggestionservice "github.com/Jersyfi/hubtask/core/application/service/suggestion"
	syncservice "github.com/Jersyfi/hubtask/core/application/service/sync"
	timeservice "github.com/Jersyfi/hubtask/core/application/service/timekeeping"
	voiceservice "github.com/Jersyfi/hubtask/core/application/service/voice"
	whiteboardservice "github.com/Jersyfi/hubtask/core/application/service/whiteboard"
	"github.com/Jersyfi/hubtask/core/application/service/work"
	workflowservice "github.com/Jersyfi/hubtask/core/application/service/workflow"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/event"
	calendardomain "github.com/Jersyfi/hubtask/core/domain/model/calendar"
	cmdbdomain "github.com/Jersyfi/hubtask/core/domain/model/cmdb"
	identitymodel "github.com/Jersyfi/hubtask/core/domain/model/identity"
	importdomain "github.com/Jersyfi/hubtask/core/domain/model/importer"
	integrationmodel "github.com/Jersyfi/hubtask/core/domain/model/integration"
	knowledgedomain "github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	moduledomain "github.com/Jersyfi/hubtask/core/domain/model/module"
	realtimedomain "github.com/Jersyfi/hubtask/core/domain/model/realtime"
	servicedeskdomain "github.com/Jersyfi/hubtask/core/domain/model/servicedesk"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	whiteboarddomain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	domainwork "github.com/Jersyfi/hubtask/core/domain/model/work"
	providerport "github.com/Jersyfi/hubtask/core/port/ai"
	chatbotport "github.com/Jersyfi/hubtask/core/port/chatbot"
	clockport "github.com/Jersyfi/hubtask/core/port/clock"
	envport "github.com/Jersyfi/hubtask/core/port/environment"
	eventbusport "github.com/Jersyfi/hubtask/core/port/eventbus"
	healthport "github.com/Jersyfi/hubtask/core/port/health"
	mailport "github.com/Jersyfi/hubtask/core/port/mail"
	persistenceport "github.com/Jersyfi/hubtask/core/port/persistence"
	queueport "github.com/Jersyfi/hubtask/core/port/queue"
	stepupport "github.com/Jersyfi/hubtask/core/port/stepup"
	storageport "github.com/Jersyfi/hubtask/core/port/storage"
	"github.com/Jersyfi/hubtask/core/shared/concurrency"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
	secretvalue "github.com/Jersyfi/hubtask/core/shared/secret"
	dbfiles "github.com/Jersyfi/hubtask/db"
	aiadapter "github.com/Jersyfi/hubtask/infrastructure/ai"
	"github.com/Jersyfi/hubtask/infrastructure/alexa"
	auditadapter "github.com/Jersyfi/hubtask/infrastructure/audit"
	"github.com/Jersyfi/hubtask/infrastructure/automation"
	"github.com/Jersyfi/hubtask/infrastructure/backupstorage"
	"github.com/Jersyfi/hubtask/infrastructure/boardfile"
	calendarpushadapter "github.com/Jersyfi/hubtask/infrastructure/calendarpush"
	chatbotadapter "github.com/Jersyfi/hubtask/infrastructure/chatbot"
	"github.com/Jersyfi/hubtask/infrastructure/clamd"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	connectoradapter "github.com/Jersyfi/hubtask/infrastructure/connector"
	coverimagesadapter "github.com/Jersyfi/hubtask/infrastructure/coverimages"
	"github.com/Jersyfi/hubtask/infrastructure/crypto"
	dnsadapter "github.com/Jersyfi/hubtask/infrastructure/dns"
	"github.com/Jersyfi/hubtask/infrastructure/documentserver"
	envadapter "github.com/Jersyfi/hubtask/infrastructure/environment"
	"github.com/Jersyfi/hubtask/infrastructure/eventbus"
	celexpression "github.com/Jersyfi/hubtask/infrastructure/expression"
	filestoreadapter "github.com/Jersyfi/hubtask/infrastructure/filestore"
	healthadapter "github.com/Jersyfi/hubtask/infrastructure/health"
	"github.com/Jersyfi/hubtask/infrastructure/httpclient"
	"github.com/Jersyfi/hubtask/infrastructure/i18n"
	importadapter "github.com/Jersyfi/hubtask/infrastructure/importer"
	"github.com/Jersyfi/hubtask/infrastructure/instancefile"
	ldapadapter "github.com/Jersyfi/hubtask/infrastructure/ldap"
	mailadapter "github.com/Jersyfi/hubtask/infrastructure/mail"
	mailboxadapter "github.com/Jersyfi/hubtask/infrastructure/mailbox"
	"github.com/Jersyfi/hubtask/infrastructure/observability"
	oidcadapter "github.com/Jersyfi/hubtask/infrastructure/oidc"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	recurrenceadapter "github.com/Jersyfi/hubtask/infrastructure/recurrence"
	"github.com/Jersyfi/hubtask/infrastructure/resilience"
	samladapter "github.com/Jersyfi/hubtask/infrastructure/saml"
	"github.com/Jersyfi/hubtask/infrastructure/security"
	storageadapter "github.com/Jersyfi/hubtask/infrastructure/storage"
	textadapter "github.com/Jersyfi/hubtask/infrastructure/text"
	"github.com/Jersyfi/hubtask/infrastructure/webauthn"
	"github.com/Jersyfi/hubtask/infrastructure/webhook"
	"github.com/Jersyfi/hubtask/presentation/calendar"
	"github.com/Jersyfi/hubtask/presentation/intake"
	"github.com/Jersyfi/hubtask/presentation/mcp"
	realtimeadapter "github.com/Jersyfi/hubtask/presentation/realtime"
	"github.com/Jersyfi/hubtask/presentation/rest"
	voicepresentation "github.com/Jersyfi/hubtask/presentation/voice"
	"github.com/Jersyfi/hubtask/presentation/webui"
	"github.com/Jersyfi/hubtask/presentation/worker"

	"github.com/Jersyfi/hubtask/presentation/stream"
)

// defaultOpsPort mirrors the default of HUBTASK_OPS_ADDR in infrastructure/environment.
const defaultOpsPort = 9090

// healthSampleInterval is how often the deep report is produced for the metrics. Not
// configurable: it is a sampling rate for a handful of gauges, and every dependency probe is
// already bounded by its own timeout.
const healthSampleInterval = 30 * time.Second

// previousUIAssets is where the release image keeps the previous release's interface assets.
const previousUIAssets = "/app/ui-previous"

// poolCloseDeadline bounds a pool's Close, which waits for every connection to come back: one held
// by a loop abandoned at the grace period would otherwise keep the process alive after SIGTERM.
const poolCloseDeadline = 5 * time.Second

// Set at build time via ldflags.
var (
	version   = "0.0.0-dev"
	commit    = "unknown"
	buildDate = "unknown"
)

func main() {
	// Subcommand for the container health check: no extra tool needed in the
	// distroless image.
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(selfCheck())
	}
	// The way back into an installation nobody can run (UC-INS-03), from the machine itself.
	if len(os.Args) > 1 && os.Args[1] == "operator" {
		os.Exit(runOperatorCommand(os.Args[2:], os.Stdout, os.Stderr))
	}
	// The instance file checked before a restart, without a database (deployment.md §6.1).
	if len(os.Args) > 1 && os.Args[1] == "instance" {
		os.Exit(runInstanceCommand(os.Args[2:], os.Stdout, os.Stderr))
	}
	// The rest of that way: a workspace its own state locks every operator out of.
	if len(os.Args) > 1 && os.Args[1] == "workspace" {
		os.Exit(runWorkspaceCommand(os.Args[2:], os.Stdout, os.Stderr))
	}
	// A person's way back where no mail goes out: the reset link, printed on the machine.
	if len(os.Args) > 1 && os.Args[1] == "account" {
		os.Exit(runAccountCommand(os.Args[2:], os.Stdout, os.Stderr))
	}
	// The bucket's CORS rule, asked about and set with the server's own storage keys.
	if len(os.Args) > 1 && os.Args[1] == "storage" {
		os.Exit(runStorageCommand(os.Args[2:], os.Stdout, os.Stderr))
	}

	// The bootstrap logger exists before the configuration does, because the first thing that
	// can fail is reading the configuration - and that error is logged (T-18).
	slog.SetDefault(observability.NewLogger(
		envport.Config{Version: version, LogFormat: "json", LogLevel: "info"}, os.Stdout))

	if err := run(); err != nil {
		slog.Error("startup failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run() error {
	cfg, err := envadapter.New(version, commit).Load()
	if err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}
	// From here on everything goes through the redacting logger (T-18).
	slog.SetDefault(observability.NewLogger(cfg, os.Stdout))

	roles := make([]string, 0, len(cfg.Roles))
	for _, r := range cfg.Roles {
		roles = append(roles, string(r))
	}

	slog.Info("Hubtask starting",
		slog.String("commit", commit),
		slog.String("build_date", buildDate),
		slog.Any("roles", roles),
		slog.String("tenancy", string(cfg.Tenancy)),
	)

	metrics, err := observability.NewMetrics(cfg)
	if err != nil {
		return fmt.Errorf("metrics: %w", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := metrics.Shutdown(shutdownCtx); err != nil {
			slog.Warn("flushing the metrics failed", slog.String("error", err.Error()))
		}
	}()

	registry := healthadapter.NewRegistry(version, roles)
	warnings := envadapter.New(version, commit).Warnings(cfg)
	registry.SetWarnings(toPortWarnings(warnings))

	// A-14's series. A hard-invalid variable stopped the process a few lines up and can never be
	// counted; what the counter carries is the misconfiguration this process runs with anyway -
	// the warn-severity findings /meta/health shows, mirrored where an alert can see them.
	for _, warning := range warnings {
		if warning.Severity == "warn" {
			metrics.ConfigInvalid(context.Background(), warning.Code)
		}
	}
	// A-13's series: the migration this build embeds, so that a scrape across pods shows a
	// rollout as a spread of values and a stuck rollout as a spread that stays.
	if embedded, err := strconv.ParseInt(schemaVersion(), 10, 64); err == nil {
		metrics.MigrationVersion(context.Background(), embedded)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	// Tracing exists even when it is switched off: the W3C propagator is installed either way,
	// so an incoming traceparent still reaches the log and still travels onwards
	// (observability-reliability.md §3.3). Off is the documented self-hosting default (§13 there).
	startupCtx, cancelStartup := context.WithTimeout(ctx, 10*time.Second)
	tracing, err := observability.NewTracing(startupCtx, cfg)
	cancelStartup()
	if err != nil {
		return fmt.Errorf("tracing: %w", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := tracing.Shutdown(shutdownCtx); err != nil {
			slog.Warn("flushing the traces failed", slog.String("error", err.Error()))
		}
	}()
	slog.Info("tracing configured", slog.Bool("enabled", tracing.Enabled))

	// PostgreSQL is the only mandatory dependency (ADR-0003). Failing to reach it here stops
	// the process: a pod that starts without its database only moves the error to the first
	// request (ADR-0015).
	//
	// The pool belongs to the role that opens it, because the query budget differs - the API
	// gets seconds, background work gets a minute. A process in several roles opens a second pool
	// below for the background ones, so that a runaway job cannot take the connections the
	// interactive path needs (bulkheads, observability-reliability.md §6).
	pool, err := postgres.NewPool(ctx, cfg, primaryRole(cfg),
		postgres.WithQueryObserver(metrics, string(primaryRole(cfg))))
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer closeWithin("database", poolCloseDeadline, pool.Close)

	// The background roles get a pool of their own whenever this process also serves the API.
	// Their budget is the long one, and their saturation is theirs alone: a worker holding ten
	// connections for a minute each is normal, and the same behaviour on the API pool is an
	// outage.
	backgroundPool := pool
	if cfg.HasRole(envport.RoleAPI) && runsBackgroundWork(cfg) {
		backgroundPool, err = postgres.NewPool(ctx, cfg, envport.RoleWorker,
			postgres.WithQueryObserver(metrics, "background"))
		if err != nil {
			return fmt.Errorf("database (background): %w", err)
		}
		defer closeWithin("database (background)", poolCloseDeadline, backgroundPool.Close)
	}

	// Every loop started below runs under this context, and it ends on any return - before the
	// pools' Close above, which waits for every connection to come back. A start refused after the
	// loops began (an instance file whose value is refused) otherwise never returned: the listeners
	// held their connections, Close waited for them, and the process served on, never ready.
	ctx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()

	registry.Register(postgres.NewProbe(pool))
	registry.SetSignals(metrics)
	if cfg.HasRole(envport.RoleAPI) {
		// Through the public address, the way a browser comes in: the base URL is the operator's
		// own configuration, so its host may be on a private network.
		registry.Register(healthadapter.NewRealtimeProbe(cfg.BaseURL, rest.APIBasePath,
			httpclient.NewGuardedClient(cfg.Outbound, httpclient.NewGuard(cfg.Outbound).ForOperatorService(baseHostOf(cfg.BaseURL))).
				HTTPClient(healthadapter.RealtimeDependency), time.Now))
	}

	// The object store exists from here on, whether or not a use case consumes it yet: an
	// operator who pointed the
	// process at a bucket deserves to read in /meta/health that it is unreachable rather than to
	// find out at the first upload (QS-11). Local storage carries no breaker and no probe - a
	// directory has no circuit to trip, and its failures are the disk's, reported per call.
	// Who mints the URLs the bytes travel through comes back with the store, because the two
	// answers are one decision: a bucket signs its own transfers, and a local installation lets
	// this server's content routes stand in for it with a token (arc42 §8.4).
	mediaTokens := security.NewMediaTokenIssuer(cfg.SecretKey)
	// The limiter verifies a download's signed link before any lookup (rest.MediaCapability).
	mediaCapability := rest.MediaCapability(mediaTokens, clockadapter.System{}.Now)
	mediaStore, mediaTransfers, err := buildObjectStore(cfg, mediaTokens, registry, metrics)
	if err != nil {
		return fmt.Errorf("object storage: %w", err)
	}
	mediaGuard := storageadapter.NewUploadGuard()
	// The upload scanner (security.md §4): none unless the instance file or HUBTASK_CLAMD_ADDRESS
	// names a daemon.
	mediaScanner, err := uploadScanner(cfg)
	if err != nil {
		return fmt.Errorf("upload scanner: %w", err)
	}
	cfg.Request.MaxUploadBytes = scannableUploadLimit(cfg, mediaScanner != nil)

	// The stream's cursor codec and its wake-up. The codec is keyed on the installation secret
	// like every other opaque value this server mints; the listener holds one connection of the
	// pool for as long as the process serves streams (ADR-0007).
	streamCursors := streamCursorAdapter{codec: security.NewStreamCursorCodec(cfg.SecretKey)}
	changeListener := postgres.NewChangeListener(pool)
	// A live document's awareness crosses the processes through the listener (offline-sync.md §13).
	liveRelay := realtimeadapter.NewRelay()
	changeListener.OnAwareness(liveRelay.Deliver)

	// The change stream's process-local bookkeeping. Built before the chain, because the
	// shutdown path needs it as much as the handler does: a stream has no natural end, so nothing
	// but CloseInWaves tells it there is one.
	streams := stream.NewRegistry(stream.Limits{
		PerCredential: cfg.LoadShed.StreamsPerCredential,
		PerTenant:     cfg.LoadShed.StreamsPerTenant,
		PerProcess:    cfg.LoadShed.StreamsPerProcess,
	})
	// A credential ended on any process asks this process's streams of that account again at once
	// (migration 0353); without the listener they still ask every 30 seconds.
	changeListener.OnCredential(func(tenantID, accountID shared.ID) {
		streams.Recheck(tenantID.String(), accountID.String())
	})

	// The mail channel, and the renderer that decides its language. Both are built whatever the
	// roles are, because the pieces are the same; what the
	// roles decide is which loops run (ADR-0014).
	mailSender := buildMailSender(cfg, registry, metrics)

	renderer, err := i18n.NewRendererFromConfig(cfg.Locale)
	if err != nil {
		return fmt.Errorf("message catalogue: %w", err)
	}
	// A catalogue with no metadata row is answered with defaults and said so once here.
	renderer.LogUnknownLocales(slog.Default())

	// The panic metric is the one an alert watches, and its target value is 0 permanently
	// (ADR-0016). The recovered value itself is deliberately not logged here: a panic value can
	// carry anything, user content included (rule 10) - SafeGo logs it with the redacting
	// logger, and this only counts.
	concurrency.SetPanicObserver(func(component string, _ any) {
		metrics.PanicRecovered(context.Background(), component)
	})

	ops := &http.Server{
		Addr: cfg.OpsAddr,
		Handler: rest.OpsController{
			Health: registry, Metrics: metrics.Handler(),
			// The ingress's question before an own domain's certificate (ADR-0095 §5).
			Certificates: identity.CertificateQuestion{
				Doors: postgres.NewOwnDomainRepository(), UnitOfWork: postgres.NewUnitOfWork(pool),
				Clock: clockadapter.System{}, Tenancy: cfg.Tenancy,
			},
		}.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 2)
	concurrency.Go(ctx, "server.ops", func(context.Context) {
		slog.Info("operations endpoints ready", slog.String("addr", cfg.OpsAddr))
		if err := ops.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("ops: %w", err)
		}
	})

	// The catalogue is built once for the process, not once per channel. Every entry is wrapped
	// with the observer on the way in, so no use case can run without its metric and its span
	// (gate RT-12), and REST, MCP and automation then execute the same handlers (arc42 §4).
	unitOfWork := postgres.NewUnitOfWork(pool)
	awarenessBus := &postgres.AwarenessBus{Work: unitOfWork, Listener: changeListener, Signals: metrics}
	liveRelay.Bus = awarenessBus
	concurrency.Go(ctx, "realtime.awareness", awarenessBus.Run)
	// Readiness compares the database's migrations with the ones this build embeds (deployment.md
	// §5): behind is not ready. The start only says so in the log - a failing startup probe would
	// restart a pod that is merely waiting for its migration.
	schemaLedger := postgres.SchemaLedger{UnitOfWork: unitOfWork}
	registry.SetMigration(dbfiles.Versions(), schemaLedger.Applied)
	registry.SetCompatibilityFloor(schemaLedger.Floor)
	// The deep report's backlogs, counted in the background and served from the last count; an
	// installation without Prometheus reads its dead letters and outbox lag there.
	backlogs := postgres.Backlogs{UnitOfWork: unitOfWork, Clock: clockadapter.System{}}.Read
	registry.SetBacklogs(backlogs)
	if mediaScanner == nil {
		// Files held while a scanner was named stay held with none: say so at start, and on the
		// report as critical, rather than leave the operator to hear it from the people.
		registry.ScanningSwitchedOff()
		warnUploadsHeldWithoutScanner(ctx, backlogs)
	}
	// The worker and the scheduler ask the same comparison before they claim or lead.
	schemaBehind := func(ctx context.Context) bool {
		state, known := registry.Migration(ctx)
		return known && healthadapter.Unserviceable(state)
	}
	if state, known := registry.Migration(ctx); known {
		switch state.Status {
		case healthadapter.MigrationBehind:
			slog.Warn("the database lacks migrations this build needs; not ready until they have run",
				slog.Int("applied", state.Applied), slog.Int("expected", state.Expected))
		case healthadapter.MigrationTooOld:
			// A rollback across a contract step: this build names what the schema dropped. Refusing
			// to start is the honest answer - serving would fail every write that touches it, and
			// waiting changes nothing, since a schema never moves back (deployment.md §5).
			slog.Error("this build is older than the schema allows; deploy a newer one or restore",
				slog.String("error_code", "config.binary_older_than_schema"),
				slog.Int("binary_migration", state.Expected), slog.Int("minimum_migration", state.CompatibleFrom))
			return fmt.Errorf("config.binary_older_than_schema: this build's newest migration is %d, the schema needs at least %d",
				state.Expected, state.CompatibleFrom)
		}
	}
	ids := clockadapter.NewUUIDv7(clockadapter.System{})
	// The device identifier of this process. Two replicas are two devices, which is what breaks a
	// tie between two changes stamped in the same millisecond (offline-sync.md §4.1).
	hybrid, err := clockadapter.NewHybridClock(clockadapter.System{}, "server-"+ids.NewID().String())
	if err != nil {
		return fmt.Errorf("clock: %w", err)
	}
	auditSink := postgres.NewAuditSink(ids).Keyed(security.NewAuditFingerprinter(cfg.SecretKey))
	// The queue is wired into the write path before any worker exists: an event carries its own
	// wake-up, so the dispatcher finds work whether or not this process is the one that runs it.
	jobs := postgres.NewQueue(ids, clockadapter.System{})
	// The same rows, asked the other question: jobRecords is what a caller polls, and it
	// shares no statement with the queue - see infrastructure/postgres/JobRepository.go.
	jobRecords := postgres.NewJobRepository()

	// The backup targets. The guard is built here rather than inside the registry because
	// it is the installation's egress policy and not the backup context's: the day a webhook
	// leaves this process, it leaves through the same one.
	//
	// A backup target's address arrives through the API, which is what makes it a T-07 subject
	// where the media endpoint is not - so a target on a private network needs
	// HUBTASK_HTTP_ALLOW_PRIVATE_NETWORKS, deliberately and once per installation.
	outboundGuard := httpclient.NewGuard(cfg.Outbound)
	outboundClient := httpclient.NewGuardedClient(cfg.Outbound, outboundGuard).
		WithTracer(tracing.Tracer("backup"))
	backupTargets := postgres.NewBackupTargetRepository()
	backupAdapters := backupstorage.NewRegistry(
		outboundClient, outboundGuard, cfg.Backup.LocalRoot, cfg.Outbound.Timeout, time.Now)
	// The envelope, whose keyring is empty on an installation that configured none - and which
	// then refuses to seal rather than writing a credential in the clear.
	keyring, err := crypto.NewKeyring(masterKeys(cfg))
	if err != nil {
		return fmt.Errorf("encryption keyring: %w", err)
	}
	encryptor := crypto.NewEnvelope(keyring, clockadapter.CryptoRandom{})

	// One observer for both channels: a use case gets its span through the registry middleware, a
	// job through the runner's hook. Two constructions would be two tracers with the same name.
	observer := observability.NewObserver(metrics, tracing)

	// The identity use cases share their dependencies, so they are built once rather than seven
	// times: the same authoriser, the same audit sink, the same clock.
	authorizer := access.Service{
		Memberships: postgres.NewMembershipRepository(),
		UnitOfWork:  unitOfWork,
		Audit:       auditSink,
		Clock:       clockadapter.System{},
	}
	// The three backup use cases share one writer, so that they cannot disagree about which
	// encryptor sealed a credential - three that did would be three chances to seal one under a
	// key the others cannot open.
	// The run use cases share theirs for the same reason: three that disagreed about the clock
	// would record a run at a moment nothing else agrees with.
	backupRuns := postgres.NewBackupRunRepository()
	backupSchedules := postgres.NewBackupScheduleRepository()
	// One normaliser for every constructor that stores user text (i18n-l10n.md §5): two
	// spellings of one character are one row only if every door brings them to the same form.
	forms := textadapter.Forms{}
	backupWriter := backupservice.Writer{
		Targets: backupTargets, Schedules: backupSchedules,
		Opener: backupAdapters, Encryptor: encryptor,
		Authorizer: authorizer, Audit: auditSink, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, Config: cfg, Text: forms,
	}
	// The workspace export's own opener (multi-tenancy.md §5): the workspace's target, or else one
	// of the installation's. Only the export holds it - every other writer to a target keeps the
	// tenant-only StoreOpener, so nothing a workspace starts reaches an installation target.
	exportTargets := backupservice.ExportStoreOpener{StoreOpener: backupservice.StoreOpener{
		Targets: backupTargets, Opener: backupAdapters, Encryptor: encryptor, UnitOfWork: unitOfWork,
	}}
	backupRunner := backupservice.Runner{
		Runs: backupRuns, Targets: backupTargets, Jobs: jobs,
		Authorizer: authorizer, Audit: auditSink, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids,
	}
	backupScheduling := backupservice.Scheduling{
		Schedules: backupSchedules, Targets: backupTargets, Jobs: jobs,
		Expander: recurrenceadapter.New(), Authorizer: authorizer, Audit: auditSink,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
	}
	// And the restore side. It gets the same cipher the run job uses, because listing an
	// archive and restoring one have to agree about how a member was closed - two ciphers here
	// would look exactly like a wrong key.
	// The sign-in flow. One dependency set for AccessTokenWriter's reason: the rules
	// about one credential pair belong in one place. Argon2id lives behind the port; its
	// construction draws the decoy, and a process that cannot draw randomness must not start.
	passwords, err := crypto.NewPasswords(clockadapter.CryptoRandom{})
	if err != nil {
		return fmt.Errorf("password hasher: %w", err)
	}
	sessionSigner := security.NewSessionTokenIssuer(cfg.SecretKey)
	mfaStore := postgres.NewMfaRepository(
		security.NewPendingTokenHasher(cfg.SecretKey),
		security.NewRecoveryCodeHasher(cfg.SecretKey))
	sessions := postgres.NewSessionRepository()
	// A managed account's address waiting for its mailbox: an ADDRESS row of the pending
	// credentials, its token hashed under their label (ADR-0074 §6).
	addressRequests := postgres.NewAddressRepository(security.NewPendingTokenHasher(cfg.SecretKey))
	signInStore := postgres.NewSignInRepository(
		security.NewRedemptionTokenHasher(cfg.SecretKey),
		security.NewAuthAttemptHasher(cfg.SecretKey))
	// One encoder for every place an address is stored or looked up: two spellings of a
	// mailbox are one row only if every door brings them to the same form.
	domains := textadapter.Domains{}

	// The devices that synchronise: the person's, like their sessions, and forgetting one
	// ends the session it last synchronised under.
	deviceWriter := syncservice.DeviceWriter{
		Devices: postgres.NewDeviceRepository(), Sessions: sessions, Cursors: streamCursors,
		Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
	}
	// The relying party. One object for the installation: the configuration travels per
	// call, so two workspaces pointed at the same provider share its discovery and neither can
	// see the other's. Through the guarded client as a standard one, because go-oidc takes one -
	// an issuer is a URL a tenant administrator typed, so it is an egress channel like any other.
	// Built before the session writer, which takes it for the step-up at the provider.
	relyingParty := oidcadapter.New(
		outboundClient.HTTPClient(oidcadapter.TargetClass), clockadapter.System{})

	// Where the provider sends the browser back: this installation's own address, computed
	// here so that nothing inwards of the composition root has to know a frontend exists
	// (ADR-0028). The path is the web UI's callback route, which reads the code and the state
	// out of the query and hands them to the API.
	oidcRedirectURL := strings.TrimSuffix(cfg.BaseURL, "/") + "/auth/callback"
	// The SAML service provider's two addresses (identity.md §26): the metadata's is the entity ID a
	// form suggests, the assertion consumer service the one every SAML provider posts to.
	samlMetadataURL := strings.TrimSuffix(cfg.BaseURL, "/") + rest.APIBasePath + "/auth/saml:metadata"
	samlACSURL := strings.TrimSuffix(cfg.BaseURL, "/") + rest.APIBasePath + "/auth/saml:acs"
	serviceProvider := samladapter.New(clockadapter.System{})

	// Who is told the provider's account link: one decision for the manifest and the sign-in
	// (multi-tenancy.md §4.2). The resolver is stateless, so this copy reads what the later one does.
	accountLinks := identity.AccountLinkTeller{Held: authorizer, Links: identity.SignInPolicyResolver{
		Workspaces: postgres.NewWorkspaceSettingsRepository(),
		Instance:   postgres.NewInstanceSettingRepository(),
		UnitOfWork: unitOfWork,
	}}
	sessionWriter := identity.SessionWriter{
		AccountLinks: accountLinks,
		// The step-up at the provider (ADR-0075 §2). In the literal rather than assigned later:
		// every verifier below is a copy of this writer, and a copy taken before an assignment
		// would neither name PROVIDER nor prove it (Wiring_test.go).
		StepUpProviders: identity.ProviderStepUps{
			Providers:   postgres.NewIdentityProviderRepository(),
			Flows:       postgres.NewOidcFlowRepository(security.NewOidcFlowHasher(cfg.SecretKey)),
			External:    postgres.NewExternalAccountRepository(),
			Workspaces:  postgres.NewWorkspaceSettingsRepository(),
			Instance:    postgres.NewInstanceSettingRepository(),
			Relying:     relyingParty,
			RedirectURL: oidcRedirectURL,
		},
		Domains:  domains,
		Text:     forms,
		Accounts: signInStore,
		Sessions: sessions,
		// Every session opened seeds its workspace's retention sweep (data-retention.md §5).
		Jobs: jobs, RetentionInterval: cfg.Retention.Interval,
		Refresh:  postgres.NewRefreshTokenRepository(security.NewSessionRefreshHasher(cfg.SecretKey)),
		Attempts: signInStore, Tenants: signInStore,
		Passwords: passwords, Signer: sessionSigner,
		Audit: auditSink, Signals: metrics,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
		Entropy: clockadapter.CryptoRandom{},
		Multi:   cfg.Tenancy == envport.TenancyMulti,
		// Where the header may name a workspace (multi-tenancy.md §3).
		InstallationHost: baseHostOf(cfg.BaseURL),
		// The second factor: the sealed enrolment, the codes, the pending credential,
		// and the tenant's enforcement switch.
		Enrollments: mfaStore, Recovery: mfaStore, Pending: mfaStore, Policy: mfaStore,
		// A passkey is a second factor as the app is (identity.md §23.2), counted where turning the
		// app off and the codes ask. In the literal: every writer below is a copy of this one.
		Keys: identity.PasskeyKeys{
			Passkeys: postgres.NewPasskeyRepository(),
			Party: identity.PasskeyParty{
				Workspaces: postgres.NewWorkspaceSettingsRepository(), Hosts: postgres.NewTenantHostRepository(),
				Installation: passkeyInstallationOf(cfg.BaseURL, cfg.Tenancy == envport.TenancyMulti),
				Domains:      domains,
			},
		},
		// A key is asked for at the factor's step, the step-up and the setup during sign-in, where it
		// can sign (identity.md §23.2). In the literal, for the same reason.
		KeyProofs: &identity.KeyProofs{
			Passkeys: postgres.NewPasskeyRepository(),
			Party: identity.PasskeyParty{
				Workspaces: postgres.NewWorkspaceSettingsRepository(), Hosts: postgres.NewTenantHostRepository(),
				Installation: passkeyInstallationOf(cfg.BaseURL, cfg.Tenancy == envport.TenancyMulti),
				Domains:      domains,
			},
			Proofs:   postgres.NewPasskeyProofRepository(security.NewPendingTokenHasher(cfg.SecretKey)),
			Holders:  postgres.NewPasskeySignInRepository(security.NewPendingTokenHasher(cfg.SecretKey)),
			Verifier: webauthn.Verifier{},
		},
		StepUps:      postgres.NewStepUpRepository(security.NewStepUpTokenHasher(cfg.SecretKey)),
		StepUpWindow: cfg.StepUpWindow,
		Encryptor:    encryptor,
		Memberships:  postgres.NewMembershipRepository(),
		People:       postgres.NewAccountRepository(),
		Issuer:       "Hubtask",
		// The terms of use at sign-in (UC-ID-19). In the literal, for the step-up's reason above:
		// every writer that opens a session is a copy of this one, and a copy taken before an
		// assignment would open sessions without the TERMS step.
		TermsIn: identity.SignInPolicyResolver{
			Workspaces: postgres.NewWorkspaceSettingsRepository(),
			Instance:   postgres.NewInstanceSettingRepository(),
			UnitOfWork: unitOfWork,
		},
		Terms: signInStore,
	}

	backupRestores := postgres.NewRestoreRunRepository()
	backupRestorer := backupservice.Restorer{
		Targets: backupTargets, Restores: backupRestores,
		Workspace: postgres.NewWorkspaceRepository(), Jobs: jobs,
		Workspaces: postgres.NewBackupImportRepository(),
		// The legal holds a reset of the workspace asks before it is accepted (backup-restore.md §8.2).
		Holds: postgres.NewLifecycleRepository(),
		// The step-up verifier - a fresh re-authentication on the
		// current session, consumed by the one privileged action it is presented to - is handed in
		// once the sign-in rule is taught (stepUpVerifier, below).
		Encryptor: encryptor, Opener: backupAdapters,
		Cipher: crypto.NewStream(clockadapter.CryptoRandom{}), Authorizer: authorizer,
		Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
	}

	// The cursor codec is shared by every list repository rather than derived once each: it is keyed
	// on the installation secret, and one derivation means one place where that key comes from
	// (api-guidelines.md §4).
	cursors := security.NewCursorCodec(cfg.SecretKey)

	accounts := postgres.NewAccountRepository()
	groups := postgres.NewGroupRepository(cursors)
	grants := postgres.NewMembershipGrantRepository(cursors)

	// The webhook subscriptions. One dependency set for the same reason the credentials
	// have one: the rule that decides who may touch a subscription is a single rule.
	//
	// The encryptor is the installation's envelope encryption (security.md §8). A signing secret
	// is sealed exactly as a backup target's credential is, under a purpose that names the row - so
	// a ciphertext lifted out of
	// one subscription and dropped into another no longer opens.
	webhookWriter := integrationservice.Writer{
		Entitlements:  postgres.NewPlanRepository(),
		Subscriptions: postgres.NewWebhookSubscriptionRepository(),
		Deliveries:    postgres.NewWebhookDeliveryRepository(),
		Authorizer:    authorizer, Encryptor: encryptor, Audit: auditSink,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
		Entropy: clockadapter.CryptoRandom{},
		// The same engine and bounds the rules compile with: a subscription's condition is the
		// automation's language (automation.md §3.1).
		Compiler: celexpression.New(),
	}

	// The three credential use cases share one dependency set, because the rule about whose
	// tokens somebody may touch is one rule. The known scopes come from the catalogue
	// rather than a list: a use case cannot read the catalogue it is part of, and a list beside
	// the descriptors is one that grows a scope no operation checks.
	accessTokenWriter := identity.AccessTokenWriter{
		Tokens:   postgres.NewAccessTokenRepository(security.NewTokenHasher(cfg.SecretKey)),
		Accounts: accounts, Authorizer: authorizer, Held: postgres.NewMembershipRepository(),
		Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
		Entropy:     clockadapter.CryptoRandom{},
		KnownScopes: catalogue.Scopes(),
		// StepUp is handed in once the sign-in rule is taught (stepUpVerifier, below).
		Text: forms,
		// The register bounds the control plane's scope where it is minted (ADR-0070 §1); the
		// other end of the same bound is in AuthenticateToken, where it is exercised.
		Operators: postgres.NewOperatorRepository(),
	}

	// The service accounts share theirs for the same reason: creating one and listing them are
	// the same permission over the same store.
	serviceAccounts := identity.ServiceAccounts{
		Accounts: accounts, Authorizer: authorizer, Audit: auditSink,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Text: forms,
	}

	// The work management use cases share theirs the same way. The capability profiles in
	// particular: /meta/capabilities answers from the same reader that decides whether a
	// placement is permitted, so what an installation advertises and what it accepts cannot
	// drift apart (ADR-0006).
	//
	// The automation rules. One dependency set for the webhook writer's reason: the six use
	// cases are one aggregate's writers, and the rule that decides who may write one is a single
	// rule - including the composition half of it, which reads accounts and memberships to answer
	// whether a writer may delegate to the account a rule would run as.
	//
	// The catalogue is deferred for BulkUpdateWorkItems' reason and it is the same circle: a rule's
	// actions are use cases, so writing one has to consult the registry - and these seven are
	// entries of the registry, so it cannot exist yet.
	// The address an INBOUND_WEBHOOK rule answers on. Its own hasher, derived from the
	// installation secret under the inbound trigger's purpose label, so a value from this column
	// can never be replayed as a calendar feed token, a personal access token or a page cursor
	// (security.md §5).
	automationInbound := postgres.NewAutomationInboundRepository(
		security.NewInboundTokenHasher(cfg.SecretKey))

	ruleCatalogue := &deferredCatalogue{}
	// The STEP_TAKEN rules a step runs in its own transaction (UC-FLW-04 check 4). Its engine is
	// the queue's, completed below once that exists: the engine dispatches into the registry this
	// step is an entry of.
	stepRules := &automationservice.StepTaken{}
	ruleReader := automationservice.Reader{
		Runs:       postgres.NewAutomationRunRepository(cursors),
		Rules:      postgres.NewAutomationRuleRepository(cursors),
		Authorizer: authorizer, UnitOfWork: unitOfWork,
	}
	ruleWriter := automationservice.Writer{
		Rules:     postgres.NewAutomationRuleRepository(cursors),
		Schedules: postgres.NewAutomationRuleRepository(cursors),
		Accounts:  accounts,
		Catalogue: ruleCatalogue,
		// Whom a notification step names, resolved at the save (UC-AUT-09 check 4).
		References:  postgres.NewAutomationReferenceRepository(),
		CustomRoles: postgres.NewCustomRoleRepository(),
		// The one place the expression engine is constructed. A rule's conditions are compiled
		// when it is written, so a mistake reaches its author rather than a log (ADR-0009).
		Conditions: celexpression.New(),
		// The one schedule engine this installation has (ADR-0008, automation.md §1.1). A
		// SCHEDULE rule's next moment is worked out here, so a recurrence this build
		// cannot read is refused to its author rather than failing on a worker.
		Expander: recurrenceadapter.New(),
		Jobs:     jobs,
		// Seals an HTTP_REQUEST's header secret at the write (T-21): the rule stores
		// ciphertext or nothing, and the outbound sender opens it for the length of one call.
		Encryptor: encryptor,

		Authorizer: authorizer, Audit: auditSink, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, Text: forms,
	}
	containers := postgres.NewContainerRepository(cursors)
	// A scope's hub or collection is checked against the workspace's containers when it is written.
	webhookWriter.Containers = containers
	items := postgres.NewItemRepository(cursors)
	trash := postgres.NewTrashRepository(cursors)
	// The item history. One repository for both halves of the port - the append every writer makes
	// and the page ListActivity reads.
	history := postgres.NewActivityRepository(cursors)
	// The reading half of the audit trail, beside the sink rather than part of it: every use case
	// that writes holds the sink, and a sink that could also read would put the whole trail one
	// call away from code that has no business reading it.
	auditTrail := postgres.NewAuditTrailRepository(cursors)
	// External anchoring (audit.md §3): the chain's end written daily to a target the workspace
	// named, and read back by a verification that asks for it.
	auditAnchoring := auditservice.Anchoring{
		Workspaces: postgres.NewWorkspaceSettingsRepository(), Targets: backupTargets,
		Trail: auditTrail, Anchors: auditTrail,
		Stores: backupservice.StoreOpener{
			Targets: backupTargets, Opener: backupAdapters, Encryptor: encryptor, UnitOfWork: unitOfWork,
		},
		Jobs: jobs, Authorizer: authorizer, Audit: auditSink, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, ProductVersion: version,
	}
	// Data subject rights. One repository over four ports - the cases, the consents, the
	// account states an erasure and a restriction write, and the pseudonyms the audit trail reads
	// at the boundary - because they are one table group and one transaction's worth of work.
	privacyStore := postgres.NewPrivacyRepository(cursors)
	lifecycleStore := postgres.NewLifecycleRepository()
	profiles := postgres.NewCapabilityProfileRepository()
	// One resolver of the structure in force, for every reader and writer of one (domain-model.md
	// §2): a value read on one door is the value written on another.
	presets := postgres.NewPresetRepository()
	installationPresets := postgres.NewInstallationPresetRepository()
	structures := work.StructureResolver{
		Containers: containers, Structures: postgres.NewStructureRepository(), Profiles: profiles,
		Presets: presets, Installation: installationPresets,
		Levels: postgres.NewLevelRepository(), Settings: postgres.SettingRepository{},
	}
	starter := work.Starter{
		Starts: postgres.NewStarterRepository(), Permits: authorizer, Authorizer: authorizer,
		Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
	}
	presetDesk := work.PresetDesk{
		Presets: presets, Structure: structures, Authorizer: authorizer, Audit: auditSink,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Text: forms,
	}
	// What counts in a collection, counted on its read (UC-WRK-29).
	milestones := postgres.NewMilestoneRepository()
	// Kept between reads while the collection is unchanged (migration 0313), recounted by
	// figure.recount.
	keptFigures := postgres.NewKeptFigureRepository()
	figures := work.FigureReader{
		Figures: postgres.NewFigureRepository(), Clock: clockadapter.System{}, Profiles: profiles,
		Kept: keptFigures, Jobs: jobs,
	}
	// A hub's figure: the open entries of its collections, each counted as above.
	hubFigures := work.HubFigureReader{Collections: containers, Structure: structures, Figures: figures}
	// What a collection offers its entries, for every item writer and reader: the refusal of what it
	// hides and the mark on every read are one answer (domain-model.md §2).
	entryTypes := postgres.NewEntryTypeRepository()
	// Links and references (F-3, UC-PLN-01): one store answers the links, the walk and the
	// summaries a reference resolves to.
	entryLinks := postgres.NewEntryLinkRepository()
	buckets := postgres.NewBucketRepository()
	labels := postgres.NewLabelRepository()
	// The vocabulary a workspace adds to its entries. Its own repository beside the items rather
	// than a method on them: this is what the keys mean, and `work_item.custom_fields` is what an
	// entry says in it.
	customFields := postgres.NewCustomFieldRepository()
	// A type's form holds every writer of its entries (P-18, D-13), through the one gate.
	// What a reader may not see of an entry's fields (UC-ID-27 check 3): every read and every
	// answer, the change stream included, narrows through it.
	fieldSight := work.FieldSight{Hidings: customFields, Containers: containers, Roles: authorizer, Compiler: celexpression.New()}
	// The release gate of the levels (data.md §7) is the migration that brought them, read from
	// the embedded files once; an entry's own level waits for it as a level and a ladder do.
	levelsMigration, err := dbfiles.LevelsMigration()
	if err != nil {
		return err
	}
	entryGate := work.EntryGate{Structure: structures, Types: items, EntryTypes: entryTypes, Forms: work.FormGate{
		Types: entryTypes, Fields: customFields, Compiler: celexpression.New(), Roles: authorizer,
	}, Sight: fieldSight, Release: work.LadderGate{Floor: schemaLedger, GateMigration: levelsMigration}}
	// The bookmark shelf: stored queries, interpreted by nobody on this side of a client.
	savedViews := postgres.NewSavedViewRepository()
	// The subscriptions over those bookmarks. Its own hasher, derived from the
	// installation secret under the calendar feed's purpose label, so a value from this table can
	// never be replayed as a personal access token or a page cursor (security.md §5).
	calendarFeeds := postgres.NewCalendarFeedRepository(
		security.NewFeedTokenHasher(cfg.SecretKey))
	reminders := postgres.NewReminderRepository()
	recurrences := postgres.NewRecurrenceRepository()
	templates := postgres.NewTemplateRepository(cursors)
	itemLabels := postgres.NewItemLabelRepository()
	itemMembers := postgres.NewItemMemberRepository()
	// The media records, beside the bytes: this stores the rows, the object store the content, and
	// keeping the two apart is what keeps every byte operation outside a transaction.
	mediaObjects := postgres.NewMediaRepository(cursors)
	// The imports: the run's row, and the converters this build serves, one per kind.
	importRuns := postgres.NewImportRunRepository()
	importConverters := map[importdomain.Kind]importrepo.Converter{
		importdomain.KindCSV:           importadapter.CSV{},
		importdomain.KindTrello:        importadapter.Trello{},
		importdomain.KindGoogleTasks:   importadapter.GoogleTasks{},
		importdomain.KindMicrosoftTodo: importadapter.MicrosoftTodo{},
		importdomain.KindIssueTracker:  importadapter.IssueTracker{},
		importdomain.KindWiki:          importadapter.Wiki{},
		importdomain.KindMarkdown:      importadapter.Markdown{},
		importdomain.KindHTML:          importadapter.HTMLFiles{},
		importdomain.KindDOCX:          importadapter.DOCX{},
		importdomain.KindXLSX:          importadapter.XLSX{},
	}
	importKinds := make([]importdomain.Kind, 0, len(importConverters))
	for kind := range importConverters {
		importKinds = append(importKinds, kind)
	}
	// The notification records and the preferences. Two repositories rather than one type with two
	// interfaces, because both need a Find and a Save.
	notifications := postgres.NewNotificationRepository()
	notificationPreferences := postgres.NewNotificationPreferenceRepository()
	outbox := postgres.NewOutbox(jobs)
	// The jumble. The writer is shared by every jumble use case; the media half is the
	// same repository the attachments use, so an entry's reference counts with theirs. The intake
	// hashes its tokens under the intake's own purpose label, so a rule's inbound token presented
	// at the jumble door matches nothing.
	jumbleIntake := postgres.NewJumbleIntakeRepository(
		security.NewJumbleIntakeHasher(cfg.SecretKey))
	jumbleWriter := jumbleservice.Writer{
		Entries:    postgres.NewJumbleRepository(cursors),
		Media:      mediaObjects,
		Events:     outbox,
		Authorizer: authorizer, Audit: auditSink, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids,
	}
	// The mail intake (ADR-0094): its settings, its log and the collections' handles. Without
	// HUBTASK_MAIL_INBOUND_DOMAIN a workspace receives through connected mailboxes only.
	mailIntake := postgres.NewMailIntakeRepository()
	mailWriter := mailservice.Writer{
		Settings: mailIntake, Receipts: mailIntake, Places: mailIntake, Containers: containers,
		Authorizer: authorizer, Audit: auditSink, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, Domain: cfg.Mail.InboundDomain,
	}
	// One intake behind every door: the operator's inbound service and the connected mailboxes
	// hand their messages to the same use case.
	receiveMail := jumbleservice.ReceiveMail{
		Settings: mailIntake, Receipts: mailIntake, Places: mailIntake,
		Accounts: accounts, Entries: postgres.NewJumbleRepository(cursors),
		Media: mediaservice.IngestMedia{
			Objects: mediaObjects, Store: mediaStore, Guard: mediaGuard, Jobs: jobs,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Config: cfg,
			Text: forms, Scanner: mediaScanner,
		},
		Catalogue: ruleCatalogue, Events: outbox, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, Domain: cfg.Mail.InboundDomain,
		// A sender without an account, filed on an account's behalf (REQUESTER, accepted.md B).
		Requesters: postgres.RequesterRepository{IDs: ids},
	}
	// Connected mailboxes (ADR-0094): IMAP spoken in-house through the egress guard, JMAP and
	// Microsoft Graph through the guarded HTTP client; the secret sealed under the installation's key.
	mailBoxes := mailservice.Boxes{
		Writer: mailWriter, Mailboxes: postgres.NewMailboxRepository(),
		Reader: mailboxadapter.Readers{
			IMAP: mailboxadapter.IMAP{Guard: outboundGuard}, JMAP: mailboxadapter.JMAP{Client: outboundClient},
			Graph: mailboxadapter.Graph{Client: outboundClient},
		},
		Encryptor: encryptor, Jobs: jobs, IDs: ids,
		// A mailbox connected through its provider's sign-in: the token endpoint through the guarded
		// client, the browser sent back to the web UI's page that hands the code to the API.
		OAuth: mailservice.OAuth{
			Authorizations: postgres.NewMailboxAuthorizationRepository(),
			Authorizer:     mailboxadapter.OAuth{Client: outboundClient},
			Entropy:        clockadapter.CryptoRandom{},
			Apps:           mailOAuthApps(cfg.Mail.OAuth),
			RedirectURL:    strings.TrimSuffix(cfg.BaseURL, "/") + "/administration/mail/oauth",
		},
	}
	// Voice assistants (ADR-0093): a workspace's settings and spoken names, and the assistant that
	// does what is said through the catalogue as the person who linked it.
	voiceAssistant := voiceservice.Assistant{
		Catalogue: ruleCatalogue, Settings: postgres.NewVoiceRepository(), UnitOfWork: unitOfWork,
	}
	voiceWriter := voiceservice.SettingsWriter{
		Settings: postgres.NewVoiceRepository(), Assistant: voiceAssistant, Authorizer: authorizer,
		Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
		SkillIDs: cfg.Voice.AlexaSkillIDs,
	}
	changes := postgres.NewChangeLog()
	// The one place a lost read access becomes a record a device can act on: every use case
	// that ends one says what was removed, and this decides who may no longer read what.
	revocations := access.Revocations{
		Permits: authorizer, Grants: grants, Groups: groups, Containers: containers, Items: items,
		Changes: changes, HLC: hybrid,
	}

	// A rule's notification steps (UC-AUT-09): the notification path every message takes, the
	// authoriser for who may read the entry and who holds a role along it.
	noticeDesk := notification.NoticeDesk{
		Notifications: notifications, Preferences: notificationPreferences, Accounts: accounts,
		Items: items, Containers: containers, Groups: groups,
		Holders: postgres.NewMembershipRepository(), CustomRoles: postgres.NewCustomRoleRepository(),
		Restricted: accounts, Authorizer: authorizer, Audit: auditSink, Jobs: jobs,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
	}

	// The workspace's own roles (UC-ID-26): shared by the seven role use cases.
	customRoles := identity.Roles{
		Store: postgres.NewCustomRoleRepository(), Authorizer: authorizer, Reach: authorizer, Held: authorizer,
		Revocations: revocations, Audit: auditSink, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, Changes: changes, HLC: hybrid,
		Rules: automationservice.RulesNaming{Rules: postgres.NewAutomationRuleRepository(cursors)},
	}

	// What every writer of an entry needs in order to leave a step in its history. Held as one
	// value rather than two fields per writer, so that what the history says about a change cannot
	// depend on which use case made it (work.ActivityJournal).
	journal := work.ActivityJournal{Entries: history, IDs: ids}
	// The parent in another place and progress, per reader (UC-WRK-48).
	partsReading := work.PartsReading{
		Items: items, Parts: items, Batch: items, Containers: containers, Anchored: authorizer, Reader: authorizer,
		Figures: items, Gate: entryGate, UnitOfWork: unitOfWork,
	}
	partOfWriter := work.PartOfWriter{
		Items: items, Parts: items, Containers: containers, Profiles: profiles, Gate: entryGate,
		Authorizer: authorizer, Permits: authorizer, Reading: partsReading, Events: outbox,
		Changes: changes, Audit: auditSink, Activity: journal, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, HLC: hybrid,
	}

	// Both directions of completion share one dependency set. The two operations are the same walk in
	// opposite directions, and wiring them separately would be two places to get one of eleven fields
	// wrong (work.CompletionWriter).
	// The workflows in force (UC-FLW-02 … 05): one gate for the step a completion, a board's drop,
	// the status control and a device's push take.
	workflows := postgres.NewWorkflowRepository()
	workflowGate := work.WorkflowGate{Workflows: workflows, Compiler: celexpression.New(), Roles: authorizer, Groups: groups}
	// One reading of a board for every door that moves a column, a completion or a status
	// (domain-model.md §3.5a), on the level the collection's ladder puts in the columns.
	boards := work.Boards{
		Buckets: buckets, Statuses: postgres.NewBucketStatusRepository(),
		Containers: containers, Ladders: work.Ladders{Profiles: profiles, Structure: structures},
	}
	completion := work.CompletionWriter{
		Workflow: workflowGate,
		Boards:   boards,
		Gate:     entryGate,
		Items:    items, Containers: containers, Profiles: profiles, Authorizer: authorizer,
		Events: outbox, Changes: changes, Audit: auditSink, Activity: journal, Jobs: jobs,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, HLC: hybrid,
		Structure: structures, Milestones: milestones, EntryTypes: entryTypes,
	}

	// The three kudos use cases share one desk: the same entry read, the same permission question
	// (work.KudosDesk).
	kudosDesk := work.KudosDesk{
		Kudos: postgres.NewKudosRepository(), Items: items, Containers: containers,
		Authorizer: authorizer, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
	}

	// Moving and reordering share one dependency set, on the reasoning that keeps them one event type: a
	// reorder is a move that keeps its parent (work.PlacementWriter).
	// The one gate every writer placing an entry in a column asks (UC-WRK-31 check 2).
	flowGate := work.FlowGate{Buckets: buckets, Fields: customFields}
	placement := work.PlacementWriter{
		Gate:       entryGate,
		Levels:     items,
		Flow:       flowGate,
		Workflow:   workflowGate,
		Statuses:   work.StatusMover{Workflows: workflows, Activity: journal, Changes: changes, HLC: hybrid, Boards: boards},
		Completion: completion,
		Items:      items, Buckets: buckets, Containers: containers, Profiles: profiles,
		Authorizer: authorizer, Events: outbox, Changes: changes, Audit: auditSink,
		Activity: journal, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
		HLC: hybrid,
	}

	// One engine behind every path that removes for good: a person purging an entry, a person
	// emptying a trash, and the retention job. They differ in what they select and in whether a
	// refusal is an error or a number - not in what removing owes (lifecycle.Purger).
	purger := lifecycle.Purger{
		Trash: trash, Expired: lifecycleStore, Holds: lifecycleStore, Removals: lifecycleStore,
		Restrictions: privacyStore,
		Events:       outbox, Audit: auditSink, Clock: clockadapter.System{}, IDs: ids,
		TombstoneWindow: cfg.Retention.TombstoneWindow, BatchSize: cfg.Retention.BatchSize,
		PartsCleared: lifecycle.PartsCleared{
			Parts: trash, Items: items, History: history, Changes: changes, HLC: hybrid,
		},
	}

	// The rule model of data-retention.md §2. One set for the three use cases, so that the
	// share a newly created rule reports and the share its preview reports come from the same
	// reading - RE-7 is exactly that they agree.
	retentionRules := lifecycle.Rules{
		Conditions:   celexpression.New(),
		Rules:        postgres.NewRetentionRuleRepository(),
		Policies:     lifecycleStore,
		Marking:      postgres.NewRetentionMarkingRepository(),
		Holds:        lifecycleStore,
		Restrictions: privacyStore,
		Authorizer:   authorizer, Audit: auditSink, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, Text: forms,
	}

	// The safeguard that outranks every rule above. One set for the three use cases, so
	// that placing a hold and lifting one cannot disagree about which clock recorded them.
	legalHolds := lifecycle.Holds{
		Holds: postgres.NewLegalHoldRepository(),
		// Lifting a hold seeds the rest of every erasure it kept part of (data-protection.md §4.1).
		Remainders: privacyservice.ErasureRemainders{Kept: privacyStore, Jobs: jobs},
		Authorizer: authorizer, Audit: auditSink, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, Text: forms,
	}

	// Every verb that moves an entry between the archive and the trash shares one dependency set.
	// They are the same walk with a different transition in the middle, and wiring them separately
	// would be one more place for "restoring records what trashing records" to stop being true
	// (work.LifecycleWriter).
	itemLifecycle := work.LifecycleWriter{
		Gate:  entryGate,
		Items: items, Containers: containers, Authorizer: authorizer,
		Events: outbox, Changes: changes, Audit: auditSink, Activity: journal,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, HLC: hybrid, Queue: jobs,
	}

	// Every verb that changes an existing container shares one dependency set: they read the same
	// container, ask the same permission question, and owe the same four writes
	// (work.ContainerWriter).
	containerWriter := work.ContainerWriter{
		Queue:      jobs,
		Containers: containers, Policies: postgres.AutoAssignPolicyRepository{}, Authorizer: authorizer,
		Events: outbox, Changes: changes, Audit: auditSink, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, HLC: hybrid, Text: forms,
	}

	// A private hub nobody is left in goes to the trash, and the workspace's owners are told without
	// its name (ADR-0073 §5): after a revocation, after an erasure, and in the retention pass.
	lastMember := work.LastMember{
		Hubs: postgres.NewPrivateHubRepository(), Writer: containerWriter,
		Owners: notification.RecordPrivateHubTrashed{
			Notifications: notifications, Accounts: accounts, Preferences: notificationPreferences,
			Jobs: jobs, Clock: clockadapter.System{}, IDs: ids,
		},
	}

	// A structure write that moves a board's level places its entries, inline up to
	// limits.max_relevel_sync, above by a job (contract.md §4).
	boardPlacement := work.BoardPlacement{
		Boards: boards, Structure: structures, Items: items, Events: outbox, Changes: changes,
		HLC: hybrid, IDs: ids, Jobs: jobs,
	}
	// A structure write whose ladder leaves a level out hides its entries or moves them to the level
	// named (L-8), inline up to limits.max_relevel_sync, above by a job.
	applyLadderChange := work.ApplyLadderChange{
		Ladders: work.Ladders{Profiles: profiles, Structure: structures}, Levels: items, Items: items,
		Events: outbox, Changes: changes, HLC: hybrid, IDs: ids, Activity: journal, Jobs: jobs,
		Placement: boardPlacement,
	}
	// Every verb that changes an existing column shares one dependency set: they read the same
	// bucket, ask the same permission question of the same collection, and owe the same four writes
	// (work.BucketWriter).
	bucketWriter := work.BucketWriter{
		Boards:  boards,
		Buckets: buckets, Containers: containers, Authorizer: authorizer,
		Events: outbox, Changes: changes, Audit: auditSink, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, HLC: hybrid, Text: forms, Activity: journal,
	}

	// Both verbs that change an existing label share one dependency set, for the reason the bucket
	// verbs do (work.LabelWriter).
	labelWriter := work.LabelWriter{
		Labels: labels, Containers: containers, Authorizer: authorizer,
		Events: outbox, Changes: changes, Audit: auditSink, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, HLC: hybrid, Text: forms,
	}

	// Both directions of an entry's labels share one dependency set. They are the same write in
	// opposite directions - the same capability gate, the same collection check, the same tag -
	// and wiring them separately would be two places to get one of thirteen fields wrong
	// (work.ItemLabelWriter).
	createLabel := work.CreateLabel{
		Labels:     labels,
		Containers: containers,
		Authorizer: authorizer,
		Events:     outbox,
		Changes:    changes,
		Audit:      auditSink,
		UnitOfWork: unitOfWork,
		Clock:      clockadapter.System{},
		IDs:        ids,
		HLC:        hybrid,
		Text:       forms,
	}
	itemLabelWriter := work.ItemLabelWriter{
		Gate:  entryGate,
		Items: items, ItemLabels: itemLabels, Labels: labels, Containers: containers,
		Profiles: profiles, Authorizer: authorizer, Events: outbox, Changes: changes,
		Audit: auditSink, Activity: journal, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, HLC: hybrid,
	}

	// Both directions of an entry's assignee share one dependency set, for the reason the completion
	// pair does: they are the same write in opposite directions, and the only thing that differs is
	// whether a person arrives or leaves (work.AssignmentWriter). `authorizer` appears twice on
	// purpose - the actor's own permission and the question about the second person are two
	// different questions answered by the same service.
	assignment := work.AssignmentWriter{
		Gate: entryGate,
		// No rule puts a person whose processing is restricted on an entry (Art. 18).
		Accounts: accounts,
		Items:    items, Containers: containers, Profiles: profiles, Authorizer: authorizer,
		Visibility: authorizer, Events: outbox, Changes: changes, Audit: auditSink,
		Activity: journal, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
		HLC: hybrid,
	}

	// One instance serves both callers: the :auto-assign route, and the create path that reuses
	// the machinery for the policy that applies itself and for an explicit assignee.
	autoAssign := work.AutoAssignWorkItem{
		Assignment: assignment, Policies: postgres.AutoAssignPolicyRepository{},
		Groups: groups, Random: clockadapter.CryptoRandom{},
		// Art. 18 as a technical state: a person under a restriction of processing is left out of
		// the draw rather than assigned work by machine (data-protection.md §4).
		Accounts: accounts,
	}

	// Both directions of an entry's due date share one dependency set, for the same reason
	// (work.DueDateWriter). The pair's own routes, the merge patch and the create path all
	// dispatch into this one instance, so a due date means the same thing whichever door it came
	// through.
	dueDateWriter := work.DueDateWriter{
		Gate:  entryGate,
		Items: items, Containers: containers, Profiles: profiles, Reminders: reminders,
		Jobs:       jobs,
		Authorizer: authorizer,
		Events:     outbox, Changes: changes, Audit: auditSink, Activity: journal,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, HLC: hybrid,
	}

	// Both directions of an entry's cover share one dependency set, for the same reason
	// (work.CoverWriter). The media record store is here rather than in the media package's own
	// wiring, because a cover is a reference an item holds: this is where the counter moves
	// (data-protection.md §5).
	coverWriter := work.CoverWriter{
		Gate:  entryGate,
		Items: items, Containers: containers, Profiles: profiles, Media: mediaObjects,
		Authorizer: authorizer, Events: outbox, Changes: changes, Audit: auditSink,
		Activity: journal, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
		HLC: hybrid,
	}

	// One custom field use case, registered once and dispatched into by the create:
	// what judges a value is the definition in force for the entry's collection, and a second
	// resolution of that would be a second answer to what a key means.
	setCustomField := work.SetCustomField{
		Gate:  entryGate,
		Items: items, Containers: containers, Profiles: profiles, Fields: customFields,
		Authorizer: authorizer, Visibility: authorizer, Events: outbox, Changes: changes,
		Audit: auditSink, Activity: journal, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, HLC: hybrid, Text: forms, Compiler: celexpression.New(),
		Groups: groups, Attachments: mediaObjects,
	}

	// The three changes to an existing view share one dependency set (work.SavedViewWriter): the
	// same find, the same visibility, the same ownership question. `authorizer` appears
	// twice on purpose - the audited permission question and the silent visibility question are
	// two doors into the same service.
	savedViewWriter := work.SavedViewWriter{
		Views: savedViews, Containers: containers, Authorizer: authorizer, Permits: authorizer,
		Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, Text: forms,
	}

	// The three feed use cases share one dependency set, and it sits beside the views' because a
	// feed is a read of a view: the visibility rule the minting asks is the one GetSavedView
	// asks.
	calendarFeedWriter := work.CalendarFeedWriter{
		Feeds: calendarFeeds, Views: savedViews, Containers: containers, Permits: authorizer,
		Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
		Entropy: clockadapter.CryptoRandom{},
	}

	fieldDefiner := work.DefineCustomField{
		Fields: customFields, Containers: containers, Profiles: profiles,
		Authorizer: authorizer, Audit: auditSink, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, Text: forms, Compiler: celexpression.New(), Jobs: jobs,
		Changes: work.FieldChanges{Changes: changes, HLC: hybrid},
	}

	// An edit and a deletion of a definition share one dependency set (work.CustomFieldWriter):
	// the same read, the same scope resolution, the same permission question, and only the write
	// at the end differs.
	customFieldWriter := work.CustomFieldWriter{
		Fields: customFields, Containers: containers, Profiles: profiles,
		Authorizer: authorizer, Audit: auditSink, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, Text: forms,
		Changes: work.FieldChanges{Changes: changes, HLC: hybrid},
	}

	// Both directions of an entry's attachments share one dependency set (work.ItemAttachmentWriter).
	// The same repository serves both halves of it: MediaRepository stores the links and the
	// records, and the reference counter moves in the same transaction as the link.
	attachmentWriter := work.ItemAttachmentWriter{
		Gate:  entryGate,
		Items: items, Containers: containers, Profiles: profiles, Attachments: mediaObjects,
		Media: mediaObjects, Authorizer: authorizer, Events: outbox, Changes: changes,
		Audit: auditSink, Activity: journal, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, HLC: hybrid,
	}

	// Both directions of an entry's member list share one dependency set, for the reason the label
	// pair does: they are the same write in opposite directions, and wiring them separately would
	// be two places to get one of fourteen fields wrong (work.ItemMemberWriter).
	itemMemberWriter := work.ItemMemberWriter{
		Gate:     entryGate,
		Accounts: accounts,
		Items:    items, ItemMembers: itemMembers, Containers: containers, Profiles: profiles,
		Authorizer: authorizer, Visibility: authorizer, Events: outbox, Changes: changes,
		Audit: auditSink, Activity: journal, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, HLC: hybrid,
	}

	// The discussion's verbs share one dependency set (work.CommentWriter): the same reads, the
	// same permission question, the same records.
	// `authorizer` appears twice on purpose: the actor's own permission and the
	// author-or-administrator question are two different questions answered by the same service.
	commentWriter := work.CommentWriter{
		Gate:     entryGate,
		Comments: postgres.NewCommentRepository(cursors), Items: items, Containers: containers,
		Profiles: profiles, Authorizer: authorizer, Moderation: authorizer,
		Events: outbox, Changes: changes,
		Audit: auditSink, Activity: journal, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, HLC: hybrid, Text: forms,
		Holds: postgres.NewLifecycleRepository(),
	}

	// The reminder's three writes share one dependency set (work.ReminderWriter): the same reads,
	// the same permission question, the same two records. `authorizer` appears twice on purpose -
	// the actor's own permission and the question about whether a named recipient can see the
	// entry are two questions answered by the same service.
	reminderWriter := work.ReminderWriter{
		Gate:      entryGate,
		Reminders: reminders, Items: items, Containers: containers, Profiles: profiles,
		Authorizer: authorizer, Visibility: authorizer, Changes: changes, Audit: auditSink,
		Jobs:       jobs,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, HLC: hybrid,
	}

	// Both directions of a series share one dependency set (work.RecurrenceWriter). The expander
	// is the library ADR-0008 chose, as a port: the writer asks it whether a text is a rule at all
	// before anything is stored, so a broken series is refused where somebody wrote it rather than
	// discovered by the scheduler.
	recurrenceWriter := work.RecurrenceWriter{
		Gate:        entryGate,
		Recurrences: recurrences, Items: items, Containers: containers, Profiles: profiles,
		Authorizer: authorizer, Expander: recurrenceadapter.New(),
		Changes: changes, Audit: auditSink, Activity: journal, Jobs: jobs,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, HLC: hybrid,
	}

	// The installation's events for a purchase platform (UC-INS-14): one value, built before every
	// service that tells the platform something, so no copy of it misses a field.
	platformEvents := platformservice.Recorder{
		Events: postgres.NewPlatformEventRepository(), Workspaces: postgres.NewAdminTenantRepository(),
		IDs: ids, Tenancy: cfg.Tenancy,
		Fanout: platformservice.Fanout{
			Subscriptions: postgres.NewPlatformSubscriptionRepository(),
			Deliveries:    postgres.NewPlatformDeliveryRepository(), Jobs: jobs, IDs: ids, Clock: clockadapter.System{},
		},
	}

	// The copy reaches almost everything an entry has, because that is what it carries: the row,
	// its three sets, the vocabulary of the collection it lands in, and the counter of every file
	// it points at. It is a value rather than a literal in the registry because the
	// materialisation reuses it: an occurrence is a copy of its template.
	// The one capacity decision of multi-tenancy.md §4, asked from every bounded create. One value,
	// shared: the ceilings, the counts and the ratio metric speak through the same guard everywhere.
	quotaGuard := quotaservice.Guard{
		Store: postgres.NewQuotaRepository(), Usage: postgres.NewQuotaRepository(),
		Meter: postgres.NewQuotaRepository(), Signals: metrics, Tenancy: cfg.Tenancy,
		Crossings: platformservice.Crossings{
			Marks: postgres.NewQuotaReachedRepository(), Recorder: platformEvents,
			UnitOfWork: unitOfWork, Scopes: unitOfWork, Clock: clockadapter.System{},
		},
	}
	mailBoxes.Quota = quotaGuard

	duplicate := work.DuplicateWorkItem{
		Boards:   boards,
		Gate:     entryGate,
		Quota:    quotaGuard,
		Workflow: workflowGate,
		Items:    items, ItemLabels: itemLabels, ItemMembers: itemMembers, Labels: labels,
		Buckets: buckets, Fields: customFields, Containers: containers,
		Attachments: mediaObjects, Media: mediaObjects, Profiles: profiles,
		// The authorisation service under three names: the permission, the question about the
		// role the actor holds, and whether a second person can see the destination.
		Authorizer: authorizer, Ownership: authorizer, Visibility: authorizer,
		Restrictions: accounts,
		Events:       outbox, Changes: changes,
		Audit: auditSink, Activity: journal, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, HLC: hybrid, Text: forms,
	}

	// The templates' three definition verbs share one dependency set (work.TemplateWriter): the
	// same scope resolution, the same permission question, the same records.
	templateWriter := work.TemplateWriter{
		Gate:      entryGate,
		Templates: templates, Containers: containers, Profiles: profiles,
		Authorizer: authorizer, Changes: changes, Audit: auditSink,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, HLC: hybrid,
		Text:  forms,
		Holds: postgres.NewLifecycleRepository(), Removals: postgres.NewLifecycleRepository(),
		TombstoneWindow: cfg.Retention.TombstoneWindow,
	}

	// The bulk performs the other use cases, so it needs the catalogue that is built from its own
	// descriptor. The holder is what breaks that circle: it is passed in now and given the
	// catalogue the moment there is one, a few lines below.
	bulkCatalogue := &deferredCatalogue{}

	// What AI proposed. The catalogue is deferred for the bulk's reason and it is the same
	// circle: accepting a suggestion performs an ordinary use case, and these three are entries of
	// the catalogue that performs them. What that buys is the whole design - the permission check,
	// the validation, the event and the entry's own history are the ones a person's own write
	// would have produced, because it *is* a person's own write.
	suggestionCatalogue := &deferredCatalogue{}
	// The governed agents (M9): the store, and the catalogue a held act is performed through.
	agentStore := postgres.NewAgentRepository()
	agentCatalogue := &deferredCatalogue{}
	suggestionStore := postgres.NewSuggestionRepository(cursors)
	suggestionCases := suggestionservice.Cases{
		Suggestions: suggestionStore,
		Targets:     suggestionservice.EntryTargets{Catalogue: suggestionCatalogue},
		Authorizer:  authorizer, Catalogue: suggestionCatalogue, Audit: auditSink,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		// The words a template is drafted from, held for the job.
		Requests: suggestionStore, IDs: ids,
		// A proposed destination is answered while it is still in the shared set.
		Containers: containers,
		// An accepted value keeps its provenance beyond the suggestion (AI-2).
		Marks: agentStore,
	}

	// The cases the privacy use cases share.
	privacyCases := privacyservice.Cases{
		Requests: privacyStore, Workspaces: postgres.NewWorkspaceSettingsRepository(),
		Subjects: privacyStore, Kept: privacyStore, Jobs: jobs, Authorizer: authorizer, Audit: auditSink,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Text: forms,
		Owners: grants,
	}

	// The provider's shared dependencies.
	oauthWriter := identity.OauthWriter{
		Session:    sessionWriter,
		Clients:    postgres.NewOauthClientRepository(security.NewOauthClientSecretHasher(cfg.SecretKey)),
		Grants:     postgres.NewOauthGrantRepository(),
		Codes:      postgres.NewOauthCodeRepository(security.NewOauthCodeHasher(cfg.SecretKey)),
		Authorizer: authorizer, KnownScopes: catalogue.Scopes(),
		SessionScopes: catalogue.SessionScopes(),
		Text:          forms,
	}

	// The installation's own host, which the canonical host of every new workspace is derived
	// from. Parsed rather than trimmed: the parser knows what a scheme and a port are, and gate
	// PG-6 reads a trimmed prefix in this tree as an address written into the source.
	installationHost := ""
	if parsed, err := url.Parse(cfg.BaseURL); err == nil {
		installationHost = parsed.Hostname()
	}

	// A person is told when a way into their account changes (ADR-0078 §6): the password writer
	// and the provider writer queue it, where there is a mail server.
	wayInNotices := wayInNoticesFor(cfg, jobs)
	oidcWriter := identity.OidcWriter{
		Domains:   domains,
		Text:      forms,
		Session:   sessionWriter,
		Providers: postgres.NewIdentityProviderRepository(),
		// Which of the installation's providers this workspace took: a flow through one it did not
		// take, or one whose withdrawal has come, is refused at the start and at the return.
		Workspaces:  postgres.NewWorkspaceSettingsRepository(),
		Instance:    postgres.NewInstanceSettingRepository(),
		Flows:       postgres.NewOidcFlowRepository(security.NewOidcFlowHasher(cfg.SecretKey)),
		External:    postgres.NewExternalAccountRepository(),
		Accounts:    accounts,
		People:      quotaGuard,
		Relying:     relyingParty,
		RedirectURL: oidcRedirectURL,
		SAML:        serviceProvider,
		SAMLACSURL:  samlACSURL,
		// What a provider names for newcomers is given in the arrival's own transaction.
		Grants: grants,
		Groups: groups,
		WayIn:  wayInNotices,
	}

	// The AI provider's configuration. The third-country confirmation is the
	// installation's rather than the workspace's: it is the operator who signs the processing
	// agreement and owes the transfer impact assessment (ADR-0018 decision 7,
	// data-protection.md §6), so the flag is read here and a workspace administrator cannot set
	// it for them.
	aiProviderWriter := integrationservice.AiProviderWriter{
		Providers: postgres.NewAiProviderRepository(), Authorizer: authorizer,
		Encryptor: encryptor, Audit: auditSink, UnitOfWork: unitOfWork,
		Clock:                 clockadapter.System{},
		ThirdCountryConfirmed: cfg.AI.AllowThirdCountryTransfer,
	}

	// Which AI source answers a workspace (ADR-0072 §2): the installation's level, the
	// workspace's narrowing, the offered models and the workspace's choice, read in one
	// transaction by every reader of the rule - the source's own use cases, the resolver and the
	// own model's configuration.
	aiRules := integrationservice.AiRules{
		Instance: postgres.NewInstanceSettingRepository(), Workspaces: postgres.NewWorkspaceSettingsRepository(),
		Offered: postgres.NewOfferedAiRepository(), Choices: postgres.NewAiChoiceRepository(),
		Own: postgres.NewAiProviderRepository(), Consents: privacyStore, Plans: postgres.NewPlanRepository(),
	}
	// The own model's configuration asks the same rule: a source the installation does not allow
	// is not configured, and an own model below the minimum is refused naming it.
	aiProviderWriter.Rules = &aiRules
	// A change of the model behind search seeds its rebuild in the same transaction, with the
	// delay the entries' own writes use (ADR-0072 §6).
	embeddingSeeder := integrationservice.EmbeddingSeeder{
		Jobs: jobs, Delay: 30 * time.Second, Clock: clockadapter.System{},
	}
	aiProviderWriter.Reindex = embeddingSeeder
	// Whose content stays out of AI (data-protection.md §4.1): one exclusion every path that hands
	// content to a model reads in the transaction it reads the material in, over two reasons: a
	// restriction of processing (Art. 18) and an objection.
	keptOut := integrationservice.Exclusion{Sources: []integrationservice.KeptOutSource{
		// First: somebody both restricted and objecting is kept out as far as a restriction reaches.
		integrationservice.RestrictionSource{Restrictions: privacyStore},
		integrationservice.ObjectionSource{
			Rules: &aiRules, People: postgres.NewPrivateHubRepository(), Consents: privacyStore,
		},
	}}
	// The asking reads what the producer will read, with the same exclusion, so that nothing to
	// work with is refused at once rather than queued. Set here, before any descriptor copies the
	// cases below.
	suggestionCases.Material = suggestionservice.CatalogueSources{
		Catalogue: suggestionCatalogue, Profiles: profiles, Kept: keptOut,
		Served: catalogue.AutomationActions(), Permits: authorizer, Text: forms,
		Jumble: postgres.NewJumbleRepository(cursors),
	}
	// A person's own view of keeping their content out of AI, over the same rule every AI call
	// resolves (data-protection.md §4.1).
	aiObjectionReader := integrationservice.AiObjectionReader{
		Rules: &aiRules, People: postgres.NewPrivateHubRepository(), Consents: privacyStore,
		Notices: privacyStore, Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
	}
	aiSourceWriter := integrationservice.AiSourceWriter{
		Rules: aiRules, Authorizer: authorizer, Audit: auditSink, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, Reindex: embeddingSeeder,
		Spaces: postgres.NewEmbeddingRepository(), Embeddings: postgres.NewEmbeddingRepository(),
	}

	// The AI provider's resolver. A provider is per tenant (ai-first.md §2), so there is
	// no one adapter to wire: this answers "which provider does this workspace use" and produces
	// NoopAi for the three cases that are not "configured and consented".
	//
	// One breaker per endpoint rather than one for the installation, because a single breaker
	// would let one workspace's dead endpoint switch off everybody's suggestions - the
	// cross-tenant interference multi-tenancy.md §4 is about. The gauge is labelled with the
	// dependency and never with the endpoint, so the series stays bounded whatever tenants
	// configure (rule 10).
	aiPrompts, err := aiadapter.NewStore()
	if err != nil {
		return fmt.Errorf("the prompt store: %w", err)
	}
	aiBreakers := &aiadapter.BreakerPool{New: func(string) aiadapter.Breaker {
		return resilience.NewBreaker(resilience.BreakerConfig{
			Dependency: providerport.Dependency,
			OnStateChange: func(dependency string, state resilience.BreakerState) {
				metrics.CircuitBreakerState(context.Background(), dependency, state.Level())
			},
		})
	}}
	// What this process has learned about embedding models' widths, per endpoint and model, the
	// way the breakers are per endpoint: the embedding pass writes it, and the capability
	// report and the health probe read it without a call.
	// Three of the pass's hourly intervals: one missed pass does not clear a real degradation,
	// and a workspace that switched models stops being reported within the afternoon.
	aiWidths := &aiadapter.WidthPool{StaleAfter: 3 * time.Hour}
	aiResolver := aiadapter.Resolver{
		Providers: postgres.NewAiProviderRepository(), UnitOfWork: unitOfWork,
		Encryptor: encryptor, Client: outboundClient, Clock: clockadapter.System{},
		Meter: metrics, Breakers: aiBreakers, Widths: aiWidths,
		Sources: aiRules,
	}
	registry.Register(aiadapter.NewProbe(aiBreakers, aiWidths, workrepo.EmbeddingWidth, clockadapter.System{}))
	// The per-tenant budget ai-first.md §2 asks for, around the resolver rather than inside
	// it. It is a quota like every other row of multi-tenancy.md §4 - resolved from the
	// workspace's settings, reported on the same ratio metric, watched by the same alert - and a
	// workspace that has spent its day's budget gets a provider that refuses exactly as an absent
	// one does, which is why nothing downstream needed changing.
	//
	// Everything below takes the wrapped resolver, so there is no path to a provider that skips
	// the counter.
	budgetedAi := integrationservice.Budgeted{
		Providers: aiResolver, Budget: quotaGuard,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{},
	}
	// One search's words are embedded once across its requests (UC-AI-07).
	searchMemo := work.NewMeaningMemo(clockadapter.System{})
	// What asking a provider does when the job runs. It acts for the person who asked, so
	// the reads it performs go through the catalogue with their rights - which is the same
	// arrangement the acceptance has, and for the same reason.
	//
	// Through the scoped catalogue, because a job presents no credential: the token that
	// asked was checked when it asked, and by the time the job runs there is nothing left for the
	// scope bound to narrow - so each call is granted the scope its own use case declares, exactly
	// as a rule's run is. Without it every read the job makes is refused, which is the state this
	// was in until an end-to-end session waited a minute for a suggestion that was never coming.
	scopedSuggestions := suggestionservice.ScopedCatalogue{
		Catalogue: suggestionCatalogue, Scopes: useCaseScopes{catalogue: suggestionCatalogue},
	}
	produceSuggestion := suggestionservice.Produce{
		Providers: budgetedAi, Prompts: aiPrompts,
		Sources: suggestionservice.CatalogueSources{
			Catalogue: scopedSuggestions, Profiles: profiles, Kept: keptOut, Collections: containers,
			Served: catalogue.AutomationActions(), Permits: authorizer, Text: forms,
			Jumble: postgres.NewJumbleRepository(cursors),
		},
		Suggestions: suggestionStore, Requests: suggestionStore,
		// An applied answer is accepted through the use case, never around it.
		Catalogue: scopedSuggestions,
		// And a proposal is narrowed to what that use case can take: `suggest-fields` proposes
		// four fields and `ConvertJumbleEntry` declares one of them, so without this a jumble
		// suggestion was produced, stored, listed - and refused by every acceptance.
		Fields:     useCaseFields{catalogue: suggestionCatalogue},
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Text: forms,
		Conditions: celexpression.New(),
		// A proposal the workspace prepares about an arrival (UC-JUM-07 check 10): read as the
		// system for it, through the repositories, and counted against the day's cap.
		Arrivals: suggestionservice.ArrivalSources{
			Entries: postgres.NewJumbleRepository(cursors), Workspaces: postgres.NewWorkspaceSettingsRepository(),
			Collections: containers, Kept: keptOut,
		},
		Cap: quotaGuard,
	}

	// The sign-in rule, resolved once for every door of the password's life (ADR-0068 §2): the
	// installation's level, the plan's - which nothing writes yet - and the workspace's own. One
	// value rather than four copies of the same three reads, because a rule resolved slightly
	// differently in the sign-in path and in the check route is the drift the ADR exists to stop.
	signInPolicyResolver := identity.SignInPolicyResolver{
		Workspaces: postgres.NewWorkspaceSettingsRepository(),
		Instance:   postgres.NewInstanceSettingRepository(),
		UnitOfWork: unitOfWork,
	}

	workspaceWriter := identity.WorkspaceWriter{
		Workspaces: postgres.NewWorkspaceSettingsRepository(),
		People:     postgres.NewPrivateHubRepository(),
		// The hosts the workspace answers at, the main one first.
		Hosts: postgres.NewTenantHostRepository(),
		// The main address and who may change it, for the workspace's *Address* screen.
		Address: identity.WorkspaceAddressReader{
			Tenancy: cfg.Tenancy, InstallationHost: installationHost,
			Settings: postgres.NewInstanceSettingRepository(),
			Changes:  postgres.NewWorkspaceAddressRepository(), Owners: grants, Clock: clockadapter.System{},
			OwnDomains: postgres.NewOwnDomainRepository(),
		},
		// The workspace's structure, answered beside its sign-in rule.
		Structure: work.WorkspaceStructureAnswer{Resolver: structures, UnitOfWork: unitOfWork},
		Starter:   starter,
		// The ways in beside the password, so that the last one cannot be switched off.
		Providers:  postgres.NewIdentityProviderRepository(),
		Authorizer: authorizer,
		Audit:      auditSink,
		UnitOfWork: unitOfWork,
		Clock:      clockadapter.System{},
		Text:       forms,
		// The sign-in rule the workspace may tighten (ADR-0068 §2). The proof the one patch that
		// touches it demands is handed in once the rule is taught (stepUpVerifier, below).
		Resolver: signInPolicyResolver,
		// Who reads who asked for an operator's opening of the password and why (ADR-0078 §3).
		Permits: authorizer,
	}

	identityProviderWriter := identity.IdentityProviderWriter{
		Session:    sessionWriter,
		Providers:  postgres.NewIdentityProviderRepository(),
		Relying:    relyingParty,
		Authorizer: authorizer,
		// Which of the installation's providers this workspace took: the switch lives in
		// the workspace's settings, because the row is the installation's.
		Workspaces: postgres.NewWorkspaceSettingsRepository(),
		// The installation's lock on the ways in, which turns its invite-only rows on everywhere
		// (identity.md §18).
		Instance: postgres.NewInstanceSettingRepository(),
		// The one value every registration form at every provider asks for, and it is this
		// installation's own rather than anything a request carries.
		RedirectURL:     oidcRedirectURL,
		SAMLACSURL:      samlACSURL,
		SAMLMetadataURL: samlMetadataURL,
		// What a newcomer gets names a group of this workspace, checked at configuration.
		Groups: groups,
		Grants: grants,
		// Removing a provider tells each person it disconnects (ADR-0078 §6).
		External: postgres.NewExternalAccountRepository(),
		WayIn:    wayInNotices,
		// A change to a way in asks for a fresh proof, at both levels (ADR-0071's addendum, E2) -
		// handed in once the rule is taught (stepUpVerifier, below).
	}

	// The operator register and the installation's own settings (ADR-0070 §1, §2). Built here
	// because the register is also what bounds the control-plane scope at both of its ends - the
	// mint and the exercise - and both of those are wired above.
	operators := postgres.NewOperatorRepository()

	// HUBTASK_OPERATORS (UC-INS-02): applied below at start and again on the scheduler's ticks,
	// and read by the health report for the entries still waiting for their account.
	operatorsFromEnvironment := adminservice.OperatorsFromEnvironment{
		Entries: cfg.Operators, Operators: operators, Single: operators,
		Journal:    postgres.NewInstanceJournal(cursors),
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
	}
	// Who runs the installation, in the health report, read live for each report (UC-INS-03
	// check 4).
	registry.AddWarningSource(adminservice.RegisterWarnings{
		State: operators, Environment: operatorsFromEnvironment, UnitOfWork: unitOfWork,
	}.Warnings)
	// A provider's installation without an accessibility statement (UC-ID-18), read live too.
	registry.AddWarningSource(adminservice.AccessibilityWarnings{
		Tenancy: cfg.Tenancy, Settings: postgres.NewInstanceSettingRepository(), UnitOfWork: unitOfWork,
	}.Warnings)
	// A key the ring lacks while values still name it, by kind (UC-INS-16 check 3): the census
	// is taken in the background, at start and hourly, and served from the last one.
	keyHealth := &sealingservice.KeyHealth{
		Tenants: postgres.NewAdminTenantRepository(), Census: postgres.NewSealingRepository(),
		Encryptor: encryptor, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
	}
	keyHealth.Refresh(ctx)
	registry.AddWarningSource(keyHealth.Warnings)
	// Whether a single-tenant installation's workspaces back up anywhere (backup-restore.md §10),
	// counted per workspace in the background like the keys above.
	targetWarnings := &backupservice.TargetWarnings{
		Tenancy: cfg.Tenancy, Workspaces: postgres.NewAdminTenantRepository(), Targets: backupTargets,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{},
	}
	targetWarnings.Refresh(ctx)
	registry.AddWarningSource(targetWarnings.Warnings)
	// Whether the bucket lets the browser's upload through (deployment.md §6.1): asked in the
	// background, at start and every storage.CORSCheckEvery, and served from the last answer.
	if watch := bucketCORSWatch(cfg, mediaTransfers); watch != nil {
		watch.Start(ctx)
		registry.AddWarningSource(watch.Warnings)
	}
	// The client address, resolved once at the edge for every bucket and every session
	// (HUBTASK_TRUSTED_PROXIES); it warns when an ingress forwards addresses nobody trusts.
	proxyTrust := rest.NewProxyTrust(cfg.Request.TrustedProxies)
	registry.AddWarningSource(proxyTrust.Warnings)
	// Connections refused at the workspace's or the process's stream cap (HUBTASK_STREAM_PER_*).
	registry.AddWarningSource(streams.Warnings)
	// The volumes this process writes, before they fill: on a Compose host the database's volume
	// usually shares their filesystem, and nothing else warns there.
	mediaPath := ""
	if cfg.Storage.Kind != envport.StorageS3 {
		mediaPath = cfg.Storage.LocalPath
	}
	registry.AddWarningSource(healthadapter.NewDiskSpace(
		healthadapter.Volume{Name: "media", Path: mediaPath},
		healthadapter.Volume{Name: "backups", Path: cfg.Backup.LocalRoot},
	).Warnings)
	// A connection role row level security does not bind - superuser, BYPASSRLS, the tables'
	// owner, or a backfill's policy left behind - opens every workspace to every query.
	registry.AddWarningSource(postgres.RoleIsolation{UnitOfWork: unitOfWork}.Warnings)

	// The third door (ADR-0070 §5): a file, in one of two modes. The repository that *serves*
	// requests carries the mode, so a read reports where the values came from and a write refuses
	// while a file enforces them. The seeding write below uses the plain one deliberately — the
	// file is what is allowed to write while it enforces, and it is the only thing that is.
	instanceFileMode, err := instancefile.ParseMode(cfg.InstanceFileMode)
	if err != nil {
		return err
	}
	servingSettings := postgres.FromFile(cfg.InstanceFile, instanceFileMode == instancefile.ModeEnforce)
	// The installation's business calendars, which a workspace without a calendar of the same key
	// falls back to; a malformed one refuses the start rather than leaving a clock on no calendar.
	installationCalendars, err := readInstallationCalendars(cfg.InstanceFile)
	if err != nil {
		return err
	}

	instanceWriter := adminservice.InstanceWriter{
		Settings: servingSettings, Operators: operators,
		Tenancy:    cfg.Tenancy,
		Journal:    postgres.NewInstanceJournal(cursors),
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
	}

	// Plans, between the installation and its workspaces (multi-tenancy.md §4.2): the instance
	// writer for the register, the level and the journal, and the mode - plans are multi mode's.
	planWriter := adminservice.PlanWriter{
		Instance: instanceWriter, Plans: postgres.NewPlanRepository(), Tenancy: cfg.Tenancy,
	}
	// The installation's presets (UC-INS-18), beside the plans and kept like them.
	installationPresetWriter := adminservice.InstallationPresetWriter{
		Instance: instanceWriter, Presets: postgres.NewInstallationPresetRepository(),
		Profiles: postgres.NewCapabilityProfileRepository(), Tenancy: cfg.Tenancy, Text: textadapter.Forms{},
	}
	// One workspace, and the query a platform finds its workspaces with (multi-tenancy.md §4.3).
	tenantReader := adminservice.TenantReader{Writer: planWriter, Finder: postgres.NewTenantQueryRepository(cursors)}

	// The same writer over the *plain* repository, for the one caller allowed to write while a
	// file enforces: the file itself. Every other door meets `servingSettings` and its refusal.
	instanceFileWriter := adminservice.InstanceWriter{
		Settings: postgres.NewInstanceSettingRepository(), Operators: operators,
		Tenancy:    cfg.Tenancy,
		Journal:    postgres.NewInstanceJournal(cursors),
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
	}

	// The control plane's half of the provider store: the same writer, under the scope that
	// has no tenant, behind the scope and the operator register both.
	instanceProviderWriter := adminservice.InstanceProviderWriter{
		Instance:  instanceWriter,
		Providers: postgres.NewIdentityProviderRepository(),
		Configure: identityProviderWriter,
		// The workspaces whose people a removal tells, each in its own scope.
		Tenants: postgres.NewAdminTenantRepository(),
	}

	// The AI models the installation offers (ADR-0072 §1): the same scope and register, the
	// installation's own journal, and the third-country confirmation a workspace's own model is
	// held to as well.
	instanceAiWriter := adminservice.InstanceAiWriter{
		Instance: instanceWriter, Offered: postgres.NewOfferedAiRepository(),
		Encryptor: encryptor, ThirdCountryConfirmed: cfg.AI.AllowThirdCountryTransfer,
	}

	// The installation's own backup targets (multi-tenancy.md §5): the backup context's validation,
	// sealing and probe under the installation's scope and the operator's authorisation. The
	// step-up is handed in once the sign-in rule is taught (stepUpVerifier, below).
	instanceTargetWriter := adminservice.InstanceBackupTargetWriter{
		Instance: instanceWriter, Targets: backupTargets, Backup: backupWriter,
	}

	// The password over its lifetime (ADR-0068 §5): one writer behind four doors, so that the rule,
	// the history and the trail have one place each. The blocklist and the breach corpus are both
	// nil on a plain installation: the operator's file comes with the instance layer, and nothing
	// wires a corpus by default.
	//
	// Named for the rows rather than for the hasher: `passwords` above is the Argon2 verifier.
	passwordStore := postgres.NewPasswordRepository()
	passwordWriter := identity.PasswordWriter{
		Session:  sessionWriter,
		Resolver: signInPolicyResolver,
		Accounts: passwordStore, Histories: passwordStore,
		Pending: mfaStore,
		// ADR-0076 §4: a workspace left with no way in that works - whatever the cause -
		// signs in by password again, and the sign-in records it. Set here, in the literal, so that
		// every copy teachTheRule hands out below carries it.
		WaysIn: identity.WaysIn{
			Providers:  postgres.NewIdentityProviderRepository(),
			Workspaces: postgres.NewWorkspaceSettingsRepository(),
			Instance:   postgres.NewInstanceSettingRepository(),
			UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		},
		Text:       forms,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
		WayIn: wayInNotices,
	}
	// And the sign-in path learns the rule - with the two copies of it that open sessions of their
	// own, which is what `teachTheRule` is for.
	teachTheRule(&sessionWriter, &passwordWriter, &oidcWriter)
	// And the second factor's step learns to finish a provider link (ADR-0071's addendum, E2): a
	// LINK that met an armed factor connects the provider when the code is right. Assigned here for
	// the same reason as the rule - every value built from `sessionWriter` after this line carries it,
	// which is exactly CompleteSignIn below.
	sessionWriter.Connector = oidcWriter

	// Every step-up verifier is a copy of the session writer, so the ones the writers above hold are
	// taken here, after the rule: a verifier copied before it cannot ask whether the password is a way
	// in, and names PASSWORD as a proof in a workspace that switched the password off - a field the
	// step-up then refuses. Wiring_test.go keeps every verifier literal below this line.
	stepUpVerifier := identity.StepUpVerifier{Writer: sessionWriter}
	backupRestorer.StepUp = stepUpVerifier
	accessTokenWriter.StepUp = stepUpVerifier
	workspaceWriter.StepUp = stepUpVerifier
	identityProviderWriter.StepUp = stepUpVerifier

	// The SCIM door a directory provisions through (UC-ID-28), and the LDAP synchronisation that
	// acts through the same service as its service account (UC-ID-31): the group acts are the
	// catalogue's own, wired as they are there.
	directory := identity.Directory{
		Accounts: accounts, Names: accounts, Links: postgres.NewDirectoryRepository(), Groups: groups,
		Sessions: sessions, Owners: grants, Authorizer: authorizer, Audit: auditSink,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Domains: domains, Text: forms,
		Limit: quotaGuard,
		CreateGroup: identity.CreateGroup{
			Groups: groups, Accounts: accounts, Authorizer: authorizer, Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Text: forms,
		},
		UpdateGroup: identity.UpdateGroup{
			Groups: groups, Accounts: accounts, Grants: grants, Authorizer: authorizer, Revocations: revocations,
			Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, Text: forms,
			Owners: grants, StepUp: stepUpVerifier, Platform: platformEvents,
			Notices: customRoles,
		},
		DeleteGroup: identity.DeleteGroup{
			Groups: groups, Grants: grants, Authorizer: authorizer, Revocations: revocations, Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, Owners: grants,
			StepUp: stepUpVerifier, Platform: platformEvents,
			Notices: customRoles,
		},
	}
	ldapDirectories := identity.LdapDirectories{
		Store: postgres.NewLdapDirectoryRepository(), Reader: ldapadapter.Directory{Guard: outboundGuard},
		Encryptor: encryptor, Directory: directory, StepUp: stepUpVerifier,
		Jobs: jobs, Entitlements: postgres.NewPlanRepository(),
	}
	instanceProviderWriter.Configure = identityProviderWriter
	passwordWriter.StepUp = stepUpVerifier
	instanceTargetWriter.StepUp = stepUpVerifier
	// Passkeys (identity.md §23), built here for the verifiers' reason: the writer is a copy of the
	// session writer, and adding one asks the step-up whose methods the rule decides.
	passkeyWriter := identity.PasskeyWriter{
		Session: sessionWriter, Passkeys: postgres.NewPasskeyRepository(), Verifier: webauthn.Verifier{},
		Challenges: postgres.NewPasskeyChallengeRepository(security.NewPendingTokenHasher(cfg.SecretKey)),
		Workspaces: postgres.NewWorkspaceSettingsRepository(), Hosts: postgres.NewTenantHostRepository(),
		Installation: passkeyInstallationOf(cfg.BaseURL, cfg.Tenancy == envport.TenancyMulti),
		StepUp:       stepUpVerifier,
		WayIn:        wayInNotices,
	}
	// Signing in with a passkey alone (identity.md §23.4): the session writer's copy, taken here for
	// the rule it must know - a passkey's session is bounded by it as every session is.
	passkeySignInWriter := identity.PasskeySignInWriter{
		Session:  sessionWriter,
		SignIns:  postgres.NewPasskeySignInRepository(security.NewPendingTokenHasher(cfg.SecretKey)),
		Verifier: webauthn.Verifier{}, Party: passkeyWriter.Party(), Resolver: signInPolicyResolver,
	}
	// And a writer whose rule cannot say whether the password is open lets the password through at
	// every door it guards - a shape kept for tests that wire no rule. The server
	// refuses to start that way rather than run with it.
	if err := requirePasswordDoors(map[string]identity.SessionWriter{
		"the sign-in path":                  sessionWriter,
		"the reset's session writer":        passwordWriter.Session,
		"the provider's session writer":     oidcWriter.Session,
		"the step-up verifier":              stepUpVerifier.Writer,
		"the password's step-up":            verifierWriter(passwordWriter.StepUp),
		"the restore's step-up":             verifierWriter(backupRestorer.StepUp),
		"the access token's step-up":        verifierWriter(accessTokenWriter.StepUp),
		"the workspace's step-up":           verifierWriter(workspaceWriter.StepUp),
		"the identity provider's step-up":   verifierWriter(identityProviderWriter.StepUp),
		"the installation provider's step":  verifierWriter(instanceProviderWriter.Configure.StepUp),
		"the installation targets' step-up": verifierWriter(instanceTargetWriter.StepUp),
		"the passkeys' session writer":      passkeyWriter.Session,
		"the passkey sign-in's writer":      passkeySignInWriter.Session,
	}); err != nil {
		return err
	}

	// The check (ADR-0060): the same catalogue, compiler and authoriser the write uses,
	// the resolver for what a rule names, and the streak's own path to the author. One value,
	// because the job a deletion seeds runs the same check the route serves.
	ruleCheck := automationservice.CheckRules{
		Rules:       postgres.NewAutomationRuleRepository(cursors),
		References:  postgres.NewAutomationReferenceRepository(),
		CustomRoles: postgres.NewCustomRoleRepository(),
		// The trigger's calendar as the run reads it, so a calendar gone is a finding.
		Calendars: servicedeskservice.RuleCalendars{
			Calendars: servicedeskservice.WithInstallation{
				Calendars: postgres.NewServiceDeskRepository().Calendars(), Installation: installationCalendars,
			},
			HubCalendars: postgres.NewServiceDeskRepository().HubCalendars(),
		},
		Catalogue: ruleCatalogue, Conditions: celexpression.New(),
		Authorizer: authorizer, Audit: auditSink,
		Owners: notification.RecordRuleDisabled{
			Notifications: notifications, Accounts: accounts,
			Preferences: notificationPreferences, Jobs: jobs,
			Clock: clockadapter.System{}, IDs: ids, Signals: metrics,
		},
		Signals:    metrics,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{},
	}

	// An operator's opening of the password for one workspace (ADR-0078 §3). Built after the
	// rule is taught, so the verifier's copy of the session writer knows whether the password is a
	// way in at all when it names the methods a step-up may use.
	passwordOpeningWriter := adminservice.PasswordOpeningWriter{
		Instance: instanceWriter, Tenants: postgres.NewAdminTenantRepository(),
		Journal: postgres.NewInstanceJournal(cursors), Audit: auditSink,
		// The end seeded by the opening's own write, and the administrators told in the same
		// transaction - who they are is the role matrix's answer at that moment.
		Jobs: jobs,
		Notices: notification.RecordPasswordOpening{
			Memberships: postgres.NewMembershipRepository(), Jobs: jobs,
		},
		StepUp:     identity.StepUpVerifier{Writer: sessionWriter},
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Text: forms,
	}

	// Provisioning, and the seeding the first start's setup shares with it: one workspace however it
	// began (UC-INS-01).
	provisioning := adminservice.ProvisionTenant{
		Tenants: postgres.NewAdminTenantRepository(), Plans: postgres.NewPlanRepository(),
		Journal:  postgres.NewInstanceJournal(cursors),
		Accounts: accounts, Redemption: signInStore, Grants: grants,
		Containers: containers, Buckets: buckets, Labels: labels, Structure: structures,
		Notes:  postgres.NewPageRepository(),
		Events: outbox, Changes: changes, Audit: auditSink, Renderer: renderer,
		Domains: domains, Text: forms,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, HLC: hybrid,
		Entropy: clockadapter.CryptoRandom{}, Tenancy: cfg.Tenancy, WorkspaceHosts: cfg.WorkspaceHosts,
		// The one host the new workspace answers at. The installation's own host comes
		// from the configured base URL and never from a request.
		Hosts: postgres.NewTenantHostRepository(), InstallationHost: installationHost,
		Jobs: jobs, RetentionInterval: cfg.Retention.Interval,
		Platform: platformEvents,
		Instance: postgres.NewInstanceSettingRepository(),
		// The owner's invitation is mailed on exactly the condition every invitation is.
		MailsOwner: cfg.Mail.Configured(),
	}
	// The first start's codes, hashed under their own purpose label (security.md, T-24).
	setupCodes := postgres.NewSetupCodeRepository(security.NewSetupCodeHasher(cfg.SecretKey))

	// What a plan leaves out is refused on the registry, inside the observer (multi-tenancy.md §4.2).
	entitlementGate := adminservice.EntitlementGate{Plans: postgres.NewPlanRepository(), UnitOfWork: unitOfWork}
	// The installation's subscriptions for a purchase platform (UC-INS-14): the instance writer for
	// the register and the journal, the envelope for the secret, the step-up for a new address -
	// copied from the session writer once it has been taught the rule.
	platformWriter := adminservice.PlatformWriter{
		Instance: instanceWriter, Subscriptions: postgres.NewPlatformSubscriptionRepository(),
		Encryptor: encryptor, Entropy: clockadapter.CryptoRandom{},
		StepUp: identity.StepUpVerifier{Writer: sessionWriter}, Tenancy: cfg.Tenancy,
		// The operator register: a registered service account - the platform - runs its own
		// subscription without the step-up it cannot give, as its deletion request does.
		Register: postgres.NewOperatorRepository(),
		// An enforcing file that names subscriptions decides them, and the API's writes are refused;
		// one that names none leaves them to the API and the screen.
		Enforced: instanceFileMode == instancefile.ModeEnforce && fileNamesPlatformSubscriptions(cfg.InstanceFile),
	}
	// The settings catalogue's module switches (UC-INS-21): read by the gate that refuses an
	// operation of a module that is off, and by the two use cases that list and switch them.
	modules := settingservice.Modules{
		Settings: postgres.SettingRepository{}, Containers: containers, Authorizer: authorizer,
		Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
		// A switch of the goals at the workspace resynchronises its devices (offline-sync.md §8).
		Epochs: postgres.NewEpochRepository(),
		Hold:   postgres.NewConfigRepository(),
		// A switch reaches the other devices as a change record (offline-sync.md §3.1).
		Changes: changes, HLC: hybrid,
		Hubs: postgres.SettingRepository{},
		// Drafts leaves a hub only once no draft waits there.
		Drafts: postgres.NewPageDraftRepository(),
		// ModuleState.bundle reads the template that switched a product on from its applied record.
		Bundles: configservice.TakenTemplates{Store: postgres.NewConfigRepository()},
		// A collection leaves out Types and forms beside the desk unless a type reaches its portal.
		PortalTypes: servicedeskservice.PortalOffer{EntryTypes: entryTypes, Gate: entryGate},
	}
	// Live documents (F-8, offline-sync.md §13): the connections write them, and the use cases that
	// replace a page's or a board's text start one anew. Each kind names where its documents sit, as
	// its service is made below; a kind not registered answers not found.
	documentKinds := map[realtimedomain.Kind]realtimeservice.Locator{}
	liveDocuments := realtimeservice.Documents{
		Store: postgres.NewRealtimeRepository(), Kinds: documentKinds, Authorizer: authorizer,
		Modules: modules, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
	}
	// Data subject requests: the erasure that serves every storage location - the job's, and the
	// operator's re-run after a point-in-time recovery.
	privacyEraser := privacyservice.Eraser{
		Requests: privacyStore, Erasure: privacyStore, Pseudonyms: privacyStore,
		Holds: postgres.NewLifecycleRepository(), Kept: privacyStore, Subjects: privacyStore,
		Statuses: privacyStore, Removals: postgres.NewLifecycleRepository(), Objects: mediaStore,
		Audit:      auditSink,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		Embeddings:      postgres.NewEmbeddingRepository(),
		TombstoneWindow: cfg.Retention.TombstoneWindow, LastMember: lastMember,
		Owners: grants,
		// A case by address erases a requester without an account (accepted.md B).
		Addresses: postgres.RequesterRepository{IDs: ids},
		// And the intake's "From:" line on what was filed for them (third answers 2).
		IntakeLines: privacyservice.StripIntakeLines{
			Lines: postgres.RequesterRepository{IDs: ids}, Entries: ruleCatalogue,
			// A page's line too, from its draft and versions, its live document started anew (sixth answers 11).
			Pages: postgres.IntakePageRepository{}, Documents: liveDocuments,
		},
	}
	// A change of the workspace's name or look reaches the other devices as the same record
	// (ADR-0112).
	workspaceWriter.Announce = modules
	// The workspace's own name and logo (ADR-0112), under the workspace's permission and rule.
	workspaceBrander := identity.WorkspaceBrander{
		Writer: workspaceWriter, Branding: postgres.WorkspaceBrandingRepository{}, Objects: mediaObjects,
	}
	// The configuration document (F-6): read and written through the registry it is part of, so
	// every block it changes goes through the use case every other door reaches.
	configCatalogue := &deferredCatalogue{}
	configDesk := configservice.Desk{
		Catalogue: configCatalogue, Store: postgres.NewConfigRepository(), Samples: postgres.SampleEntryRepository{}, SampleMarks: postgres.SampleObjectRepository{},
		TemplatePages: postgres.TemplatePageRepository{}, GoalSets: postgres.GoalSetRepository{}, Drafts: postgres.ConfigDraftRepository{},
		Settings:   postgres.SettingRepository{},
		Authorizer: authorizer, Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
		// A Hubtask template's names in the applying account's language, else the workspace's
		// (user-experience.md §4, i18n-l10n.md §2).
		Words: renderer, Workspaces: postgres.NewWorkspaceSettingsRepository(),
		// A reworked shipped template waits for the release gate (data.md §7).
		Floor: schemaLedger,
	}
	// The first start keeps the configuration as it left it as a version (configuration.md §5).
	starterKept := starter
	starterKept.Baseline = configservice.StarterTemplates{Desk: configDesk}
	// The workspace's type registry (UC-FLW-01), shared by its four use cases.
	entryTypeRegistry := workflowservice.Registry{
		Types: entryTypes, Authorizer: authorizer, Changes: changes, Audit: auditSink,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, HLC: hybrid, Text: forms,
		Hubs: containers, Visibility: authorizer, Levels: postgres.NewLevelRepository(),
	}
	// The workspace's levels (UC-WRK-47), shared by their use cases.
	levelRegistry := levelservice.Registry{
		Levels: postgres.NewLevelRepository(), Authorizer: authorizer, Visibility: authorizer, Hubs: containers,
		Changes: changes, Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
		HLC: hybrid, Text: forms, Floor: schemaLedger, GateMigration: levelsMigration, Options: modules,
		Settings: postgres.SettingRepository{},
	}
	// A structure write's ladder: Own levels and the release gate, as for the levels themselves.
	ladderGate := work.LadderGate{Options: modules, Floor: schemaLedger, GateMigration: levelsMigration}
	// The workflows' designer, publish and scheme (UC-FLW-02, UC-FLW-04 check 5, UC-FLW-05).
	workflowDesk := workflowservice.Desk{
		Workflows: workflows, Containers: containers, Items: items,
		Mover: work.StatusMover{Workflows: workflows, Activity: journal, Changes: changes, HLC: hybrid, Boards: boards},
		Gate:  workflowGate, Compiler: celexpression.New(), Authorizer: authorizer, Changes: changes,
		Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, HLC: hybrid, Text: forms,
		Roles: customRoles.Store, Groups: groups, Visibility: authorizer,
		Boards: work.SchemeBoards{Columns: bucketWriter, Types: entryTypes}, Options: modules,
	}
	linkTypeRegistry := work.LinkTypeRegistry{
		Types: postgres.NewLinkTypeRepository(), Authorizer: authorizer, Audit: auditSink,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Text: forms,
		Changes: changes, HLC: hybrid,
	}
	linking := work.Linking{
		Items: items, Containers: containers, Types: linkTypeRegistry.Types, Links: entryLinks,
		References: entryLinks, Views: savedViews, Pages: postgres.NewPageRepository(), Boards: postgres.NewWhiteboardRepository(),
		Cis: postgres.NewCmdbRepository(), Goals: postgres.NewGoalRepository(), Groups: postgres.NewSnapshotRepository(),
		Workflow: workflowGate, Authorizer: authorizer, Reader: authorizer,
		Permits: authorizer, Events: outbox, Audit: auditSink, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, Changes: changes, HLC: hybrid, Activity: journal,
		PageReaders: postgres.NewPageRepository(),
	}
	// The Knowledge context's pages (M3): a hub's notes, judged at the hub.
	// A verified page's review clock (UC-DOC-12 check 4): a durable timer, its firing told to the
	// page's owner by the timer pass below.
	reviewClocks := calendarservice.Clocks{
		Timers: postgres.NewTimerRepository(), Jobs: jobs, Clock: clockadapter.System{}, IDs: ids,
	}
	// A personal space is a private hub made through CreateContainer in the registry (UC-DOC-07),
	// so it is made, announced and owned as any hub is.
	personalHubs := &deferredCatalogue{}
	pageSpace := knowledgeservice.Space{
		Pages: postgres.NewPageRepository(), Containers: containers, Entries: entryLinks,
		Authorizer: authorizer, Reader: authorizer, Audit: auditSink, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, Text: forms, Reviews: reviewClocks, Changes: changes, HLC: hybrid,
		PersonalHubs: privateHubMaker{catalogue: personalHubs}, Words: renderer,
		Workspaces: postgres.NewWorkspaceSettingsRepository(),
		// A page's public link, where the workspace allows it (UC-DOC-08).
		Public: knowledgeservice.PublicLinking{
			Links:    postgres.NewPagePublicLinkRepository(security.NewPageLinkHasher(cfg.SecretKey)),
			Settings: postgres.SettingRepository{}, Entropy: clockadapter.CryptoRandom{},
			Accounts: accounts, Modules: modules,
		},
		// A page published to a service's portal (UC-DOC-13).
		Articles: postgres.NewPageArticleRepository(),
		Variants: postgres.PageLanguageVariantRepository{},
		// A template's page keeps its mark where it moves (configuration.md §6).
		Marks: postgres.TemplatePageRepository{},
		// A portal reads a variant only where the page's hub uses Translations.
		Options: modules,
		// A page's pictures and files (UC-DOC-14).
		Media: mediaObjects,
		// A space's drafts until they are published (UC-DOC-15).
		Drafting: knowledgeservice.Drafting{Drafts: postgres.NewPageDraftRepository(), Settings: postgres.SettingRepository{}},
		// An image library a cover may take a picture from, where the workspace chooses one
		// (UC-DOC-16 check 5): through the guarded client, with room for a cover-sized picture.
		Covers: knowledgeservice.CoverLibrary{
			Library:  coverimagesadapter.NewOpenLibrary(coverImagesClient(cfg.Outbound), cfg.Outbound.CoverImagesURL, cfg.Outbound.Timeout),
			Settings: postgres.SettingRepository{},
		},
		// A hub's posts, a scheduled one published by its timer (UC-DOC-17, UC-DOC-18).
		Posting: knowledgeservice.Posting{
			Posts: postgres.NewPostRepository(), Timers: reviewClocks,
			Notify: notification.RecordPost{
				Notifications: notifications, Accounts: accounts, Preferences: notificationPreferences,
				Jobs: jobs, Clock: clockadapter.System{}, IDs: ids, Signals: metrics,
			},
		},
	}
	// Office files of a board's or a page's own (specification §7.1, UC-CNV-08 check 2, UC-DOC-14
	// check 5).
	officeCopies := mediaservice.CopyFiles{
		Objects: mediaObjects, Store: mediaStore, Quota: quotaGuard, Jobs: jobs,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
	}
	pageSpace.Copier = officeCopies
	pageSpace.Live = liveDocuments
	// The whiteboard module's boards (M4): a hub's boards, judged at the hub as its pages are.
	boardStudio := whiteboardservice.Studio{
		Boards: postgres.NewWhiteboardRepository(), Contents: postgres.NewWhiteboardRepository(),
		Containers: containers, Authorizer: authorizer,
		Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Text: forms,
		Texts: pageSpace.Pages, Entries: entryLinks, Reader: authorizer, Media: mediaObjects,
		Changes: changes, HLC: hybrid, Sizer: postgres.WhiteboardSceneSizer{},
		Templates: postgres.NewWhiteboardTemplateRepository(cursors),
		// A template, and a board made from one, keeps office files of its own (specification §7.1).
		Copier: officeCopies,
		// The people a comment names who read the board are told (UC-CNV-09).
		People: authorizer,
		// A copy's target hub, which the gate does not read from the input, is judged here.
		Products: modules,
		// Whom a move to another hub's preview asks whether they read the board there.
		Reaching: postgres.NewPostRepository(),
		Live:     liveDocuments,
		Mentions: notification.RecordWhiteboardMention{
			Notifications: notifications, Accounts: accounts, Preferences: notificationPreferences,
			Jobs: jobs, IDs: ids, Signals: metrics,
		},
	}
	// The boards stand among the pages in one content tree (UC-CNV-10).
	pageSpace.Boards = whiteboardservice.PageSide{Studio: boardStudio}
	documentKinds[knowledgedomain.DocumentKind] = knowledgeservice.Locator{Space: pageSpace}
	documentKinds[whiteboarddomain.DocumentKind] = whiteboardservice.Locator{Studio: boardStudio}
	documentKinds[domainwork.PresenceKind] = work.PresenceLocator{Items: items, Containers: containers}
	// A workspace's own templates (UC-CNV-12), removed as an entry template is (data-retention.md §4).
	boardTemplates := whiteboardservice.Templates{
		Studio: boardStudio, Holds: lifecycleStore, Removals: lifecycleStore,
		TombstoneWindow: cfg.Retention.TombstoneWindow,
	}
	// The service desk's calendars and SLA policies (M5); the clocks run on the durable timers.
	// Every approval, SLA record and rating written reaches the change log through its store, so
	// that a device reads them while the server is away (offline-sync.md §3.1).
	serviceDeskStore := postgres.NewServiceDeskRepository()
	deskAnnouncer := servicedeskservice.Announcer{Changes: changes, HLC: hybrid, Items: items}
	slaRecords := deskAnnouncer.Records(serviceDeskStore.Records())
	deskApprovals := deskAnnouncer.Approvals(serviceDeskStore.Approvals())
	serviceDesk := servicedeskservice.Desk{
		Calendars: serviceDeskStore.Calendars(), Offered: installationCalendars, Policies: serviceDeskStore.Policies(),
		Records: slaRecords, Replies: serviceDeskStore.Replies(),
		OLAs: serviceDeskStore.Records(), Groups: servicedeskservice.HeldGroups{Groups: groups},
		Ratings:       deskAnnouncer.Ratings(serviceDeskStore.Ratings()),
		Organisations: serviceDeskStore.Organisations(),
		HubCalendars:  serviceDeskStore.HubCalendars(), Containers: containers, Authorizer: authorizer, Audit: auditSink,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Text: forms, Visibility: authorizer, Domains: domains,
		Rules:   automationservice.RulesNaming{Rules: postgres.NewAutomationRuleRepository(cursors)},
		Options: modules,
	}
	// The requester portal (UC-SVC-05): it raises and answers through the entry use cases in the
	// registry, on the PORTAL door.
	portalEntries := &deferredCatalogue{}
	publicFormLinks := postgres.NewPublicFormRepository(security.NewPublicFormHasher(cfg.SecretKey))
	requestPortal := servicedeskservice.Portal{
		Entries: portalEntries, Items: items, Containers: containers, Comments: postgres.NewCommentRepository(cursors),
		EntryTypes: entryTypes, Fields: customFields, Gate: entryGate, Desk: serviceDesk, Accounts: accounts,
		Logos: postgres.DeskLogoRepository{}, Links: entryLinks, Permits: authorizer, Forms: publicFormLinks,
		Workflow: workflowGate, Paces: serviceDeskStore.Paces(), Options: modules,
	}
	// A collection's public form (UC-SVC-13): requests raised without signing in, filed as the
	// link's maker; the proof of work is signed under its own purpose label.
	publicForms := servicedeskservice.PublicForms{
		Portal:   requestPortal,
		Links:    publicFormLinks,
		Settings: postgres.SettingRepository{}, Entropy: clockadapter.CryptoRandom{},
		Accounts: accounts, Modules: modules, Permits: authorizer,
		Requesters: postgres.RequesterRepository{IDs: ids},
		Signer:     security.NewPublicFormChallengeSigner(cfg.SecretKey),
		Spent:      postgres.PublicFormChallengeRepository{},
		History:    postgres.RequesterRepository{IDs: ids},
	}
	// The satisfaction question by mail for a requester without an account (UC-SVC-07 check 6):
	// links mailed on resolution, answered without signing in.
	satisfactionLinks := postgres.NewSatisfactionLinkRepository(security.NewSatisfactionLinkHasher(cfg.SecretKey))
	// Approvals (UC-SVC-08 to 10): a step waiting for people's yes; the decision takes the step
	// through TakeStep in the registry. A level's people are told by mail and reminded by its
	// durable timers, which the timer pass below hands to ApprovalElapsed.
	approvalSteps := &deferredCatalogue{}
	approvalMail := notification.RecordApproval{
		Notifications: notifications, Accounts: accounts, Preferences: notificationPreferences,
		Jobs: jobs, Clock: clockadapter.System{}, IDs: ids, Signals: metrics,
	}
	// Beside the mail, a person who linked a chat account is posted a card there (UC-SVC-09 check 6).
	chatLinks := postgres.ChatLinkRepository{}
	approvalNotice := servicedeskservice.Notifiers{approvalMail, chatbotservice.ApprovalCards{Links: chatLinks, Jobs: jobs}}
	stepApprovals := servicedeskservice.Approvals{
		Store: deskApprovals, Items: items, Containers: containers, Groups: groups,
		Roles: authorizer, Steps: approvalSteps, Desk: serviceDesk, Timers: reviewClocks, Notify: approvalNotice,
		Workflows: workflows,
	}
	// The planning module (M2): a plan is a hub or a collection, read for whoever may see its
	// entries; an accepted move goes through UpdateWorkItem in the registry.
	planMoves := &deferredCatalogue{}
	planningStore := postgres.NewPlanningRepository()
	// `expand=estimate` (#s6): an entry's estimate where its hub uses Estimates.
	partsReading.Estimates = work.EstimateReading{Estimates: planningStore.Sprints(), Options: modules, Containers: containers, UnitOfWork: unitOfWork}
	planner := planningservice.Planner{
		Plans: planningStore, Baselines: planningStore.Baselines(), Sprints: planningStore.Sprints(), Releases: planningStore.Releases(), Settings: postgres.SettingRepository{}, Items: items, Containers: containers, Options: modules,
		LinkTypes: linkTypeRegistry.Types, Links: entryLinks, References: entryLinks, Workflows: workflows,
		Calendars: servicedeskservice.WithInstallation{Calendars: serviceDeskStore.Calendars(), Installation: installationCalendars},
		Templates: configservice.TakenTemplates{Store: postgres.NewConfigRepository()},
		Catalogue: planMoves, Authorizer: authorizer, Reader: authorizer, Boards: boards, Heads: partsReading,
		Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Text: forms,
		Changes: changes, HLC: hybrid,
		Exceptions: notification.RecordPlanException{
			Notifications: notifications, Accounts: accounts, Preferences: notificationPreferences,
			Jobs: jobs, IDs: ids, Signals: metrics,
		},
	}
	// The time module (M7): a person's records, timer and weeks, judged by who approves time where
	// the entries lie.
	keeper := timeservice.Keeper{
		Store: postgres.NewTimeRepository(), Resources: postgres.NewTimeResourceRepository(),
		Roles:     authorizer,
		Calendars: servicedeskservice.WithInstallation{Calendars: serviceDeskStore.Calendars(), Installation: installationCalendars},
		Items:     items, Containers: containers, References: entryLinks,
		Plans: planningStore, Estimates: planningStore.Sprints(), Authorizer: authorizer, Reader: authorizer,
		Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
		Changes: changes, HLC: hybrid,
		// The installation and the plan decide the time policy above the workspace's row.
		Settings: postgres.SettingRepository{},
	}
	// The query's keys only a use case answers (UC-WRK-43): the group words with the asker's right
	// to read groups, time.logged by the time module's reach, plan.critical by the scheduler.
	queryGroups := identity.GroupPeople{Members: authorizer, Groups: postgres.GroupPeopleRepository{}, UnitOfWork: unitOfWork}
	queryTime := timeservice.TimeReach{Keeper: keeper, Modules: modules}
	queryCritical := planningservice.CriticalEntries{Planner: planner}
	queryLevels := postgres.NewLevelRepository()
	queryGoalPlaces := postgres.NewGoalRepository()
	// due_bucket's week ends by the hub's SLA calendar, else the workspace's.
	queryWeeks := servicedeskservice.WeekCalendars{
		Policies: serviceDeskStore.Policies(), Calendars: serviceDeskStore.Calendars(),
		HubCalendars: serviceDeskStore.HubCalendars(),
	}
	// A drop on a group hands its write to the entry's own operation in the registry (D-15).
	groupDrops := &deferredCatalogue{}
	// The goals and insight module (M8): every number it shows is POST /items:aggregate's or a
	// saved view's summary, run as the reader.
	goalSummaries := work.AggregateItems{
		Query: work.QueryItems{
			Groups: queryGroups, Time: queryTime, Critical: queryCritical, Levels: queryLevels, Weeks: queryWeeks,
			Collections: containers, Reader: authorizer, Parts: partsReading, GoalPlaces: queryGoalPlaces, GoalsInUse: modules,
			Gate:  entryGate,
			Items: items, Containers: containers, Fields: customFields,
			Authorizer: authorizer, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		},
		Aggregates: items, Collections: containers, Reader: authorizer,
		Shared: postgres.NewMembershipRepository(), Workflows: workflows, Time: timeservice.TimeReach{Keeper: keeper, Modules: modules},
		Pages: knowledgeservice.PageReach{Space: pageSpace},
	}
	moduleGate := settingservice.ModuleGate{Modules: modules, Items: items, Objects: moduleObjects(items), Trashed: trashedObjects()}
	steward := goalservice.Steward{
		Store: postgres.NewGoalRepository(), References: entryLinks, Containers: containers, Workflows: workflows,
		Summaries: goalSummaries.Descriptor().Handler,
		Items:     goalSummaries.Query.Descriptor().Handler,
		ViewSummaries: work.AggregateView{
			Views: savedViews, Containers: containers, Permits: authorizer, UnitOfWork: unitOfWork,
			Aggregate: goalSummaries,
		}.Descriptor().Handler,
		Budgets:    portfolioBudgets(moduleGate, timeservice.ReadBudget{Keeper: keeper}.Descriptor()),
		Schedules:  planningservice.ReadPlanSchedule{Planner: planner}.Descriptor().Handler,
		Heads:      partsReading,
		Authorizer: authorizer, Reader: authorizer, Audit: auditSink, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, Text: forms, Jobs: jobs, Changes: changes, HLC: hybrid,
		// A dashboard shared with groups reaches their members only.
		Groups: postgres.NewSnapshotRepository(),
		// A portfolio roadmap's public link (UC-GOL-03 check 15), a page link's way.
		Products: modules,
		Public: goalservice.RoadmapLinking{
			Links:    postgres.NewPortfolioPublicLinkRepository(security.NewRoadmapLinkHasher(cfg.SecretKey)),
			Settings: postgres.SettingRepository{}, Entropy: clockadapter.CryptoRandom{},
			Accounts: accounts, Modules: modules,
		},
	}
	// The assets and configuration module (M6): a hub's CIs, judged at the hub; every write of a CI
	// goes through the inventory's reconciliation.
	inventory := cmdbservice.Inventory{
		Store: postgres.NewCmdbRepository(), Containers: containers, Authorizer: authorizer, Audit: auditSink,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Changes: changes, HLC: hybrid,
		Assurance: postgres.NewCmdbAssuranceRepository(),
		// An object's files and the reader that judges another object's upload (UC-AST-01).
		Files: mediaObjects, Reader: authorizer,
		// Each object's own history, written with every write of it (UC-AST-01).
		History: postgres.NewCmdbHistoryRepository(cursors),
		// A round's owners reminded by a writer (UC-AST-10).
		Notify: notification.RecordAttestation{
			Notifications: notifications, Accounts: accounts, Preferences: notificationPreferences,
			Jobs: jobs, Clock: clockadapter.System{}, IDs: ids, Signals: metrics,
		},
	}
	// An entry's affected CIs read the entries and who may see them (UC-AST-09).
	affecting := cmdbservice.Affecting{Inventory: inventory, Pointers: cmdbservice.Pointers{Entries: entryLinks, Reader: authorizer}, Workflows: workflows}
	// Its connectors (research itsm-cmdb-ai §6.3): every pull through the guarded client and the
	// inventory's reconciliation, a breaker per connector; an alert's entry through the registry.
	alertEntries := &deferredCatalogue{}
	// Whoever can fix a connection that stopped, told once it does (a connector switched off, a
	// calendar push refused for good).
	connectionNotices := notification.ConnectionNotices{
		Notifications: notifications, Accounts: accounts, Memberships: postgres.NewMembershipRepository(),
		Preferences: notificationPreferences, Jobs: jobs, Clock: clockadapter.System{}, IDs: ids,
	}
	connectors := cmdbservice.Connectors{
		Inventory: inventory, Store: postgres.NewCmdbConnectorRepository(), Options: modules,
		Pullers: connectoradapter.Pullers{
			Client: outboundClient.WithTracer(tracing.Tracer("connector")),
			Breakers: &connectoradapter.BreakerPool{New: func(string) connectoradapter.Breaker {
				return resilience.NewBreaker(resilience.BreakerConfig{
					Dependency: "connector",
					OnStateChange: func(dependency string, state resilience.BreakerState) {
						metrics.CircuitBreakerState(context.Background(), dependency, state.Level())
					},
				})
			}},
		},
		Encryptor: encryptor, Entropy: clockadapter.CryptoRandom{}, Jobs: jobs, Entries: alertEntries,
		SwitchedOff: connectionNotices,
	}
	// The code on an entry (UC-INT-13): a forge's hooks, their secrets derived from the
	// installation key, an entry's key resolved as the mail intake resolves it.
	codeForge := forgeservice.Forge{
		Store: postgres.NewCodeForgeRepository(), Containers: containers, Keys: mailIntake, Entries: entryLinks,
		Secrets: security.NewCodeHookSecrets(cfg.SecretKey), Authorizer: authorizer, Audit: auditSink,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Entropy: clockadapter.CryptoRandom{},
		Changes: changes, HLC: hybrid, SwitchedOff: connectionNotices,
	}
	// An entry's files in a store (UC-INT-14): kept by address, never fetched.
	entryFiles := filelinkservice.Files{
		Store: postgres.NewFileLinkRepository(), Entries: entryLinks, Authorizer: authorizer, Audit: auditSink,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Changes: changes, HLC: hybrid,
	}
	// A calendar feed written into its owner's calendar at Microsoft 365 or Google (UC-INT-16):
	// the mailboxes' apps with a consent for the calendar's events alone, Graph and the Calendar
	// API through the guarded client, the feed read as its owner by the .ics route's own reader.
	calendarPushes := calendarpushservice.Pushes{
		Store: postgres.NewCalendarPushRepository(), Feeds: calendarFeeds,
		Rows: pushedFeedRows{read: work.ReadCalendarFeed{
			Feeds: calendarFeeds, Accounts: accounts,
			Export: work.ExportView{
				Views: savedViews, Containers: containers, Permits: authorizer,
				Query: work.QueryItems{
					Groups: queryGroups, Time: queryTime, Critical: queryCritical, Levels: queryLevels, Weeks: queryWeeks,
					Collections: containers, Reader: authorizer, Parts: partsReading, GoalPlaces: queryGoalPlaces, GoalsInUse: modules,
					Gate:  entryGate,
					Items: items, ItemLabels: itemLabels, Containers: containers, Fields: customFields,
					Authorizer: authorizer, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
				},
				ItemLabels: itemLabels, Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
			},
			UnitOfWork: unitOfWork,
		}},
		Calendar: calendarpushadapter.Calendar{Client: outboundClient}, Authorizer: mailboxadapter.OAuth{Client: outboundClient},
		Encryptor: encryptor, Entropy: clockadapter.CryptoRandom{}, Apps: calendarPushApps(cfg.Mail.OAuth),
		RedirectURL: strings.TrimSuffix(cfg.BaseURL, "/") + "/profile/calendars",
		Addresses:   workspaceAddress(cfg), Jobs: jobs, Audit: auditSink, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, Stopped: connectionNotices,
	}
	// A hub's chat bot: a Matrix bot reads its room through the guarded client every minute
	// (UC-INT-18), a Slack, Teams or Mattermost app posts to its intake (UC-INT-19); either runs the
	// entry use cases as whoever seated it, through the catalogue set below.
	botEntries := &deferredCatalogue{}
	// What another product's dashboard and search box show (UC-INT-20): the searches of the
	// registry run as the reader, through the catalogue set below.
	glanceSearches := &deferredCatalogue{}
	searchNames := postgres.NewSearchNamesRepository()
	// Entries and tickets share one entry search per search; a ticket is an entry of a collection that acts as a desk.
	searchEntries := searchservice.Entries{
		Invoker: glanceSearches, Containers: containers, UnitOfWork: unitOfWork,
		Keys:  work.ByKey{Reader: authorizer, Names: searchNames, UnitOfWork: unitOfWork},
		Desks: servicedeskservice.DeskCollections{EntryTypes: entryTypes, Gate: entryGate},
	}
	searchTickets := searchEntries
	searchTickets.Tickets = true
	// A person's stars are read as the person through the catalogue set below (UC-WRK-37).
	starReads := &deferredCatalogue{}
	starService := identity.Stars{
		Stars: postgres.NewStarRepository(), Accounts: accounts, Reader: starReads, Authorizer: authorizer,
		Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
	}
	glance := glanceservice.Glance{
		Invoker: glanceSearches, Addresses: workspaceAddress(cfg), Containers: containers, UnitOfWork: unitOfWork,
	}
	chatBots := chatbotservice.Bots{
		Store: postgres.NewChatBotRepository(), Links: chatLinks, Entropy: clockadapter.CryptoRandom{}, Containers: containers, Entries: entryLinks,
		Room: chatbotadapter.Matrix{Client: outboundClient}, Invoker: botEntries, Texts: renderer,
		Platforms: map[integrationmodel.DeliveryFormat]chatbotport.Platform{
			integrationmodel.FormatSlack: chatbotadapter.Slack{Client: outboundClient},
			integrationmodel.FormatTeams: chatbotadapter.NewTeams(outboundClient), integrationmodel.FormatMattermost: chatbotadapter.Mattermost{Client: outboundClient},
		},
		Addresses: workspaceAddress(cfg), Encryptor: encryptor, Authorizer: authorizer, Jobs: jobs,
		Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
	}
	// A person's own file store for *Link a file* (UC-INT-17): a Nextcloud by its login flow, needing
	// no app; Microsoft by the mailboxes' app with a consent to read files alone.
	fileStores := filestoreservice.Connections{
		Store: postgres.NewFileStoreConnectionRepository(), Files: filestoreadapter.Store{Client: outboundClient},
		Authorizer: mailboxadapter.OAuth{Client: outboundClient}, Encryptor: encryptor, Entropy: clockadapter.CryptoRandom{},
		Apps: fileStoreApps(cfg.Mail.OAuth), RedirectURL: strings.TrimSuffix(cfg.BaseURL, "/") + "/profile/files",
		Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
	}
	// The agents' desk; Sources is ReadAiSource's own use case, run as the registering person.
	agentDesk := agentservice.Desk{
		Store: agentStore, Catalogue: agentCatalogue, Authorizer: authorizer,
		Sources: integrationservice.ReadAiSource{Writer: aiSourceWriter}.Descriptor().Handler,
		Audit:   auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Text: forms,
		Queue: jobs, Changes: changes, HLC: hybrid, Settings: postgres.SettingRepository{},
		// Every act approved is read where the act's input places it, as the module gate reads it.
		Products: moduleGate,
		// An act run with its owner told tells them, once an hour (NOTIFY).
		Notices: notification.RecordAgentNotice{
			Notifications: notifications, Accounts: accounts, Preferences: notificationPreferences,
			Jobs: jobs, IDs: ids, Signals: metrics,
		},
	}
	createContainer := work.CreateContainer{
		Containers:  containers,
		Authorizer:  authorizer,
		OwnHubs:     authorizer,
		PrivateHubs: signInPolicyResolver,
		Grants:      grants,
		Events:      outbox,
		Changes:     changes,
		Audit:       auditSink,
		UnitOfWork:  unitOfWork,
		Clock:       clockadapter.System{},
		IDs:         ids,
		HLC:         hybrid,
		Text:        forms,
		Structure:   structures,
		Buckets:     buckets,
		Workspaces:  postgres.NewWorkspaceSettingsRepository(),
		Renderer:    renderer,
		Workflow:    workflowGate,
		Statuses:    boards.Statuses,
	}
	// A change of a workspace's address (multi-tenancy.md §3.1): the lockout read through the
	// session writer, the proof by password or provider only, an owner's cooldown from the last change.
	changeAddress := adminservice.ChangeTenantAddress{
		Instance: instanceWriter, Tenants: postgres.NewAdminTenantRepository(),
		Addresses: postgres.NewWorkspaceAddressRepository(),
		Audience:  postgres.NewWorkspaceAddressRepository(),
		Notices: notification.RecordAddressChange{
			Jobs: jobs, Notices: postgres.NewWorkspaceAddressRepository(),
		},
		Owners: grants, Ways: identity.LastingWays{Writer: sessionWriter},
		Journal: postgres.NewInstanceJournal(cursors), Audit: auditSink,
		StepUp:     identity.StepUpVerifier{Writer: sessionWriter},
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
		Entropy: clockadapter.CryptoRandom{}, Domains: domains,
		Tenancy: cfg.Tenancy, WorkspaceHosts: cfg.WorkspaceHosts,
		InstallationHost: installationHost, Settings: postgres.NewInstanceSettingRepository(),
		Changes: postgres.NewWorkspaceAddressRepository(),
	}
	// A workspace's own domain (UC-INS-15): the owner's set-up, the operator's list and block.
	// The entry update, beside the board's drop that moves a column through it (UC-WRK-05).
	updateWorkItem := work.UpdateWorkItem{
		Boards:     boards,
		Completion: completion,
		Gate:       entryGate,
		Flow:       flowGate,
		Items:      items,
		Buckets:    buckets,
		Containers: containers,
		Profiles:   profiles,
		Authorizer: authorizer,
		Events:     outbox,
		Changes:    changes,
		Audit:      auditSink,
		Activity:   journal,
		UnitOfWork: unitOfWork,
		Clock:      clockadapter.System{},
		IDs:        ids,
		HLC:        hybrid,
		DueDates:   dueDateWriter,
		Text:       forms,
		Structure:  structures,
	}

	ownDomains := adminservice.OwnDomains{
		Instance: instanceWriter, Domains: postgres.NewOwnDomainRepository(),
		Doors: postgres.NewOwnDomainRepository(), Owners: grants,
		Settings: postgres.NewInstanceSettingRepository(), Tenants: postgres.NewAdminTenantRepository(),
		Journal: postgres.NewInstanceJournal(cursors), Audit: auditSink,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
		Entropy: clockadapter.CryptoRandom{}, Encoder: domains, Registry: textadapter.Registry{},
		Tenancy: cfg.Tenancy, InstallationHost: installationHost,
	}
	// The own domain as the main address and back (UC-INS-15 checks 6 and 8): the change of
	// address's lockout rule, proof, audience and notices.
	mainAddress := adminservice.MainAddress{OwnDomains: ownDomains, Change: changeAddress, Authorizer: authorizer}
	// The WOPI host (UC-MED-06, ADR-0104): a document server reaches a file at the installation's
	// address, server to server, with a token that names the workspace.
	mediaRead := mediaservice.GetMedia{
		Objects: mediaObjects, Containers: containers, Transfers: mediaTransfers,
		Reader: authorizer, Members: authorizer, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		Pages: knowledgeservice.PageMediaReach{Space: pageSpace}, CiFiles: mediaObjects,
	}
	// The document server the administration entered may sit on a private network where the
	// installation allows it (security.md §10): its calls, and only its, go through a client
	// opened for that one host.
	officeServer := documentserver.Server{Client: outboundClient}
	if cfg.Outbound.DocumentServerPrivate {
		officeServer.Entered = func(host string) documentserver.Client { return outboundClient.ForEnteredServer(host) }
	}
	wopiHost := mediaservice.WopiHost{
		Read: mediaRead, Wopi: postgres.WopiRepository{}, Store: mediaStore, Guard: mediaGuard,
		Tokens: security.NewWopiTokenIssuer(cfg.SecretKey), UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, SizeLimit: cfg.Request.MaxUploadBytes,
		Files:  strings.TrimSuffix(cfg.BaseURL, "/") + rest.APIBasePath + "/wopi/files/",
		Server: officeServer,
		Pages:  knowledgeservice.PageMediaReach{Space: pageSpace},
		// The places that hold a file and the first of them (UC-MED-06).
		Placements: mediaObjects,
	}
	mediaRead.Editing = wopiHost
	// Placing an office file asks the one question editing asks: may the person change a place
	// that holds it (UC-CNV-08 check 2, UC-DOC-14 check 5). Set before the descriptors copy them.
	boardStudio.Writers, pageSpace.Writers = wopiHost, wopiHost
	// An entry and an inventory object put a file the placer neither uploaded nor reads at a place
	// that holds it nowhere, and an office file they change at no such place as their own copy.
	filePlacing := mediaservice.Placing{Host: wopiHost, Copier: officeCopies, Jumble: mediaObjects}
	attachmentWriter.Placing, inventory.Placing = filePlacing, filePlacing
	attachmentWriter.Copies = mediaObjects
	coverWriter.Reading, duplicate.Placing = filePlacing, filePlacing
	documentServers := mediaservice.DocumentServers{
		Wopi: postgres.WopiRepository{}, Authorizer: authorizer, Audit: auditSink,
		UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		Server: officeServer,
	}
	// What a sign-in card may know before anybody signed in, and - through the same resolution - the
	// pictures it draws (UC-INS-22 check 8).
	signInRules := identity.GetSignInRules{
		Resolver: signInPolicyResolver, Tenants: signInStore,
		InstallationHost: baseHostOf(cfg.BaseURL),
		Providers:        postgres.NewIdentityProviderRepository(),
		// Which of the installation's providers this workspace took: an offered one is not a
		// button until somebody here switched it on.
		Workspaces: postgres.NewWorkspaceSettingsRepository(),
		// Whether the card asks for a sign-in name too (ADR-0074 §3).
		Managed: postgres.NewAccountRepository(),
		// Where a passkey ceremony can finish (identity.md §23.3).
		Party: &identity.PasskeyParty{
			Workspaces: postgres.NewWorkspaceSettingsRepository(), Hosts: postgres.NewTenantHostRepository(),
			Installation: passkeyInstallationOf(cfg.BaseURL, cfg.Tenancy == envport.TenancyMulti),
			Domains:      domains,
		},
		// The moment an offer is read at: a withdrawn provider is not a button (ADR-0076 §2).
		Clock:      clockadapter.System{},
		UnitOfWork: unitOfWork, Multi: cfg.Tenancy == envport.TenancyMulti,
	}
	useCases, err := usecase.NewRegistry(
		// Every act of a registered agent passes its governance first (UC-AGT-02).
		agentservice.Gate{Desk: agentDesk}.Wrap(
			moduleGate.Wrap(entitlementGate.Wrap(observer.Registry()))),
		agentservice.RegisterAgentModel{Desk: agentDesk}.Descriptor(),
		agentservice.ListAgentModels{Desk: agentDesk}.Descriptor(),
		agentservice.ChangeAgentModel{Desk: agentDesk}.Descriptor(),
		agentservice.RegisterAgent{Desk: agentDesk}.Descriptor(),
		agentservice.ListAgents{Desk: agentDesk}.Descriptor(),
		agentservice.ReadAgent{Desk: agentDesk}.Descriptor(),
		agentservice.ChangeAgent{Desk: agentDesk}.Descriptor(),
		agentservice.ApproveAgent{Desk: agentDesk}.Descriptor(),
		agentservice.ActivateAgent{Desk: agentDesk}.Descriptor(),
		agentservice.SuspendAgent{Desk: agentDesk}.Descriptor(),
		agentservice.RetireAgent{Desk: agentDesk}.Descriptor(),
		agentservice.SetAgentHalt{Desk: agentDesk}.Descriptor(),
		agentservice.ReadAgentPolicy{Desk: agentDesk}.Descriptor(),
		agentservice.SetAgentPolicy{Desk: agentDesk}.Descriptor(),
		agentservice.ReadAgentHalt{Desk: agentDesk}.Descriptor(),
		agentservice.ListAgentRequests{Desk: agentDesk}.Descriptor(),
		agentservice.DecideAgentRequest{Desk: agentDesk}.Descriptor(),
		agentservice.ListAgentActions{Desk: agentDesk}.Descriptor(),
		agentservice.ReadAgentMetering{Desk: agentDesk}.Descriptor(),
		agentservice.AddAgentCase{Desk: agentDesk}.Descriptor(),
		agentservice.ListAgentCases{Desk: agentDesk}.Descriptor(),
		agentservice.RemoveAgentCase{Desk: agentDesk}.Descriptor(),
		agentservice.RecordAgentEvaluation{Desk: agentDesk}.Descriptor(),
		agentservice.RunAgentEvaluation{Desk: agentDesk, Labels: suggestionservice.CaseLabels{Produce: produceSuggestion}}.Descriptor(),
		agentservice.ListAgentEvaluations{Desk: agentDesk}.Descriptor(),
		agentservice.ListValueProvenance{Desk: agentDesk}.Descriptor(),
		agentservice.StartAgentJob{Desk: agentDesk}.Descriptor(),
		agentservice.ListAgentJobs{Desk: agentDesk}.Descriptor(),
		knowledgeservice.CreatePage{Space: pageSpace}.Descriptor(),
		knowledgeservice.MakeEntryFromNote{Space: pageSpace, Catalogue: ruleCatalogue}.Descriptor(),
		knowledgeservice.WriteNoteAboutEntry{Space: pageSpace, Catalogue: ruleCatalogue}.Descriptor(),
		knowledgeservice.CopyPage{Space: pageSpace}.Descriptor(),
		knowledgeservice.PublishPage{Space: pageSpace}.Descriptor(),
		knowledgeservice.DiscardPageDraft{Space: pageSpace}.Descriptor(),
		knowledgeservice.ReadSpaceDrafts{Space: pageSpace}.Descriptor(),
		knowledgeservice.SetSpaceDrafts{Space: pageSpace}.Descriptor(),
		knowledgeservice.ListPageLabels{Space: pageSpace}.Descriptor(),
		knowledgeservice.SetPageLabels{Space: pageSpace}.Descriptor(),
		knowledgeservice.ListSpaceLabels{Space: pageSpace}.Descriptor(),
		knowledgeservice.ReadPage{Space: pageSpace}.Descriptor(),
		knowledgeservice.ListPages{Space: pageSpace}.Descriptor(),
		knowledgeservice.UpdatePage{Space: pageSpace}.Descriptor(),
		knowledgeservice.MovePage{Space: pageSpace}.Descriptor(),
		knowledgeservice.MovePageToHub{Space: pageSpace}.Descriptor(),
		knowledgeservice.PreviewPageMoveToHub{Space: pageSpace}.Descriptor(),
		knowledgeservice.TrashPage{Space: pageSpace}.Descriptor(),
		knowledgeservice.RestorePage{Space: pageSpace}.Descriptor(),
		knowledgeservice.ListTrashedPages{Space: pageSpace}.Descriptor(),
		knowledgeservice.VerifyPage{Space: pageSpace}.Descriptor(),
		knowledgeservice.ListPageVersions{Space: pageSpace}.Descriptor(),
		knowledgeservice.ReadPageVersion{Space: pageSpace}.Descriptor(),
		knowledgeservice.NamePageVersion{Space: pageSpace}.Descriptor(),
		knowledgeservice.RestorePageVersion{Space: pageSpace}.Descriptor(),
		knowledgeservice.AddPageComment{Space: pageSpace}.Descriptor(),
		knowledgeservice.ListPageComments{Space: pageSpace}.Descriptor(),
		knowledgeservice.ChangePageComment{Space: pageSpace}.Descriptor(),
		knowledgeservice.DeletePageComment{Space: pageSpace}.Descriptor(),
		knowledgeservice.SearchPages{Space: pageSpace, Searcher: pageSpace.Pages}.Descriptor(),
		knowledgeservice.ListPageBacklinks{Space: pageSpace}.Descriptor(),
		knowledgeservice.ExportPage{Space: pageSpace}.Descriptor(),
		knowledgeservice.RestrictPage{Space: pageSpace}.Descriptor(),
		knowledgeservice.ReadPageAccess{Space: pageSpace}.Descriptor(),
		knowledgeservice.SharePage{Space: pageSpace}.Descriptor(),
		knowledgeservice.UnsharePage{Space: pageSpace}.Descriptor(),
		knowledgeservice.CreatePagePublicLink{Space: pageSpace}.Descriptor(),
		knowledgeservice.DeletePagePublicLink{Space: pageSpace}.Descriptor(),
		knowledgeservice.ReadPublicLinksPolicy{Space: pageSpace}.Descriptor(),
		knowledgeservice.SetPublicLinksPolicy{Space: pageSpace}.Descriptor(),
		knowledgeservice.ReadCoverImagesPolicy{Space: pageSpace}.Descriptor(),
		knowledgeservice.SetCoverImagesPolicy{Space: pageSpace}.Descriptor(),
		knowledgeservice.SearchCoverImages{Space: pageSpace}.Descriptor(),
		knowledgeservice.FetchCoverImage{Space: pageSpace}.Descriptor(),
		knowledgeservice.ListHubPosts{Space: pageSpace}.Descriptor(),
		knowledgeservice.ListUnreadPosts{Space: pageSpace}.Descriptor(),
		knowledgeservice.CreatePost{Space: pageSpace}.Descriptor(),
		knowledgeservice.ReadPost{Space: pageSpace}.Descriptor(),
		knowledgeservice.ListPostHistory{Space: pageSpace, History: auditservice.ObjectHistory{Trail: auditTrail}}.Descriptor(),
		knowledgeservice.SetPostSettings{Space: pageSpace}.Descriptor(),
		knowledgeservice.PublishPost{Space: pageSpace}.Descriptor(),
		knowledgeservice.MarkPostSeen{Space: pageSpace}.Descriptor(),
		knowledgeservice.ConfirmPost{Space: pageSpace}.Descriptor(),
		knowledgeservice.ReadPostConfirmations{Space: pageSpace}.Descriptor(),
		knowledgeservice.RemindPost{Space: pageSpace}.Descriptor(),
		knowledgeservice.FollowHubPosts{Space: pageSpace}.Descriptor(),
		knowledgeservice.ListPostReplies{Space: pageSpace}.Descriptor(),
		knowledgeservice.AddPostReply{Space: pageSpace}.Descriptor(),
		knowledgeservice.DeletePostReply{Space: pageSpace}.Descriptor(),
		knowledgeservice.ReactToPostReply{Space: pageSpace}.Descriptor(),
		knowledgeservice.UnreactToPostReply{Space: pageSpace}.Descriptor(),
		knowledgeservice.PublishPageToPortal{Space: pageSpace}.Descriptor(),
		knowledgeservice.UnpublishPageFromPortal{Space: pageSpace}.Descriptor(),
		knowledgeservice.ListPageLanguageVariants{Space: pageSpace}.Descriptor(),
		knowledgeservice.LinkPageLanguageVariant{Space: pageSpace}.Descriptor(),
		knowledgeservice.UnlinkPageLanguageVariant{Space: pageSpace}.Descriptor(),
		knowledgeservice.SuggestArticles{Space: pageSpace}.Descriptor(),
		knowledgeservice.ListPortalKnowledge{Space: pageSpace}.Descriptor(),
		knowledgeservice.ReadArticle{Space: pageSpace}.Descriptor(),
		knowledgeservice.RateArticle{Space: pageSpace}.Descriptor(),
		knowledgeservice.ListSharedPages{Space: pageSpace}.Descriptor(),
		knowledgeservice.ReadPersonalSpace{Space: pageSpace}.Descriptor(),
		knowledgeservice.OpenDailyNote{Space: pageSpace}.Descriptor(),
		knowledgeservice.AttachPageMedia{Space: pageSpace}.Descriptor(),
		whiteboardservice.CreateWhiteboard{Studio: boardStudio}.Descriptor(),
		whiteboardservice.ReadWhiteboard{Studio: boardStudio}.Descriptor(),
		whiteboardservice.ListWhiteboards{Studio: boardStudio}.Descriptor(),
		whiteboardservice.MoveWhiteboard{Studio: boardStudio}.Descriptor(),
		whiteboardservice.UpdateWhiteboard{Studio: boardStudio}.Descriptor(),
		whiteboardservice.TrashWhiteboard{Studio: boardStudio}.Descriptor(),
		whiteboardservice.RestoreWhiteboard{Studio: boardStudio}.Descriptor(),
		whiteboardservice.CopyWhiteboard{Studio: boardStudio}.Descriptor(),
		whiteboardservice.MoveWhiteboardToHub{Studio: boardStudio}.Descriptor(),
		whiteboardservice.PreviewWhiteboardMoveToHub{Studio: boardStudio}.Descriptor(),
		whiteboardservice.ExportWhiteboard{Studio: boardStudio}.Descriptor(),
		whiteboardservice.ConvertWhiteboardFile{
			Studio: boardStudio, Converter: boardfile.New(), Store: mediaStore, MaxUploadBytes: cfg.Request.MaxUploadBytes,
			Slots: whiteboardservice.NewConvertSlots(), Quota: quotaGuard,
			Ingest: mediaservice.IngestMedia{
				Objects: mediaObjects, Store: mediaStore, Guard: mediaGuard, Jobs: jobs,
				UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Config: cfg,
				Text: forms, Scanner: mediaScanner,
			},
		}.Descriptor(),
		whiteboardservice.ListWhiteboardVersions{Studio: boardStudio}.Descriptor(),
		whiteboardservice.ReadWhiteboardVersion{Studio: boardStudio}.Descriptor(),
		whiteboardservice.NameWhiteboardVersion{Studio: boardStudio}.Descriptor(),
		whiteboardservice.AddWhiteboardComment{Studio: boardStudio}.Descriptor(),
		whiteboardservice.ListWhiteboardComments{Studio: boardStudio}.Descriptor(),
		whiteboardservice.ChangeWhiteboardComment{Studio: boardStudio}.Descriptor(),
		whiteboardservice.DeleteWhiteboardComment{Studio: boardStudio}.Descriptor(),
		whiteboardservice.ListWhiteboardBacklinks{Studio: boardStudio}.Descriptor(),
		whiteboardservice.AttachWhiteboardMedia{Studio: boardStudio}.Descriptor(),
		whiteboardservice.ListWhiteboardMedia{Studio: boardStudio, Files: mediaObjects, Transfers: mediaTransfers}.Descriptor(),
		whiteboardservice.ListWhiteboardTemplates{Templates: boardTemplates}.Descriptor(),
		whiteboardservice.ReadWhiteboardTemplate{Templates: boardTemplates}.Descriptor(),
		whiteboardservice.CreateWhiteboardTemplate{Templates: boardTemplates}.Descriptor(),
		whiteboardservice.ChangeWhiteboardTemplate{Templates: boardTemplates}.Descriptor(),
		whiteboardservice.RemoveWhiteboardTemplate{Templates: boardTemplates}.Descriptor(),
		servicedeskservice.ListBusinessCalendars{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.DefineBusinessCalendar{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.DeleteBusinessCalendar{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.ListHubCalendars{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.ListHubQueues{
			Desk: serviceDesk, Views: savedViews, EntryTypes: entryTypes, Gate: entryGate,
			Query: work.QueryItems{
				Groups: queryGroups, Time: queryTime, Critical: queryCritical, Levels: queryLevels, Weeks: queryWeeks,
				Collections: containers, Reader: authorizer, Parts: partsReading, GoalPlaces: queryGoalPlaces, GoalsInUse: modules,
				Gate: entryGate, Items: items, Containers: containers, Fields: customFields, Counter: items,
				Authorizer: authorizer, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
			},
		}.Descriptor(),
		servicedeskservice.DefineHubCalendar{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.DeleteHubCalendar{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.ListSlaPolicies{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.DefineSlaPolicy{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.CopySlaPolicyHere{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.DeleteSlaPolicy{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.ReadEntrySla{Desk: serviceDesk, Items: items, Containers: containers}.Descriptor(),
		servicedeskservice.ReadEntryRequester{
			Desk: serviceDesk, Items: items, Containers: containers, Accounts: accounts, Assets: postgres.NewCmdbRepository(), Modules: modules,
			Requesters: postgres.RequesterRepository{IDs: ids},
		}.Descriptor(),
		servicedeskservice.ReportSla{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.ReadMyDeadlinesKept{Desk: serviceDesk, Kept: postgres.ServiceDeskRecords{}}.Descriptor(),
		servicedeskservice.ListReplyTemplates{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.DefineReplyTemplate{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.DeleteReplyTemplate{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.RenderReplyTemplate{
			Desk: serviceDesk, Items: items, Containers: containers, Accounts: accounts,
		}.Descriptor(),
		servicedeskservice.ListRequestCatalogue{Portal: requestPortal}.Descriptor(),
		servicedeskservice.SetDeskLogo{Desk: serviceDesk, Logos: postgres.DeskLogoRepository{}, Objects: mediaObjects}.Descriptor(),
		servicedeskservice.GetDeskLogo{Desk: serviceDesk, Logos: postgres.DeskLogoRepository{}}.Descriptor(),
		servicedeskservice.RemoveDeskLogo{Desk: serviceDesk, Logos: postgres.DeskLogoRepository{}, Objects: mediaObjects}.Descriptor(),
		servicedeskservice.RaiseRequest{Portal: requestPortal}.Descriptor(),
		servicedeskservice.ReadPublicFormsPolicy{Forms: publicForms}.Descriptor(),
		servicedeskservice.SetPublicFormsPolicy{Forms: publicForms}.Descriptor(),
		servicedeskservice.CreatePublicForm{Forms: publicForms}.Descriptor(),
		servicedeskservice.ReadPublicForm{Forms: publicForms}.Descriptor(),
		servicedeskservice.DeletePublicForm{Forms: publicForms}.Descriptor(),
		servicedeskservice.ListMyRequests{Portal: requestPortal}.Descriptor(),
		servicedeskservice.ListRequesterOrganisations{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.DefineRequesterOrganisation{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.DeleteRequesterOrganisation{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.ReadMyRequest{Portal: requestPortal}.Descriptor(),
		servicedeskservice.CommentOnMyRequest{Portal: requestPortal}.Descriptor(),
		servicedeskservice.RateMyRequest{Portal: requestPortal}.Descriptor(),
		servicedeskservice.DecideApproval{Approvals: stepApprovals}.Descriptor(),
		servicedeskservice.ListMyApprovals{Approvals: stepApprovals}.Descriptor(),
		servicedeskservice.ReadEntryApprovals{Approvals: stepApprovals}.Descriptor(),
		servicedeskservice.SetApprovalDelegation{Approvals: stepApprovals}.Descriptor(),
		servicedeskservice.ReadApprovalDelegation{Approvals: stepApprovals}.Descriptor(),
		servicedeskservice.EndApprovalDelegation{Approvals: stepApprovals}.Descriptor(),
		planningservice.ReadPlanSchedule{Planner: planner}.Descriptor(),
		planningservice.ApplyPlanSchedule{Planner: planner}.Descriptor(),
		planningservice.SetDependencyTiming{Planner: planner}.Descriptor(),
		planningservice.SetEntryScheduling{Planner: planner}.Descriptor(),
		planningservice.TakeBaseline{Planner: planner}.Descriptor(),
		planningservice.ListBaselines{Planner: planner}.Descriptor(),
		planningservice.CompareBaseline{Planner: planner}.Descriptor(),
		planningservice.DeleteBaseline{Planner: planner}.Descriptor(),
		planningservice.ReadPlanTolerance{Planner: planner}.Descriptor(),
		planningservice.SetPlanTolerance{Planner: planner}.Descriptor(),
		planningservice.ReadWorkspaceTolerance{Planner: planner}.Descriptor(),
		planningservice.SetWorkspaceTolerance{Planner: planner}.Descriptor(),
		planningservice.ImportPlan{Planner: planner, Ladders: work.Ladders{Profiles: profiles, Structure: structures}}.Descriptor(),
		planningservice.CreateRelease{Planner: planner}.Descriptor(),
		planningservice.UpdateRelease{Planner: planner}.Descriptor(),
		planningservice.ListReleases{Planner: planner}.Descriptor(),
		planningservice.ReadRelease{Planner: planner}.Descriptor(),
		planningservice.DeleteRelease{Planner: planner}.Descriptor(),
		planningservice.RestoreRelease{Planner: planner}.Descriptor(),
		planningservice.ListReleaseHistory{Planner: planner, History: auditservice.ObjectHistory{Trail: auditTrail}}.Descriptor(),
		planningservice.AddReleaseEntries{Planner: planner}.Descriptor(),
		planningservice.RemoveReleaseEntries{Planner: planner}.Descriptor(),
		planningservice.PublishRelease{Planner: planner}.Descriptor(),
		planningservice.CreateSprint{Planner: planner}.Descriptor(),
		planningservice.UpdateSprint{Planner: planner}.Descriptor(),
		planningservice.ListSprints{Planner: planner}.Descriptor(),
		planningservice.ReadSprint{Planner: planner}.Descriptor(),
		planningservice.DeleteSprint{Planner: planner}.Descriptor(),
		planningservice.RestoreSprint{Planner: planner}.Descriptor(),
		planningservice.ListSprintHistory{Planner: planner, History: auditservice.ObjectHistory{Trail: auditTrail}}.Descriptor(),
		planningservice.AddSprintEntries{Planner: planner}.Descriptor(),
		planningservice.RemoveSprintEntries{Planner: planner}.Descriptor(),
		planningservice.StartSprint{Planner: planner}.Descriptor(),
		planningservice.CloseSprint{Planner: planner}.Descriptor(),
		planningservice.ReadSprintBacklog{Planner: planner}.Descriptor(),
		planningservice.ReadVelocity{Planner: planner}.Descriptor(),
		planningservice.ListMyRunningSprints{Planner: planner}.Descriptor(),
		planningservice.SetEntryEstimate{Planner: planner}.Descriptor(),
		planningservice.ClearEntryEstimate{Planner: planner}.Descriptor(),
		timeservice.LogTime{Keeper: keeper}.Descriptor(),
		timeservice.UpdateTimeRecord{Keeper: keeper}.Descriptor(),
		timeservice.DeleteTimeRecord{Keeper: keeper}.Descriptor(),
		timeservice.RestoreTimeRecord{Keeper: keeper}.Descriptor(),
		timeservice.ListTimeRecordHistory{Keeper: keeper, History: auditservice.ObjectHistory{Trail: auditTrail}}.Descriptor(),
		timeservice.CorrectTimeRecord{Keeper: keeper}.Descriptor(),
		timeservice.ListTimeRecords{Keeper: keeper}.Descriptor(),
		timeservice.StartTimer{Keeper: keeper}.Descriptor(),
		timeservice.StopTimer{Keeper: keeper}.Descriptor(),
		timeservice.DiscardTimer{Keeper: keeper}.Descriptor(),
		timeservice.ReadTimer{Keeper: keeper}.Descriptor(),
		timeservice.ReadTimesheet{Keeper: keeper}.Descriptor(),
		timeservice.CopyTimesheetWeek{Keeper: keeper}.Descriptor(),
		timeservice.SubmitTimesheet{Keeper: keeper}.Descriptor(),
		timeservice.WithdrawTimesheet{Keeper: keeper}.Descriptor(),
		timeservice.ApproveTimesheet{Keeper: keeper}.Descriptor(),
		timeservice.RejectTimesheet{Keeper: keeper}.Descriptor(),
		timeservice.ListTimesheets{Keeper: keeper}.Descriptor(),
		timeservice.ListWorkTypes{Keeper: keeper}.Descriptor(),
		timeservice.DefineWorkType{Keeper: keeper}.Descriptor(),
		timeservice.ReadTimePolicy{Keeper: keeper}.Descriptor(),
		timeservice.SetTimePolicy{Keeper: keeper}.Descriptor(),
		timeservice.ReadTimeReport{Keeper: keeper}.Descriptor(),
		timeservice.ReadEstimatesVsActuals{Keeper: keeper}.Descriptor(),
		timeservice.ExportTimeRecords{Keeper: keeper}.Descriptor(),
		timeservice.ListCapacities{Keeper: keeper}.Descriptor(),
		timeservice.SetCapacity{Keeper: keeper}.Descriptor(),
		timeservice.RemoveCapacity{Keeper: keeper}.Descriptor(),
		timeservice.ListAbsences{Keeper: keeper}.Descriptor(),
		timeservice.RecordAbsence{Keeper: keeper}.Descriptor(),
		timeservice.UpdateAbsence{Keeper: keeper}.Descriptor(),
		timeservice.RemoveAbsence{Keeper: keeper}.Descriptor(),
		timeservice.ReadWorkload{Keeper: keeper}.Descriptor(),
		timeservice.ListCostRates{Keeper: keeper}.Descriptor(),
		timeservice.SetCostRate{Keeper: keeper}.Descriptor(),
		timeservice.RemoveCostRate{Keeper: keeper}.Descriptor(),
		timeservice.ListBillingRates{Keeper: keeper}.Descriptor(),
		timeservice.SetBillingRate{Keeper: keeper}.Descriptor(),
		timeservice.RemoveBillingRate{Keeper: keeper}.Descriptor(),
		timeservice.ReadBudget{Keeper: keeper}.Descriptor(),
		timeservice.SetBudget{Keeper: keeper}.Descriptor(),
		timeservice.RemoveBudget{Keeper: keeper}.Descriptor(),
		goalservice.ListGoalPeriods{Steward: steward}.Descriptor(),
		goalservice.DefineGoalPeriod{Steward: steward}.Descriptor(),
		goalservice.CloseGoalPeriod{Steward: steward}.Descriptor(),
		goalservice.ListGoals{Steward: steward}.Descriptor(),
		goalservice.ReadGoal{Steward: steward}.Descriptor(),
		goalservice.CreateGoal{Steward: steward}.Descriptor(),
		goalservice.CopyGoal{Steward: steward}.Descriptor(),
		goalservice.UpdateGoal{Steward: steward}.Descriptor(),
		goalservice.DeleteGoal{Steward: steward}.Descriptor(),
		goalservice.RestoreGoal{Steward: steward}.Descriptor(),
		goalservice.ListGoalHistory{Steward: steward, History: auditservice.ObjectHistory{Trail: auditTrail}}.Descriptor(),
		goalservice.LinkGoalEntries{Steward: steward}.Descriptor(),
		goalservice.UnlinkGoalEntry{Steward: steward}.Descriptor(),
		goalservice.CheckInGoal{Steward: steward}.Descriptor(),
		goalservice.ListGoalCheckIns{Steward: steward}.Descriptor(),
		goalservice.ListEntryGoals{Steward: steward}.Descriptor(),
		goalservice.ListPortfolios{Steward: steward}.Descriptor(),
		goalservice.ReadPortfolio{Steward: steward}.Descriptor(),
		goalservice.ReadPortfolioRoadmap{Steward: steward}.Descriptor(),
		goalservice.ReadPortfolioPublicLink{Steward: steward}.Descriptor(),
		goalservice.CreatePortfolioPublicLink{Steward: steward}.Descriptor(),
		goalservice.DeletePortfolioPublicLink{Steward: steward}.Descriptor(),
		goalservice.ReadPublicRoadmapsPolicy{Steward: steward}.Descriptor(),
		goalservice.SetPublicRoadmapsPolicy{Steward: steward}.Descriptor(),
		goalservice.CreatePortfolio{Steward: steward}.Descriptor(),
		goalservice.UpdatePortfolio{Steward: steward}.Descriptor(),
		goalservice.DeletePortfolio{Steward: steward}.Descriptor(),
		goalservice.ReportPortfolioStatus{Steward: steward}.Descriptor(),
		goalservice.ListPortfolioUpdates{Steward: steward}.Descriptor(),
		goalservice.ListDashboards{Steward: steward}.Descriptor(),
		goalservice.ReadDashboard{Steward: steward}.Descriptor(),
		goalservice.CreateDashboard{Steward: steward}.Descriptor(),
		goalservice.UpdateDashboard{Steward: steward}.Descriptor(),
		goalservice.DeleteDashboard{Steward: steward}.Descriptor(),
		goalservice.RestoreDashboard{Steward: steward}.Descriptor(),
		goalservice.ListDashboardHistory{Steward: steward, History: auditservice.ObjectHistory{Trail: auditTrail}}.Descriptor(),
		goalservice.ReadDashboardFigures{Steward: steward}.Descriptor(),
		goalservice.DraftDashboardFigures{Steward: steward}.Descriptor(),
		goalservice.ReadDashboardDigest{Steward: steward}.Descriptor(),
		goalservice.SetDashboardDigest{Steward: steward}.Descriptor(),
		goalservice.DeleteDashboardDigest{Steward: steward}.Descriptor(),
		cmdbservice.ListCiClasses{Inventory: inventory}.Descriptor(),
		cmdbservice.DefineCiClass{Inventory: inventory}.Descriptor(),
		cmdbservice.ListCiRelationTypes{Inventory: inventory}.Descriptor(),
		cmdbservice.DefineCiRelationType{Inventory: inventory}.Descriptor(),
		cmdbservice.ListCiSources{Inventory: inventory}.Descriptor(),
		cmdbservice.DefineCiSource{Inventory: inventory}.Descriptor(),
		cmdbservice.ListCis{Inventory: inventory}.Descriptor(),
		cmdbservice.ExportCis{Inventory: inventory}.Descriptor(),
		cmdbservice.ReadCi{Inventory: inventory}.Descriptor(),
		cmdbservice.CreateCi{Inventory: inventory}.Descriptor(),
		cmdbservice.CopyCi{Inventory: inventory}.Descriptor(),
		cmdbservice.UpdateCi{Inventory: inventory}.Descriptor(),
		cmdbservice.SetCiCompliance{Inventory: inventory}.Descriptor(),
		cmdbservice.RelateCis{Inventory: inventory}.Descriptor(),
		cmdbservice.UnrelateCis{Inventory: inventory}.Descriptor(),
		cmdbservice.ReconcileCis{Inventory: inventory}.Descriptor(),
		cmdbservice.ImportCiFile{Inventory: inventory}.Descriptor(),
		cmdbservice.ListCiRuns{Inventory: inventory}.Descriptor(),
		cmdbservice.ReadCiRun{Inventory: inventory}.Descriptor(),
		cmdbservice.ListCiHolds{Inventory: inventory}.Descriptor(),
		cmdbservice.DismissCiHold{Inventory: inventory}.Descriptor(),
		cmdbservice.ListCiDuplicates{Inventory: inventory}.Descriptor(),
		cmdbservice.ResolveCiDuplicate{Inventory: inventory}.Descriptor(),
		cmdbservice.ReadCmdbHealth{Inventory: inventory}.Descriptor(),
		cmdbservice.ReadCiImpact{Inventory: inventory}.Descriptor(),
		cmdbservice.ListEntryCis{Affecting: affecting}.Descriptor(),
		cmdbservice.ListCiWork{Affecting: affecting}.Descriptor(),
		cmdbservice.ListHubCiWork{Affecting: affecting}.Descriptor(),
		cmdbservice.AffectEntryCi{Affecting: affecting}.Descriptor(),
		cmdbservice.UnaffectEntryCi{Affecting: affecting}.Descriptor(),
		cmdbservice.ListCiCampaigns{Inventory: inventory}.Descriptor(),
		cmdbservice.StartCiCampaign{Inventory: inventory}.Descriptor(),
		cmdbservice.ReadCiCampaign{Inventory: inventory}.Descriptor(),
		cmdbservice.AttestCi{Inventory: inventory}.Descriptor(),
		cmdbservice.ConfirmCi{Inventory: inventory}.Descriptor(),
		cmdbservice.DeleteCiGroup{Inventory: inventory}.Descriptor(),
		cmdbservice.RemindCiCampaign{Inventory: inventory}.Descriptor(),
		cmdbservice.CloseCiCampaign{Inventory: inventory}.Descriptor(),
		cmdbservice.ListCiGroups{Inventory: inventory}.Descriptor(),
		cmdbservice.DefineCiGroup{Inventory: inventory}.Descriptor(),
		cmdbservice.ListCiGroupMembers{Inventory: inventory}.Descriptor(),
		cmdbservice.ReadServiceMap{Inventory: inventory}.Descriptor(),
		cmdbservice.ListCiAssets{Inventory: inventory}.Descriptor(),
		cmdbservice.ReadCiAsset{Inventory: inventory}.Descriptor(),
		cmdbservice.RegisterCiAsset{Inventory: inventory}.Descriptor(),
		cmdbservice.MoveCiAsset{Inventory: inventory}.Descriptor(),
		cmdbservice.ListSoftwareAliases{Inventory: inventory}.Descriptor(),
		cmdbservice.DefineSoftwareAlias{Inventory: inventory}.Descriptor(),
		cmdbservice.RemoveSoftwareAlias{Inventory: inventory}.Descriptor(),
		cmdbservice.ListSoftwareProducts{Inventory: inventory}.Descriptor(),
		forgeservice.ListCodeHooks{Forge: codeForge}.Descriptor(),
		forgeservice.CreateCodeHook{Forge: codeForge}.Descriptor(),
		forgeservice.UpdateCodeHook{Forge: codeForge}.Descriptor(),
		forgeservice.RotateCodeHookSecret{Forge: codeForge}.Descriptor(),
		forgeservice.ListEntryCodeLinks{Forge: codeForge}.Descriptor(),
		filelinkservice.ListEntryFileLinks{Files: entryFiles}.Descriptor(),
		filelinkservice.LinkEntryFile{Files: entryFiles}.Descriptor(),
		filelinkservice.UnlinkEntryFile{Files: entryFiles}.Descriptor(),
		calendarpushservice.ListCalendarPushes{Pushes: calendarPushes}.Descriptor(),
		calendarpushservice.AuthorizeCalendarPush{Pushes: calendarPushes}.Descriptor(),
		calendarpushservice.CompleteCalendarPushAuthorization{Pushes: calendarPushes}.Descriptor(),
		calendarpushservice.DisconnectCalendarPush{Pushes: calendarPushes}.Descriptor(),
		filestoreservice.ListFileStoreConnections{Connections: fileStores}.Descriptor(),
		glanceservice.ListMyOpenEntries{Glance: glance}.Descriptor(),
		glanceservice.SearchEverywhere{Glance: glance}.Descriptor(),
		// One search over every kind (UC-WRK-18 check 9): entries and pages through their own searches as the
		// reader, the other kinds by their names, each narrowed by its own permission question.
		searchservice.SearchAll{Modules: modules, Finders: map[string]searchservice.Finder{
			searchservice.KindEntry:      searchEntries,
			searchservice.KindTicket:     searchTickets,
			searchservice.KindPage:       knowledgeservice.PageFinder{Pages: knowledgeservice.SearchPages{Space: pageSpace, Searcher: pageSpace.Pages}},
			searchservice.KindWhiteboard: whiteboardservice.Finder{Studio: boardStudio, Names: searchNames},
			searchservice.KindGoal:       goalservice.GoalFinder{Steward: steward, Names: searchNames},
			searchservice.KindDashboard:  goalservice.DashboardFinder{Steward: steward, Names: searchNames},
			searchservice.KindAsset:      cmdbservice.Finder{Inventory: inventory, Reader: authorizer, Names: searchNames},
			searchservice.KindPerson:     identity.PeopleFinder{Members: authorizer, Names: searchNames, UnitOfWork: unitOfWork},
			searchservice.KindFile: searchservice.Together{
				work.OnEntries{Reader: authorizer, Names: searchNames, UnitOfWork: unitOfWork},
				knowledgeservice.OnPages{Space: pageSpace, Names: searchNames},
				whiteboardservice.OnBoards{Studio: boardStudio, Names: searchNames},
			},
			searchservice.KindComment: searchservice.Together{
				work.OnEntries{Reader: authorizer, Names: searchNames, UnitOfWork: unitOfWork, Comments: true},
				knowledgeservice.OnPages{Space: pageSpace, Names: searchNames, Comments: true},
				whiteboardservice.OnBoards{Studio: boardStudio, Names: searchNames, Comments: true},
			},
			searchservice.KindPortfolio: goalservice.PortfolioFinder{Steward: steward, Names: searchNames},
			searchservice.KindRelease:   planningservice.ReleaseFinder{Planner: planner, Names: searchNames},
			searchservice.KindSprint:    planningservice.SprintFinder{Planner: planner, Names: searchNames},
			searchservice.KindPost:      knowledgeservice.PostFinder{Space: pageSpace},
		}}.Descriptor(),
		chatbotservice.ListChatBots{Bots: chatBots}.Descriptor(),
		chatbotservice.CreateChatBot{Bots: chatBots}.Descriptor(),
		chatbotservice.UpdateChatBot{Bots: chatBots}.Descriptor(),
		chatbotservice.DeleteChatBot{Bots: chatBots}.Descriptor(),
		chatbotservice.LinkChatAccount{Bots: chatBots}.Descriptor(),
		chatbotservice.UnlinkChatAccount{Bots: chatBots}.Descriptor(),
		filestoreservice.ConnectFileStore{Connections: fileStores}.Descriptor(),
		filestoreservice.CompleteFileStoreConnection{Connections: fileStores}.Descriptor(),
		filestoreservice.DisconnectFileStore{Connections: fileStores}.Descriptor(),
		filestoreservice.BrowseFileStore{Connections: fileStores}.Descriptor(),
		filestoreservice.ShareFileStoreItem{Connections: fileStores}.Descriptor(),
		cmdbservice.ListCiConnectors{Connectors: connectors}.Descriptor(),
		cmdbservice.DefineCiConnector{Connectors: connectors}.Descriptor(),
		cmdbservice.SetCiConnectorCredential{Connectors: connectors}.Descriptor(),
		cmdbservice.RunCiConnector{Connectors: connectors}.Descriptor(),
		cmdbservice.ListCiAlerts{Connectors: connectors}.Descriptor(),
		cmdbservice.AttachCiMedia{Inventory: inventory}.Descriptor(),
		cmdbservice.ListCiHistory{Inventory: inventory}.Descriptor(),
		cmdbservice.DetachCiMedia{Inventory: inventory}.Descriptor(),
		cmdbservice.ListCiBacklinks{Inventory: inventory, Pointers: cmdbservice.Pointers{
			Texts: pageSpace.Pages, Boards: boardStudio.Boards, Entries: entryLinks, Reader: authorizer,
		}}.Descriptor(),
		work.ListLinkTypes{Registry: linkTypeRegistry}.Descriptor(),
		work.CreateLinkType{Registry: linkTypeRegistry}.Descriptor(),
		work.ChangeLinkType{Registry: linkTypeRegistry}.Descriptor(),
		work.DeleteLinkType{Registry: linkTypeRegistry}.Descriptor(),
		work.LinkEntries{Linking: linking}.Descriptor(),
		work.UnlinkEntries{Linking: linking}.Descriptor(),
		work.ListEntryLinks{Linking: linking}.Descriptor(),
		work.ListLinksAmong{Linking: linking}.Descriptor(),
		work.ResolveReferences{Linking: linking}.Descriptor(),
		settingservice.ListModules{Modules: modules}.Descriptor(),
		settingservice.ListContainerModules{Modules: modules}.Descriptor(),
		settingservice.SetModule{Modules: modules}.Descriptor(),
		settingservice.ListModuleOptions{Modules: modules}.Descriptor(),
		settingservice.SetModuleOption{Modules: modules}.Descriptor(),
		settingservice.SetModuleStandardSet{Modules: modules}.Descriptor(),
		settingservice.PreviewModuleOptionReach{
			Modules: modules, People: postgres.NewMembershipRepository(), Objects: postgres.OptionReachRepository{},
		}.Descriptor(),
		settingservice.PreviewModuleReach{
			Modules: modules, People: postgres.NewMembershipRepository(),
			Rules: postgres.NewAutomationRuleRepository(cursors), Actions: ruleCatalogue,
		}.Descriptor(),
		settingservice.ReadSettingsCatalogue{}.Descriptor(),
		configservice.ReadConfigSchema{Desk: configDesk}.Descriptor(),
		configservice.ExportConfig{Desk: configDesk}.Descriptor(),
		configservice.ExplainConfig{Desk: configDesk}.Descriptor(),
		configservice.CheckConfig{Desk: configDesk}.Descriptor(),
		configservice.ValidateConfig{Desk: configDesk}.Descriptor(),
		configservice.PlanConfig{Desk: configDesk}.Descriptor(),
		configservice.ProposeConfig{Desk: configDesk}.Descriptor(),
		configservice.ApplyConfig{Desk: configDesk}.Descriptor(),
		configservice.ListConfigVersions{Desk: configDesk}.Descriptor(),
		configservice.ReadConfigVersion{Desk: configDesk}.Descriptor(),
		configservice.ListConfigProposals{Desk: configDesk}.Descriptor(),
		configservice.DecideConfigProposal{Desk: configDesk}.Descriptor(),
		configservice.SetConfigPolicy{Desk: configDesk}.Descriptor(),
		configservice.ListConfigTemplates{Desk: configDesk}.Descriptor(),
		configservice.PublishConfigTemplate{Desk: configDesk}.Descriptor(),
		configservice.PlanConfigTemplate{Desk: configDesk}.Descriptor(),
		configservice.ReadConfigSandbox{Desk: configDesk}.Descriptor(),
		configservice.WriteConfigSandbox{Desk: configDesk}.Descriptor(),
		configservice.ListSampleEntries{Desk: configDesk}.Descriptor(),
		configservice.AddSampleEntry{Desk: configDesk}.Descriptor(),
		configservice.RemoveSampleEntries{Desk: configDesk}.Descriptor(),
		configservice.ListWorkspaceSamples{Desk: configDesk}.Descriptor(),
		configservice.MarkWorkspaceSample{Desk: configDesk}.Descriptor(),
		configservice.RemoveWorkspaceSamples{Desk: configDesk}.Descriptor(),
		configservice.ListHubTemplatePages{Desk: configDesk}.Descriptor(),
		configservice.AddHubTemplatePage{Desk: configDesk}.Descriptor(),
		configservice.ListGoalSets{Desk: configDesk}.Descriptor(),
		configservice.AddGoalSet{Desk: configDesk}.Descriptor(),
		configservice.ListConfigDrafts{Desk: configDesk}.Descriptor(),
		configservice.SaveConfigDraft{Desk: configDesk}.Descriptor(),
		configservice.DiscardConfigDraft{Desk: configDesk}.Descriptor(),
		levelservice.ListLevels{Registry: levelRegistry}.Descriptor(),
		levelservice.CreateLevel{Registry: levelRegistry}.Descriptor(),
		levelservice.ChangeLevel{Registry: levelRegistry}.Descriptor(),
		levelservice.DeleteLevel{Registry: levelRegistry}.Descriptor(),
		levelservice.PreviewLevelChange{Registry: levelRegistry}.Descriptor(),
		workflowservice.ListEntryTypes{Registry: entryTypeRegistry}.Descriptor(),
		workflowservice.CreateEntryType{Registry: entryTypeRegistry}.Descriptor(),
		workflowservice.ChangeEntryType{Registry: entryTypeRegistry}.Descriptor(),
		workflowservice.DeleteEntryType{Registry: entryTypeRegistry}.Descriptor(),
		workflowservice.CopyEntryTypeHere{Registry: entryTypeRegistry}.Descriptor(),
		workflowservice.SetEntryTypeForm{Registry: entryTypeRegistry, Desk: workflowservice.FormDesk{
			Fields: customFields, Compiler: celexpression.New(),
			// A portal channel is refused where a collection leaves out Types and forms beside the desk.
			Portal: servicedeskservice.PortalForms{
				Collections: postgres.SettingRepository{}, Containers: containers, Modules: modules, Gate: entryGate,
			},
		}}.Descriptor(),
		work.EvaluateEntryForm{
			Items: items, Containers: containers, Gate: entryGate, Authorizer: authorizer, UnitOfWork: unitOfWork,
		}.Descriptor(),
		workflowservice.ListWorkflows{Desk: workflowDesk}.Descriptor(),
		workflowservice.CreateWorkflow{Desk: workflowDesk}.Descriptor(),
		workflowservice.CopyWorkflowHere{Desk: workflowDesk}.Descriptor(),
		workflowservice.SaveWorkflowDraft{Desk: workflowDesk}.Descriptor(),
		workflowservice.PreviewWorkflowPublish{Desk: workflowDesk}.Descriptor(),
		workflowservice.PublishWorkflow{Desk: workflowDesk}.Descriptor(),
		workflowservice.DeleteWorkflow{Desk: workflowDesk}.Descriptor(),
		workflowservice.PreviewWorkflowScheme{Desk: workflowDesk}.Descriptor(),
		workflowservice.SetWorkflowScheme{Desk: workflowDesk}.Descriptor(),
		workflowservice.MakeBoardWorkflow{Desk: workflowDesk}.Descriptor(),
		workflowservice.TryWorkflowStep{Desk: workflowDesk}.Descriptor(),
		work.TakeStep{Completion: completion, Rules: stepRules, Approvals: stepApprovals, Options: modules}.Descriptor(),
		work.ListEntrySteps{Completion: completion}.Descriptor(),
		work.SetItemEntryType{
			Gate:  entryGate,
			Items: items, Containers: containers, Profiles: profiles, EntryTypes: entryTypes,
			Authorizer: authorizer, Changes: changes, Audit: auditSink, UnitOfWork: unitOfWork,
			Clock: clockadapter.System{}, HLC: hybrid, Forms: entryGate.Forms, Recurrences: recurrences,
			Workflow: workflowGate, Activity: journal,
			Statuses: work.StatusMover{Workflows: workflows, Activity: journal, Changes: changes, HLC: hybrid, Boards: boards},
		}.Descriptor(),
		work.ChangeEntryLevel{
			Gate: entryGate, Items: items, Levels: items, Containers: containers, Profiles: profiles, Boards: boards,
			Authorizer: authorizer, Events: outbox, Changes: changes, Audit: auditSink, Activity: journal,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, HLC: hybrid,
		}.Descriptor(),
		work.SetEntryPartOf{Writer: partOfWriter}.Descriptor(),
		work.ClearEntryPartOf{Writer: partOfWriter}.Descriptor(),
		work.ListEntryParts{
			Items: items, Containers: containers, Authorizer: authorizer, Reading: partsReading,
			UnitOfWork: unitOfWork,
		}.Descriptor(),
		identity.InviteAccount{
			Accounts: accounts, Authorizer: authorizer, Notifier: jobs, Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Domains: domains,
			Text: forms, Links: invitationLinks(cfg, signInStore, unitOfWork), People: quotaGuard,
		}.Descriptor(),
		identity.RenewInvitation{
			Accounts: accounts, Authorizer: authorizer, Held: postgres.NewMembershipRepository(),
			Notifier: jobs, Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
			Links: invitationLinks(cfg, signInStore, unitOfWork), People: quotaGuard,
			HandOver: handOverLinks(cfg, signInStore, unitOfWork),
			Jobs:     postgres.NewInvitationJobRepository(), StepUp: stepUpVerifier,
		}.Descriptor(),
		identity.GetOwnAccount{
			Accounts: accounts, UnitOfWork: unitOfWork, Recovery: mfaStore, Enrollments: mfaStore,
			Keys:     sessionWriter.Keys,
			Factor:   sessionWriter,
			Password: sessionWriter,
			// The same reading a private hub of one's own is decided on (ADR-0073 §2).
			Access:        postgres.NewMembershipRepository(),
			Portals:       postgres.NewMembershipRepository(),
			Undeliverable: postgres.NewMailUndeliverableRepository(),
		}.Descriptor(),
		identity.ClearOwnMailUndeliverable{
			Marks: postgres.NewMailUndeliverableRepository(), Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		}.Descriptor(),
		identity.ReadOwnSettings{Accounts: accounts, UnitOfWork: unitOfWork, Resolver: signInPolicyResolver}.Descriptor(),
		identity.GetAccount{Members: authorizer, Accounts: accounts, UnitOfWork: unitOfWork}.Descriptor(),
		identity.ResolveAccounts{Members: authorizer, Accounts: accounts, UnitOfWork: unitOfWork}.Descriptor(),
		identity.ReadInvitationDeliveries{
			Jobs: postgres.NewInvitationJobRepository(), Accounts: accounts,
			Authorizer: authorizer, UnitOfWork: unitOfWork,
		}.Descriptor(),
		identity.ReadSignInDetails{
			Details: postgres.NewAccountRepository(), Authorizer: authorizer, UnitOfWork: unitOfWork,
		}.Descriptor(),
		identity.CreateManagedAccount{
			Managed: postgres.NewAccountRepository(), Authorizer: authorizer,
			Grant: identity.GrantMembership{
				Grants: grants, Accounts: accounts, Groups: groups, Hubs: postgres.NewHubLockRepository(),
				Authorizer: authorizer, Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
				StepUp: identity.StepUpVerifier{Writer: sessionWriter}, Platform: platformEvents,
			},
			Rule: signInPolicyResolver, Passwords: passwords, Entropy: clockadapter.CryptoRandom{},
			Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
			Text: forms, People: quotaGuard,
		}.Descriptor(),
		identity.IssueStartPassword{
			Accounts: accounts, StartPasswords: postgres.NewAccountRepository(), Sessions: sessions,
			Authorizer: authorizer, Held: postgres.NewMembershipRepository(),
			StepUp:    identity.StepUpVerifier{Writer: sessionWriter},
			Passwords: passwords, Entropy: clockadapter.CryptoRandom{}, Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		}.Descriptor(),
		identity.ResetSecondFactor{
			Accounts: accounts, Enrollments: mfaStore, Recovery: mfaStore, Keys: sessionWriter.Keys,
			Sessions: sessions, Pending: postgres.NewAccountRepository(),
			Authorizer: authorizer, Held: postgres.NewMembershipRepository(),
			StepUp:  identity.StepUpVerifier{Writer: sessionWriter},
			Notices: wayInNotices, Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		}.Descriptor(),
		identity.RequestAddress{
			Requests: addressRequests, Authorizer: authorizer, Held: postgres.NewMembershipRepository(),
			Notifier: jobs, Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Domains: domains,
			Door: passwordWriter,
		}.Descriptor(),
		identity.UpdateAccountPreferences{
			Accounts: accounts, Authorizer: authorizer, Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, Floor: schemaLedger, GateMigration: levelsMigration,
		}.Descriptor(),
		identity.UpdateOwnAccount{
			Accounts: accounts, Names: accounts, Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, Text: forms,
		}.Descriptor(),
		identity.SetOwnAvatar{
			Accounts: accounts, Avatars: accounts, Objects: mediaObjects, Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		}.Descriptor(),
		identity.RemoveOwnAvatar{
			Accounts: accounts, Avatars: accounts, Objects: mediaObjects, Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		}.Descriptor(),
		identity.ListStars{Stars: starService}.Descriptor(),
		identity.ReplaceStars{Stars: starService}.Descriptor(),
		identity.ListNotificationPreferences{
			Accounts: accounts, Preferences: notificationPreferences, Authorizer: authorizer,
			UnitOfWork: unitOfWork,
		}.Descriptor(),
		identity.SetNotificationPreference{
			Accounts: accounts, Preferences: notificationPreferences, Authorizer: authorizer,
			Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		}.Descriptor(),
		identity.ListMemberships{
			Grants: grants, Containers: containers, Items: items,
			Authorizer: authorizer, Permits: authorizer, Grantable: authorizer, UnitOfWork: unitOfWork,
		}.Descriptor(),
		identity.GrantMembership{
			Grants: grants, Accounts: accounts, Groups: groups, Hubs: postgres.NewHubLockRepository(),
			Authorizer: authorizer, Audit: auditSink, UnitOfWork: unitOfWork,
			Clock: clockadapter.System{}, IDs: ids,
			StepUp: identity.StepUpVerifier{Writer: sessionWriter},
			// The person given the role is told in the grant's transaction (UC-NOT-01 check 9).
			Notices: notification.RecordRoleGranted{
				Notifications: notifications, Accounts: accounts, Preferences: notificationPreferences,
				Jobs: jobs, Clock: clockadapter.System{}, IDs: ids, Signals: metrics,
			},
			Platform: platformEvents,
		}.Descriptor(),
		identity.RevokeMembership{
			Grants: grants, Authorizer: authorizer, Revocations: revocations, LastMember: lastMember,
			Owners:     grants,
			Audit:      auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{},
			StepUp:   identity.StepUpVerifier{Writer: sessionWriter},
			Platform: platformEvents,
		}.Descriptor(),
		identity.ListRoles{Roles: customRoles}.Descriptor(),
		identity.CreateRole{Roles: customRoles}.Descriptor(),
		identity.ChangeRole{Roles: customRoles}.Descriptor(),
		identity.DeleteRole{Roles: customRoles}.Descriptor(),
		identity.GrantRole{Roles: customRoles, Grants: identity.GrantMembership{
			Accounts: accounts, Groups: groups, Hubs: postgres.NewHubLockRepository(),
		}}.Descriptor(),
		identity.RevokeRoleGrant{Roles: customRoles}.Descriptor(),
		identity.ExplainAccess{
			Roles: customRoles, Containers: containers, Items: items, Entries: authorizer, Agents: agentStore,
			Administration: postgres.NewMembershipRepository(), Accounts: accounts, Members: authorizer,
		}.Descriptor(),
		identity.ListGroups{Members: authorizer, Groups: groups, UnitOfWork: unitOfWork}.Descriptor(),
		identity.GetGroup{Members: authorizer, Groups: groups, Grants: grants, Grantable: authorizer, UnitOfWork: unitOfWork}.Descriptor(),
		identity.CreateGroup{
			Groups: groups, Accounts: accounts, Authorizer: authorizer, Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Text: forms,
		}.Descriptor(),
		identity.UpdateGroup{
			Groups: groups, Accounts: accounts, Grants: grants, Authorizer: authorizer, Revocations: revocations,
			Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, Text: forms,
			Owners: grants, StepUp: identity.StepUpVerifier{Writer: sessionWriter}, Platform: platformEvents,
			Notices: customRoles,
		}.Descriptor(),
		identity.DeleteGroup{
			Groups: groups, Grants: grants, Authorizer: authorizer, Revocations: revocations, Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, Owners: grants,
			StepUp: identity.StepUpVerifier{Writer: sessionWriter}, Platform: platformEvents,
			Notices: customRoles,
		}.Descriptor(),
		identity.ChangePassword{Writer: passwordWriter}.Descriptor(),
		identity.CheckPassword{Writer: passwordWriter}.Descriptor(),
		identity.ForgetPassword{
			Writer: passwordWriter, Notifier: jobs, Tenants: signInStore,
			Multi: cfg.Tenancy == envport.TenancyMulti,
		}.Descriptor(),
		identity.ResetPassword{Writer: passwordWriter}.Descriptor(),
		identity.ConfirmAddress{
			Requests: addressRequests, Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		}.Descriptor(),
		identity.SetPasswordAndSignIn{Writer: passwordWriter}.Descriptor(),
		identity.RegenerateRecoveryCodes{Writer: sessionWriter}.Descriptor(),
		identity.StartViewAs{
			Accounts: accounts, Sessions: postgres.NewSessionRepository(), Held: postgres.NewMembershipRepository(),
			Authorizer: authorizer, Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		}.Descriptor(),
		identity.GetViewAs{}.Descriptor(),
		identity.EndViewAs{
			Sessions: postgres.NewSessionRepository(), Audit: auditSink, UnitOfWork: unitOfWork,
			Clock: clockadapter.System{},
		}.Descriptor(),
		identity.ElevateSession{
			Writer: sessionWriter, Operators: operators,
			Journal: postgres.NewInstanceJournal(cursors), UnitOfWork: unitOfWork,
			Clock: clockadapter.System{}, IDs: ids,
		}.Descriptor(),
		signInRules.Descriptor(),
		identity.SignIn{Writer: sessionWriter}.Descriptor(),
		identity.RefreshSession{Writer: sessionWriter}.Descriptor(),
		identity.ListSessions{Writer: sessionWriter}.Descriptor(),
		identity.RevokeSession{Writer: sessionWriter}.Descriptor(),
		identity.RevokeAllSessions{Writer: sessionWriter}.Descriptor(),
		identity.RevokeOtherSessions{Writer: sessionWriter}.Descriptor(),
		syncservice.ListSyncDevices{Writer: deviceWriter}.Descriptor(),
		syncservice.ForgetSyncDevice{Writer: deviceWriter}.Descriptor(),
		identity.RedeemInvitation{
			Writer: sessionWriter, Passwords: &passwordWriter,
			// The provisioned owner's untouched defaults, in the owner's language, else the one the
			// card was read in - which then becomes the owner's.
			Seed: adminservice.LocaliseSeed{
				Locales: renderer, Tenants: provisioning.Tenants,
				Containers: containers, Buckets: buckets, Labels: labels,
				Events: outbox, Changes: changes, Renderer: renderer, Text: forms, IDs: ids, HLC: hybrid,
			},
			Accounts: accounts,
		}.Descriptor(),
		identity.SetUpInstallation{
			Writer: sessionWriter, Passwords: &passwordWriter, Codes: setupCodes,
			Seeder: provisioning, Owners: signInStore, Operators: operators,
			Journal: postgres.NewInstanceJournal(cursors),
			Domains: domains, Text: forms, Tenancy: cfg.Tenancy,
			WorkspaceHosts: cfg.WorkspaceHosts, InstallationHost: installationHost,
			Instance: postgres.NewInstanceSettingRepository(),
		}.Descriptor(),
		identity.CompleteSignIn{Writer: sessionWriter}.Descriptor(),
		identity.EnrollTotp{Writer: sessionWriter}.Descriptor(),
		identity.ConfirmTotp{Writer: sessionWriter}.Descriptor(),
		identity.DisableTotp{Writer: sessionWriter}.Descriptor(),
		identity.StartAuthenticatorReplacement{Writer: sessionWriter}.Descriptor(),
		identity.ConfirmAuthenticatorReplacement{Writer: sessionWriter}.Descriptor(),
		identity.StepUp{Writer: sessionWriter}.Descriptor(),
		identity.StartProviderStepUp{Writer: sessionWriter}.Descriptor(),
		identity.StartPasskeyStepUp{Writer: sessionWriter}.Descriptor(),
		identity.RegisterOauthClient{Writer: oauthWriter}.Descriptor(),
		identity.ListOauthClients{Writer: oauthWriter}.Descriptor(),
		identity.ReadOauthClient{Writer: oauthWriter}.Descriptor(),
		identity.DeleteOauthClient{Writer: oauthWriter}.Descriptor(),
		identity.AuthorizeOauthClient{Writer: oauthWriter}.Descriptor(),
		identity.ExchangeOauthCode{Writer: oauthWriter}.Descriptor(),
		identity.ListOauthGrants{Writer: oauthWriter}.Descriptor(),
		identity.RevokeOauthGrant{Writer: oauthWriter}.Descriptor(),
		identity.ReadWorkspace{Writer: workspaceWriter}.Descriptor(),
		identity.ReadWorkspaceLook{Writer: workspaceWriter}.Descriptor(),
		identity.UpdateWorkspace{Writer: workspaceWriter}.Descriptor(),
		identity.SetWorkspaceHeader{Brander: workspaceBrander}.Descriptor(),
		identity.SetWorkspacePicture{Brander: workspaceBrander}.Descriptor(),
		identity.RemoveWorkspacePicture{Brander: workspaceBrander}.Descriptor(),
		identity.ConfigureIdentityProvider{Writer: identityProviderWriter}.Descriptor(),
		identity.ShowLdapDirectory{Directories: ldapDirectories}.Descriptor(),
		identity.ConfigureLdapDirectory{Directories: ldapDirectories}.Descriptor(),
		identity.RemoveLdapDirectory{Directories: ldapDirectories}.Descriptor(),
		identity.SyncLdapDirectory{Directories: ldapDirectories}.Descriptor(),
		identity.ListIdentityProviders{Writer: identityProviderWriter}.Descriptor(),
		identity.CountAccountsWithoutProvider{
			Writer: identityProviderWriter, External: postgres.NewExternalAccountRepository(),
		}.Descriptor(),
		identity.ReadIdentityProvider{Writer: identityProviderWriter}.Descriptor(),
		identity.ConfigureFirstIdentityProvider{Writer: identityProviderWriter}.Descriptor(),
		identity.OfferIdentityProvider{
			Writer: identityProviderWriter, Workspaces: postgres.NewWorkspaceSettingsRepository(),
		}.Descriptor(),
		identity.RemoveIdentityProvider{Writer: identityProviderWriter}.Descriptor(),
		identity.ListIdentityProviderPresets{Writer: identityProviderWriter}.Descriptor(),
		adminservice.ListInstanceIdentityProviders{Writer: instanceProviderWriter}.Descriptor(),
		adminservice.ConfigureInstanceIdentityProvider{Writer: instanceProviderWriter}.Descriptor(),
		adminservice.RemoveInstanceIdentityProvider{Writer: instanceProviderWriter}.Descriptor(),
		adminservice.WithdrawInstanceIdentityProvider{Writer: instanceProviderWriter}.Descriptor(),
		adminservice.CancelInstanceIdentityProviderWithdrawal{Writer: instanceProviderWriter}.Descriptor(),
		adminservice.ListInstanceAiProviders{Writer: instanceAiWriter}.Descriptor(),
		adminservice.ConfigureInstanceAiProvider{Writer: instanceAiWriter}.Descriptor(),
		adminservice.RemoveInstanceAiProvider{Writer: instanceAiWriter}.Descriptor(),
		adminservice.ListInstanceBackupTargets{Writer: instanceTargetWriter}.Descriptor(),
		adminservice.CreateInstanceBackupTarget{Writer: instanceTargetWriter}.Descriptor(),
		adminservice.TestInstanceBackupTarget{Writer: instanceTargetWriter}.Descriptor(),
		adminservice.DeleteInstanceBackupTarget{Writer: instanceTargetWriter}.Descriptor(),
		integrationservice.ConfigureAiProvider{Writer: aiProviderWriter}.Descriptor(),
		integrationservice.ReadAiSource{Writer: aiSourceWriter}.Descriptor(),
		integrationservice.ChooseAiSource{Writer: aiSourceWriter}.Descriptor(),
		// What a person reads before asking AI: the chosen source's day, never a number.
		integrationservice.ReadAiBudgetState{
			Choices: postgres.NewAiChoiceRepository(), Budget: quotaGuard,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		}.Descriptor(),
		integrationservice.SetAiPersonOptOut{Writer: aiSourceWriter}.Descriptor(),
		integrationservice.SetAiArrivalProposals{Writer: aiSourceWriter}.Descriptor(),
		integrationservice.ReadAiProvider{Writer: aiProviderWriter}.Descriptor(),
		integrationservice.RemoveAiProvider{Writer: aiProviderWriter}.Descriptor(),
		suggestionservice.ListSuggestions{Cases: suggestionCases}.Descriptor(),
		suggestionservice.AcceptSuggestion{Cases: suggestionCases}.Descriptor(),
		suggestionservice.DismissSuggestion{Cases: suggestionCases}.Descriptor(),
		suggestionservice.SuggestDecomposition{
			Cases: suggestionCases,
			AI:    suggestionservice.Availability{Providers: budgetedAi},
			Queue: jobs,
		}.Descriptor(),
		// automation.md §1.3's three AI actions. An automation action is a use case, so these
		// exist here or a rule cannot name them.
		suggestionservice.AiSuggestFields{
			Cases: suggestionCases,
			AI:    suggestionservice.Availability{Providers: budgetedAi},
			Queue: jobs,
		}.Descriptor(),
		suggestionservice.AiSummarize{
			Cases: suggestionCases,
			AI:    suggestionservice.Availability{Providers: budgetedAi},
			Queue: jobs,
		}.Descriptor(),
		suggestionservice.AiClassify{
			Cases: suggestionCases,
			AI:    suggestionservice.Availability{Providers: budgetedAi},
			Queue: jobs,
		}.Descriptor(),
		suggestionservice.AiSummarizeThread{
			Cases: suggestionCases,
			AI:    suggestionservice.Availability{Providers: budgetedAi},
			Queue: jobs,
		}.Descriptor(),
		suggestionservice.AiSummarizeContainer{
			Cases: suggestionCases,
			AI:    suggestionservice.Availability{Providers: budgetedAi},
			Queue: jobs,
		}.Descriptor(),
		suggestionservice.AiGenerateTemplate{
			Cases: suggestionCases,
			AI:    suggestionservice.Availability{Providers: budgetedAi},
			Queue: jobs,
		}.Descriptor(),
		suggestionservice.DescribeRule{
			Cases: suggestionCases,
			AI:    suggestionservice.Availability{Providers: budgetedAi},
			Queue: jobs,
		}.Descriptor(),
		suggestionservice.MakeEntries{
			Cases: suggestionCases,
			AI:    suggestionservice.Availability{Providers: budgetedAi},
			Queue: jobs,
		}.Descriptor(),
		suggestionservice.AskWorkspace{
			Cases: suggestionCases,
			AI:    suggestionservice.Availability{Providers: budgetedAi},
			Queue: jobs,
		}.Descriptor(),
		// The one that asks nothing of a provider: no `AI`, no `Queue`, and no provider
		// anywhere in its dependencies - which is what makes "no budget is spent" structural.
		suggestionservice.SuggestDuplicates{
			Cases:      suggestionCases,
			Neighbours: postgres.NewEmbeddingRepository(),
			Semantic:   postgres.NewSemanticSearchRepository(),
			Reader:     authorizer,
			IDs:        ids,
			Floor:      cfg.AI.DuplicateThreshold,
		}.Descriptor(),
		// Duplicates of a title before it is an entry: the search's own embedding of typed words,
		// so the consent, the kept-out rule and the short wait are the search's.
		suggestionservice.FindDuplicatesByTitle{
			Meaning: work.SearchMeaning{
				Providers: budgetedAi, Semantic: postgres.NewSemanticSearchRepository(),
				UnitOfWork: unitOfWork, Kept: keptOut, Memo: searchMemo,
			},
			Neighbours: postgres.NewEmbeddingRepository(),
			Reader:     authorizer,
			Items:      items,
			UnitOfWork: unitOfWork,
			Floor:      cfg.AI.DuplicateThreshold,
		}.Descriptor(),
		identity.StartOidcSignIn{Writer: oidcWriter}.Descriptor(),
		identity.CompleteOidcSignIn{Writer: oidcWriter}.Descriptor(),
		// Where a provider's return belongs: the workspace's own address in multi-tenant
		// operation, where the flow began (multi-tenancy.md §3).
		identity.LocateOidcFlow{
			Flows:   postgres.NewOidcFlowRepository(security.NewOidcFlowHasher(cfg.SecretKey)),
			Address: workspaceAddress(cfg), UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		}.Descriptor(),
		// And a mailbox's, a calendar push's or a file store's provider return, the same way.
		identity.LocateConnectorReturn{
			Awaited: map[string]identity.AwaitedReturns{
				identity.ConnectorMailbox:      postgres.NewMailboxAuthorizationRepository(),
				identity.ConnectorCalendarPush: postgres.NewCalendarPushRepository(),
				identity.ConnectorFileStore:    postgres.NewFileStoreConnectionRepository(),
			},
			Address: workspaceAddress(cfg), UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		}.Descriptor(),
		identity.CompleteLink{Writer: oidcWriter}.Descriptor(),
		// Connecting a provider from a signed-in session (ADR-0078 §1).
		identity.StartProviderConnect{
			Writer: oidcWriter, StepUp: identity.StepUpVerifier{Writer: sessionWriter},
		}.Descriptor(),
		identity.CompleteProviderConnect{Writer: oidcWriter}.Descriptor(),
		identity.ListOwnIdentities{Writer: oidcWriter}.Descriptor(),
		identity.ListOwnPasskeys{Writer: passkeyWriter}.Descriptor(),
		identity.StartPasskeyRegistration{Writer: passkeyWriter}.Descriptor(),
		identity.CompletePasskeyRegistration{Writer: passkeyWriter}.Descriptor(),
		identity.StartPasskeyEnrollment{Writer: passkeyWriter}.Descriptor(),
		identity.CompletePasskeyEnrollment{Writer: passkeyWriter}.Descriptor(),
		identity.StartPasskeySignIn{Writer: passkeySignInWriter}.Descriptor(),
		identity.CompletePasskeySignIn{Writer: passkeySignInWriter}.Descriptor(),
		identity.RenameOwnPasskey{Writer: passkeyWriter}.Descriptor(),
		identity.RemoveOwnPasskey{Writer: passkeyWriter}.Descriptor(),
		identity.AgreeToTerms{Writer: sessionWriter, Arrivals: oidcWriter}.Descriptor(),
		identity.InspectInvitation{Writer: sessionWriter}.Descriptor(),
		identity.CreateAccessToken{Writer: accessTokenWriter}.Descriptor(),
		identity.ListAccessTokens{Writer: accessTokenWriter}.Descriptor(),
		identity.RevokeAccessToken{Writer: accessTokenWriter}.Descriptor(),
		identity.CreateServiceAccount{Accounts: serviceAccounts}.Descriptor(),
		identity.ListServiceAccounts{Accounts: serviceAccounts}.Descriptor(),
		integrationservice.CreateWebhookSubscription{Writer: webhookWriter, Quota: quotaGuard}.Descriptor(),
		integrationservice.GetWebhookSubscription{Writer: webhookWriter}.Descriptor(),
		integrationservice.ListWebhookSubscriptions{Writer: webhookWriter}.Descriptor(),
		integrationservice.UpdateWebhookSubscription{Writer: webhookWriter}.Descriptor(),
		integrationservice.DeleteWebhookSubscription{Writer: webhookWriter}.Descriptor(),
		integrationservice.ListWebhookDeliveries{Writer: webhookWriter}.Descriptor(),
		integrationservice.ReplayWebhookDelivery{Writer: webhookWriter, Jobs: jobs}.Descriptor(),
		integrationservice.SendWebhook{Writer: webhookWriter, Jobs: jobs, Events: outbox}.Descriptor(),
		notification.NotifyAccount{Desk: noticeDesk}.Descriptor(),
		notification.NotifyGroup{Desk: noticeDesk}.Descriptor(),
		notification.NotifyRole{Desk: noticeDesk}.Descriptor(),
		integrationservice.RotateWebhookSecret{Writer: webhookWriter}.Descriptor(),
		automationservice.CreateRule{Writer: ruleWriter}.Descriptor(),
		automationservice.GetRule{Writer: ruleWriter}.Descriptor(),
		automationservice.ListRules{Writer: ruleWriter}.Descriptor(),
		automationservice.UpdateRule{Writer: ruleWriter}.Descriptor(),
		automationservice.EnableRule{Writer: ruleWriter}.Descriptor(),
		automationservice.DisableRule{Writer: ruleWriter}.Descriptor(),
		automationservice.DeleteRule{Writer: ruleWriter}.Descriptor(),
		automationservice.TriggerRuleManually{
			Rules:   postgres.NewAutomationRuleRepository(cursors),
			Entries: items, Containers: containers,
			Jobs: jobs, Authorizer: authorizer, Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
		}.Descriptor(),
		automationservice.RotateInboundTrigger{
			Rules:      postgres.NewAutomationRuleRepository(cursors),
			Inbound:    automationInbound,
			Authorizer: authorizer, Audit: auditSink, UnitOfWork: unitOfWork,
			Clock: clockadapter.System{}, Entropy: clockadapter.CryptoRandom{},
		}.Descriptor(),
		automationservice.ListRuleRuns{Reader: ruleReader}.Descriptor(),
		automationservice.GetRuleRun{Reader: ruleReader}.Descriptor(),
		automationservice.HttpRequest{
			Jobs: jobs, Authorizer: authorizer, Encryptor: encryptor,
			Conditions: celexpression.New(), Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
		}.Descriptor(),
		automationservice.TestRule{
			Rules:     postgres.NewAutomationRuleRepository(cursors),
			Catalogue: ruleCatalogue, Conditions: celexpression.New(),
			Entries: items, Containers: containers, Labels: itemLabels, Members: itemMembers, Links: entryLinks,
			Authorizer: authorizer, Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Text: forms,
		}.Descriptor(),
		ruleCheck.Descriptor(),
		automationservice.ReplayRuleRun{
			Runs:  postgres.NewAutomationRunRepository(cursors),
			Rules: postgres.NewAutomationRuleRepository(cursors),
			Jobs:  jobs, Authorizer: authorizer, Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
		}.Descriptor(),
		jumbleservice.SubmitJumbleEntry{Writer: jumbleWriter}.Descriptor(),
		jumbleservice.ListJumbleEntries{Writer: jumbleWriter}.Descriptor(),
		jumbleservice.GetJumbleEntry{Writer: jumbleWriter}.Descriptor(),
		jumbleservice.ConvertJumbleEntry{
			Writer: jumbleWriter, Catalogue: ruleCatalogue, Origins: items,
		}.Descriptor(),
		jumbleservice.FileJumbleEntryAsNote{Writer: jumbleWriter, Catalogue: ruleCatalogue}.Descriptor(),
		jumbleservice.DismissJumbleEntry{Writer: jumbleWriter}.Descriptor(),
		jumbleservice.SuggestFromJumbleEntry{
			Writer: jumbleWriter,
			AI:     suggestionservice.Availability{Providers: budgetedAi},
			Queue:  jobs, Kept: keptOut,
		}.Descriptor(),
		jumbleservice.CommentJumbleEntry{Writer: jumbleWriter, Catalogue: ruleCatalogue}.Descriptor(),
		voiceservice.ShowVoiceSettings{Writer: voiceWriter}.Descriptor(),
		voiceservice.SaveVoiceSettings{Writer: voiceWriter}.Descriptor(),
		voiceservice.TryVoiceSentence{Writer: voiceWriter}.Descriptor(),
		voiceservice.ShowAlexaModel{Writer: voiceWriter}.Descriptor(),
		mailservice.ShowMailSettings{Writer: mailWriter}.Descriptor(),
		mailservice.SaveMailSettings{Writer: mailWriter}.Descriptor(),
		mailservice.ListMailReceipts{Writer: mailWriter}.Descriptor(),
		mailservice.SetCollectionHandle{Writer: mailWriter}.Descriptor(),
		mailservice.ListMailboxes{Boxes: mailBoxes}.Descriptor(),
		mailservice.ConnectMailbox{Boxes: mailBoxes}.Descriptor(),
		mailservice.CheckMailbox{Boxes: mailBoxes}.Descriptor(),
		mailservice.RemoveMailbox{Boxes: mailBoxes}.Descriptor(),
		mailservice.AuthorizeMailbox{Boxes: mailBoxes}.Descriptor(),
		mailservice.CompleteMailboxAuthorization{Boxes: mailBoxes}.Descriptor(),
		jumbleservice.RotateJumbleIntake{
			Intake:     jumbleIntake,
			Authorizer: authorizer, Audit: auditSink, UnitOfWork: unitOfWork,
			Clock: clockadapter.System{}, Entropy: clockadapter.CryptoRandom{},
		}.Descriptor(),
		integrationservice.PollTriggerEvents{
			Events: outbox, Policies: lifecycleStore, Reach: authorizer, Members: authorizer,
			Cursors:   security.NewTriggerCursorCodec(cfg.SecretKey),
			Rendering: cloudEventRendering{source: cfg.BaseURL},
			// The pull half renders through the very function the push half delivers, so that one
			// schema really is two transports rather than two renderings that agree for now.
			UnitOfWork: unitOfWork, Clock: clockadapter.System{},
			Lag: cfg.Queue.TriggerPollLag,
		}.Descriptor(),
		createContainer.Descriptor(),
		work.CreateWorkItem{
			Options:      modules,
			PartOf:       partOfWriter,
			Workflow:     workflowGate,
			Gate:         entryGate,
			Items:        items,
			Quota:        quotaGuard,
			Buckets:      buckets,
			Containers:   containers,
			Profiles:     profiles,
			Authorizer:   authorizer,
			Ownership:    authorizer,
			Events:       outbox,
			Changes:      changes,
			Audit:        auditSink,
			Activity:     journal,
			UnitOfWork:   unitOfWork,
			Clock:        clockadapter.System{},
			IDs:          ids,
			HLC:          hybrid,
			AutoAssign:   autoAssign,
			DueDates:     dueDateWriter,
			Labels:       itemLabelWriter,
			Members:      itemMemberWriter,
			Covers:       coverWriter,
			CustomFields: setCustomField,
			EntryTypes:   entryTypes,
			Text:         forms,
			Structure:    structures,
			Flow:         flowGate,
			Boards:       boards,
		}.Descriptor(),
		updateWorkItem.Descriptor(),
		work.DropItemOnColumn{
			Update: updateWorkItem,
			Step:   work.TakeStep{Completion: completion, Rules: stepRules, Approvals: stepApprovals, Options: modules},
		}.Descriptor(),
		work.DropItemOnGroup{
			Items: items, Containers: containers, Fields: customFields, Weeks: queryWeeks,
			Operations: groupDrops, Authorizer: authorizer, Audit: auditSink, UnitOfWork: unitOfWork,
			Clock: clockadapter.System{},
		}.Descriptor(),
		work.RenameContainer{Writer: containerWriter}.Descriptor(),
		work.UpdateContainerPolicies{Writer: containerWriter}.Descriptor(),
		work.SetContainerStructure{
			Writer: containerWriter, Structure: structures, Epochs: postgres.NewEpochRepository(),
			Labels: labels, Ladders: ladderGate, Placement: boardPlacement, Apply: applyLadderChange,
			Flatten: work.StructureFlattener{
				Placement: placement, Labels: itemLabelWriter, NewLabels: createLabel, Shapes: items, Flat: items,
			},
		}.Descriptor(),
		work.PreviewContainerStructure{
			Set: work.SetContainerStructure{
				Writer: containerWriter, Structure: structures, Labels: labels, Ladders: ladderGate,
				Apply: applyLadderChange,
			},
			Shapes: items, Reader: authorizer,
		}.Descriptor(),
		work.SetWorkspaceStructure{
			Structure: structures, Authorizer: authorizer, Changes: changes,
			Epochs: postgres.NewEpochRepository(), Audit: auditSink, UnitOfWork: unitOfWork,
			Clock: clockadapter.System{}, HLC: hybrid, Text: forms, Ladders: ladderGate,
			Placement: boardPlacement, Apply: applyLadderChange,
		}.Descriptor(),
		work.PreviewWorkspaceStructure{
			Set: work.SetWorkspaceStructure{
				Structure: structures, Authorizer: authorizer, UnitOfWork: unitOfWork, Text: forms, Ladders: ladderGate,
				Apply: applyLadderChange,
			},
			Shapes: items, Reader: authorizer,
		}.Descriptor(),
		work.SavePreset{Desk: presetDesk}.Descriptor(),
		work.ChangePreset{Desk: presetDesk}.Descriptor(),
		work.WithdrawPreset{Desk: presetDesk}.Descriptor(),
		work.CloseStarter{Starter: starterKept}.Descriptor(),
		work.ApplyStarter{
			Starter: starterKept, Containers: createContainer, Templates: configservice.StarterTemplates{Desk: configDesk},
			Samples: configservice.StarterTemplates{Desk: configDesk},
		}.Descriptor(),
		work.CreateHubFromTemplate{
			Containers: createContainer, Templates: configservice.StarterTemplates{Desk: configDesk},
		}.Descriptor(),
		work.ListPrivateHubs{
			Hubs: postgres.NewPrivateHubRepository(), Policies: lifecycleStore,
			Authorizer: authorizer, UnitOfWork: unitOfWork,
			Accesses: postgres.NewEmergencyAccessRepository(), Owners: authorizer, Clock: clockadapter.System{},
		}.Descriptor(),
		work.ListPrivateHubAccesses{
			Accesses: postgres.NewEmergencyAccessRepository(), Authorizer: authorizer, UnitOfWork: unitOfWork,
		}.Descriptor(),
		work.ListEmergencyNotices{
			Accesses: postgres.NewEmergencyAccessRepository(), UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		}.Descriptor(),
		work.AcknowledgeEmergencyNotice{
			Accesses: postgres.NewEmergencyAccessRepository(), Audit: auditSink, UnitOfWork: unitOfWork,
			Clock: clockadapter.System{},
		}.Descriptor(),
		work.OpenPrivateHub{
			Accesses: postgres.NewEmergencyAccessRepository(), Hubs: postgres.NewHubLockRepository(),
			// Every member told in the transaction that opens the hub (ADR-0073 §4).
			Notices: notification.RecordEmergencyAccess{
				Notifications: notifications, Accounts: accounts, Preferences: notificationPreferences,
				Jobs: jobs, Clock: clockadapter.System{}, IDs: ids,
			},
			Authorizer: authorizer, StepUp: identity.StepUpVerifier{Writer: sessionWriter},
			Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
		}.Descriptor(),
		work.SetHubPrivacy{
			Writer: containerWriter, Hubs: postgres.NewHubLockRepository(), Revocations: revocations,
			PrivateHubs: signInPolicyResolver,
		}.Descriptor(),
		work.ArchiveContainer{Writer: containerWriter}.Descriptor(),
		work.UnarchiveContainer{Writer: containerWriter}.Descriptor(),
		work.MoveContainer{Writer: containerWriter, Revocations: revocations, Structure: structures, EntryTypes: entryTypes, Workflows: workflows, Levels: postgres.NewLevelRepository()}.Descriptor(),
		work.PreviewContainerMove{
			Move:    work.MoveContainer{Writer: containerWriter, Revocations: revocations, Structure: structures, EntryTypes: entryTypes, Workflows: workflows, Levels: postgres.NewLevelRepository()},
			Permits: authorizer, Leftovers: postgres.MovePreviewRepository{},
		}.Descriptor(),
		work.ReorderContainer{Writer: containerWriter}.Descriptor(),
		work.TrashContainer{Writer: containerWriter}.Descriptor(),
		work.RestoreContainer{Writer: containerWriter}.Descriptor(),
		work.CreateBucket{
			Buckets:    buckets,
			Containers: containers,
			Authorizer: authorizer,
			Events:     outbox,
			Changes:    changes,
			Audit:      auditSink,
			UnitOfWork: unitOfWork,
			Clock:      clockadapter.System{},
			IDs:        ids,
			HLC:        hybrid,
			Text:       forms,
		}.Descriptor(),
		work.ListBuckets{
			Buckets: buckets, Containers: containers, Authorizer: authorizer, UnitOfWork: unitOfWork,
			Statuses: boards.Statuses,
		}.Descriptor(),
		work.UpdateBucket{Writer: bucketWriter}.Descriptor(),
		work.ReorderBucket{Writer: bucketWriter}.Descriptor(),
		work.DeleteBucket{Writer: bucketWriter}.Descriptor(),
		createLabel.Descriptor(),
		work.ListLabels{
			Labels: labels, Containers: containers, Authorizer: authorizer, UnitOfWork: unitOfWork,
		}.Descriptor(),
		work.UpdateLabel{Writer: labelWriter}.Descriptor(),
		work.DeleteLabel{Writer: labelWriter}.Descriptor(),
		work.RestoreLabel{Writer: labelWriter}.Descriptor(),
		work.AddLabel{Writer: itemLabelWriter}.Descriptor(),
		work.RemoveLabel{Writer: itemLabelWriter}.Descriptor(),
		work.AssignWorkItem{Assignment: assignment}.Descriptor(),
		work.UnassignWorkItem{Assignment: assignment}.Descriptor(),
		autoAssign.Descriptor(),
		work.AddComment{Writer: commentWriter}.Descriptor(),
		work.EditComment{Writer: commentWriter}.Descriptor(),
		work.DeleteComment{Writer: commentWriter}.Descriptor(),
		work.AddMember{Writer: itemMemberWriter}.Descriptor(),
		work.RemoveMember{Writer: itemMemberWriter}.Descriptor(),
		work.GetContainer{
			Containers: containers, Authorizer: authorizer, UnitOfWork: unitOfWork,
			Structure: structures, Figures: figures, HubFigures: hubFigures, Milestones: milestones,
			Levels: work.StateModes{Boards: boards, Workflow: workflowGate, EntryTypes: entryTypes, Entries: entryGate},
		}.Descriptor(),
		// The authorisation service twice, under two names: Authorize for the level a client named,
		// Permitted for the hub level, which is anchored to nothing and is narrowed to what the actor
		// may see rather than refused outright (ReadContainers.Execute).
		work.ListContainers{
			Containers: containers, Authorizer: authorizer, Reader: authorizer,
			UnitOfWork: unitOfWork, Structure: structures, Figures: figures, HubFigures: hubFigures,
			Milestones: milestones,
			Viewer: work.HubViewer{
				Roles: authorizer, Modules: modules, Reviews: postgres.NewReviewPageRepository(),
				PageReaders: postgres.NewPageRepository(),
				UnitOfWork:  unitOfWork, Clock: clockadapter.System{},
			},
		}.Descriptor(),
		work.ListPresets{
			Profiles: profiles, Presets: presets, Installation: installationPresets, Authorizer: authorizer,
			UnitOfWork: unitOfWork,
		}.Descriptor(),
		work.ListJumbleDestinations{
			Collections: containers, Authorizer: authorizer, Reader: authorizer,
			UnitOfWork: unitOfWork,
		}.Descriptor(),
		work.GetWorkItem{
			Gate:  entryGate,
			Items: items, ItemLabels: itemLabels, Containers: containers,
			Authorizer: authorizer, UnitOfWork: unitOfWork, Parts: partsReading,
		}.Descriptor(),
		// The entry in another language: a read through the entry's own read, then the
		// budgeted provider - so a workspace without consent, without a provider or without
		// budget is refused the way the search's meaning is, and nothing is stored.
		work.AiTranslate{
			Reader: work.GetWorkItem{
				Gate:  entryGate,
				Items: items, ItemLabels: itemLabels, Containers: containers,
				Authorizer: authorizer, UnitOfWork: unitOfWork,
			},
			Providers: budgetedAi, Prompts: aiPrompts, Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, Kept: keptOut,
		}.Descriptor(),
		work.AskQuery{
			Providers: budgetedAi, Prompts: aiPrompts, Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, Kept: keptOut,
		}.Descriptor(),
		work.ListWorkItems{
			Gate:  entryGate,
			Items: items, ItemLabels: itemLabels, Containers: containers,
			Authorizer: authorizer, UnitOfWork: unitOfWork, Parts: partsReading,
		}.Descriptor(),
		work.QueryItems{
			Groups: queryGroups, Time: queryTime, Critical: queryCritical, Levels: queryLevels, Weeks: queryWeeks,
			Collections: containers, Reader: authorizer, Parts: partsReading, GoalPlaces: queryGoalPlaces, GoalsInUse: modules,
			Gate:  entryGate,
			Items: items, ItemLabels: itemLabels, Tallies: postgres.NewItemTallyRepository(), Containers: containers, Fields: customFields,
			Authorizer: authorizer, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		}.Descriptor(),
		work.AggregateItems{
			Query: work.QueryItems{
				Groups: queryGroups, Time: queryTime, Critical: queryCritical, Levels: queryLevels, Weeks: queryWeeks,
				Collections: containers, Reader: authorizer, Parts: partsReading, GoalPlaces: queryGoalPlaces, GoalsInUse: modules,
				Gate:  entryGate,
				Items: items, Containers: containers, Fields: customFields,
				Authorizer: authorizer, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
			},
			Aggregates: items, Collections: containers, Reader: authorizer,
			Shared: postgres.NewMembershipRepository(), Workflows: workflows, Time: timeservice.TimeReach{Keeper: keeper, Modules: modules},
			Pages: knowledgeservice.PageReach{Space: pageSpace},
		}.Descriptor(),
		work.AggregateView{
			Views: savedViews, Containers: containers, Permits: authorizer, UnitOfWork: unitOfWork,
			Aggregate: work.AggregateItems{
				Query: work.QueryItems{
					Groups: queryGroups, Time: queryTime, Critical: queryCritical, Levels: queryLevels, Weeks: queryWeeks,
					Collections: containers, Reader: authorizer, Parts: partsReading, GoalPlaces: queryGoalPlaces, GoalsInUse: modules,
					Gate:  entryGate,
					Items: items, Containers: containers, Fields: customFields,
					Authorizer: authorizer, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
				},
				Aggregates: items, Collections: containers, Reader: authorizer,
				Shared: postgres.NewMembershipRepository(), Workflows: workflows, Time: timeservice.TimeReach{Keeper: keeper, Modules: modules},
				Pages: knowledgeservice.PageReach{Space: pageSpace},
			},
		}.Descriptor(),
		// The authorisation service under three names, because a search asks the question in three
		// shapes: about a hub the client named, about how far the caller reaches into a collection,
		// and about each row of an unanchored page (SearchItems.reach).
		work.SearchItems{
			Groups: queryGroups, Time: queryTime, Critical: queryCritical, Levels: queryLevels, Weeks: queryWeeks,
			Gate:     entryGate,
			Searcher: items, Containers: containers, Fields: customFields,
			Authorizer: authorizer, Anchored: authorizer, Reader: authorizer,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{},
			// The semantic half. Optional four times over - the extension, the provider,
			// the consent, and whether it answers in time - and every one of those is a lexical
			// search rather than a failure.
			Meaning: work.SearchMeaning{
				Providers: budgetedAi, Semantic: postgres.NewSemanticSearchRepository(),
				UnitOfWork: unitOfWork, Kept: keptOut, Memo: searchMemo,
			},
		}.Descriptor(),
		// The index brought current at an administrator's request: what the row's
		// recorded configuration says was built differently from how it would be built today.
		work.ReindexSearch{
			Index: postgres.NewSearchIndexRepository(), Jobs: jobs, Authorizer: authorizer,
			Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		}.Descriptor(),
		work.SwitchBoard{
			Columns: bucketWriter, Workflow: workflowGate,
			Workspaces: postgres.NewWorkspaceSettingsRepository(), Renderer: renderer, Placement: boardPlacement,
		}.Descriptor(),
		work.AddColumns{
			Columns: bucketWriter, Workflow: workflowGate,
			Workspaces: postgres.NewWorkspaceSettingsRepository(), Renderer: renderer, Placement: boardPlacement,
		}.Descriptor(),
		work.RemoveColumns{Columns: bucketWriter, Workflow: workflowGate}.Descriptor(),
		work.ListActivity{
			History: history, Items: items, Containers: containers,
			Authorizer: authorizer, UnitOfWork: unitOfWork, Sight: fieldSight,
		}.Descriptor(),
		work.ListComments{
			Comments: commentWriter.Comments, Items: items, Containers: containers,
			Authorizer: authorizer, UnitOfWork: unitOfWork,
		}.Descriptor(),
		work.CompleteWorkItem{Completion: completion}.Descriptor(),
		work.ReopenWorkItem{Completion: completion}.Descriptor(),
		work.ReadKudos{Desk: kudosDesk}.Descriptor(),
		work.GiveKudos{Desk: kudosDesk}.Descriptor(),
		work.TakeBackKudos{Desk: kudosDesk}.Descriptor(),

		work.MoveWorkItem{Placement: placement}.Descriptor(),
		work.BulkUpdateWorkItems{
			Catalogue: bulkCatalogue, Audit: auditSink, UnitOfWork: unitOfWork,
			Clock: clockadapter.System{},
		}.Descriptor(),
		duplicate.Descriptor(),
		work.ReorderWorkItem{Placement: placement}.Descriptor(),
		work.ArchiveWorkItem{Lifecycle: itemLifecycle}.Descriptor(),
		work.MergeWorkItems{
			Link: work.LinkEntries{Linking: linking}, Archive: work.ArchiveWorkItem{Lifecycle: itemLifecycle},
		}.Descriptor(),
		work.SplitWorkItem{Duplicate: duplicate, Link: work.LinkEntries{Linking: linking}}.Descriptor(),
		work.UnarchiveWorkItem{Lifecycle: itemLifecycle}.Descriptor(),
		work.TrashWorkItem{Lifecycle: itemLifecycle}.Descriptor(),
		work.RestoreWorkItem{Lifecycle: itemLifecycle}.Descriptor(),
		work.ListTrash{
			Trash: trash, Reader: authorizer, UnitOfWork: unitOfWork,
			Policies: lifecycleStore, TombstoneWindow: cfg.Retention.TombstoneWindow,
			Holds: legalHolds.Holds, Contributors: lifecycleStore, Restrictions: privacyStore,
			PageReaders: postgres.NewPageRepository(),
		}.Descriptor(),
		lifecycle.PurgeWorkItem{
			Items: items, Containers: containers, Purger: purger,
			Authorizer: authorizer, UnitOfWork: unitOfWork,
		}.Descriptor(),
		lifecycle.EmptyTrash{
			Purger: purger, Authorizer: authorizer, UnitOfWork: unitOfWork,
			Documents: lifecycle.DocumentSweep{Trash: postgres.DocumentTrash{}, Changes: changes, HLC: hybrid},
		}.Descriptor(),
		lifecycle.CreateRetentionPolicy{Rules: retentionRules}.Descriptor(),
		lifecycle.ListRetentionPolicies{Rules: retentionRules}.Descriptor(),
		lifecycle.UpdateRetentionPolicy{Rules: retentionRules}.Descriptor(),
		lifecycle.DeleteRetentionPolicy{Rules: retentionRules}.Descriptor(),
		lifecycle.PreviewRetentionPolicy{Rules: retentionRules}.Descriptor(),
		lifecycle.PlaceLegalHold{Holds: legalHolds}.Descriptor(),
		lifecycle.ReleaseLegalHold{Holds: legalHolds}.Descriptor(),
		lifecycle.ListLegalHolds{Holds: legalHolds}.Descriptor(),
		// The operator's step of a point-in-time recovery (backup-restore.md §8.5 step 5).
		lifecycle.ReplaceLegalHolds{
			Holds: legalHolds, Workspaces: postgres.NewAdminTenantRepository(),
			Archive: backupservice.ArchivedHolds{Restorer: backupRestorer, Keys: encryptor},
		}.Descriptor(),
		// The cases of the same step, after the holds and before the erasures.
		privacyservice.ReplaceCases{
			Requests: privacyStore, Replaced: privacyStore, Statuses: privacyStore, Subjects: privacyStore,
			Jobs: jobs, Workspaces: postgres.NewAdminTenantRepository(), StepUp: stepUpVerifier,
			Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
			Embeddings: postgres.NewEmbeddingRepository(),
		}.Descriptor(),
		// The erasure half of the same step, after the holds and before traffic is admitted.
		privacyservice.ReapplyErasures{
			Requests: privacyStore, Recovered: privacyStore, Eraser: privacyEraser,
			Workspaces: postgres.NewAdminTenantRepository(), StepUp: stepUpVerifier,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		}.Descriptor(),
		auditservice.ListAuditEntries{
			Trail: auditTrail, Authorizer: authorizer, Pseudonyms: privacyStore,
			UnitOfWork: unitOfWork,
		}.Descriptor(),
		auditservice.VerifyAuditChain{
			Trail: auditTrail, Chain: auditadapter.Links{}, Authorizer: authorizer, Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, Anchoring: &auditAnchoring,
		}.Descriptor(),
		auditservice.ConfigureAuditAnchoring{Anchoring: auditAnchoring}.Descriptor(),
		privacyservice.CreateDataSubjectRequest{Cases: privacyCases}.Descriptor(),
		privacyservice.ListDataSubjectRequests{Cases: privacyCases}.Descriptor(),
		privacyservice.UpdateDataSubjectRequest{Cases: privacyCases}.Descriptor(),
		privacyservice.ExtendDataSubjectRequest{Cases: privacyCases}.Descriptor(),
		privacyservice.PreviewErasure{
			Cases:  privacyCases,
			Eraser: privacyservice.Eraser{Erasure: privacyStore, Holds: postgres.NewLifecycleRepository()},
		}.Descriptor(),
		privacyservice.RestrictProcessing{
			Subjects: privacyStore, Statuses: privacyStore, Kept: privacyStore, Authorizer: authorizer,
			Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
			Embeddings: postgres.NewEmbeddingRepository(),
		}.Descriptor(),
		privacyservice.WithdrawConsent{
			Consents: privacyStore, Authorizer: authorizer, Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Reindex: embeddingSeeder,
			Embeddings: postgres.NewEmbeddingRepository(),
		}.Descriptor(),
		privacyservice.ListConsents{
			Consents: privacyStore, Authorizer: authorizer, UnitOfWork: unitOfWork,
		}.Descriptor(),
		privacyservice.GiveConsent{
			Consents: privacyStore, Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Reindex: embeddingSeeder,
		}.Descriptor(),
		integrationservice.ReadOwnAiPosition{Reader: aiObjectionReader}.Descriptor(),
		integrationservice.AcknowledgeAiPosition{Reader: aiObjectionReader}.Descriptor(),
		auditservice.ExportAuditTrail{
			Jobs: jobs, Authorizer: authorizer, Audit: auditSink, UnitOfWork: unitOfWork,
			Clock: clockadapter.System{}, IDs: ids,
		}.Descriptor(),
		// The imports: the request, and the read of its report. The kinds this build
		// converts are the converters wired below; a kind the contract declares and no converter
		// serves is refused by name at the request.
		importservice.ImportEntries{
			Runs: importRuns, Objects: mediaObjects, Containers: containers, Authorizer: authorizer,
			Jobs: jobs, Kinds: importKinds, Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
		}.Descriptor(),
		importservice.GetImport{Runs: importRuns, Authorizer: authorizer, UnitOfWork: unitOfWork}.Descriptor(),
		lifecycle.RetainItem{
			Gate:  entryGate,
			Items: items, Containers: containers,
			Marking: postgres.NewRetentionMarkingRepository(), Authorizer: authorizer,
			Audit: auditSink, Changes: changes, UnitOfWork: unitOfWork,
			Clock: clockadapter.System{}, HLC: hybrid,
		}.Descriptor(),

		mediaservice.RequestMediaUpload{
			Quota:   quotaGuard,
			Objects: mediaObjects, Transfers: mediaTransfers, Audit: auditSink, Jobs: jobs,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Config: cfg,
			Text: forms,
		}.Descriptor(),
		mediaservice.ConfirmMediaUpload{
			Objects: mediaObjects, Store: mediaStore, Guard: mediaGuard, Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, Config: cfg,
			Scanner: mediaScanner, Jobs: jobs,
		}.Descriptor(),
		work.SetCover{Cover: coverWriter}.Descriptor(),
		work.ClearCover{Cover: coverWriter}.Descriptor(),
		work.SetDueDate{Due: dueDateWriter}.Descriptor(),
		work.ClearDueDate{Due: dueDateWriter}.Descriptor(),
		work.CreateReminder{Writer: reminderWriter}.Descriptor(),
		work.ListReminders{
			Reminders: reminders, Items: items, Containers: containers,
			Authorizer: authorizer, UnitOfWork: unitOfWork,
		}.Descriptor(),
		work.UpdateReminder{Writer: reminderWriter}.Descriptor(),
		work.DeleteReminder{Writer: reminderWriter}.Descriptor(),
		work.SetRecurrence{Writer: recurrenceWriter}.Descriptor(),
		work.RemoveRecurrence{Writer: recurrenceWriter}.Descriptor(),
		work.SkipOccurrence{Writer: recurrenceWriter}.Descriptor(),
		work.CreateTemplate{Writer: templateWriter}.Descriptor(),
		work.ListTemplates{
			Templates: templates, Containers: containers, Authorizer: authorizer,
			UnitOfWork: unitOfWork,
		}.Descriptor(),
		work.GetTemplate{Writer: templateWriter}.Descriptor(),
		work.UpdateTemplate{Writer: templateWriter}.Descriptor(),
		work.DeleteTemplate{Writer: templateWriter}.Descriptor(),
		work.InstantiateTemplate{
			Quota:  quotaGuard,
			Writer: templateWriter, Items: items, ItemMembers: itemMembers,
			Visibility: authorizer, Restrictions: accounts, Events: outbox, Activity: journal,
			Workflow: workflowGate,
		}.Descriptor(),
		work.GetRecurrence{
			Recurrences: recurrences, Items: items, Containers: containers,
			Authorizer: authorizer, UnitOfWork: unitOfWork,
		}.Descriptor(),
		work.AttachMedia{Writer: attachmentWriter}.Descriptor(),

		fieldDefiner.Descriptor(),
		work.CopyCustomFieldHere{Define: fieldDefiner}.Descriptor(),
		work.ListCustomFields{
			Fields: customFields, Containers: containers, Authorizer: authorizer,
			UnitOfWork: unitOfWork,
		}.Descriptor(),
		work.UpdateCustomField{Writer: customFieldWriter}.Descriptor(),
		work.DeleteCustomField{Writer: customFieldWriter}.Descriptor(),
		work.PreviewCustomFieldReach{Writer: customFieldWriter, Counts: customFields}.Descriptor(),
		work.CreateSavedView{
			Views: savedViews, Containers: containers, Authorizer: authorizer,
			Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
			Text: forms,
		}.Descriptor(),
		work.ListSavedViews{
			Views: savedViews, Containers: containers, Authorizer: authorizer,
			UnitOfWork: unitOfWork,
		}.Descriptor(),
		work.GetSavedView{
			Views: savedViews, Containers: containers, Permits: authorizer,
			UnitOfWork: unitOfWork,
		}.Descriptor(),
		work.ExportView{
			Views: savedViews, Containers: containers, Permits: authorizer,
			Query: work.QueryItems{
				Groups: queryGroups, Time: queryTime, Critical: queryCritical, Levels: queryLevels, Weeks: queryWeeks,
				Collections: containers, Reader: authorizer, Parts: partsReading, GoalPlaces: queryGoalPlaces, GoalsInUse: modules,
				Gate:  entryGate,
				Items: items, ItemLabels: itemLabels, Containers: containers, Fields: customFields,
				Authorizer: authorizer, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
			},
			ItemLabels: itemLabels, Audit: auditSink, UnitOfWork: unitOfWork,
			Clock: clockadapter.System{}, Renderer: renderer, Structure: structures,
		}.Descriptor(),
		work.ExportItems{
			Query: work.QueryItems{
				Groups: queryGroups, Time: queryTime, Critical: queryCritical, Levels: queryLevels, Weeks: queryWeeks,
				Collections: containers, Reader: authorizer, Parts: partsReading, GoalPlaces: queryGoalPlaces, GoalsInUse: modules,
				Gate:  entryGate,
				Items: items, ItemLabels: itemLabels, Containers: containers, Fields: customFields,
				Authorizer: authorizer, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
			},
			ItemLabels: itemLabels, Audit: auditSink, UnitOfWork: unitOfWork,
			Clock: clockadapter.System{}, Renderer: renderer, Structure: structures,
		}.Descriptor(),
		work.CreateCalendarFeed{Writer: calendarFeedWriter}.Descriptor(),
		work.ListCalendarFeeds{Writer: calendarFeedWriter}.Descriptor(),
		work.RevokeCalendarFeed{Writer: calendarFeedWriter}.Descriptor(),
		work.UpdateSavedView{Writer: savedViewWriter}.Descriptor(),
		work.DeleteSavedView{Writer: savedViewWriter}.Descriptor(),
		work.ShareSavedView{Writer: savedViewWriter}.Descriptor(),
		setCustomField.Descriptor(),
		work.DetachMedia{Writer: attachmentWriter}.Descriptor(),

		mediaRead.Descriptor(),
		mediaservice.ReadDocumentServer{Servers: documentServers}.Descriptor(),
		mediaservice.SetDocumentServer{Servers: documentServers}.Descriptor(),
		mediaservice.CheckDocumentServer{Servers: documentServers}.Descriptor(),
		mediaservice.DeleteMedia{
			Objects: mediaObjects, Authorizer: authorizer, Audit: auditSink, Jobs: jobs,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		}.Descriptor(),
		mediaservice.ListAttachments{
			Objects: mediaObjects, Items: items, Containers: containers,
			Authorizer: authorizer, UnitOfWork: unitOfWork,
		}.Descriptor(),
		mediaservice.ListCiAttachments{
			CIs: inventory.Store, Files: mediaObjects, Authorizer: authorizer, UnitOfWork: unitOfWork,
		}.Descriptor(),

		backupservice.CreateBackupTarget{Writer: backupWriter}.Descriptor(),
		backupservice.DeleteBackupTarget{Writer: backupWriter}.Descriptor(),
		backupservice.ListBackupTargets{Writer: backupWriter}.Descriptor(),
		backupservice.TestBackupTarget{Writer: backupWriter}.Descriptor(),
		backupservice.StartBackup{Runner: backupRunner}.Descriptor(),
		backupservice.GetBackupRun{Runner: backupRunner}.Descriptor(),
		backupservice.VerifyBackup{Runner: backupRunner}.Descriptor(),
		backupservice.CreateBackupSchedule{Scheduling: backupScheduling}.Descriptor(),
		backupservice.ListBackupSchedules{Scheduling: backupScheduling}.Descriptor(),
		backupservice.UpdateBackupSchedule{Scheduling: backupScheduling}.Descriptor(),
		backupservice.DeleteBackupSchedule{Scheduling: backupScheduling}.Descriptor(),
		backupservice.ListBackupsAtTarget{Restorer: backupRestorer}.Descriptor(),
		backupservice.StartRestore{Restorer: backupRestorer}.Descriptor(),
		backupservice.GetRestoreRun{Restorer: backupRestorer}.Descriptor(),

		jobservice.GetJob{
			Jobs: jobRecords, Authorizer: authorizer, UnitOfWork: unitOfWork,
		}.Descriptor(),
		jobservice.CancelJob{
			Jobs: jobRecords, Authorizer: authorizer, Audit: auditSink,
			Clock: clockadapter.System{}, UnitOfWork: unitOfWork,
		}.Descriptor(),
		// The level above the workspaces (ADR-0070). One API, and `hubctl admin`, the instance
		// dashboard and the file an operator checks into a repository are three clients of it.
		adminservice.ReadInstanceSettings{Writer: instanceWriter}.Descriptor(),
		adminservice.PlanInstanceSettings{Writer: instanceWriter}.Descriptor(),
		adminservice.WriteInstanceSettings{Writer: instanceWriter}.Descriptor(),
		adminservice.ListOperators{Writer: instanceWriter}.Descriptor(),
		adminservice.ReadInstanceOverview{
			Writer: instanceWriter, Installation: postgres.NewInstallationRepository(),
		}.Descriptor(),
		// The workspaces A-18 counts, by name, read on the request's own deadline.
		adminservice.ListWorkspacesNearQuota{Writer: instanceWriter, Census: quotaservice.Census{
			Tenants: postgres.NewAdminTenantRepository(),
			Store:   postgres.NewQuotaRepository(), Usage: postgres.NewQuotaRepository(),
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, Tenancy: cfg.Tenancy,
		}}.Descriptor(),
		adminservice.ListInstanceJournal{Writer: instanceWriter}.Descriptor(),
		adminservice.ListDeadLetters{
			Writer: instanceWriter, DeadLetters: postgres.NewDeadLetterRepository(), Cursors: cursors,
		}.Descriptor(),
		adminservice.RequeueDeadLetter{Writer: instanceWriter, DeadLetters: postgres.NewDeadLetterRepository()}.Descriptor(),
		adminservice.ListPlatformSubscriptions{Writer: platformWriter}.Descriptor(),
		adminservice.CreatePlatformSubscription{Writer: platformWriter}.Descriptor(),
		adminservice.ReadPlatformSubscription{Writer: platformWriter}.Descriptor(),
		adminservice.UpdatePlatformSubscription{Writer: platformWriter}.Descriptor(),
		adminservice.DeletePlatformSubscription{Writer: platformWriter}.Descriptor(),
		adminservice.RotatePlatformSubscriptionSecret{Writer: platformWriter}.Descriptor(),
		adminservice.ListPlatformDeliveries{
			Writer: platformWriter, Deliveries: postgres.NewPlatformDeliveryRepository(), Cursors: cursors,
		}.Descriptor(),
		adminservice.RedeliverPlatformSubscription{
			Writer: platformWriter, Deliveries: postgres.NewPlatformDeliveryRepository(), Jobs: jobs,
		}.Descriptor(),
		adminservice.ReadUsage{Writer: instanceWriter, Ledger: postgres.NewUsageRepository(cursors), Tenancy: cfg.Tenancy}.Descriptor(),
		adminservice.ListPlatformEvents{
			Writer: instanceWriter, Events: postgres.NewPlatformEventRepository(),
			Cursors:   security.NewPlatformEventCursorCodec(cfg.SecretKey),
			Rendering: cloudEventRendering{source: cfg.BaseURL}, Tenancy: cfg.Tenancy,
		}.Descriptor(),
		adminservice.AddOperator{Writer: instanceWriter}.Descriptor(),
		adminservice.RemoveOperator{Writer: instanceWriter}.Descriptor(),
		adminservice.ListPlans{Writer: planWriter}.Descriptor(),
		adminservice.ReadPlan{Writer: planWriter}.Descriptor(),
		adminservice.CreatePlan{Writer: planWriter}.Descriptor(),
		adminservice.ChangePlan{Writer: planWriter}.Descriptor(),
		adminservice.RemovePlan{Writer: planWriter}.Descriptor(),
		adminservice.ListInstallationPresets{Writer: installationPresetWriter}.Descriptor(),
		adminservice.CreateInstallationPreset{Writer: installationPresetWriter}.Descriptor(),
		adminservice.ChangeInstallationPreset{Writer: installationPresetWriter}.Descriptor(),
		adminservice.WithdrawInstallationPreset{Writer: installationPresetWriter}.Descriptor(),
		adminservice.ReadTenant{Reader: tenantReader}.Descriptor(),
		adminservice.QueryTenants{Reader: tenantReader}.Descriptor(),
		adminservice.UpdateTenant{
			Writer: planWriter, Tenants: postgres.NewAdminTenantRepository(),
			Finder: postgres.NewTenantQueryRepository(cursors), Audit: auditSink,
		}.Descriptor(),
		adminservice.MoveTenantPlan{
			Writer: planWriter, Tenants: postgres.NewAdminTenantRepository(),
			Quotas: postgres.NewQuotaRepository(), Usage: postgres.NewQuotaRepository(), Audit: auditSink, Platform: platformEvents,
		}.Descriptor(),
		// The control plane. Its credential is a PAT carrying admin:tenants, or for a purchase
		// platform the subset admin:provisioning on the verbs that declare it - never a
		// session (api-guidelines.md §7) - and its authorisation is the scope **and** the operator
		// register (ADR-0070 §1): the scope says what a credential may reach and the register says whose
		// credential it may be, and either alone is a hole.
		provisioning.Descriptor(),
		adminservice.ListTenants{
			Tenants: postgres.NewAdminTenantRepository(), UnitOfWork: unitOfWork,
			Clock: clockadapter.System{},
		}.Descriptor(),
		adminservice.SuspendTenant{LifecycleShift: adminservice.LifecycleShift{
			Tenants: postgres.NewAdminTenantRepository(), Journal: postgres.NewInstanceJournal(cursors),
			Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
			Tenancy: cfg.Tenancy, Platform: platformEvents,
		}}.Descriptor(),
		adminservice.ResumeTenant{LifecycleShift: adminservice.LifecycleShift{
			Tenants: postgres.NewAdminTenantRepository(), Journal: postgres.NewInstanceJournal(cursors),
			Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
			Platform: platformEvents,
		}}.Descriptor(),
		adminservice.RequestTenantDeletion{
			Tenants: postgres.NewAdminTenantRepository(), Journal: postgres.NewInstanceJournal(cursors),
			Automations: postgres.NewAutomationSwitch(), Jobs: jobs,
			Holds:  postgres.NewLifecycleRepository(),
			StepUp: identity.StepUpVerifier{Writer: sessionWriter},
			// A purchase platform's service account in the register sends the typed name alone.
			Register: postgres.NewOperatorRepository(),
			Audit:    auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
			Tenancy: cfg.Tenancy, Platform: platformEvents,
		}.Descriptor(),
		// The edge back from a pending deletion: the rules the request switched off come back
		// on through the automation package, which owns how a schedule's next moment is found.
		adminservice.CancelTenantDeletion{
			Tenants: postgres.NewAdminTenantRepository(), Journal: postgres.NewInstanceJournal(cursors),
			Automations: automationservice.PausedRules{
				Paused: postgres.NewPausedAutomationRules(), Expander: recurrenceadapter.New(), Jobs: jobs,
			},
			Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
			Platform: platformEvents,
		}.Descriptor(),
		// An operator's opening of the password for one workspace (ADR-0078 §3): the scope
		// and the register through the instance writer, the step-up through the session's verifier.
		adminservice.OpenTenantPassword{Writer: passwordOpeningWriter}.Descriptor(),
		adminservice.CloseTenantPassword{Writer: passwordOpeningWriter}.Descriptor(),
		// A change of a workspace's address: the operator's always, the owners' where the
		// installation allows it.
		changeAddress.Descriptor(),
		adminservice.ChangeWorkspaceAddress{Change: changeAddress, Authorizer: authorizer}.Descriptor(),
		adminservice.SetUpOwnDomain{OwnDomains: ownDomains, Authorizer: authorizer}.Descriptor(),
		adminservice.RemoveOwnDomain{OwnDomains: ownDomains, Authorizer: authorizer}.Descriptor(),
		adminservice.ListOwnDomains{OwnDomains: ownDomains}.Descriptor(),
		adminservice.BlockOwnDomain{OwnDomains: ownDomains}.Descriptor(),
		adminservice.MakeOwnDomainMain{MainAddress: mainAddress}.Descriptor(),
		adminservice.SwitchBackFromOwnDomain{MainAddress: mainAddress}.Descriptor(),
		identity.ListAddressNotices{
			Notices: postgres.NewWorkspaceAddressRepository(), UnitOfWork: unitOfWork,
		}.Descriptor(),
		identity.AcknowledgeAddressNotices{
			Notices: postgres.NewWorkspaceAddressRepository(), Audit: auditSink,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		}.Descriptor(),
		// The device's list of workspaces (ADR-0095 §7): the entry a sign-in hands over, signed by
		// the installation, and the check its own address asks before keeping or showing one.
		identity.IssueDeviceListEntry{
			Signer: security.NewDeviceListEntryCodec(cfg.SecretKey), Address: workspaceAddress(cfg),
			Workspaces: postgres.NewWorkspaceSettingsRepository(), UnitOfWork: unitOfWork,
		}.Descriptor(),
		identity.CheckDeviceList{
			Signer: security.NewDeviceListEntryCodec(cfg.SecretKey), Hosts: postgres.NewOwnDomainRepository(),
			UnitOfWork: unitOfWork, Multi: cfg.Tenancy == envport.TenancyMulti,
		}.Descriptor(),
		adminservice.ExportTenant{
			Tenants: postgres.NewAdminTenantRepository(), Targets: exportTargets, Quota: quotaGuard,
			Jobs: jobs, Audit: auditSink, UnitOfWork: unitOfWork,
			Clock: clockadapter.System{}, IDs: ids,
		}.Descriptor(),
		// The §4 quota surface: the workspace reads its own standing, the operator
		// moves the walls.
		quotaservice.ReadQuotas{
			Store: postgres.NewQuotaRepository(), Usage: postgres.NewQuotaRepository(),
			Authorizer: authorizer, UnitOfWork: unitOfWork,
			Clock: clockadapter.System{}, Tenancy: cfg.Tenancy,
		}.Descriptor(),
		// The workspace's own budget for its own AI model (UC-AI-06 check 6): the workspace's to
		// set, never the operator's.
		quotaservice.SetOwnAiBudget{
			Store: postgres.NewQuotaRepository(), Usage: postgres.NewQuotaRepository(),
			Authorizer: authorizer, Audit: auditSink, UnitOfWork: unitOfWork,
			Clock: clockadapter.System{}, Tenancy: cfg.Tenancy,
		}.Descriptor(),
		adminservice.UpdateTenantQuotas{
			Tenants: postgres.NewAdminTenantRepository(),
			Store:   postgres.NewQuotaRepository(), Usage: postgres.NewQuotaRepository(),
			Audit: auditSink, UnitOfWork: unitOfWork,
			Clock: clockadapter.System{}, Tenancy: cfg.Tenancy,
		}.Descriptor(),
		// The deep self-diagnosis. The same registry `/readyz` and the operations
		// listener read, asked through a use case so that who may see how much of it is decided
		// in the application layer and once - an operator's credential reads the whole report, a
		// workspace administrator reads its status and what is degraded.
		meta.GetHealthReport{Health: registry, Authorizer: authorizer}.Descriptor(),
		// The keyring's census and the re-seal (ADR-0045): the control plane's act, so the
		// control plane's credential, and each workspace counted or queued in a bounded
		// transaction of its own.
		sealingservice.ReadEncryptionStatus{
			Tenants: postgres.NewAdminTenantRepository(), Census: postgres.NewSealingRepository(),
			Encryptor: encryptor, UnitOfWork: unitOfWork, Observer: keyHealth,
		}.Descriptor(),
		sealingservice.ResealSecrets{
			Tenants: postgres.NewAdminTenantRepository(), Jobs: jobs, Encryptor: encryptor,
			Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		}.Descriptor(),
	)
	if err != nil {
		// A use case registered without its audit declaration or its handler stops the process
		// rather than being discovered later by whoever needed the audit entry (ADR-0015).
		return fmt.Errorf("use case catalogue: %w", err)
	}
	// And now the bulk can reach the catalogue it is part of. Every operation it performs therefore
	// goes through the same registry a REST call or an MCP tool call goes through, with the same
	// input check, the same permission check and the same metric.
	bulkCatalogue.catalogue = useCases
	configCatalogue.catalogue = useCases
	ruleCatalogue.catalogue = useCases
	alertEntries.catalogue = useCases
	botEntries.catalogue = useCases
	glanceSearches.catalogue = useCases
	starReads.catalogue = useCases
	agentCatalogue.catalogue = useCases
	portalEntries.catalogue = useCases
	approvalSteps.catalogue = useCases
	groupDrops.catalogue = useCases
	personalHubs.catalogue = useCases
	planMoves.catalogue = useCases
	suggestionCatalogue.catalogue = useCases

	var api *http.Server
	// Load shedding's refusals, written as a line per scope, workspace and minute
	// (rest.ShedSummary); the timer writes a minute that no refusal follows, the shutdown the
	// minute that is open once the API has drained.
	var shedSummary *rest.ShedSummary
	if cfg.HasRole(envport.RoleAPI) {
		shedSummary = rest.NewShedSummary(clockadapter.System{}.Now)
		concurrency.Go(correlation.ContextWithComponent(ctx, "shed.summary"), "shed.summary", func(ctx context.Context) {
			ticker := time.NewTicker(10 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					shedSummary.Flush(ctx)
					return
				case <-ticker.C:
					shedSummary.Flush(ctx)
				}
			}
		})
		// The routes come from api/openapi.yaml through the generated registration list; nothing
		// here names a path (ADR-0004). Operations without a use case yet answer 404 - the route
		// exists because the contract declares it, not because it works.
		controller := rest.NewRestController()
		controller.UseCases = useCases
		// The two content routes are not catalogue entries: they take a stream and answer a
		// stream, which is neither what MCP nor what an automation rule could do with them. On an
		// object-storage installation they are never reached - the token this server would have to
		// have minted is one it never mints there.
		// The owner's way out without a target (UC-BAK-07 check 7): the export's archive, streamed.
		controller.WorkspaceArchive = &rest.WorkspaceArchiveDoor{Concurrent: cfg.Backup.ConcurrentDownloads, Signals: metrics, Summary: shedSummary, Downloads: adminservice.DownloadWorkspaceArchive{
			Roles: authorizer, StepUp: stepUpVerifier, Downloads: postgres.NewAdminTenantRepository(),
			Quota: quotaGuard, Audit: auditSink, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
			Archive: adminservice.TenantExportArchivist{
				Rows:    postgres.NewBackupExportRepository(postgres.DefaultExportBatch),
				Objects: mediaStore, Cipher: crypto.NewStream(clockadapter.CryptoRandom{}),
				Deriver:  crypto.NewPassphrase(clockadapter.CryptoRandom{}),
				Snapshot: unitOfWork, Clock: clockadapter.System{},
				SchemaVersion: schemaVersion(), ProductVersion: version,
			},
		}}
		controller.Wopi = &rest.WopiDoor{Host: wopiHost}
		controller.Media = &rest.MediaDoor{
			Content: mediaservice.MediaContent{
				Objects: mediaObjects, Store: mediaStore, Guard: mediaGuard,
				UnitOfWork: unitOfWork, Config: cfg,
			},
			Tokens: mediaTokens, Clock: clockadapter.System{},
			// The pictures a sign-in card draws, before anybody signed in (UC-INS-22 check 8).
			SignIn: identity.SignInPictures{Rules: signInRules, Objects: mediaObjects},
		}
		samlMetadata, err := samladapter.Metadata(samlMetadataURL, samlACSURL)
		if err != nil {
			return err
		}
		controller.SAML = &rest.SAMLDoor{
			Answers: identity.ReceiveSAMLAnswer{
				Session: sessionWriter,
				Answers: postgres.NewOidcFlowRepository(security.NewOidcFlowHasher(cfg.SecretKey)),
			},
			CallbackURL: oidcRedirectURL, Metadata: samlMetadata,
		}
		// The address a calendar client is handed and an export's links: the workspace's main
		// row, never the request's Host, so that one caller cannot decide what the next person's
		// client stores (UC-INS-19 check 9).
		controller.Links = identity.WorkspaceLinks{Address: workspaceAddress(cfg), UnitOfWork: unitOfWork}
		// The public .ics route. Not a catalogue entry: it answers a credential nobody in this
		// system holds, and every question it asks is asked inwards of the controller.
		// A page's public link: not a catalogue entry, for the feed's reason.
		controller.Feeds = &rest.FeedDoor{
			Links: controller.Links, Pages: knowledgeservice.ReadPublicPage{Space: pageSpace},
			Pictures: controller.Media.Content,
		}
		// A portfolio roadmap's public link, the page link's way (UC-GOL-03 check 15).
		controller.Feeds.Roadmaps = goalservice.ReadPublicRoadmap{Steward: steward}
		// A collection's public form, the page link's way (UC-SVC-13).
		controller.Feeds.Forms = rest.PublicFormService{
			Opener:    servicedeskservice.OpenPublicForm{Forms: publicForms},
			Submitter: servicedeskservice.SubmitPublicForm{Forms: publicForms},
		}
		// A resolution mail's satisfaction link, the same way (UC-SVC-07 check 6).
		controller.Feeds.Satisfaction = servicedeskservice.AnswerSatisfactionLink{
			Links: satisfactionLinks, Items: items, Containers: containers, Options: modules,
			Ratings: serviceDesk.Ratings, Audit: auditSink,
			IDs: ids, Clock: clockadapter.System{}, UnitOfWork: unitOfWork,
		}
		controller.Feeds.Calendar = work.ReadCalendarFeed{
			Feeds: calendarFeeds, Accounts: accounts,
			Export: work.ExportView{
				Views: savedViews, Containers: containers, Permits: authorizer,
				Query: work.QueryItems{
					Groups: queryGroups, Time: queryTime, Critical: queryCritical, Levels: queryLevels, Weeks: queryWeeks,
					Collections: containers, Reader: authorizer, Parts: partsReading, GoalPlaces: queryGoalPlaces, GoalsInUse: modules,
					Gate:  entryGate,
					Items: items, ItemLabels: itemLabels, Containers: containers, Fields: customFields,
					Authorizer: authorizer, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
				},
				ItemLabels: itemLabels, Audit: auditSink, UnitOfWork: unitOfWork,
				Clock: clockadapter.System{},
			},
			UnitOfWork: unitOfWork,
		}
		// A data feed (UC-INT-15): the same read, a data feed's token alone.
		controller.Feeds.Data = work.ReadCalendarFeed{
			Kind:  integrationmodel.DataKind,
			Feeds: calendarFeeds, Accounts: accounts,
			Export: work.ExportView{
				Views: savedViews, Containers: containers, Permits: authorizer,
				Query: work.QueryItems{
					Groups: queryGroups, Time: queryTime, Critical: queryCritical, Levels: queryLevels, Weeks: queryWeeks,
					Collections: containers, Reader: authorizer, Parts: partsReading, GoalPlaces: queryGoalPlaces, GoalsInUse: modules,
					Gate:  entryGate,
					Items: items, ItemLabels: itemLabels, Containers: containers, Fields: customFields,
					Authorizer: authorizer, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
				},
				ItemLabels: itemLabels, Audit: auditSink, UnitOfWork: unitOfWork,
				Clock: clockadapter.System{},
			},
			Parts:      partsReading,
			UnitOfWork: unitOfWork,
		}
		// The public inbound-webhook route, for the same reason and with the same discipline: it
		// answers a credential nobody in this system holds, it can do exactly one thing - start
		// that one rule's run - and every question it asks is asked inwards of the controller
		// (automation.md §1.1).
		controller.Intake = &rest.IntakeDoor{}
		controller.Intake.InboundRuns = automationservice.StartInboundRun{
			Entitlements: postgres.NewPlanRepository(),
			Inbound:      automationInbound, Jobs: jobs, UnitOfWork: unitOfWork,
			Clock: clockadapter.System{}, IDs: ids,
		}
		// The jumble's public door: a delivery on the tenant's address becomes an entry.
		controller.Intake.JumbleIntake = intake.WebhookIntake{
			Deliveries: jumbleservice.IntakeJumbleEntry{
				Intake: jumbleIntake, Entries: postgres.NewJumbleRepository(cursors),
				Events: outbox, UnitOfWork: unitOfWork,
				Clock: clockadapter.System{}, IDs: ids,
			},
		}
		// The mail door beside it: the message is parsed here, its files go through the
		// media pipeline's server-side end, and what lands is an EMAIL entry.
		controller.Intake.CodeIntake = intake.CodeIntake{Deliveries: codeForge}
		// The chat bots' intake (UC-INT-19): Slack, Teams and Mattermost post to a bot.
		controller.Intake.ChatIntake = chatBots
		controller.Intake.CmdbAlerts = intake.AlertIntake{Deliveries: connectors}
		controller.Intake.CmdbInventory = intake.InventoryIntake{Deliveries: connectors}
		// The SCIM door a directory provisions through (UC-ID-28): the group acts are the
		// catalogue's own, wired as they are there.
		controller.Scim = &rest.ScimDoor{Directory: directory, Links: controller.Links}
		controller.Intake.MailIntake = intake.MailIntake{
			Deliveries: jumbleservice.IntakeMail{
				Intake: jumbleIntake, Entries: postgres.NewJumbleRepository(cursors),
				Media: mediaservice.IngestMedia{
					Objects: mediaObjects, Store: mediaStore, Guard: mediaGuard, Jobs: jobs,
					UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, Config: cfg,
					Text: forms, Scanner: mediaScanner,
				},
				Events: outbox, UnitOfWork: unitOfWork,
				Clock: clockadapter.System{}, IDs: ids,
			},
		}
		// The operator's inbound service's door (ADR-0094): it posts each message with the
		// installation's key, and the intake files it where it is meant to go - as the admitted
		// sender, through the catalogue, or into the jumble with the reason.
		controller.Intake.AddressedMail = intake.AddressedMailIntake{
			Key:        cfg.Mail.InboundKey.Reveal(),
			Deliveries: receiveMail,
		}
		// The change stream is not a catalogue entry either: it is a connection being held rather
		// than an operation being invoked, so there is nothing for MCP or an automation rule to
		// call. The listener is the wake-up; without it the stream still works, at its idle
		// poll interval.
		changeStream := syncservice.StreamChanges{
			Changes: changes, Containers: containers, Authorizer: authorizer, Fields: fieldSight,
			UnitOfWork: unitOfWork, Cursors: streamCursors,
			// A group's grant of a custom role reaches its members' devices only.
			Groups: postgres.NewSnapshotRepository(),
			// A parent in another place is judged where it stands now, not where it stood
			// when the record was written.
			Parents: postgres.NewSnapshotRepository(),
			// The workspace's synchronisation epoch: a restore advances it, and a cursor
			// minted before is refused.
			Epochs: postgres.NewEpochRepository(),
			Clock:  clockadapter.System{},
			// The maximum offline window, which is also the minimum tombstone period: beyond
			// it the log no longer holds everything that happened (offline-sync.md §7).
			Window: cfg.Retention.TombstoneWindow,
			// The goals reach a device only while the module is on at the workspace.
			Modules: modules,
			Batch:   cfg.Queue.OutboxBatch,
		}
		controller.Stream = &rest.StreamController{
			Stream:   changeStream,
			Registry: streams,
			Wakeups:  changeListener,
			Signals:  metrics,
		}
		controller.Realtime = &rest.RealtimeController{
			Handler: realtimeadapter.Handler{
				Documents:       liveDocuments,
				Wakeups:         changeListener,
				DocumentWakeups: changeListener,
				Relay:           liveRelay,
				// A workspace's live documents write within one budget on this process, so one
				// script cannot saturate the shared database's writes for every tenant.
				Workspaces: realtimeadapter.NewBudget(realtimeadapter.DefaultWorkspaceBytes),
				Signals:    metrics,
				// The socket admits exactly the origins the REST layer does (security.md §9).
				OriginPatterns: rest.SocketOrigins(cfg.CORS),
			},
			Registry: streams,
		}
		// The pull is the same reader served in pages: the same records, the same order,
		// the same cursor, which is what makes the stream an accelerator over it.
		controller.Sync = &rest.SyncController{
			Pull: syncservice.PullChanges{
				Stream: changeStream,
				// Every pull registers or touches the device it comes from.
				Devices: postgres.NewDeviceRepository(),
				// The initial synchronisation reads the current state kind by kind.
				Snapshot: postgres.NewSnapshotRepository(),
				// A container's structure in force rides on its record, as on every read of it.
				Structure: structures,
				// The time policy rides as it is in force, under the installation and the plan.
				Settings: postgres.SettingRepository{},
				// A kind the walk skipped is counted (A-39).
				Signals: metrics,
				// The module switches of the workspace and of each hub, as their records carry them.
				Switches: modules,
			},
			Signals: metrics,
			// The push applies a device's queue through the catalogue as the pushing person:
			// nothing here writes by any other path.
			Push: syncservice.PushChanges{
				Stream: changeStream, Devices: postgres.NewDeviceRepository(), IDs: ids,
				Ops: postgres.NewSyncOpLog(), Tombstones: postgres.NewTombstoneRepository(),
				// The server's clock per field, kept by the change log.
				Clocks:    changes,
				Catalogue: useCases, Skew: cfg.Sync.ClockSkew,
				// What a merge owes beside the use case it performed: the history's step
				// for a change that lost, and the comment that keeps displaced free text.
				Activity:  journal,
				Displaced: work.AddComment{Writer: commentWriter},
				// Where each set's tags are read for the OR-set merge.
				Sets: syncservice.Sets{
					Labels:      postgres.NewItemLabelRepository(),
					Members:     postgres.NewItemMemberRepository(),
					Attachments: mediaObjects,
				},
			},
			PushSignals: metrics,
			// The snapshot is the walk as one response, admitted and counted with the
			// streams because it is a connection held open like one.
			Registry: streams, StreamSignals: metrics,
		}
		controller.Meta = &rest.MetaDoor{HealthReport: meta.GetHealthReport{Health: registry, Authorizer: authorizer}}
		controller.Meta.Capabilities = meta.GetCapabilities{
			Profiles:  profiles,
			Languages: postgres.NewTextLanguageRepository(),
			Locales:   renderer,
			Semantic:  postgres.NewSemanticSearchRepository(),
			Ordering:  postgres.NewNaturalOrderingRepository(),
			// The same resolver every asking route reaches through, so the manifest cannot say
			// the workspace has AI while the route refuses. Budgeted, which is the
			// honest one: a workspace that has spent the day's tokens is a workspace whose next
			// suggestion will be refused.
			Providers: budgetedAi,
			// And per caller: a person who keeps their own content out is offered no AI action.
			Kept: keptOut,
			// The four links the installation is obliged to show, through the one resolver that
			// knows the levels. The same object `/auth/sign-in-rules` reads, so a footer
			// inside the application and the signed-out card cannot disagree.
			Legal: signInPolicyResolver,
			// Whether the caller operates this installation. The same register the
			// control plane checks, so the menu cannot offer what the route refuses.
			Operators: operators,
			// What the caller holds on the workspace, from the authoriser every request is
			// decided by, so the manifest cannot offer what a route refuses.
			Workspace: authorizer,
			// Whether the caller may create a private hub of their own: the authoriser's own
			// question, the switch creating one reads, and the people count `/tenant` reads, so
			// the offer and the create cannot disagree.
			OwnHubs:     authorizer,
			PrivateHubs: signInPolicyResolver,
			People:      postgres.NewPrivateHubRepository(),
			// Whether the first start's setup is offered: the same function the setup's claim
			// reads, so the card is drawn exactly where the route would accept it.
			Setup:      setupCodes,
			UnitOfWork: unitOfWork,
			Config:     cfg,
			// The same catalogue the mint validates against, so the manifest cannot offer a scope
			// `CreateAccessToken` would refuse. Handed in here for the reason KnownScopes is: the
			// catalogue is assembled from these very use cases.
			Scopes: catalogue.Scopes(),
			// And the action kinds, for the same reason: the rule writer validates against the
			// catalogue this manifest would otherwise have to describe from a copy.
			Actions:         catalogue.AutomationActions(),
			ActionFields:    catalogue.AutomationActionFields(),
			ActionSummaries: catalogue.AutomationActionSummaries(),
			// What the caller's plan leaves out, read as the registry's gate reads it.
			ActionEntitlements: catalogue.ActionEntitlements(),
			Entitlements:       entitlementGate,
			Modules:            modules,
			AccountLinks:       accountLinks,
		}
		// The MCP endpoint is mounted beside the specification's routes rather than on them: it is
		// JSON-RPC over one path, not a REST resource, so it belongs in no OpenAPI document - and
		// it still travels through the whole middleware chain, which is what makes an agent's call
		// authenticated, rate limited and observed exactly like a person's (ai-first.md §1.1).
		// The CalDAV tree is mounted the same way, as a prefix: WebDAV rather than REST,
		// outside the contract, inside the middleware chain - authenticated by the same token
		// path, through HTTP Basic because a calendar client can send nothing else. The discovery
		// address of RFC 6764 redirects into it.
		caldav := rest.Mounted{
			Router: rest.Mounted{
				Router: controller.Routes(),
				Path:   calendar.WellKnown,
				Mount:  calendar.Discovery(),
			},
			Path:   calendar.Prefix,
			Prefix: true,
			Mount: &calendar.Controller{
				Feeds: work.ListCalendarFeeds{Writer: calendarFeedWriter},
				Views: work.ExportView{
					Views: savedViews, Containers: containers, Permits: authorizer,
					Query: work.QueryItems{
						Groups: queryGroups, Time: queryTime, Critical: queryCritical, Levels: queryLevels, Weeks: queryWeeks,
						Collections: containers, Reader: authorizer, Parts: partsReading, GoalPlaces: queryGoalPlaces, GoalsInUse: modules,
						Gate:  entryGate,
						Items: items, ItemLabels: itemLabels, Containers: containers, Fields: customFields,
						Authorizer: authorizer, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
					},
					ItemLabels: itemLabels, Audit: auditSink, UnitOfWork: unitOfWork,
					Clock: clockadapter.System{},
				},
				// The entry behind an address the view no longer answers: the same
				// read the API performs, so the permission is the same one.
				Items: work.GetWorkItem{
					Gate:  entryGate,
					Items: items, ItemLabels: itemLabels, Containers: containers,
					Authorizer: authorizer, UnitOfWork: unitOfWork,
				},
				Links: identity.WorkspaceLinks{Address: workspaceAddress(cfg), UnitOfWork: unitOfWork},
				Now:   clockadapter.System{}.Now,
				// The writes: a completion, a date, a name, a deletion, each the
				// ordinary use case performed as the token's account through the registry.
				UseCases: useCases,
			},
		}
		apiRoutes := rest.Mounted{
			Router: caldav,
			Path:   mcp.Path,
			Mount: mcp.Server{
				Catalogue: useCases,
				// The same store the outbound adapters read. One store, because two is how
				// one prompt comes to exist in two versions - and a suggestion's recorded prompt
				// version would then name a text that depends on who is reading it.
				Prompts: aiPrompts,
				// The streaming half. `Streams` is the *same* registry the change stream
				// uses, deliberately: an agent's stream is not a different kind of connection from
				// a browser's, so a pod's capacity is one number whoever is holding it and a
				// refusal shows up in the same metric.
				Sessions: security.NewMcpSessionIssuer(cfg.SecretKey),
				Streams:  streams,
				Wakeups:  changeListener,
				Signals:  metrics,
				Name:     "hubtask",
				Version:  version,
			},
		}

		authenticate := identity.AuthenticateToken{
			Tokens:     postgres.NewAccessTokenRepository(security.NewTokenHasher(cfg.SecretKey)),
			UnitOfWork: unitOfWork,
			Clock:      clockadapter.System{},
			// The week's first day for an account that set none: the locale's row.
			WeekStarts: renderer,
			// The session half: the signature refuses forgeries before any lookup, the
			// row answers whether the session is still alive. A session carries every declared
			// scope except the control plane's, because it is the person rather than a bounded
			// credential - and the admin surface is entered by a deliberately minted credential,
			// never by whoever happens to be signed in (api-guidelines.md §7).
			Sessions:      sessions,
			Signer:        sessionSigner,
			SessionScopes: catalogue.SessionScopes(),
			// The other end of the control plane's bound (ADR-0070 §1): a credential that names
			// `admin:tenants` loses it when the register does not name its holder, so a token
			// minted last month by somebody since removed stops reaching the control plane.
			Operators: postgres.NewOperatorRepository(),
			// A running view ends once its viewer may no longer start it (UC-ID-29 check 3).
			ViewRights: identity.ViewAsRights{
				Held: postgres.NewMembershipRepository(), Authorizer: authorizer, UnitOfWork: unitOfWork,
			},
		}
		// In multi mode a host that names another workspace than the credential is refused
		// (multi-tenancy.md §3); single mode reads no host.
		if cfg.Tenancy == envport.TenancyMulti {
			authenticate.Hosts = signInStore
			authenticate.InstallationHost = baseHostOf(cfg.BaseURL)
		}

		// Alexa's endpoint (ADR-0093): Amazon's signature checked, the linked account's token
		// authenticated as every other bearer is, the sentence done through the catalogue.
		controller.Intake.Alexa = voicepresentation.Alexa{
			Verifier: &alexa.Verifier{Client: outboundClient},
			Authenticate: func(ctx context.Context, token, locale string) (appshared.ActorContext, error) {
				return authenticate.Execute(ctx, identity.AuthenticateTokenCommand{
					Credential: token, RequestedLocale: locale,
					FallbackLocale: cfg.Locale.DefaultLocale, FallbackTimeZone: cfg.Locale.DefaultTimeZone,
				})
			},
			Assistant: voiceAssistant, Renderer: renderer, SkillIDs: cfg.Voice.AlexaSkillIDs,
		}

		// One limiter, two levels: per credential or client address before authentication, per
		// tenant after it. The first needs no database - it keys on a fingerprint of the
		// presented string - so a flood of invalid tokens costs no lookups.
		limiter := rest.NewRateLimiter()

		// Admission control in front of the whole API: above the configured number of
		// requests in flight, deferrable work - bulk, export, search, the query shapes - is
		// refused with `503` and a `Retry-After` instead of queueing behind the interactive path
		// (observability-reliability.md §6, RT-6). Nil when the threshold is zero, which is how
		// an installation on one machine says its rate limits are the whole of its admission
		// control.
		var admit rest.Shedder
		// The second stage, behind authentication: one workspace's deferrable calls hold at most a
		// quarter of the threshold, so its flood cannot shed everybody else's.
		var admitTenant rest.TenantShedder
		if cfg.LoadShed.Inflight > 0 {
			shedder := resilience.NewLoadShedder(resilience.LoadShedderConfig{
				Limit:      cfg.LoadShed.Inflight,
				RetryAfter: cfg.LoadShed.RetryAfter,
			})
			// The class is the middleware's decision, taken from the route template; what
			// crosses the boundary is a bool, because the presentation layer does not import the
			// outbound side (project-structure.md §2).
			admit = func(deferrable bool) (func(), error) {
				class := resilience.ClassInteractive
				if deferrable {
					class = resilience.ClassDeferrable
				}
				return shedder.Admit(class)
			}
			admitTenant = shedder.AdmitTenant
		}
		// A bearer the second stage refused is refused by the first until its Retry-After passes,
		// in front of the sign-in check (rest.RefusedBearers).
		refusedBearers := rest.NewRefusedBearers(clockadapter.System{}.Now)

		// The web interface, when this installation serves one (ADR-0028). It is built from the
		// bundle embedded at link time, so it is the same version as the API by construction -
		// there is no second artefact that could be a release behind.
		var ui http.Handler
		// The bundle's build, on every answer: during a rolling update a client and a pod can be of
		// two releases, and an unknown route is then a retry, not a 404 (api-guidelines.md §8).
		var build string
		if cfg.UI.Enabled {
			files, fsErr := webui.FS()
			if fsErr != nil {
				return fmt.Errorf("web interface: %w", fsErr)
			}
			// The origin the interface may reach for its media (ADR-0047): the storage
			// endpoint's under s3, none under local - derived from the configuration the
			// storage adapter was built from, so the two cannot disagree.
			mediaOrigin, originErr := storageadapter.MediaOrigin(cfg.Storage)
			if originErr != nil {
				return fmt.Errorf("web interface: %w", originErr)
			}
			handler, uiErr := webui.NewHandler(files, rest.WriteSecurityHeaders, mediaOrigin, cfg.UI.FrameAncestors...)
			if uiErr != nil {
				return fmt.Errorf("web interface: %w", uiErr)
			}
			// The previous release's content-hashed assets, where the image carries them
			// (deployment.md §5): a tab still on that release asks this pod for its chunks.
			if info, statErr := os.Stat(previousUIAssets); statErr == nil && info.IsDir() {
				handler = handler.WithPrevious(os.DirFS(previousUIAssets))
			}
			// The editor's frame opens, per page load, for the document server the page's
			// workspace entered and no other (ADR-0104, security.md §9).
			framed := mediaservice.FramedServer{
				Tenants: signInStore, Wopi: postgres.WopiRepository{}, UnitOfWork: unitOfWork,
				Multi: cfg.Tenancy == envport.TenancyMulti, InstallationHost: installationHost,
			}
			ui = handler.FramingSources(cfg.UI.FrameSources).WithDocumentServers(framed.OriginFor)
			build = webui.Build(files)
			if webui.IsPlaceholder(files) {
				// Worth saying once at startup rather than leaving somebody to discover it in a
				// browser: this binary was built without a frontend build, so "/" answers the
				// placeholder. It is the normal state of a `go build` and a defect in an image.
				slog.Warn("no user interface bundle was built into this binary; / serves the placeholder")
			}
		}

		// The chain, from the outside in. Observed stays outermost: a panic anywhere below it
		// still becomes a problem document, and every answer carries a request ID and a metric -
		// including the ones no handler produced. Authentication sits inside the bounds and
		// inside the first limit, so neither an oversized body nor a flood reaches a database
		// lookup.
		//
		// Fallback sits directly beneath it, above everything else, because the interface is
		// static: it needs no actor, no tenant and no idempotency key, and a page load that spent
		// six requests of the anonymous budget would make the first visit the last one. The API
		// keeps every path it owns; the interface gets what is left.
		//
		// Shedding sits under the CORS headers and above everything else the API does, because a
		// refusal must cost nothing: a shed request that had already read a body and resolved an
		// actor would be load rather than the absence of it. Under the headers, because a browser
		// that cannot read the `503` cannot act on its `Retry-After` either.
		api = &http.Server{
			Addr: cfg.HTTPAddr,
			Handler: proxyTrust.Wrap(rest.Observed{
				Router: rest.Fallback{
					API:      apiRoutes,
					Reserved: []string{rest.APIBasePath + "/", mcp.Path, calendar.Prefix, calendar.WellKnown},
					UI:       ui,
					// A page load beside a workspace's main address goes on to it (UC-INS-15 check 7).
					Browsers: identity.BrowserAddress{
						Hosts: postgres.NewOwnDomainRepository(), UnitOfWork: unitOfWork,
						BaseURL: cfg.BaseURL, InstallationHost: installationHost, Tenancy: cfg.Tenancy,
					},
					Serve: rest.Secured{CORS: cfg.CORS, Next: rest.BuildMarked{Build: build, Routes: apiRoutes, Next: rest.Shedding{
						Routes: apiRoutes, Admit: admit, Signals: metrics, Refused: refusedBearers, Summary: shedSummary,
						Next: rest.Bounded{
							MaxBodyBytes: cfg.Request.MaxBodyBytes,
							// The mail door's own bound: a message is not a document, and the
							// route reads one whole.
							MaxMailBytes: cfg.Request.MaxMailBytes,
							Timeout:      cfg.Request.Timeout,
							// A download's signed link is verified once for the three levels
							// that ask for it.
							Next: rest.VerifiedOnce{Capability: mediaCapability, Next: rest.Limited{
								Limiter: limiter, Signals: metrics,
								Level: "credential",
								Bucket: rest.CredentialBucket(
									cfg.RateLimit.AnonymousPerMinute,
									cfg.RateLimit.TokenPerMinute,
									cfg.RateLimit.Burst,
									cfg.RateLimit.TokenDepth(),
									mediaCapability),
								// The auth bucket (T-02): stricter than the anonymous budget, on the
								// three routes where a credential is guessed rather than presented.
								// In front of the ledger and the Argon2id work, so a fast guesser is
								// shed before either is reached. It applies to those routes and
								// passes everything else through.
								Next: rest.Limited{
									Limiter: limiter, Signals: metrics,
									Level: "auth",
									Bucket: rest.AuthBucket(
										cfg.RateLimit.AuthPerMinute, cfg.RateLimit.Burst),
									// The feed's own bucket, in front of the lookup rather than
									// behind it: a subscription polls, and one client polling hard
									// must not shed the calendar of somebody else behind the same
									// address (T-21).
									Next: rest.Limited{
										Limiter: limiter, Signals: metrics,
										Level: "feed",
										Bucket: rest.FeedBucket(
											cfg.RateLimit.TokenPerMinute, cfg.RateLimit.Burst),
										// A public form's submissions, per client address
										// (UC-SVC-13): the sign-in's budget, beside the proof of
										// work each one carries.
										Next: rest.Limited{
											Limiter: limiter, Signals: metrics,
											Level: "public_form",
											Bucket: rest.PublicFormBucket(
												cfg.RateLimit.AuthPerMinute, cfg.RateLimit.Burst),
											// And per network origin, so an address rotated
											// inside one /64 buys no fresh budget.
											Next: rest.Limited{
												Limiter: limiter, Signals: metrics,
												Level: "public_network",
												Bucket: rest.PublicFormNetworkBucket(
													cfg.RateLimit.AuthPerMinute, cfg.RateLimit.Burst),
												// A download whose signed link verifies counts per link, at the anonymous
												// rate, and per workspace, apart from its API budget (security.md §9); the
												// credential level let it pass the address. Every other request passes both.
												Next: rest.Limited{
													Limiter: limiter, Signals: metrics,
													Level:  "capability",
													Bucket: rest.CapabilityBucket(mediaCapability, cfg.RateLimit.AnonymousPerMinute, cfg.RateLimit.Burst),
													Next: rest.Limited{
														Limiter: limiter, Signals: metrics,
														Level:  "media",
														Bucket: rest.MediaBucket(mediaCapability, cfg.RateLimit.TenantPerMinute, cfg.RateLimit.TenantDepth()),
														Next: rest.Localised{
															Locale: cfg.Locale,
															// The catalogues present decide what a header lands
															// on; the renderer is the matcher.
															Negotiator: renderer,
															Next: rest.Authenticated{
																Routes:        apiRoutes,
																Authenticator: authenticate,
																Locale:        cfg.Locale,
																Next: rest.Limited{
																	// The workspace's own per-token ceiling,
																	// engaging only where one is configured.
																	Limiter: limiter, Signals: metrics,
																	Level:  "token",
																	Bucket: rest.OverrideBucket(cfg.RateLimit.OverrideDepth),
																	Next: rest.Limited{
																		Limiter: limiter, Signals: metrics,
																		Level: "tenant",
																		Bucket: rest.TenantBucket(
																			cfg.RateLimit.TenantPerMinute, cfg.RateLimit.TenantDepth()),
																		Next: rest.TenantShedding{
																			Routes: apiRoutes, Admit: admitTenant, Signals: metrics, Refused: refusedBearers, Summary: shedSummary,
																			Next: rest.Idempotent{
																				Guard:  idempotency.Guard{Store: postgres.NewIdempotencyStore(), UnitOfWork: unitOfWork},
																				Routes: apiRoutes,
																				Next:   apiRoutes,
																			},
																		},
																	},
																},
															},
														},
													},
												},
											},
										},
									},
								},
							}},
						}}}},
				},
				Metrics: metrics,
				Tracer:  tracing.Tracer("rest"),
				Role:    string(envport.RoleAPI),
			}),
			ReadHeaderTimeout: 5 * time.Second,
			IdleTimeout:       60 * time.Second,
		}
		concurrency.Go(ctx, "server.api", func(context.Context) {
			slog.Info("API ready", slog.String("addr", cfg.HTTPAddr))
			if err := api.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				errCh <- fmt.Errorf("api: %w", err)
			}
		})
	}

	// The loops this process runs, so that the shutdown can wait for them. Without that the grace
	// period would protect the request path only, and a pod being replaced would cut a job in
	// half and leave its lease to expire (deployment.md §5).
	var background []<-chan struct{}

	// The queue channel. It is wired whatever the roles are, because the pieces are the same;
	// what the roles decide is which loops run (ADR-0014).
	backgroundWork := postgres.NewUnitOfWork(backgroundPool)
	// Who is told about what happens. The first subscriber there has ever been: automation,
	// webhooks, the live stream and the search index register beside it.
	notify := notification.RecordNotifications{
		Notifications: notifications, Preferences: notificationPreferences, Accounts: accounts,
		Items: items, ItemMembers: itemMembers, Jobs: jobs,
		Clock: clockadapter.System{}, IDs: ids, Signals: metrics, Reach: authorizer, Requesters: authorizer,
		Links: entryLinks,
	}

	// The automation engine. The subscriber turns one event into one job per matching rule;
	// the engine that runs a job is the handler below, and the two are separate because a
	// subscriber runs inside the dispatcher's transaction and may not reach the use case registry.
	automationRuns := postgres.NewAutomationRunRepository(cursors)
	matchRules := automationservice.MatchRules{
		Entitlements: postgres.NewPlanRepository(),
		Rules:        automationRuns, Containers: containers, Jobs: jobs,
		Conditions: celexpression.New(),
		Jumble:     postgres.NewJumbleRepository(cursors),
		Clock:      clockadapter.System{},
		Reach:      authorizer,
		Readers:    authorizer,
	}

	// The relative-date producer. A second subscriber rather than a branch inside the first,
	// because it answers a different question: MatchRules asks which rules *want* this event, and
	// this one asks what the entry's deadline now means for the rules that measure from it.
	relativeDates := automationservice.RelativeDates{
		Rules: automationRuns, Occurrences: postgres.NewAutomationRuleRepository(cursors),
		Entries: items, Containers: containers, Jobs: jobs,
		Clock: clockadapter.System{}, IDs: ids,
		Workspaces: postgres.NewWorkspaceSettingsRepository(),
		Calendars: servicedeskservice.RuleCalendars{
			Calendars:    servicedeskservice.WithInstallation{Calendars: serviceDeskStore.Calendars(), Installation: installationCalendars},
			HubCalendars: serviceDeskStore.HubCalendars(),
		},
	}

	// The optional bus (ADR-0042). Everything about it is conditional on a URL having been
	// configured, and that is what "optional" has to mean: with none, no connection is attempted,
	// no subscriber is registered, no job is written and no row is paid for.
	// The probe is registered either way, so that /meta/health says "disabled" rather than saying
	// nothing: an operator looking for the bus should find out that this installation has none,
	// which is a different answer from the report having forgotten about it (the mail sender makes
	// the same choice for the same reason).
	busGuard := busBreaker(cfg.Bus.Enabled(), metrics, registry)

	var busFanOut []eventbusport.Subscriber
	var busPublication queueport.Handler
	if cfg.Bus.Enabled() {
		bus := eventbus.NewResilient(
			eventbus.NewPublisher(ctx, eventbus.PublisherConfig{
				URL:             cfg.Bus.URL,
				SubjectPrefix:   cfg.Bus.SubjectPrefix,
				CredentialsFile: cfg.Bus.CredentialsFile,
				ConnectTimeout:  cfg.Bus.ConnectTimeout,
				PublishTimeout:  cfg.Bus.PublishTimeout,
			}),
			busGuard,
		)
		busFanOut = []eventbusport.Subscriber{integrationservice.BusFanOut{
			Jobs: jobs, Clock: clockadapter.System{},
		}}
		busPublication = eventbus.Publication{
			Events: outbox, Bus: bus, UnitOfWork: backgroundWork,
			Source: cfg.BaseURL, Signals: metrics,
		}
	}

	webhookFanOut := integrationservice.FanOut{
		Entitlements:  postgres.NewPlanRepository(),
		Subscriptions: postgres.NewWebhookSubscriptionRepository(),
		Deliveries:    postgres.NewWebhookDeliveryRepository(),
		Jobs:          jobs, Clock: clockadapter.System{}, IDs: ids,
		Reach: authorizer, Containers: containers, Conditions: celexpression.New(),
	}

	dispatcher := eventbus.Dispatcher{
		Events:   postgres.NewOutbox(jobs),
		Consumed: postgres.NewConsumption(clockadapter.System{}),
		// The webhook fan-out is a subscriber like the notifications: one event in, a delivery job
		// per interested subscription out. It deliberately does not implement TakesReplays, so a
		// restore reaches no external system (backup-restore.md §8.4).
		// The automation engine beside them, and it deliberately does not implement TakesReplays
		// either: no rule fires for a restore's events (backup-restore.md §8.4, BK-5).
		// The bus joins them only when one is configured: appending an empty slice is how
		// an installation without a bus ends up with exactly the subscriber list it had before.
		Subscribers: append([]eventbusport.Subscriber{
			notify, webhookFanOut, matchRules, relativeDates,
			// The SLA clocks (UC-SVC-02): armed, paused, met and stopped by what happens to the
			// entry, in the dispatcher's transaction; never on a replay.
			servicedeskservice.SLAClocks{
				Calendars:    servicedeskservice.WithInstallation{Calendars: serviceDeskStore.Calendars(), Installation: installationCalendars},
				Policies:     serviceDeskStore.Policies(),
				HubCalendars: serviceDeskStore.HubCalendars(), Containers: containers,
				Records: slaRecords, Items: items, IDs: ids,
				Timers:     calendarservice.Clocks{Timers: postgres.NewTimerRepository(), Jobs: jobs, IDs: ids},
				Requesters: postgres.RequesterRepository{IDs: ids},
				Accounts:   accounts, Organisations: serviceDeskStore.Organisations(),
				Options: modules,
			},
			// The teams' promises beside the requester's (UC-SVC-02 checks 10 to 12).
			servicedeskservice.OLAClocks{
				Calendars:    servicedeskservice.WithInstallation{Calendars: serviceDeskStore.Calendars(), Installation: installationCalendars},
				Policies:     serviceDeskStore.Policies(),
				HubCalendars: serviceDeskStore.HubCalendars(), Containers: containers,
				Records: serviceDeskStore.Records(), Groups: servicedeskservice.HeldGroups{Groups: groups},
				Items: items, IDs: ids, Options: modules,
				Timers: calendarservice.Clocks{Timers: postgres.NewTimerRepository(), Jobs: jobs, IDs: ids},
			},
			// A public reply mailed to the requesters an entry was filed for by mail (UC-SVC-12):
			// one job per comment, the mail sent outside the dispatcher's transaction.
			servicedeskservice.RequesterReplies{Requesters: postgres.RequesterRepository{IDs: ids}, Jobs: jobs, Links: entryLinks},
			// The satisfaction question of a resolved entry filed for requesters by mail
			// (UC-SVC-07 check 6): one job per completion.
			servicedeskservice.SatisfactionQuestions{Requesters: postgres.RequesterRepository{IDs: ids}, Jobs: jobs},
			// The check a deletion seeds (ADR-0060): one job per workspace, never the check itself
			// inside the dispatcher's transaction.
			automationservice.CheckOnDeletion{Jobs: jobs},
			// What asks for a workspace's vectors to be brought up to date. A seed rather
			// than the work: one deduplicated job per workspace, and the pass behind it decides
			// which entries actually owe an embedding.
			work.SeedEmbedding{
				Jobs: jobs, Delay: 30 * time.Second, Clock: clockadapter.System{},
			},
			// What asks for a proposal about each new jumble entry where the workspace switched
			// that on: a seed, one job per arrival, judged when it runs (UC-JUM-07 check 10).
			jumbleservice.ArrivalProposals{
				Workspaces: postgres.NewWorkspaceSettingsRepository(), Jobs: jobs,
				Audit: auditSink, Clock: clockadapter.System{},
			},
		},
			busFanOut...),
		Clock:       clockadapter.System{},
		Batch:       cfg.Queue.OutboxBatch,
		MinInterval: cfg.Queue.OutboxMinInterval,
		MaxInterval: cfg.Queue.OutboxMaxInterval,
		Lag:         metrics.OutboxLag,
	}

	// The kinds this build knows. The scheduler publishes a zero for each of them, so that the
	// backlog gauge exists before there is a backlog.
	// The retention run, and the queue's way into it. One pass per job execution, because the
	// handler runs inside the transaction the runner opened - the job comes back for the next pass
	// rather than looping inside one transaction (data-retention.md §5).

	// The reclamation of unreferenced files. The one handler that runs outside the runner's
	// transaction (queue.Detached): the pass deletes bytes from a bucket between two writes, and a
	// transaction held open across that call is what observability-reliability.md §8 forbids.
	mediaReconciliation := worker.MediaReconciliation{
		Reconciliation: mediaservice.ReconcileMedia{
			Objects: mediaObjects, Store: mediaStore, Removals: lifecycleStore,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{},
			Config: cfg.Media, Retention: cfg.Retention, Signals: metrics,
			// The revival's bound: this release's recount in the instance journal (data-protection.md §5).
			Counting: &mediaservice.Counting{Census: mediaObjects, IDs: ids, Release: version},
		},
		Interval:     cfg.Media.Interval,
		Continuation: cfg.Queue.OutboxMinInterval,
	}

	// The two halves of telling somebody something. The invitation writes a record inside the
	// runner's transaction; the delivery reaches an SMTP server and therefore owns its own
	// (queue.Detached, observability-reliability.md §8).
	invitationMessage := worker.InvitationMessage{
		Invitation: notification.RecordInvitation{
			Notifications: notifications, Accounts: accounts, Jobs: jobs,
			Clock: clockadapter.System{}, IDs: ids, Signals: metrics,
		},
	}
	// The reset link (ADR-0068 §6). Its own handler rather than a notification record: there is no
	// preference to consult, nothing to list and nothing to mark read - what there is, is a
	// credential on its way to a mailbox.
	passwordResetMessage := worker.PasswordResetMessage{
		Reset: notification.SendPasswordReset{
			Resets:         resetMinterAdapter{mint: identity.MintResetToken{Writer: passwordWriter}},
			Mail:           mailSender,
			Renderer:       renderer,
			Workspaces:     postgres.NewWorkspaceSettingsRepository(),
			UnitOfWork:     unitOfWork,
			FallbackLocale: cfg.Locale.DefaultLocale,
			Addresses:      workspaceAddress(cfg),
		},
	}
	// The link that confirms a managed account's new address, minted at delivery.
	addressConfirmationMessage := worker.AddressConfirmationMessage{
		Send: notification.SendAddressConfirmation{
			Links: addressMinterAdapter{mint: identity.MintAddressLink{
				Requests: addressRequests, Entropy: clockadapter.CryptoRandom{}, UnitOfWork: unitOfWork,
				Clock: clockadapter.System{},
			}},
			Mail:           mailSender,
			Renderer:       renderer,
			Workspaces:     postgres.NewWorkspaceSettingsRepository(),
			UnitOfWork:     unitOfWork,
			FallbackLocale: cfg.Locale.DefaultLocale,
			Addresses:      workspaceAddress(cfg),
		},
	}
	// An operator's opening of the password: its notices to the administrators, and the job
	// that records its end once the time has passed.
	passwordOpeningMessage := worker.PasswordOpeningMessage{
		Send: notification.SendPasswordOpening{
			Accounts: accounts, Workspaces: postgres.NewWorkspaceSettingsRepository(),
			Mail: mailSender, Renderer: renderer, UnitOfWork: unitOfWork,
			FallbackLocale: cfg.Locale.DefaultLocale, Addresses: workspaceAddress(cfg),
		},
	}
	// A person told that a way into their account changed (ADR-0078 §6).
	wayInChangedMessage := worker.WayInChangedMessage{
		Send: notification.SendWayInChanged{
			Accounts: accounts, Workspaces: postgres.NewWorkspaceSettingsRepository(),
			Providers: postgres.NewIdentityProviderRepository(),
			Mail:      mailSender, Renderer: renderer, UnitOfWork: unitOfWork,
			FallbackLocale: cfg.Locale.DefaultLocale, Addresses: workspaceAddress(cfg),
		},
	}
	// A member told by mail that the workspace's address changed (multi-tenancy.md §3.1).
	addressChangeMessage := worker.AddressChangeMessage{
		Send: notification.SendAddressChange{
			Accounts: accounts, Workspaces: postgres.NewWorkspaceSettingsRepository(),
			Mail: mailSender, Renderer: renderer, UnitOfWork: unitOfWork,
			FallbackLocale: cfg.Locale.DefaultLocale, Addresses: workspaceAddress(cfg),
		},
	}
	passwordOpeningEnd := worker.PasswordOpeningEnd{
		End: adminservice.EndPasswordOpening{Writer: passwordOpeningWriter},
	}
	notificationDelivery := worker.NotificationDelivery{
		Delivery: notification.DeliverNotification{
			Notifications: notifications, Preferences: notificationPreferences,
			Accounts: accounts, Items: items, Mail: mailSender, Renderer: renderer,
			// No mail server: suppressed at once, not retried into the dead letters.
			WithoutMail: !cfg.Mail.Configured(),
			// The subjects that are not an entry: the rule that was switched off,
			// the subscription that stopped being called.
			Rules:         postgres.NewAutomationRuleRepository(cursors),
			Subscriptions: postgres.NewWebhookSubscriptionRepository(),
			// The emergency access a member is told of: opener, times, reason and hub.
			Accesses: postgres.NewEmergencyAccessRepository(),
			// The role somebody was given, and the hub or collection it is on.
			Grants: grants, Places: containers,
			// The page whose review fell due.
			Pages: postgres.NewPageRepository(),
			// The agent its owner is told of.
			Agents: agentStore,
			// The connected mailbox its administrators are told has refused for an hour.
			Mailboxes: mailboxAddresses{postgres.NewMailboxRepository()},
			// The SAML provider whose certificates end, and when.
			SAMLProviders: samlProviderEnds{postgres.NewIdentityProviderRepository()},
			// The calendar push, connector or forge hook that stopped, by the name it is known by.
			Connections: connectionNames{pushes: postgres.NewCalendarPushRepository(), connectors: postgres.NewCmdbConnectorRepository(), hooks: postgres.NewCodeForgeRepository()},
			Boards:      postgres.NewWhiteboardRepository(),
			// The attestation round a reminder names, and how many of the owner's objects wait.
			Rounds: roundsWaiting{postgres.NewCmdbAssuranceRepository()},
			// The approval a message is about, and through it the entry.
			Approvals: serviceDeskStore.Approvals(),
			// The baseline a plan slipped from, and through it the plan's place.
			Baselines: postgres.NewPlanningRepository().Baselines(),
			// The entry's ticket key on the intake's address as Reply-To, so an answer becomes a
			// comment (ADR-0094).
			Replies: mailservice.Replies{Writer: mailWriter},
			// The workspace's default language for a recipient who has not chosen one,
			// and the installation's after it - the chain authentication resolves too.
			Workspaces: postgres.NewWorkspaceSettingsRepository(), FallbackLocale: cfg.Locale.DefaultLocale,
			UnitOfWork: backgroundWork, Clock: clockadapter.System{},
			// An address refused for good is not tried again until its person clears it.
			Undeliverable: postgres.NewMailUndeliverableRepository(),
			// Every link leads to the workspace's main address (ADR-0095 §2).
			Addresses: workspaceAddress(cfg),
			Signals:   metrics,
			// The invitation mail's link is the redemption token, minted at delivery so
			// the plaintext exists exactly once, in the message on its way out.
			Redemptions: identity.MintRedemptionToken{
				Accounts: postgres.NewSignInRepository(
					security.NewRedemptionTokenHasher(cfg.SecretKey),
					security.NewAuthAttemptHasher(cfg.SecretKey)),
				UnitOfWork: backgroundWork, Clock: clockadapter.System{},
				Entropy: clockadapter.CryptoRandom{},
			},
		},
	}

	// The firing of what is due. It reads the reminders, writes the records through the same
	// notification path everything else uses, and decides when to come back - which is why it
	// holds its own job row for the pass.
	reminderFiring := worker.ReminderFiring{
		Firing: work.FireReminders{
			Reminders: reminders, Items: items, Schedule: items, Containers: containers,
			ItemMembers: itemMembers,
			Visibility:  authorizer,
			Notifier: notification.RecordReminder{
				Notifications: notifications, Preferences: notificationPreferences,
				Accounts: accounts, Jobs: jobs,
				Clock: clockadapter.System{}, IDs: ids, Signals: metrics,
			},
			Events: outbox, Changes: changes,
			Clock: clockadapter.System{}, IDs: ids, HLC: hybrid, Signals: metrics,
			BatchSize: work.DefaultReminderBatch,
		},
		Queue: jobs,
		Clock: clockadapter.System{},
		// A batch that filled comes straight back, at the same short wait the other pollers use
		// for the same reason; a wake-up that is due now waits a moment rather than spinning.
		Continuation: cfg.Queue.OutboxMinInterval,
		MinimumWait:  cfg.Queue.OutboxMinInterval,
	}

	// What a series owes. The copy is the duplicate use case's, wired with the same repositories the use
	// case uses: an occurrence is a copy of the template with its subtree, and rebuilding that
	// would be a second answer to what a copy carries.
	recurrenceMaterialisation := worker.RecurrenceMaterialisation{
		Materialisation: work.MaterializeOccurrences{
			Recurrences: recurrences, Items: items, Containers: containers,
			Copy:     duplicate,
			Expander: recurrenceadapter.New(),
			Events:   outbox,
			Clock:    clockadapter.System{}, IDs: ids, Signals: metrics,
			RuleBatch: work.DefaultRuleBatch, OccurrenceBatch: work.DefaultOccurrenceBatch,
		},
		Queue:        jobs,
		Clock:        clockadapter.System{},
		Continuation: cfg.Queue.OutboxMinInterval,
		MinimumWait:  cfg.Queue.OutboxMinInterval,
	}

	// The backup run and the two jobs around it. The run is Detached: it holds a
	// REPEATABLE READ snapshot while it streams to somebody else's machine, and doing that inside
	// the runner's own transaction would mean two open at once - the runner's for minutes, on the
	// pool the API shares.
	backupPerformer := backupservice.Performer{
		Runs: backupRuns, Targets: backupTargets,
		Export: postgres.NewBackupExportRepository(postgres.DefaultExportBatch),
		Opener: backupAdapters, Encryptor: encryptor, Keys: encryptor,
		Cipher: crypto.NewStream(clockadapter.CryptoRandom{}), Objects: mediaStore,
		Snapshot: unitOfWork, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids, Entropy: clockadapter.CryptoRandom{},
		SchemaVersion: schemaVersion(), ProductVersion: version,
	}
	// Data subject requests: the export that is a Hubtask archive rather than a second format.
	privacyExporter := privacyservice.Exporter{
		Requests: privacyStore, Subjects: privacyStore, Accounts: accounts, Kudos: privacyStore,
		IntakeLines: postgres.RequesterRepository{IDs: ids}, Mail: postgres.RequesterRepository{IDs: ids},
		Targets: backupservice.StoreOpener{
			Targets: backupTargets, Opener: backupAdapters, Encryptor: encryptor,
			UnitOfWork: unitOfWork,
		},
		Rows:    postgres.NewBackupExportRepository(postgres.DefaultExportBatch),
		Objects: mediaStore, Cipher: crypto.NewStream(clockadapter.CryptoRandom{}),
		Audit: auditSink, Snapshot: unitOfWork, UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids,
		SchemaVersion: schemaVersion(), ProductVersion: version,
	}
	privacyPerformer := privacyservice.Performer{
		Requests: privacyStore, Eraser: privacyEraser, Exporter: privacyExporter,
		Audit: privacyEraser.Audit, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
	}

	// The audit export. It writes to a backup target through the seam that owns a target's
	// credentials, because an export needs somewhere to put bytes and has no business with them.
	auditArchivist := auditservice.Archivist{
		Trail: auditTrail, Pseudonyms: privacyStore,
		Targets: backupservice.StoreOpener{
			Targets: backupTargets, Opener: backupAdapters, Encryptor: encryptor,
			UnitOfWork: unitOfWork,
		},
		Encryptor: encryptor, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		ProductVersion: version,
	}

	// The restore, and the backup it takes before a destructive mode. It shares the
	// performer so that the safety copy is the same act a scheduled backup is - a second way of
	// writing an archive would be a second archive format to keep in step.
	backupApplier := backupservice.Applier{
		Restores: backupRestores, Targets: backupTargets,
		Import:  postgres.BackupImportRepository{Generations: liveDocuments},
		Journal: postgres.NewDeletionJournalRepository(postgres.DefaultJournalBatch),
		Opener:  backupAdapters, Encryptor: encryptor, Keys: encryptor,
		Cipher: crypto.NewStream(clockadapter.CryptoRandom{}), Objects: mediaStore,
		// An archive downloaded with a passphrase opens with the key it derives (§4).
		Deriver: crypto.NewPassphrase(clockadapter.CryptoRandom{}),
		Safety:  backupPerformer, UnitOfWork: unitOfWork,
		// The legal holds a replace reads in the transaction that empties the workspace (§8.2).
		Holds: postgres.NewLifecycleRepository(),
		// The synchronisation epoch a restore advances (backup-restore.md §8.3), so that every
		// device's cursor minted before is refused and the restored rows reach them through the walk.
		Epochs: postgres.NewEpochRepository(),
		// A purchase platform learns of a restore in place and of one into a new workspace.
		Platform: platformEvents,
		// A page or a board a merge writes over starts its live document anew.
		Live:  liveDocuments,
		Clock: clockadapter.System{}, IDs: ids,
		SchemaVersion: schemaVersion(), Batch: backupservice.DefaultRestoreBatch,
		// The archive carries no timers (§8.4): what a restore wrote gets its clocks back.
		Clocks: []backupservice.ClockRearmer{
			servicedeskservice.RestoredClocks{
				Records: serviceDeskStore.Records(), Approvals: serviceDeskStore.Approvals(),
				Policies:     serviceDeskStore.Policies(),
				Calendars:    servicedeskservice.WithInstallation{Calendars: serviceDeskStore.Calendars(), Installation: installationCalendars},
				HubCalendars: serviceDeskStore.HubCalendars(), Containers: containers, Items: items,
				Timers: calendarservice.Clocks{
					Timers: postgres.NewTimerRepository(), Jobs: jobs, Clock: clockadapter.System{}, IDs: ids,
				},
			},
			knowledgeservice.RestoredReviews{
				Pages: postgres.NewPageRepository(), Timers: reviewClocks, Clock: clockadapter.System{},
			},
		},
	}
	// The trial restore (backup-restore.md §5): the run that wrote a FULL archive reads it back
	// through the applier, in the same job. The applier's own safety copy keeps the performer as it was
	// before this line - a copy taken before a restore has no archive to read back yet.
	backupPerformer.Trial = backupApplier
	retention := worker.RetentionSweep{
		Retention: lifecycle.RunRetention{
			Policies: lifecycleStore, Runs: lifecycleStore, Purger: purger,
			Remainders: privacyservice.ErasureRemainders{Kept: privacyStore, Jobs: jobs},
			Orphans:    lastMember,
			// The templates a legal hold kept after their deletion, removed once none does
			// (data-retention.md §4).
			DeletedTemplates:           postgres.DeletedTemplateRepository{},
			DeletedWhiteboardTemplates: postgres.DeletedWhiteboardTemplateRepository{},
			History:                    notifications,
			// The outbox's own rows: ADR-0007's second countermeasure, for a table that would
			// otherwise only ever grow.
			Events: postgres.NewDispatchedEvents(),
			// The jumble. Ninety days from the arrival for what was never converted, which
			// is the one place raw inbound text would otherwise sit
			// for ever.
			Inbox: postgres.NewJumbleRepository(cursors),
			// The webhook delivery log, thirty days (data-retention.md §3).
			Deliveries: postgres.NewWebhookDeliveryRepository(),
			// The mail intake's log, thirty days (ADR-0094).
			MailReceipts: postgres.NewMailIntakeRepository(),
			// A live document's compacted history, thirty days (offline-sync.md §13).
			DocumentHistory: postgres.NewRealtimeRepository(),
			// The agents' ledger thirteen months, their held acts and jobs ninety days (accepted.md B).
			AgentLedger: postgres.AgentLedgerExpiry{}, AgentRequests: postgres.AgentRequestExpiry{},
			AgentJobs: postgres.AgentJobExpiry{},
			// Ended timers thirty days, connector runs ninety (data-retention.md §3).
			Timers: postgres.EndedTimerExpiry{}, ConnectorRuns: postgres.ConnectorRunExpiry{},
			// Requesters without an account, 24 months after their last contact (accepted.md B).
			Requesters: postgres.RequesterRepository{IDs: ids},
			// Their intake's "From:" line goes with them (third answers 2).
			RequesterLines: privacyservice.StripIntakeLines{
				Lines: postgres.RequesterRepository{IDs: ids}, Entries: ruleCatalogue,
				Pages: postgres.IntakePageRepository{}, Documents: liveDocuments,
			},
			// Pages and boards trashed on their own, after the trash's period, page versions
			// thinned after ninety days (accepted.md B), and a board's history only under the
			// workspace's own rule (WHITEBOARD_HISTORY).
			Documents: lifecycle.DocumentSweep{
				Trash: postgres.DocumentTrash{}, Versions: postgres.PageVersionThinning{},
				Whiteboards: postgres.WhiteboardHistoryAging{}, Rules: postgres.NewRetentionRuleRepository(),
				Changes: changes, HLC: hybrid,
			},
			// The SESSION kind: expired and revoked sessions age out through the engine,
			// not a second sweeper.
			Sessions: postgres.NewSessionRepository(),
			// The devices that synchronise: silent past their period, their sign-in is
			// revoked and the row goes.
			Devices: postgres.NewDeviceRepository(),
			// The synchronisation's records: the operation log and the tombstones past
			// the offline window; the change log's months fall as partitions, the leader's duty.
			SyncLog: postgres.NewSyncLogSweeper(),
			// Requests' stored answers, a day after they arrived: the data catalogue's promise,
			// and the floor of the replay api-guidelines.md §5 promises.
			IdempotencyKeys: postgres.NewIdempotencyStore(),
			// The text a legal hold kept on a deleted comment, cleared once no hold
			// covers it (data-retention.md §4).
			KeptTexts: postgres.KeptCommentTextRepository{},
			// What AI proposed. Thirty days, the shortest default in the catalogue: a
			// suggestion is about a state of an entry, and an entry's state does not stay still.
			Proposals: postgres.NewSuggestionRepository(cursors),
			Clock:     clockadapter.System{}, IDs: ids, Signals: metrics,
			// The rule-driven half. It shares the purger, so a retention hard delete owes
			// exactly what a person's purge owes: a journal entry, a tombstone and an event per
			// row that goes.
			Rules: postgres.NewRetentionRuleRepository(),
			// A rule set aside for a pass shows why, written beside the pass (data-retention.md §2).
			RuleFailures: postgres.NewRetentionRuleRepository(), Independent: unitOfWork,
			Sweeper: lifecycle.Sweeper{
				Rules:   postgres.NewRetentionRuleRepository(),
				Marking: postgres.NewRetentionMarkingRepository(),
				Holds:   lifecycleStore, Items: items, Entries: items, Purger: purger, Conditions: celexpression.New(), Changes: changes,
				Restrictions: privacyStore,
				// The advance warning of data-retention.md §6 (R-1), through the notification path:
				// the preference is honoured, the record is deduplicated, and the send is a job.
				Warnings: notification.RecordRetentionWarning{
					Notifications: notifications, Accounts: accounts,
					Memberships: postgres.NewMembershipRepository(), Members: itemMembers,
					Preferences: notificationPreferences, Jobs: jobs,
					Clock: clockadapter.System{}, IDs: ids, Signals: metrics, Reach: authorizer,
				},
				Export: backupservice.RetentionExport{
					Performer: backupPerformer, IDs: ids,
				},
				Clock: clockadapter.System{}, IDs: ids, HLC: hybrid,
				Batch: cfg.Retention.BatchSize,
				// Where each read stopped, so a long read-past continues on the next pass rather
				// than starting over inside the job's deadline (data-retention.md §5).
				Cursors: postgres.NewRetentionCursorRepository(),
			},
		},
		Interval:     cfg.Retention.Interval,
		Continuation: cfg.Queue.OutboxMinInterval,
	}

	backupPass := backupservice.SchedulePass{
		Schedules: backupSchedules, Runs: backupRuns, Jobs: jobs,
		Expander: recurrenceadapter.New(), UnitOfWork: unitOfWork,
		Clock: clockadapter.System{}, IDs: ids,
	}
	backupRun := worker.BackupRun{
		Performer: backupPerformer,
		Progress:  jobs,
		Expiry: worker.BackupExpiry{
			Performer: backupPerformer,
			Schedules: backupservice.SchedulePlans{Schedules: backupSchedules, UnitOfWork: unitOfWork},
		},
	}

	// The webhook deliverer. Detached, because the call to somebody else's server happens
	// between two short transactions rather than inside one long one - holding a database
	// connection for as long as a subscriber's server feels like taking is what
	// observability-reliability.md §8 forbids.
	//
	// Through the guarded client, always: a webhook target is an egress channel exactly as a
	// backup target is, so a private range or the cloud metadata address is refused unless the
	// installation has deliberately released private networks (rule 6, T-07).
	webhookDelivery := webhook.Deliverer{
		Entitlements:  postgres.NewPlanRepository(),
		Subscriptions: postgres.NewWebhookSubscriptionRepository(),
		Deliveries:    postgres.NewWebhookDeliveryRepository(),
		Events:        postgres.NewOutbox(jobs),
		Outcomes: integrationservice.Outcomes{
			Subscriptions: postgres.NewWebhookSubscriptionRepository(),
			Audit:         auditSink, Clock: clockadapter.System{},
			// The owner is told through the notification path rather than a new channel: the
			// preference is honoured and the send is a job like every other.
			Notifier: notification.RecordWebhookDisabled{
				Notifications: notifications, Accounts: accounts,
				Preferences: notificationPreferences, Jobs: jobs,
				Clock: clockadapter.System{}, IDs: ids, Signals: metrics,
			},
		},
		Encryptor: encryptor, Signer: security.NewWebhookSigner(),
		Client:     outboundClient,
		UnitOfWork: backgroundWork, Jobs: jobs,
		Clock: clockadapter.System{}, IDs: ids,
		Source: cfg.BaseURL,
		NextAttempt: resilience.Backoff{
			// automation.md §3.1's ladder: eight attempts with the backoff reaching a day, which
			// comes to a little over two days of trying before the dead letter.
			Attempts: integrationmodel.MaxDeliveryAttempts,
			Base:     30 * time.Second,
			Max:      24 * time.Hour,
		}.Delay,
		Signals: metrics,
		// A chat room's sentence, from the catalogue in the subscription's language (UC-INT-12).
		Texts: renderer,
	}
	// The installation's deliveries to a purchase platform (UC-INS-14): the same signature, client
	// and ladder, and no switching off.
	platformDelivery := webhook.PlatformDeliverer{
		Subscriptions: postgres.NewPlatformSubscriptionRepository(),
		Deliveries:    postgres.NewPlatformDeliveryRepository(),
		Events:        postgres.NewPlatformEventRepository(),
		Encryptor:     encryptor, Signer: security.NewWebhookSigner(), Client: outboundClient,
		UnitOfWork: backgroundWork, Jobs: jobs, Clock: clockadapter.System{}, Source: cfg.BaseURL,
		NextAttempt: webhookDelivery.NextAttempt, Signals: metrics,
	}

	// The outbound call: an HTTP_REQUEST action's HTTP, detached from every transaction and
	// through the guarded client, with the sealed header secret opened for the length of one call.
	outboundCall := automation.OutboundCall{
		Events:     postgres.NewOutbox(jobs),
		Encryptor:  encryptor,
		Compiler:   celexpression.New(),
		Signer:     security.NewWebhookSigner(),
		Client:     outboundClient,
		UnitOfWork: backgroundWork,
		Clock:      clockadapter.System{},
		Entries:    items,
		Containers: containers,
	}

	// The engine. It reaches the use case registry as the rule's own account, which is why
	// it is a queue handler rather than a subscriber: a subscriber runs inside the dispatcher's
	// transaction, and an action is a use case.
	automationRun := worker.AutomationRun{
		Engine: automationservice.RunRule{
			Entitlements: postgres.NewPlanRepository(),
			Reach:        authorizer,
			Quota:        quotaGuard,
			Rules:        postgres.NewAutomationRuleRepository(cursors),
			Runs:         automationRuns,
			Failures:     automationRuns,
			Events:       outbox,
			Source:       outbox,
			Dispatcher:   dispatchActions{catalogue: ruleCatalogue},
			Scopes:       actionScopes{catalogue: ruleCatalogue},
			Conditions:   celexpression.New(),
			// *For which entries* (UC-AUT-01/13) is POST /items:query's use case, asked as run_as.
			EntryScope: goalSummaries.Query.Descriptor().Handler,
			Entries:    items,
			Containers: containers,
			Labels:     itemLabels,
			Members:    itemMembers,
			Links:      entryLinks,
			Jumble:     postgres.NewJumbleRepository(cursors),
			Guard:      runClaims{store: postgres.NewIdempotencyStore()},
			Signals:    metrics,
			// No run acts as or about a person whose processing is restricted (Art. 18).
			Restrictions: privacyStore,
			Owners: notification.RecordRuleDisabled{
				Notifications: notifications, Accounts: accounts,
				Preferences: notificationPreferences, Jobs: jobs,
				Clock: clockadapter.System{}, IDs: ids, Signals: metrics,
			},
			// Where a WAIT parks its resume: the suspended run and the job that brings it
			// back commit together with the runner's transaction.
			Jobs:       jobs,
			UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
		},
		Rules: postgres.NewAutomationRuleRepository(cursors),
	}
	stepRules.Rules = automationRuns
	stepRules.Containers = containers
	stepRules.Entitlements = postgres.NewPlanRepository()
	stepRules.Engine = automationRun.Engine

	// The installation's sweep of what it keeps for a purchase platform (UC-INS-14): one job
	// without a tenant, seeded below when a worker starts.
	// The own domains' check (ADR-0095 §4): every lookup through the DNS port under its deadline.
	ownDomainCheck := adminservice.CheckOwnDomains{
		OwnDomains: adminservice.OwnDomains{
			Domains: postgres.NewOwnDomainRepository(), Doors: postgres.NewOwnDomainRepository(),
			Audit: auditSink, UnitOfWork: backgroundWork, Clock: clockadapter.System{},
			Tenancy: cfg.Tenancy, InstallationHost: installationHost,
		},
		Resolver: dnsadapter.Resolver{Timeout: cfg.Outbound.ConnectTimeout},
		Jobs:     jobs,
	}
	platformSweep := adminservice.SweepPlatformEvents{
		Events: postgres.NewPlatformEventRepository(), Deliveries: postgres.NewPlatformDeliveryRepository(),
		Jobs: jobs, UnitOfWork: backgroundWork,
		Clock: clockadapter.System{}, Tenancy: cfg.Tenancy,
	}
	importJob := worker.Import{
		Runner: importservice.Runner{
			Runs: importRuns, Objects: mediaObjects, Store: mediaStore, Converters: importConverters,
			Containers: containers, Buckets: buckets, Labels: labels, Items: items,
			Applier: backupApplier, Forms: entryGate.Forms, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
			Ladders: work.Ladders{Profiles: profiles, Structure: structures}, Options: modules,
			MaxBytes: cfg.Request.MaxUploadBytes, SchemaVersion: schemaVersion(), ProductVersion: version,
			Statuses: work.StatusSettler{
				Workflow: workflowGate,
				Statuses: work.StatusMover{Workflows: workflows, Activity: journal, Changes: changes, HLC: hybrid, Boards: boards},
			},
		},
		Progress: jobs,
	}
	// Durable timers on business calendars (domain-model.md §3.7): every purpose has its handler
	// in Elapsed.
	timerFiring := worker.TimerFiring{
		Firing: calendarservice.FireTimers{
			Timers: postgres.NewTimerRepository(), Clock: clockadapter.System{},
			BatchSize:  calendarservice.DefaultTimerBatch,
			Savepoints: unitOfWork, Signals: metrics,
			Elapsed: map[calendardomain.Purpose]calendarservice.TimerElapsed{
				calendardomain.PurposeSLA: servicedeskservice.SLAElapsed{
					Records: slaRecords, Items: items, Events: outbox, IDs: ids,
					Containers: containers, Options: modules,
				},
				calendardomain.PurposeOLA: servicedeskservice.OLAElapsed{
					Records: serviceDeskStore.Records(), Items: items, Events: outbox, IDs: ids,
					Containers: containers, Options: modules,
				},
				calendardomain.PurposeApproval: servicedeskservice.ApprovalElapsed{
					Store: deskApprovals, Notify: approvalNotice,
					Items: items, Containers: containers, Options: modules,
				},
				calendardomain.PurposePostPublish: knowledgeservice.PostPublishElapsed{
					Pages: postgres.NewPageRepository(), Posts: postgres.NewPostRepository(),
					Timers: reviewClocks, Clock: clockadapter.System{},
					Published: pageSpace.ScheduledPostPublished,
				},
				calendardomain.PurposePageReview: knowledgeservice.PageReviewElapsed{
					Pages: postgres.NewPageRepository(), Timers: reviewClocks, Clock: clockadapter.System{}, Options: modules,
					Readers: pageSpace,
					Notify: notification.RecordPageReview{
						Notifications: notifications, Accounts: accounts, Preferences: notificationPreferences,
						Jobs: jobs, Clock: clockadapter.System{}, IDs: ids, Signals: metrics,
					},
				},
			},
		},
		Queue: jobs, Clock: clockadapter.System{},
		Continuation: cfg.Queue.OutboxMinInterval,
		MinimumWait:  cfg.Queue.OutboxMinInterval,
	}
	handlers := map[queueport.Kind]queueport.Handler{
		queueport.KindReminderFire: reminderFiring,
		queueport.KindTimerFire:    timerFiring,
		// A new CALCULATED field written on the entries defined before it, a page per job.
		queueport.KindFieldFill: worker.FieldFilling{Filling: work.FillCalculatedFields{
			Walk: items, Setter: setCustomField, Jobs: jobs,
		}},
		// A connected mailbox read into the intake, a minute at a time (ADR-0094).
		queueport.KindMailboxPoll: mailservice.PollMailbox{
			Boxes: mailBoxes, Receive: receiveMail,
			// The workspace's administrators told once a mailbox has refused for an hour.
			Failing: connectionNotices,
			Parse: func(raw []byte, _ string) (jumbleservice.ReceivedMail, error) {
				return intake.Parsed(raw, nil, intake.MailLimits{})
			},
		},
		queueport.KindRecurrenceMaterialize: recurrenceMaterialisation,
		queueport.KindOutboxDispatch:        dispatcher,
		queueport.KindRetentionSweep:        retention,
		queueport.KindMediaReconcile:        mediaReconciliation,
		queueport.KindMediaScan: worker.MediaScan{Scan: mediaservice.ScanHeldMedia{
			Objects: mediaObjects, Store: mediaStore, Scanner: mediaScanner, UnitOfWork: unitOfWork,
		}},
		queueport.KindFigureRecount: worker.FigureRecount{
			Recount: work.RecountFigures{
				Kept: keptFigures, Figures: figures.Figures, UnitOfWork: unitOfWork,
				Clock: clockadapter.System{}, Signals: metrics,
			},
			Interval: 10 * time.Minute, Continuation: cfg.Queue.OutboxMinInterval,
		},
		queueport.KindInvitationEmail:    invitationMessage,
		queueport.KindPasswordResetEmail: passwordResetMessage,
		queueport.KindPasswordResetRequest: worker.PasswordResetRequest{
			Record: identity.RecordResetRequest{Writer: passwordWriter, Notifier: jobs},
		},
		queueport.KindPasswordOpeningEmail:     passwordOpeningMessage,
		queueport.KindWayInChangedEmail:        wayInChangedMessage,
		queueport.KindAddressChangedEmail:      addressChangeMessage,
		queueport.KindAddressConfirmationEmail: addressConfirmationMessage,
		queueport.KindPasswordOpeningEnd:       passwordOpeningEnd,
		queueport.KindAiSuggest:                worker.AiSuggestion{Produce: produceSuggestion, Jobs: jobs},
		queueport.KindAiDraftRule:              worker.AiSuggestion{Produce: produceSuggestion, Jobs: jobs},
		queueport.KindAiMakeEntries:            worker.AiSuggestion{Produce: produceSuggestion, Jobs: jobs},
		queueport.KindAiAnswer:                 worker.AiSuggestion{Produce: produceSuggestion, Jobs: jobs},
		// Its own kind, which a process of the previous release leaves alone.
		queueport.KindAiSuggestArrival: worker.AiSuggestionArrival{Produce: produceSuggestion},
		queueport.KindAiEmbed: worker.AiEmbedding{
			Embed: work.EmbedItems{
				Embeddings: postgres.NewEmbeddingRepository(), Providers: budgetedAi,
				Semantic: postgres.NewSemanticSearchRepository(), UnitOfWork: unitOfWork,
				Clock: clockadapter.System{}, Kept: keptOut,
			},
			// A quiet workspace pays one pass an hour for having the machinery; a busy one comes
			// straight back while there is known work left. The retention sweep's two numbers, for
			// the same reason it has two.
			Interval: time.Hour, Continuation: 5 * time.Second,
		},
		// One workspace's search documents brought current, batch by batch, at an
		// administrator's request (ADR-0034). Detached like the embedding pass, so that
		// each batch commits on its own; unlike it, the walk finishes.
		// A board's new level placed a batch per run, in the runner's transaction (contract.md §4).
		queueport.KindBoardPlacement: worker.BoardPlacing{Placement: boardPlacement, Clock: clockadapter.System{}},
		queueport.KindLevelMove:      worker.LevelMoving{Apply: applyLadderChange, Clock: clockadapter.System{}},
		queueport.KindSearchReindex: worker.SearchReindex{
			Rebuild: work.RebuildSearchIndex{
				Index: postgres.NewSearchIndexRepository(), UnitOfWork: unitOfWork,
			},
			Progress:     jobs,
			Continuation: 2 * time.Second,
		},
		queueport.KindNotificationDeliver: notificationDelivery,
		// The same delivery under its own kind, which a process of the previous release leaves alone
		// (queue.KindEmergencyAccessEmail).
		queueport.KindEmergencyAccessEmail: notificationDelivery,
		// And under the role's own kind, for the same reason (queue.KindRoleGrantedEmail).
		queueport.KindRoleGrantedEmail: notificationDelivery,
		// And under a page review's (queue.KindPageReviewEmail).
		queueport.KindPageReviewEmail: notificationDelivery,
		// And under an agent's notice (queue.KindAgentNoticeEmail).
		queueport.KindAgentNoticeEmail: notificationDelivery,
		// And under a whiteboard mention's (queue.KindWhiteboardMentionEmail).
		queueport.KindWhiteboardMentionEmail: notificationDelivery,
		// And under an approval's (queue.KindApprovalEmail).
		queueport.KindApprovalEmail: notificationDelivery,
		// And under a plan exception's (queue.KindPlanExceptionEmail).
		queueport.KindPlanExceptionEmail: notificationDelivery,
		// And under a post's (queue.KindPostEmail).
		queueport.KindPostEmail: notificationDelivery,
		// And under an attestation round's reminder (queue.KindAttestationEmail).
		queueport.KindAttestationEmail: notificationDelivery,
		queueport.KindWebhookDeliver:   webhookDelivery,
		queueport.KindPlatformSweep:    worker.PlatformSweep{Sweep: platformSweep},
		queueport.KindOwnDomainCheck:   worker.OwnDomainCheck{Check: ownDomainCheck},
		queueport.KindPlatformDeliver:  platformDelivery,
		queueport.KindAutomationRun:    automationRun,
		queueport.KindAutomationHTTP:   outboundCall,
		queueport.KindBackupRun:        backupRun,
		queueport.KindBackupVerify:     worker.BackupVerify{Performer: backupPerformer},
		queueport.KindBackupRestore: worker.BackupRestore{
			Applier: backupApplier, Progress: jobs,
		},
		queueport.KindBackupSchedule: worker.BackupScheduling{
			Pass: backupPass, Fallback: cfg.Retention.Interval,
		},
		queueport.KindAutomationSchedule: worker.AutomationScheduling{
			Pass: automationservice.SchedulePass{
				Entitlements: postgres.NewPlanRepository(),
				Schedules:    postgres.NewAutomationRuleRepository(cursors),
				Occurrences:  postgres.NewAutomationRuleRepository(cursors),
				Jobs:         jobs, Expander: recurrenceadapter.New(),
				UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
			},
			Fallback: cfg.Retention.Interval,
		},
		queueport.KindCmdbConnectorPull: worker.CmdbConnectorPull{Connectors: connectors},
		// A workspace's LDAP synchronisation, rescheduling itself (UC-ID-31).
		queueport.KindLdapSync: identity.LdapSyncJob{Directories: ldapDirectories},
		// A shipped agent's job, acting through the gate on its own account (G11).
		queueport.KindAgentJob: worker.AgentJob{Runner: agentservice.Runner{
			Desk: agentDesk, Proposer: suggestionservice.AgentProposals{Produce: produceSuggestion},
		}},
		// An approved held act's check after its perform window: one interrupted is recorded FAILED.
		queueport.KindAgentRequestCheck: worker.AgentRequestCheck{Check: agentservice.RequestCheck{Desk: agentDesk}},
		// A dashboard's digest by mail, computed as its subscriber (UC-GOL-04).
		queueport.KindDashboardDigest: worker.DashboardDigest{Digests: goalservice.DashboardDigests{
			Steward: steward, Accounts: accounts, Preferences: notificationPreferences,
			Addresses: workspaceAddress(cfg), Mail: mailSender, Renderer: renderer, Decimals: renderer,
			Background: backgroundWork, FallbackLocale: cfg.Locale.DefaultLocale,
		}},
		// A public reply mailed to an entry's requesters by mail (UC-SVC-12).
		queueport.KindRequesterReply: worker.RequesterReply{Replies: servicedeskservice.SendRequesterReply{
			Comments: postgres.NewCommentRepository(cursors), Items: items,
			Requesters: postgres.RequesterRepository{IDs: ids}, Links: entryLinks, Keys: mailIntake, Accounts: accounts,
			Replies: mailservice.Replies{Writer: mailWriter}, Workspaces: postgres.NewWorkspaceSettingsRepository(),
			FallbackLocale: cfg.Locale.DefaultLocale, Mail: mailSender, Renderer: renderer, Background: backgroundWork,
		}},
		// A resolved entry's satisfaction question mailed to its requesters by mail (UC-SVC-07).
		queueport.KindRequesterSatisfaction: worker.SatisfactionQuestion{Questions: servicedeskservice.SendSatisfactionQuestion{
			Items: items, Containers: containers, Options: modules,
			Requesters: postgres.RequesterRepository{IDs: ids}, Keys: mailIntake, Links: satisfactionLinks,
			Address: workspaceAddress(cfg), Replies: mailservice.Replies{Writer: mailWriter},
			Workspaces: postgres.NewWorkspaceSettingsRepository(), FallbackLocale: cfg.Locale.DefaultLocale,
			Entropy: clockadapter.CryptoRandom{}, Clock: clockadapter.System{}, Mail: mailSender, Renderer: renderer,
			Background: backgroundWork,
		}},
		// A calendar push's run every quarter hour (UC-INT-16).
		queueport.KindCalendarPush: worker.CalendarPush{Pushes: calendarPushes},
		// A chat bot's read of its room every minute (UC-INT-18).
		queueport.KindChatBot: worker.ChatBot{Bots: chatBots},
		// An approval's card to a linked chat account (UC-SVC-09 check 6).
		queueport.KindChatApprovalCard:     worker.ChatApprovalCard{Bots: chatBots},
		queueport.KindAutomationCheck:      worker.AutomationCheck{Check: ruleCheck},
		queueport.KindAuditExport:          worker.AuditExport{Archivist: auditArchivist},
		queueport.KindImport:               importJob,
		queueport.KindImportIntoCollection: importJob,
		queueport.KindAuditAnchor:          worker.AuditAnchoring{Anchoring: auditAnchoring, Fallback: 24 * time.Hour},
		// A month of the trail that went, recorded in each workspace's own trail (audit.md §3).
		queueport.KindAuditTrailRemoved: worker.AuditTrailRemoved{
			Record: auditservice.RecordTrailRemoval{
				Workspaces: postgres.NewWorkspaceSettingsRepository(), Audit: auditSink,
				Clock: clockadapter.System{},
			},
		},
		// The grace job the deletion request seeded. Detached for the media
		// reconciliation's reason: bytes leave a bucket between two transactions.
		// The workspace export the control plane seeds. Detached for the audit
		// export's reason: an archive streams to a target between reads.
		queueport.KindTenantExport: worker.TenantExport{
			Archivist: adminservice.TenantExportArchivist{
				Targets: exportTargets,
				Rows:    postgres.NewBackupExportRepository(postgres.DefaultExportBatch),
				Objects: mediaStore, Cipher: crypto.NewStream(clockadapter.CryptoRandom{}),
				Snapshot:      unitOfWork,
				Clock:         clockadapter.System{},
				SchemaVersion: schemaVersion(), ProductVersion: version,
			},
			Told: adminservice.TellExportFinished{
				Platform: platformEvents, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
			},
		},
		queueport.KindTenantHardDelete: worker.TenantHardDelete{
			Deletion: adminservice.HardDeleteTenant{
				Tenants: postgres.NewAdminTenantRepository(), Purge: postgres.NewTenantPurge(),
				Journal: postgres.NewInstanceJournal(cursors), Store: mediaStore,
				Holds:      postgres.NewLifecycleRepository(),
				UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
				Platform: platformEvents,
			},
		},
		// One workspace's re-sealing round (ADR-0045): each service that owns a sealed value
		// moves its own rows, and the round composes them inside the tenant's transaction.
		queueport.KindSecretReseal: worker.SecretReseal{
			Round: sealingservice.RunReseal{
				Resealers: []sealingservice.Resealer{
					identity.MfaResealer{Enrollments: mfaStore, Encryptor: encryptor},
					identity.IdentityProviderResealer{
						Providers: postgres.NewIdentityProviderRepository(), Encryptor: encryptor,
					},
					integrationservice.WebhookResealer{
						Subscriptions: postgres.NewWebhookSubscriptionRepository(), Encryptor: encryptor,
					},
					backupservice.TargetResealer{Targets: backupTargets, Encryptor: encryptor},
					integrationservice.AiProviderResealer{
						Providers: postgres.NewAiProviderRepository(), Encryptor: encryptor,
					},
					automationservice.RuleResealer{
						Rules: postgres.NewAutomationRuleRepository(cursors), Encryptor: encryptor,
					},
					automationservice.CallResealer{
						Calls: postgres.NewCallSealingRepository(), Encryptor: encryptor,
					},
					cmdbservice.ConnectorResealer{Connectors: postgres.NewCmdbConnectorRepository(), Encryptor: encryptor},
				},
				Encryptor: encryptor, Audit: auditSink, Clock: clockadapter.System{}, Signals: metrics,
			},
			// The installation's own round: the secrets of no workspace, in the scope with none.
			Installation: sealingservice.RunInstallationReseal{
				Resealers: []sealingservice.Resealer{
					identity.IdentityProviderResealer{
						Providers: postgres.NewIdentityProviderRepository(), Encryptor: encryptor,
					},
					integrationservice.OfferedAiProviderResealer{
						Providers: postgres.NewOfferedAiRepository(), Encryptor: encryptor,
					},
				},
				Encryptor: encryptor, Journal: postgres.NewInstanceJournal(cursors),
				Clock: clockadapter.System{}, IDs: ids, Signals: metrics,
			},
		},
		queueport.KindPrivacyRequest: worker.PrivacyRequest{Performer: privacyPerformer},
		queueport.KindPrivacyErasureRemainder: worker.PrivacyErasureRemainder{
			Resume: privacyservice.ResumeErasure{
				Requests: privacyStore, Kept: privacyStore, Eraser: privacyEraser,
				UnitOfWork: unitOfWork, Clock: clockadapter.System{},
			},
		},
		queueport.KindPrivacyExtensionEntry: worker.PrivacyExtensionEntry{
			Record: privacyservice.RecordExtensionEntry{
				Workspaces: postgres.NewWorkspaceSettingsRepository(), Audit: auditSink,
				Clock: clockadapter.System{},
			},
		},
		queueport.KindPrivacyDeadlines: worker.PrivacyDeadlines{
			Watch: privacyservice.WatchDeadlines{
				Requests: privacyStore, Signals: metrics, UnitOfWork: unitOfWork,
				Clock: clockadapter.System{},
			},
			Queue: jobs, Clock: clockadapter.System{},
		},
		// The workspace's administrators told 30, 7 and 1 days before a SAML provider's
		// certificates end (identity.md §26.1).
		queueport.KindSAMLCertificateWatch: worker.SAMLCertificateWatch{
			Watch: identity.WatchSAMLCertificates{
				Watches:    postgres.NewIdentityProviderRepository(),
				Tell:       connectionNotices,
				UnitOfWork: unitOfWork, Clock: clockadapter.System{},
			},
			Queue: jobs, Clock: clockadapter.System{},
		},
	}
	// The bus's handler joins the map only when a bus is configured. Registering it always would
	// give an installation with no bus a kind whose backlog gauge exists and whose jobs never
	// arrive - a series that can only ever be zero, which §3.2 asks not to publish.
	if busPublication != nil {
		handlers[queueport.KindBusPublish] = busPublication
	}
	kinds := make([]queueport.Kind, 0, len(handlers))
	var dutyKinds []queueport.Kind
	for kind, handler := range handlers {
		kinds = append(kinds, kind)
		if _, duty := handler.(queueport.Perpetual); duty {
			dutyKinds = append(dutyKinds, kind)
		}
	}

	if cfg.HasRole(envport.RoleAPI) {
		// The wake-up loop, and only where streams are served: a worker holding a LISTEN would be
		// a connection occupied for notifications nobody in that process is waiting for.
		background = append(background, start(ctx, "api.change_listener", changeListener.Run))
	}

	if cfg.HasRole(envport.RoleWorker) || cfg.HasRole(envport.RoleAutomation) {
		// The dispatcher's wake-up, and only where jobs are run: an API process holding a LISTEN
		// for a queue it does not drain would be a connection occupied for notifications nobody
		// in it is waiting for - the mirror of the change listener above.
		//
		// On the background pool rather than the request pool. A held connection out of the pool
		// that serves requests is one fewer for them, and the background pool is where every
		// other long-lived hold already lives (the leader's).
		jobListener := postgres.NewJobListener(backgroundPool)
		background = append(background, start(ctx, "worker.job_listener", jobListener.Run))

		// The backoff policy is the resilience adapter's, handed to the runner as a function: the
		// presentation layer decides when to retry, not how far apart (project-structure.md §2).
		backoff := resilience.Backoff{
			Attempts: cfg.Queue.MaxAttempts,
			Base:     cfg.Queue.RetryBase,
			Max:      cfg.Queue.RetryMax,
		}
		runner := worker.Runner{
			Queue:        jobs,
			UnitOfWork:   backgroundWork,
			Handlers:     handlers,
			Clock:        clockadapter.System{},
			Signals:      metrics,
			Batch:        cfg.Queue.BatchSize,
			Concurrency:  jobConcurrency(ctx, cfg),
			PollInterval: cfg.Queue.PollInterval,
			JobTimeout:   cfg.Queue.JobTimeout,
			// A backup, restore, export or import: the long budget, its lease kept alive.
			LongJobTimeout: cfg.Queue.LongJobTimeout,
			Lease:          cfg.Queue.Lease(),
			NextAttempt:    backoff.Delay,
			Observe:        observer.Job,
			// The poll interval stays what it was. This shortens the wait when the notification
			// arrives and changes nothing when it does not (ADR-0007).
			Woken: jobListener.Woken(),
			// A failed statement's constraint and SQLSTATE beside the code, never its message.
			Diagnose: postgres.Diagnostics,
			// No job against a schema this build is ahead of; readiness gives the same answer.
			SchemaBehind: schemaBehind,
		}
		runner.Only, runner.Except = claimedKinds(cfg)
		background = append(background, start(ctx, "worker.runner", runner.Run))
	}

	if cfg.HasRole(envport.RoleWorker) {

		// The connected IMAP mailboxes held open (IDLE), each shard of the workspaces by one worker,
		// so mail reaches the desk in seconds; the minute's read above stays whatever happens here.
		// Each shard this worker leads holds one connection of the background pool for its lock.
		shards := max(cfg.Mail.WatchShards, 1)
		seats := worker.NewMailboxWatchSeats(cmp.Or(cfg.Mail.WatchShardsPerWorker, shards))
		for shard := range shards {
			mailboxWatch := worker.MailboxWatch{
				Holds: mailservice.WatchMailbox{
					Boxes: mailBoxes, Watcher: mailboxadapter.IMAP{Guard: outboundGuard}, Keys: jobs,
				},
				Leadership:   postgres.NewLeader(backgroundPool, postgres.MailboxWatchShardLock(shard)),
				Signals:      metrics,
				SchemaBehind: schemaBehind,
				Limit:        cfg.Mail.WatchLimit,
				Shard:        queueport.Shard{Index: shard, Count: shards},
				Seats:        seats,
			}
			background = append(background, start(ctx, "worker.mailbox_watch", mailboxWatch.Run))
		}

		// Seeded by every worker that starts; the dedupe key keeps it one job. A failure costs a
		// pass, not the start: the next worker to start seeds it again.
		seeding, cancelSeeding := context.WithTimeout(ctx, 10*time.Second)
		if err := platformSweep.Seed(seeding); err != nil {
			slog.WarnContext(ctx, "the platform events' sweep could not be seeded",
				slog.String("code", shared.AsError(err).DetailCode))
		}
		if err := ownDomainCheck.Seed(seeding); err != nil {
			slog.WarnContext(ctx, "the own domains' check could not be seeded",
				slog.String("code", shared.AsError(err).DetailCode))
		}
		cancelSeeding()
	}

	if cfg.HasRole(envport.RoleScheduler) {
		// The leader holds one connection of the background pool for as long as it leads, which is
		// why that pool is never sized at one.
		scheduler := worker.Scheduler{
			// HUBTASK_OPERATORS again on the first tick of every minute, for the entries whose
			// account has come to exist since (UC-INS-02 check 4).
			Operators: func() adminservice.OperatorsFromEnvironment {
				onBackground := operatorsFromEnvironment
				onBackground.UnitOfWork = backgroundWork
				return onBackground
			}(),
			Leadership: postgres.NewLeader(backgroundPool, postgres.SchedulerLock),
			// Alert A-18's numbers: every workspace's standing, read on the leader's own clock
			// rather than on whichever workspace created last.
			Quotas: quotaservice.Census{
				Tenants: postgres.NewAdminTenantRepository(),
				Store:   postgres.NewQuotaRepository(), Usage: postgres.NewQuotaRepository(),
				UnitOfWork: backgroundWork, Clock: clockadapter.System{}, Tenancy: cfg.Tenancy,
			},
			QuotaSignals: metrics,
			// Alert A-21's number: the dead letters waiting for a purchase platform (UC-INS-14).
			PlatformDeliveries: postgres.NewPlatformDeliveryRepository(),
			Queue:              jobs,
			Backlog:            jobs,
			// Alert A-23's number: the workspaces whose uploads wait for a scan (UC-MED-01).
			Unsettled: jobs,
			// Alert A-25's number: a snapshot or a session pinning vacuum.
			Transactions: jobs, Horizon: jobs,
			Indexes: jobs,
			// Alert A-29's numbers, across workspaces through the door of migration 0365.
			MailApps: postgres.NewMailboxRepository(),
			// The SAML providers' certificate ends, across workspaces through the door of 0369.
			SAMLProviders: postgres.NewIdentityProviderRepository(),
			// The data catalogue's seven days for a finished job, installation-wide: the table has
			// no tenant.
			FinishedJobs: jobs,
			// A dead duty back to work, hourly with a doubling wait (queue.Perpetual).
			DeadDuties: jobs, DutyKinds: dutyKinds,
			// The use counts' 13 months, inside workspaces and in the installation's ledger
			// (multi-tenancy.md §4.3).
			Usage: postgres.NewUsageRepository(cursors),
			// The trail's months past their period, a partition at a time (audit.md §3).
			AuditTrail:   postgres.NewAuditPartitionRepository(),
			UnitOfWork:   backgroundWork,
			Clock:        clockadapter.System{},
			Signals:      metrics,
			Kinds:        kinds,
			TickInterval: cfg.Queue.SchedulerTick,
			SchemaBehind: schemaBehind,
			// The leader's one duty beyond measurement, and the reading behind alert A-12.
			InstanceBackups: backupPass,
			BackupFreshness: backupRunsInBackground{Runs: backupRuns, Cadence: backupRuns, Work: backgroundWork},
			// The partition duty `0001_init` wrote down: next month's partition of `audit_log`
			// exists before the first entry of it does, and carries its own policy and its own
			// revokes (audit.md §3).
			AuditPartitions: auditPartitionsInBackground{
				Partitions: postgres.NewAuditPartitionRepository(), Work: backgroundWork,
			},
			// The same duty for the four monthly streams (the change log with the offline window
			// as the floor of its drop).
			StreamPartitions: streamPartitionsInBackground{
				Partitions: postgres.NewStreamPartitionRepository(), Work: backgroundWork,
			},
			OfflineWindow: cfg.Retention.TombstoneWindow,
			StreamEvidence: streamEvidenceInBackground{
				Journal: postgres.NewInstanceJournal(cursors), IDs: ids, Work: backgroundWork,
				Clock: clockadapter.System{},
			},
		}
		background = append(background, start(ctx, "worker.scheduler", scheduler.Run))
	}

	// The third door, applied (ADR-0070 §5). It goes through `WriteInstanceSettings` exactly as the
	// dashboard and `hubctl` do — "drei Türen, eine API" meant literally — so a value a file may
	// set is a value the API accepts, and one set of refusals covers all three.
	//
	// After the registry and before the first request: a file that names a switch this build
	// refuses should stop the start rather than serve one request under a configuration nobody
	// asked for.
	if err := applyInstanceFile(ctx, applyingInstanceFile{
		path: cfg.InstanceFile, mode: instanceFileMode,
		write:      adminservice.WriteInstanceSettings{Writer: instanceFileWriter},
		ai:         instanceAiWriter,
		plans:      planWriter,
		presets:    installationPresetWriter,
		platform:   platformWriter,
		unitOfWork: unitOfWork,
	}); err != nil {
		return err
	}

	// The operators the environment names (UC-INS-02 check 4), before the first request: an
	// installation brought up from a file has them from its first minute. A failure is logged and
	// the scheduler tries again.
	applyOperatorsFromEnvironment(ctx, operatorsFromEnvironment)

	// Every workspace's main address, before the first request: a request's host names its
	// workspace only through a row, and a workspace older than its row has none (ADR-0095 §1).
	// With assigned hosts every workspace got its host when it was made, and a subdomain written
	// now would be an address the operator never gave it.
	if cfg.Tenancy == envport.TenancyMulti && cfg.WorkspaceHosts != envport.HostsAssigned {
		ensureMainHosts(ctx, identity.EnsureMainHosts{
			Hosts: postgres.NewTenantHostRepository(), UnitOfWork: unitOfWork, BaseHost: installationHost,
		})
	}

	// The first start (UC-INS-01): a process that serves the API, on an installation with no
	// workspace and nobody in its register, prints a one-time setup code. After the instance file,
	// so a file's level is in place before the first workspace is set up under it.
	if cfg.HasRole(envport.RoleAPI) {
		firstStart(ctx, identity.IssueSetupCode{
			Codes: setupCodes, UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids,
			Entropy: clockadapter.CryptoRandom{},
		}, func(code string, params map[string]string) string {
			return renderer.Render(cfg.Locale.DefaultLocale, code, params)
		}, cfg.BaseURL)
	}

	registry.MarkStarted()

	// hubtask_dependency_up is described as "self-diagnosis as a time series"
	// (observability-reliability.md §4), and a series
	// needs a regular sample. Nothing scrapes /meta/health, and /readyz only touches the
	// mandatory dependencies - so the full report is produced on a timer and mirrored into the
	// gauges from there.
	concurrency.Go(ctx, "health.sampler", func(ctx context.Context) {
		ticker := time.NewTicker(healthSampleInterval)
		defer ticker.Stop()
		for {
			registry.Report(ctx)
			// The pool gauges ride the same sample: saturation is part of the same diagnosis,
			// and A-11 needs a series, not a number in a report nobody scrapes.
			stats := postgres.Stats(pool)
			metrics.PoolConnections(ctx, string(primaryRole(cfg)),
				int64(stats.Acquired), int64(stats.Idle), int64(stats.Max))
			if backgroundPool != pool {
				stats = postgres.Stats(backgroundPool)
				metrics.PoolConnections(ctx, "background",
					int64(stats.Acquired), int64(stats.Idle), int64(stats.Max))
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	})

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		slog.Info("SIGTERM received, shutting down gracefully")
	}

	// The order matters: deregister from /readyz first, then wait out a grace period so
	// the load balancer stops sending new requests, and only then drain the in-flight
	// ones.
	//
	// How long that wait has to be is the load balancer's property, not this process's, which is
	// why it is configuration rather than a constant. It was two seconds, and RT-8 found what two
	// seconds buys: an ingress still holding the endpoint, and two requests answered with 502
	// during a rollout that was otherwise clean (docs/archive/evidence/RT-8-2026-08-21.md).
	registry.MarkClosing()
	slog.Info("shutdown: deregistered, still serving while the load balancer lets go",
		slog.Int("seconds", cfg.ShutdownDeregisterSeconds))

	// The streams are asked to end during the deregistration wait rather than after it, in waves
	// spread over it. A stream has no natural end, so Shutdown would otherwise sit out the whole
	// grace period on connections that are working exactly as designed; in waves, so the clients
	// reconnect elsewhere and resume from their cursors without all arriving at once (deployment.md §5).
	deregister := time.Duration(cfg.ShutdownDeregisterSeconds) * time.Second
	deregistered := time.Now().Add(deregister)
	streams.CloseInWaves(deregister)
	time.Sleep(time.Until(deregistered))

	grace := time.Duration(cfg.ShutdownGraceSeconds) * time.Second
	shutdownCtx, cancel := context.WithTimeout(context.Background(), grace)
	defer cancel()

	slog.Info("shutdown: draining requests", slog.Int("grace_seconds", cfg.ShutdownGraceSeconds))
	var shutdownErr error
	if api != nil {
		if err := api.Shutdown(shutdownCtx); err != nil {
			shutdownErr = errors.Join(shutdownErr, err)
		}
		shedSummary.Close(correlation.ContextWithComponent(shutdownCtx, "shed.summary"))
	}
	if err := ops.Shutdown(shutdownCtx); err != nil {
		shutdownErr = errors.Join(shutdownErr, err)
	}

	slog.Info("shutdown: waiting for the background loops")
	// The background loops stopped claiming when the context ended; what they had already claimed
	// runs to its own deadline. Waiting for it here is what makes terminationGracePeriodSeconds
	// mean something for jobs rather than only for requests.
	for _, done := range background {
		select {
		case <-done:
		case <-shutdownCtx.Done():
			slog.Warn("a background loop did not finish within the grace period")
		}
	}

	slog.Info("stopped")
	return shutdownErr
}

// closeWithin runs a close and waits for it no longer than the deadline, saying which stage gave
// up. It reports whether the close finished. A close that never returns is left behind: the
// process is on its way out, and an exit is what releases what it holds.
func closeWithin(stage string, deadline time.Duration, closer func()) bool {
	slog.Info("shutdown: closing", slog.String("stage", stage))
	done := make(chan struct{}, 1)
	concurrency.Go(context.Background(), "shutdown."+stage, func(context.Context) {
		defer func() { done <- struct{}{} }()
		closer()
	})
	timer := time.NewTimer(deadline)
	defer timer.Stop()
	select {
	case <-done:
		return true
	case <-timer.C:
		slog.Warn("shutdown: a close did not finish in time; exiting without it",
			slog.String("stage", stage), slog.Duration("deadline", deadline))
		return false
	}
}

// start runs a loop and hands back the channel that closes when it has finished. concurrency.Go
// is the only place a goroutine may be created (rule 5); what it does not offer is a way to wait
// for one, and a shutdown that cannot wait is a shutdown that only looks graceful.
func start(ctx context.Context, name string, loop func(context.Context)) <-chan struct{} {
	done := make(chan struct{})
	// The name the loop is started under is also what its log lines say they came from
	// (observability-reliability.md §3.1). Set here rather than inside each loop: this is the one
	// place that knows every one of them, and a field each author has to remember is the field
	// missing from the line somebody is reading during an incident.
	ctx = correlation.ContextWithComponent(ctx, name)
	concurrency.Go(ctx, name, func(ctx context.Context) {
		defer close(done)
		loop(ctx)
	})
	return done
}

// teachTheRule hands the sign-in rule to the session writer and to the two copies of it that open
// sessions themselves. Assigned rather than passed, because the two read each other: the password
// writer holds a copy of the session writer for the hasher and the trail.
//
// The copies are the point. The writers are values, so a copy taken before the rule
// is assigned never learns it: the password writer's, which a reset opens its session through, read
// the old boolean instead of the rule and gave its session no bounds; the provider's, which a
// provider sign-in and the LINK step open theirs through, gave its sessions no bounds either. Every
// other value built from `sessionWriter` before this reads the second factor and not the policy.
func teachTheRule(
	session *identity.SessionWriter, passwords *identity.PasswordWriter, oidc *identity.OidcWriter,
) {
	rule := *passwords
	session.Rule = rule
	passwords.Session.Rule = rule
	oidc.Session.Rule = rule
}

// passkeyInstallationOf reads the installation's public address for the relying party a workspace's
// passkeys belong to (identity.md §23.3). An address that does not parse, or none, binds nothing.
func passkeyInstallationOf(baseURL string, multi bool) identity.PasskeyInstallation {
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Hostname() == "" {
		return identity.PasskeyInstallation{Multi: multi}
	}
	return identity.PasskeyInstallation{
		Host: parsed.Hostname(), Scheme: parsed.Scheme, Port: parsed.Port(), Multi: multi,
	}
}

// requirePasswordDoors refuses a set of session writers in which one holds a rule that cannot say
// whether the password is a way into a workspace (identity.PasswordDoor). Such a writer lets the
// password through at every door it guards and offers it as a step-up proof, silently - which is what
// a test that wires no rule wants, and what a server must never do.
func requirePasswordDoors(writers map[string]identity.SessionWriter) error {
	names := make([]string, 0, len(writers))
	for name := range writers {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if _, ok := writers[name].Rule.(identity.PasswordDoor); !ok {
			return fmt.Errorf("server: %s holds no sign-in rule that can say whether the password "+
				"is open, so every password door it guards would let the password through", name)
		}
	}
	return nil
}

// verifierWriter is the session writer a step-up verifier proves with; the zero writer - which
// requirePasswordDoors refuses - where the verifier is not the session's.
func verifierWriter(verifier stepupport.Verifier) identity.SessionWriter {
	held, _ := verifier.(identity.StepUpVerifier)
	return held.Writer
}

// runsBackgroundWork reports whether this process runs a loop of its own rather than only serving
// requests.
func runsBackgroundWork(cfg envport.Config) bool {
	return cfg.HasRole(envport.RoleWorker) || cfg.HasRole(envport.RoleScheduler) ||
		cfg.HasRole(envport.RoleAutomation)
}

// connectionNames names a stopped calendar push by its address at the provider and a switched-off
// connector by its key, a switched-off forge hook by its name and hub.
type connectionNames struct {
	pushes     postgres.CalendarPushRepository
	connectors postgres.CmdbConnectorRepository
	hooks      postgres.CodeForgeRepository
}

func (c connectionNames) CodeHook(ctx context.Context, id shared.ID) (string, shared.ID, error) {
	hook, err := c.hooks.FindHook(ctx, id)
	return hook.Name, hook.HubID, err
}

func (c connectionNames) CalendarPushName(ctx context.Context, id shared.ID) (string, error) {
	push, _, err := c.pushes.Find(ctx, id)
	return push.Address, err
}

func (c connectionNames) ConnectorName(ctx context.Context, id shared.ID) (string, error) {
	connector, err := c.connectors.FindConnector(ctx, id, false)
	return connector.Key, err
}

// roundsWaiting names an attestation round, its hub and how many of an owner's objects it still
// waits for, for the reminder's mail.
type roundsWaiting struct {
	assurance postgres.CmdbAssuranceRepository
}

func (r roundsWaiting) RoundWaiting(ctx context.Context, campaignID, owner shared.ID) (string, shared.ID, int, error) {
	c, err := r.assurance.FindCampaign(ctx, campaignID)
	if err != nil {
		return "", shared.ID(""), 0, err
	}
	as, err := r.assurance.Attestations(ctx, campaignID)
	if err != nil {
		return "", shared.ID(""), 0, err
	}
	return c.Name, c.HubID, cmdbdomain.Waiting(as, shared.ID(""))[owner], nil
}

// samlProviderEnds names a SAML provider and the end of its last certificate for the warning.
type samlProviderEnds struct {
	providers postgres.IdentityProviderRepository
}

func (s samlProviderEnds) SAMLProviderEnd(ctx context.Context, id shared.ID) (string, time.Time, error) {
	configured, err := s.providers.Find(ctx, id)
	if err != nil {
		return "", time.Time{}, err
	}
	end, _ := identitymodel.SAMLCertificatesEnd(configured.SAMLCertificate)
	return configured.DisplayName, end, nil
}

// mailboxAddresses names a connected mailbox by its address for the notice that it turned failing.
type mailboxAddresses struct{ boxes postgres.MailboxRepository }

func (m mailboxAddresses) MailboxAddress(ctx context.Context, id shared.ID) (string, error) {
	box, _, err := m.boxes.Find(ctx, id)
	return box.Address, err
}

// portfolioBudgets is Time's ReadBudget as a portfolio runs it for the reader, past the registry:
// through the module gate, so a budget where the plan's hub leaves Rates and budgets out is never
// answered.
func portfolioBudgets(gate settingservice.ModuleGate, budget usecase.Descriptor) usecase.Handler {
	return gate.Wrap(nil)(budget, budget.Handler)
}

// moduleObjects finds the hub of a page, a board, a configuration item or a goal, so that an operation naming only one is
// judged where its hub narrowed the module (UC-INS-21 check 3).
func moduleObjects(items settingservice.GateItems) map[string]settingservice.GateObject {
	pages, boards := postgres.NewPageRepository(), postgres.NewWhiteboardRepository()
	page := func(ctx context.Context, id shared.ID) (shared.ID, error) {
		found, err := pages.Find(ctx, id)
		return found.HubID, err
	}
	return map[string]settingservice.GateObject{
		"page_id": page, "source_page_id": page,
		"whiteboard_id": func(ctx context.Context, id shared.ID) (shared.ID, error) {
			found, err := boards.Find(ctx, id)
			return found.HubID, err
		},
		// A page comment is judged at its page's hub, a board comment at its board's.
		settingservice.GateObjectKey(moduledomain.Knowledge, "comment_id"): func(ctx context.Context, id shared.ID) (shared.ID, error) {
			comment, err := pages.FindComment(ctx, id)
			if err != nil {
				return "", err
			}
			found, err := pages.Find(ctx, comment.PageID)
			return found.HubID, err
		},
		settingservice.GateObjectKey(moduledomain.Whiteboard, "comment_id"): func(ctx context.Context, id shared.ID) (shared.ID, error) {
			comment, err := boards.FindComment(ctx, id)
			if err != nil {
				return "", err
			}
			found, err := boards.Find(ctx, comment.BoardID)
			return found.HubID, err
		},
		"ci_id": func(ctx context.Context, id shared.ID) (shared.ID, error) {
			found, err := postgres.NewCmdbRepository().FindCI(ctx, id, false)
			return found.HubID, err
		},
		// Discovery's connectors, runs, holds and duplicates are judged at their hub; run_id and
		// hold_id name other modules' objects as well.
		settingservice.GateObjectKey(moduledomain.Assets, "connector_id"): func(ctx context.Context, id shared.ID) (shared.ID, error) {
			found, err := postgres.NewCmdbConnectorRepository().FindConnector(ctx, id, false)
			return found.HubID, err
		},
		settingservice.GateObjectKey(moduledomain.Assets, "run_id"): func(ctx context.Context, id shared.ID) (shared.ID, error) {
			found, err := postgres.NewCmdbRepository().FindRun(ctx, id)
			return found.HubID, err
		},
		settingservice.GateObjectKey(moduledomain.Assets, "hold_id"): func(ctx context.Context, id shared.ID) (shared.ID, error) {
			found, err := postgres.NewCmdbRepository().FindHold(ctx, id)
			return found.HubID, err
		},
		settingservice.GateObjectKey(moduledomain.Assets, "duplicate_id"): func(ctx context.Context, id shared.ID) (shared.ID, error) {
			found, err := postgres.NewCmdbRepository().FindDuplicate(ctx, id)
			return found.HubID, err
		},
		settingservice.GateObjectKey(moduledomain.Assets, "campaign_id"): func(ctx context.Context, id shared.ID) (shared.ID, error) {
			found, err := postgres.NewCmdbAssuranceRepository().FindCampaign(ctx, id)
			return found.HubID, err
		},
		// A workspace's goal or dashboard has no hub, and is judged at the workspace.
		"goal_id": func(ctx context.Context, id shared.ID) (shared.ID, error) {
			found, err := postgres.NewGoalRepository().Goal(ctx, id)
			return found.HubID, err
		},
		"dashboard_id": func(ctx context.Context, id shared.ID) (shared.ID, error) {
			found, err := postgres.NewGoalRepository().Dashboard(ctx, id)
			return found.HubID, err
		},
		"release_id": func(ctx context.Context, id shared.ID) (shared.ID, error) {
			found, err := postgres.NewPlanningRepository().Releases().Find(ctx, id)
			return found.HubID, err
		},
		// A baseline is judged at its plan, a hub or a collection.
		"baseline_id": func(ctx context.Context, id shared.ID) (shared.ID, error) {
			found, err := postgres.NewPlanningRepository().Baselines().Find(ctx, id)
			return found.PlanID, err
		},
		// A sprint and an approval are judged at their collection, an option a collection may
		// leave out included.
		"sprint_id": func(ctx context.Context, id shared.ID) (shared.ID, error) {
			found, err := postgres.NewPlanningRepository().Sprints().Find(ctx, id)
			return found.CollectionID, err
		},
		"approval_id": func(ctx context.Context, id shared.ID) (shared.ID, error) {
			found, err := postgres.NewServiceDeskRepository().Approvals().Find(ctx, id)
			if err != nil {
				return "", err
			}
			item, err := items.Find(ctx, found.ItemID)
			return item.CollectionID, err
		},
	}
}

// trashedObjects finds the hub or collection of an object in the trash, for its restore and its
// history, so that both are judged where the object was rather than refused as unfound.
func trashedObjects() map[string]settingservice.GateObject {
	return map[string]settingservice.GateObject{
		"goal_id": func(ctx context.Context, id shared.ID) (shared.ID, error) {
			found, err := postgres.NewGoalRepository().TrashedGoal(ctx, id)
			return found.HubID, err
		},
		"dashboard_id": func(ctx context.Context, id shared.ID) (shared.ID, error) {
			found, err := postgres.NewGoalRepository().TrashedDashboard(ctx, id)
			return found.HubID, err
		},
		"sprint_id": func(ctx context.Context, id shared.ID) (shared.ID, error) {
			found, err := postgres.NewPlanningRepository().Sprints().Trashed(ctx, id)
			return found.CollectionID, err
		},
		"release_id": func(ctx context.Context, id shared.ID) (shared.ID, error) {
			found, err := postgres.NewPlanningRepository().Releases().Trashed(ctx, id)
			return found.HubID, err
		},
	}
}

// claimedKinds is the role's bulkhead (deployment.md §2.2): the automation role alone claims the
// rule jobs, a worker alone every other kind, and a process holding both claims everything.
func claimedKinds(cfg envport.Config) (only, except []queueport.Kind) {
	worker, automation := cfg.HasRole(envport.RoleWorker), cfg.HasRole(envport.RoleAutomation)
	switch {
	case worker && automation:
		return nil, nil
	case automation:
		return queueport.AutomationKinds(), nil
	default:
		return nil, queueport.AutomationKinds()
	}
}

// buildObjectStore composes the configured store. For S3 that is the whole
// vocabulary: the adapter, a breaker the health probe reads, and a bulkhead so the storage pool
// is this size and not the process (ADR-0016).
// The transfer issuer comes back with it, because which one applies is the same decision: the S3
// adapter signs its own presigned URLs, and a local installation has nothing to presign - so this
// server's token-protected content routes take that part instead. The resilient wrapper is
// deliberately not the issuer: signing a URL reaches nothing, and putting it behind a circuit
// breaker would refuse to mint a target because a previous byte transfer failed.
func buildObjectStore(
	cfg envport.Config, tokens security.MediaTokenIssuer,
	registry *healthadapter.Registry, metrics *observability.Metrics,
) (storageport.ObjectStore, storageport.TransferIssuer, error) {
	if cfg.Storage.Kind != envport.StorageS3 {
		return storageadapter.NewLocalStorage(cfg.Storage.LocalPath),
			storageadapter.NewLocalTransfers(tokens, cfg.BaseURL), nil
	}

	s3, err := storageadapter.NewS3Storage(cfg.Storage, cfg.Request.Timeout)
	if err != nil {
		return nil, nil, err
	}
	breaker := resilience.NewBreaker(resilience.BreakerConfig{
		Dependency: "object_storage",
		OnStateChange: func(dependency string, state resilience.BreakerState) {
			metrics.CircuitBreakerState(context.Background(), dependency, state.Level())
		},
	})
	// Eight slots, failing fast: media is the interactive path's optional extra, and a request
	// that cannot get a slot should hear so now rather than queue behind an outage
	// (observability-reliability.md §6).
	bulkhead := resilience.NewBulkhead(resilience.BulkheadConfig{Name: "s3", Capacity: 8})

	registry.Register(storageadapter.NewProbe(breaker))
	return storageadapter.NewResilientStore(s3, breaker, bulkhead), s3, nil
}

// busBreaker is the bus's own breaker, and the probe that reads it (ADR-0042).
//
// No bulkhead beside it, unlike the mail sender's: every publish is already a job, so the worker
// pool is the compartment, and a second one inside it would be a limit on a limit.
func busBreaker(
	configured bool, metrics *observability.Metrics, registry *healthadapter.Registry,
) *resilience.Breaker {
	breaker := resilience.NewBreaker(resilience.BreakerConfig{
		Dependency: eventbus.BusDependency,
		OnStateChange: func(dependency string, state resilience.BreakerState) {
			metrics.CircuitBreakerState(context.Background(), dependency, state.Level())
		},
	})
	registry.Register(eventbus.NewProbe(breaker, configured))
	return breaker
}

// invitationLinks is how invitations travel on this installation: by mail where one is configured
// (the zero value), and as a link answered once where none is - the same reading `features.mail`
// gives every client, so the screen's promise and the server's behaviour cannot part.
func invitationLinks(
	cfg envport.Config, store identity.RedemptionTokenStore, unitOfWork persistenceport.UnitOfWork,
) identity.InvitationLinks {
	if cfg.Mail.Configured() {
		return identity.InvitationLinks{}
	}
	return handOverLinks(cfg, store, unitOfWork)
}

// handOverLinks mints an invitation's link to hand over by hand, whether or not mail is sent: a
// renewal by link (*Copy invitation link*) asks for it where mail is configured too.
func handOverLinks(
	cfg envport.Config, store identity.RedemptionTokenStore, unitOfWork persistenceport.UnitOfWork,
) identity.InvitationLinks {
	return identity.InvitationLinks{
		Minter: identity.MintRedemptionToken{
			Accounts: store, UnitOfWork: unitOfWork, Clock: clockadapter.System{},
			Entropy: clockadapter.CryptoRandom{},
		},
		Address: workspaceAddress(cfg),
	}
}

// workspaceAddress is where every link to a workspace leads: its main row's host in multi mode,
// the installation's address in single mode (ADR-0095 §2). Every writer of such a link is handed
// this one, so none reads the installation's address for it.
func workspaceAddress(cfg envport.Config) identity.WorkspaceAddress {
	return identity.WorkspaceAddress{
		Workspaces: postgres.NewWorkspaceSettingsRepository(), Hosts: postgres.NewTenantHostRepository(),
		Domains: textadapter.Domains{}, BaseURL: cfg.BaseURL, Multi: cfg.Tenancy == envport.TenancyMulti,
	}
}

// buildMailSender assembles the mail port: the SMTP adapter behind a breaker and a bulkhead, and
// the probe that reads the same breaker.
//
// Always built, even where nothing is configured. An installation with no HUBTASK_SMTP_HOST is not
// an installation without notifications - the records are written either way, and the delivery
// reports the dependency as down so that /meta/health says why nothing is arriving. A nil sender
// would be a nil check in the delivery path instead.
func buildMailSender(
	cfg envport.Config, registry *healthadapter.Registry, metrics *observability.Metrics,
) mailport.Sender {
	breaker := resilience.NewBreaker(resilience.BreakerConfig{
		Dependency: mailadapter.Dependency,
		OnStateChange: func(dependency string, state resilience.BreakerState) {
			metrics.CircuitBreakerState(context.Background(), dependency, state.Level())
		},
	})
	// Four slots. Notifications are never on the interactive path - every send is a job - so the
	// bulkhead is here to bound how much of the worker one slow mail server can hold rather than
	// to keep a request fast.
	bulkhead := resilience.NewBulkhead(resilience.BulkheadConfig{
		Name: mailadapter.Dependency, Capacity: 4,
	})

	registry.Register(mailadapter.NewProbe(breaker, cfg.Mail.Host != ""))
	return mailadapter.NewResilientSender(mailadapter.NewSMTP(cfg.Mail), breaker, bulkhead)
}

// primaryRole picks the role whose query budget the pool runs under. The API is the strictest,
// so a process serving the API uses that budget for everything it does - being cut off early is
// the safer mistake on a shared pool.
func primaryRole(cfg envport.Config) envport.Role {
	if cfg.HasRole(envport.RoleAPI) {
		return envport.RoleAPI
	}
	return cfg.Roles[0]
}

func toPortWarnings(in []envport.Warning) []healthport.Warning {
	out := make([]healthport.Warning, 0, len(in))
	for _, w := range in {
		out = append(out, healthport.Warning{Code: w.Code, Severity: w.Severity, Params: w.Params})
	}
	return out
}

// selfCheck queries the process's own liveness endpoint (container health check).
//
// The target is always loopback: only the port is taken from the environment, and it goes
// through strconv, so nothing from the environment can reach the URL as text. That is also why
// this call does not use GuardedClient - its SSRF protection blocks loopback by design.
//
//nolint:gosec // G704: the host is the constant 127.0.0.1; the environment contributes a port number only
func selfCheck() int {
	port := defaultOpsPort
	if _, p, err := net.SplitHostPort(os.Getenv("HUBTASK_OPS_ADDR")); err == nil {
		if n, cerr := strconv.Atoi(p); cerr == nil && n > 0 && n <= 65535 {
			port = n
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		fmt.Sprintf("http://127.0.0.1:%d/healthz", port), nil)
	if err != nil {
		return 1
	}
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 1
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

// streamCursorAdapter bridges the stream's cursor port to the keyed codec in
// infrastructure/security.
//
// Two lines of translation rather than one type implementing both sides, because the two are
// deliberately different shapes: the application says `sync.Position` and knows nothing about
// HMACs, and the adapter says `security.StreamPosition` and knows nothing about change logs. The
// alternative is one of them importing the other, and the one that would have to give is the core.
// resetMinterAdapter brings the identity service's answer to the shape the notification service
// asks for. Two packages, one seam, and neither importing the other: the composition root is where
// two shapes of one fact are allowed to meet (project-structure.md §3).
type resetMinterAdapter struct{ mint identity.MintResetToken }

func (a resetMinterAdapter) MintResetToken(
	ctx context.Context, tenantID, accountID shared.ID,
) (notification.ResetLink, error) {
	link, err := a.mint.MintResetToken(ctx, tenantID, accountID)
	if err != nil {
		return notification.ResetLink{}, err
	}
	return notification.ResetLink{
		Token:       link.Token,
		HasPassword: link.HasPassword,
		First:       link.First,
		Connect:     link.Connect,
		Address:     link.Address,
		Locale:      link.Locale,
	}, nil
}

type addressMinterAdapter struct{ mint identity.MintAddressLink }

func (a addressMinterAdapter) MintAddressLink(
	ctx context.Context, tenantID, requestID shared.ID,
) (notification.AddressLink, error) {
	link, err := a.mint.MintAddressLink(ctx, tenantID, requestID)
	if err != nil {
		return notification.AddressLink{}, err
	}
	return notification.AddressLink{
		Token: link.Token, Address: link.Address, Locale: link.Locale, DisplayName: link.DisplayName,
	}, nil
}

type streamCursorAdapter struct{ codec security.StreamCursorCodec }

func (a streamCursorAdapter) Encode(position syncservice.Position) string {
	return a.codec.Encode(security.StreamPosition{
		Seq: position.Seq, IssuedAt: position.IssuedAt, Epoch: position.Epoch,
		Kind: position.Kind, After: position.After, Skipped: position.Skipped, Retry: position.Retry,
	})
}

func (a streamCursorAdapter) Decode(cursor string) (syncservice.Position, error) {
	decoded, err := a.codec.Decode(cursor)
	if err != nil {
		return syncservice.Position{}, err
	}
	return syncservice.Position{
		Seq: decoded.Seq, IssuedAt: decoded.IssuedAt, Epoch: decoded.Epoch,
		Kind: decoded.Kind, After: decoded.After, Skipped: decoded.Skipped, Retry: decoded.Retry,
	}, nil
}

// dispatchActions and actionScopes bridge the engine to the use case registry.
//
// Two small translations rather than the engine naming the adapter's types: the dispatcher lives in
// infrastructure and the application layer may not import one (ADR-0001). What crosses is a kind and
// a document, which is what the rule stored.
type dispatchActions struct{ catalogue *deferredCatalogue }

func (d dispatchActions) Dispatch(
	ctx context.Context, runAs appshared.ActorContext, kind string,
	params map[string]any, supplied map[string]any,
) (usecase.Output, error) {
	return automation.NewActionDispatcher(d.catalogue).
		Dispatch(ctx, runAs, automation.Action{Kind: kind, Params: params}, supplied)
}

// useCaseScopes answers which token scope a use case declares, by name. `actionScopes` beside it
// answers the same question for an automation action; both exist because the two callers name a use
// case differently - one by its action kind, one by its own name.
type useCaseScopes struct{ catalogue *deferredCatalogue }

func (s useCaseScopes) ForUseCase(name string) (string, bool) {
	descriptor, found := s.catalogue.Lookup(name)
	if !found {
		return "", false
	}
	return descriptor.TokenScope, true
}

// useCaseFields answers the input names a use case declares, for the narrowing above.
type useCaseFields struct{ catalogue *deferredCatalogue }

func (f useCaseFields) InputsOf(name string) ([]string, bool) {
	descriptor, found := f.catalogue.Lookup(name)
	if !found {
		return nil, false
	}
	names := make([]string, 0, len(descriptor.Input))
	for _, field := range descriptor.Input {
		names = append(names, field.Name)
	}
	return names, true
}

// actionScopes answers which token scope an action's use case declares, which is the one the engine
// grants a run. See automationservice.Scopes for why a rule is granted a scope rather than narrowed
// by one.
type actionScopes struct{ catalogue *deferredCatalogue }

func (a actionScopes) ForAction(kind string) (string, bool) {
	descriptor, found := a.catalogue.ByAutomationAction(kind)
	if !found {
		return "", false
	}
	return descriptor.TokenScope, true
}

// runClaims is the engine's half of the idempotency store: reserve a key, and say whether this
// attempt is the first.
//
// It uses the store directly rather than the Guard, because the Guard's shape is the REST path's -
// a request hash to compare and an answer to replay. An action has neither: what it needs is the
// reservation, and the answer it would replay is the effect the first attempt already had.
type runClaims struct{ store postgres.IdempotencyStore }

func (c runClaims) Claim(
	ctx context.Context, _ appshared.ActorContext, key string,
) (bool, error) {
	_, reserved, err := c.store.Reserve(ctx,
		// A colon rather than a dot: the endpoint is a scope for the key, not a message code, and
		// the message-code gate reads anything shaped like one as a promise to translate.
		idempotencyrepo.Key{Key: key, Endpoint: "automation:run"}, []byte(key))
	return reserved, err
}

// Release lets a failed action's claim go, so a replay can perform what the first run never
// did. See the engine's Idempotency port for why a failed claim must not outlive its failure.
func (c runClaims) Release(ctx context.Context, _ appshared.ActorContext, key string) error {
	return c.store.Release(ctx, idempotencyrepo.Key{Key: key, Endpoint: "automation:run"})
}

// cloudEventRendering bridges the polling trigger's rendering port to the CloudEvents mapping the
// webhook deliverer already sends.
//
// The point is that there is one function. The pull half and the push half are two transports over
// one contract, and the way to keep that true is for both to call ToCloudEvent rather than for each
// to build a document that happens to match. The source is the installation's own identifier, the
// same value a delivery carries, so a consumer receiving from two installations tells them apart
// whichever way the event reached it.
type cloudEventRendering struct{ source string }

func (r cloudEventRendering) Render(envelope event.Envelope) map[string]any {
	return eventbus.ToCloudEvent(envelope, r.source)
}

// deferredCatalogue hands the bulk use case the catalogue it is itself an entry of.
//
// The circle is real rather than accidental: `BulkUpdateWorkItems` performs the other use cases, so
// it needs the registry - and the registry is built from its descriptor, so it cannot be handed one
// that does not exist yet. This holder is passed in at construction and filled the moment the
// registry is built, a few lines later and in the same function, so there is no window in which a
// request could find it empty.
//
// It lives in the composition root rather than in the application layer because that is what it is:
// wiring. The use case declares a narrow port (`work.Catalogue`) and knows nothing about how the
// thing behind it came to exist.
type deferredCatalogue struct{ catalogue *usecase.Registry }

// privateHubMaker makes a person's private hub through CreateContainer in the registry.
type privateHubMaker struct{ catalogue *deferredCatalogue }

func (m privateHubMaker) MakePrivateHub(ctx context.Context, actor appshared.ActorContext, name string) (shared.ID, error) {
	out, err := m.catalogue.Invoke(ctx, work.CreateContainerName, actor, usecase.Input{
		"type": string(domainwork.ContainerHub), "name": name, "private": true,
	})
	if err != nil {
		return "", err
	}
	id, _ := out["id"].(string)
	return shared.ParseID(id)
}

func (d *deferredCatalogue) Invoke(
	ctx context.Context, name string, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	if d.catalogue == nil {
		// Unreachable: the holder is filled before the server accepts a request. A named internal
		// error rather than a nil dereference, because fail closed is the rule (ADR-0015).
		return nil, shared.ErrInternal.WithDetail("usecase.catalogue_unavailable")
	}
	return d.catalogue.Invoke(ctx, name, actor, in)
}

// ByAutomationAction is the same circle from the other side: the rule writer validates an action
// against the catalogue, and is itself an entry of it.
//
// A rule with no catalogue answers "no such action" for every kind, which is the fail-closed
// direction: unreachable, because the holder is filled before the server accepts a request, and if
// it ever were reached it would refuse rules rather than accept unvalidated ones.
// All is the third face of the same holder, and the last one the dispatcher needs. Empty before the
// registry exists, which is the fail-closed direction: an engine that ran then would find no action
// rather than an unvalidated one.
func (d *deferredCatalogue) All() []usecase.Descriptor {
	if d.catalogue == nil {
		return nil
	}
	return d.catalogue.All()
}

func (d *deferredCatalogue) ByAutomationAction(kind string) (usecase.Descriptor, bool) {
	if d.catalogue == nil {
		return usecase.Descriptor{}, false
	}
	return d.catalogue.ByAutomationAction(kind)
}

func (d *deferredCatalogue) Lookup(name string) (usecase.Descriptor, bool) {
	if d.catalogue == nil {
		return usecase.Descriptor{}, false
	}
	return d.catalogue.Lookup(name)
}

// masterKeys is the configured keyring as the envelope adapter takes it. A translation of two
// field names rather than a shared type, because the environment port and the cipher adapter have
// no business knowing each other.
func masterKeys(cfg envport.Config) []crypto.KeyMaterial {
	keys := make([]crypto.KeyMaterial, 0, len(cfg.Encryption.Keys))
	for _, key := range cfg.Encryption.Keys {
		keys = append(keys, crypto.KeyMaterial{ID: key.ID, Material: key.Material})
	}
	return keys
}

// schemaVersion is the migration this build was compiled against, and it goes into every archive's
// manifest: a restore compares it with its own and runs the migrations in between
// (backup-restore.md §3).
//
// Read from the embedded migrations rather than from the database, and deliberately: what an
// archive has to record is the shape of the data this build writes, and a build knows that about
// itself. Asking the database would answer what it has been migrated to, which is the same number
// on every day except the one that matters.
func schemaVersion() string {
	entries, err := dbfiles.Migrations.ReadDir("migrations")
	if err != nil {
		return ""
	}
	latest := ""
	for _, entry := range entries {
		if number, _, found := strings.Cut(entry.Name(), "_"); found && number > latest {
			latest = number
		}
	}
	return latest
}

// streamEvidenceInBackground writes the drop's evidence into the instance journal - the record
// a partition spanning every tenant can have, where no per-tenant trail could hold it
// (audit.md §6).
type streamEvidenceInBackground struct {
	Journal adminrepo.Journal
	IDs     clockport.IDGenerator
	Clock   clockport.Clock
	Work    persistenceport.UnitOfWork
}

func (b streamEvidenceInBackground) PartitionDropped(
	ctx context.Context, table, partition string, rows int64,
) error {
	return b.Work.Within(ctx, persistenceport.SystemScope(), func(ctx context.Context) error {
		return b.Journal.Record(ctx, adminrepo.InstanceEvent{
			ID: b.IDs.NewID(), OccurredAt: b.Clock.Now(), Action: "retention.partition_dropped",
			Details: map[string]any{
				"table": table, "partition": partition, "rows": rows,
			},
		})
	})
}

// DefaultMonthMoved records a month moved out of the trail's catch-all partition. The month is
// its first day, the form move_audit_default_month reads back.
func (b streamEvidenceInBackground) DefaultMonthMoved(
	ctx context.Context, table string, month time.Time, rows int64,
) error {
	return b.record(ctx, "retention.default_month_moved", map[string]any{
		"table": table, "month": month.Format("2006-01-02"), "rows": rows,
	})
}

// DefaultMonthLeftOver records a month the move left in the catch-all partition; the next moves
// skip it.
func (b streamEvidenceInBackground) DefaultMonthLeftOver(ctx context.Context, table string, month time.Time) error {
	return b.record(ctx, "retention.default_month_left_over", map[string]any{
		"table": table, "month": month.Format("2006-01-02"),
	})
}

func (b streamEvidenceInBackground) record(ctx context.Context, action string, details map[string]any) error {
	return b.Work.Within(ctx, persistenceport.SystemScope(), func(ctx context.Context) error {
		return b.Journal.Record(ctx, adminrepo.InstanceEvent{
			ID: b.IDs.NewID(), OccurredAt: b.Clock.Now(), Action: action, Details: details,
		})
	})
}

// streamPartitionsInBackground is auditPartitionsInBackground's shape for the three monthly
// streams: the system-scoped transaction both narrow acts run in.
type streamPartitionsInBackground struct {
	Partitions streamsrepo.Partitions
	Work       persistenceport.UnitOfWork
}

func (b streamPartitionsInBackground) Ensure(
	ctx context.Context, table string, month time.Time,
) (string, error) {
	var name string
	err := b.Work.Within(ctx, persistenceport.SystemScope(), func(ctx context.Context) error {
		ensured, err := b.Partitions.Ensure(ctx, table, month)
		name = ensured
		return err
	})
	return name, err
}

func (b streamPartitionsInBackground) DropAged(
	ctx context.Context, table string, defaultDays int,
) ([]streamsrepo.Dropped, error) {
	var dropped []streamsrepo.Dropped
	err := b.Work.Within(ctx, persistenceport.SystemScope(), func(ctx context.Context) error {
		aged, err := b.Partitions.DropAged(ctx, table, defaultDays)
		dropped = aged
		return err
	})
	return dropped, err
}

// auditPartitionsInBackground gives the partition duty the transaction it needs. A system scope,
// because a partition belongs to the installation rather than to a tenant - and a write one,
// because the duty creates a table when there is one to create.
type auditPartitionsInBackground struct {
	Partitions auditrepo.Partitions
	Work       persistenceport.UnitOfWork
}

func (a auditPartitionsInBackground) Ensure(ctx context.Context, month time.Time) (string, error) {
	var name string
	err := a.Work.Within(ctx, persistenceport.SystemScope(), func(ctx context.Context) error {
		var err error
		name, err = a.Partitions.Ensure(ctx, month)
		return err
	})
	return name, err
}

// backupRunsInBackground reads the backup freshness on the background pool, which is where every
// leader duty runs: the API's pool is for requests.
type backupRunsInBackground struct {
	Runs    backuprepo.Runs
	Cadence interface {
		CadencePerTarget(ctx context.Context) (map[shared.ID]time.Duration, error)
	}
	Work persistenceport.UnitOfWork
}

func (b backupRunsInBackground) CadencePerTarget(ctx context.Context) (map[shared.ID]time.Duration, error) {
	var cadences map[shared.ID]time.Duration
	err := b.Work.WithinReadOnly(ctx, persistenceport.SystemScope(), func(ctx context.Context) error {
		var err error
		cadences, err = b.Cadence.CadencePerTarget(ctx)
		return err
	})
	return cadences, err
}

func (b backupRunsInBackground) LastSuccessPerTarget(
	ctx context.Context,
) (map[shared.ID]time.Time, error) {
	var moments map[shared.ID]time.Time
	err := b.Work.WithinReadOnly(ctx, persistenceport.SystemScope(), func(ctx context.Context) error {
		var err error
		moments, err = b.Runs.LastSuccessPerTarget(ctx)
		return err
	})
	return moments, err
}

// applyingInstanceFile is what the third door needs: the path, the mode, and the two halves of a
// write that is allowed to happen while the API's own is refused.
type applyingInstanceFile struct {
	path string
	mode instancefile.Mode
	// write is the level's writer over the plain repository; `seed` asks it first whether the level
	// is already there.
	write adminservice.WriteInstanceSettings
	// ai offers the models the file names, through the operator's writer without its
	// authorisation: the file is the operator's own configuration.
	ai adminservice.InstanceAiWriter
	// plans writes the plans the file names, as the file: it passes every check the API's writes
	// pass, and is the one writer of plans while the file enforces.
	plans adminservice.PlanWriter
	// presets writes the installation's presets the file names, as the file.
	presets adminservice.InstallationPresetWriter
	// platform writes the subscriptions for a purchase platform the file names, their secrets read
	// from the files it names.
	platform   adminservice.PlatformWriter
	unitOfWork persistenceport.UnitOfWork
}

// applyInstanceFile writes the file's level, in the mode the operator chose (ADR-0070 §5).
//
// `seed` writes once, at the first start that finds the level empty — "schreibt sie beim ersten
// Start und lässt sie danach in Ruhe". `enforce` writes at every start, which is what makes the
// API's refusal honest rather than an inconvenience: the file really is the source.
//
// No file configured is the ordinary case and does nothing at all.
// applyAiModels offers the models the file names (ADR-0072 §1). The keys come from the variables
// the file names, never from the file itself.
func applyAiModels(ctx context.Context, applying applyingInstanceFile, document map[string]any) error {
	models, present, err := instancefile.AiModels(document, os.LookupEnv, applying.path)
	if err != nil || !present {
		return err
	}
	commands := make([]adminservice.ConfigureInstanceAiCommand, 0, len(models))
	for _, model := range models {
		cmd := adminservice.ConfigureInstanceAiCommand{
			DisplayName: model.DisplayName, Processor: model.Processor,
			Kind: integrationmodel.AiProviderKind(model.Kind), BaseURL: model.BaseURL,
			CompletionModel: model.CompletionModel, EmbeddingModel: model.EmbeddingModel,
			Jurisdiction: integrationmodel.AiJurisdiction(model.Jurisdiction),
		}
		if model.HasKey {
			cmd.APIKey, cmd.APIKeyPresent = secretvalue.New(model.APIKey), true
		}
		commands = append(commands, cmd)
	}
	if err := applying.ai.ApplyFile(ctx, commands, applying.mode == instancefile.ModeEnforce, applying.path); err != nil {
		return err
	}
	slog.Info("the offered AI models were written from the file",
		"source", applying.path, "mode", string(applying.mode), "models", len(commands))
	return nil
}

// applyPlans writes the plans the file names (multi-tenancy.md §4.2). In single mode there are no
// plans, and the file's are skipped with a line saying so rather than refusing the start.
func applyPlans(ctx context.Context, applying applyingInstanceFile, document map[string]any) error {
	plans, present, err := instancefile.Plans(document, applying.path)
	if err != nil || !present {
		return err
	}
	outcome, err := applying.plans.ApplyFile(ctx, plans, applying.mode == instancefile.ModeEnforce, applying.path)
	if err != nil {
		return err
	}
	if outcome.Skipped {
		slog.Info("the instance file names plans, and this installation runs one workspace: skipped",
			"source", applying.path)
		return nil
	}
	for _, kept := range outcome.Kept {
		slog.Warn("a plan the instance file no longer names was kept: workspaces are on it",
			"source", applying.path, "plan", kept)
	}
	slog.Info("the plans were written from the file",
		"source", applying.path, "mode", string(applying.mode), "plans", len(plans))
	return nil
}

// applyInstallationPresets writes the installation's presets the file names (UC-INS-18 check 1): in
// `seed` where the installation has none, in `enforce` as the whole set.
func applyInstallationPresets(ctx context.Context, applying applyingInstanceFile, document map[string]any) error {
	presets, present, err := instancefile.Presets(document, applying.path)
	if err != nil || !present {
		return err
	}
	outcome, err := applying.presets.ApplyFile(ctx, presets, applying.mode == instancefile.ModeEnforce, applying.path)
	if err != nil {
		return err
	}
	if outcome.Skipped {
		slog.Info("the instance file names presets, and this installation runs one workspace: skipped",
			"source", applying.path)
		return nil
	}
	slog.Info("the installation's presets were written from the file", "source", applying.path,
		"mode", string(applying.mode), "created", outcome.Created, "changed", outcome.Changed,
		"withdrawn", outcome.Withdrawn)
	return nil
}

func applyInstanceFile(ctx context.Context, applying applyingInstanceFile) error {
	if applying.path == "" {
		return nil
	}

	document, found, err := instancefile.Read(applying.path)
	if err != nil {
		return err
	}
	if !found {
		// Configured for a file nobody has written yet. Not an error: the deployment this mode is
		// for is one where the file arrives with the next rollout.
		slog.Info("the instance file names nothing yet",
			"source", applying.path, "mode", string(applying.mode))
		return nil
	}

	// The offered AI models first, and on their own terms: they are rows rather than values of the
	// level, so `seed` asks whether any is offered rather than whether the level is set.
	if err := applyAiModels(ctx, applying, document); err != nil {
		return err
	}
	if err := applyLevel(ctx, applying, document); err != nil {
		return err
	}
	// The plans after the level: a plan is checked against the installation's values, so the
	// file's own values have to be in place first.
	if err := applyPlans(ctx, applying, document); err != nil {
		return err
	}
	// The presets after the level too: a file that enforces the level is their one writer.
	if err := applyInstallationPresets(ctx, applying, document); err != nil {
		return err
	}
	return applyPlatformSubscriptions(ctx, applying, document)
}

// applyPlatformSubscriptions writes the subscriptions for a purchase platform the file names
// (UC-INS-14 check 7): in `seed` the file adds, in `enforce` its set is the whole set.
func applyPlatformSubscriptions(ctx context.Context, applying applyingInstanceFile, document map[string]any) error {
	declared, present, err := instancefile.PlatformSubscriptions(document, os.ReadFile, applying.path)
	if err != nil || !present {
		return err
	}
	file := make([]adminservice.FileSubscription, 0, len(declared))
	for _, d := range declared {
		file = append(file, adminservice.FileSubscription{TargetURL: d.TargetURL, Secret: secretvalue.New(d.Secret)})
	}
	outcome, err := applying.platform.ApplyFile(ctx, file, applying.mode == instancefile.ModeEnforce)
	if err != nil {
		return err
	}
	if outcome.Skipped {
		slog.Info("the instance file names platform subscriptions, and this installation runs one workspace: skipped",
			"source", applying.path)
		return nil
	}
	if !outcome.Seeded {
		slog.Info("the platform subscriptions stand already: the seeding file leaves them as they are",
			"source", applying.path)
		return nil
	}
	slog.Info("the platform subscriptions were written from the file", "source", applying.path,
		"mode", string(applying.mode), "created", outcome.Created, "rotated", outcome.Rotated,
		"kept", outcome.Kept, "removed", outcome.Removed)
	return nil
}

// warnUploadsHeldWithoutScanner logs the uploads held for a scan on an installation that names no
// scanner: they can be attached and never downloaded until a scanner is named again (RB-A23).
func warnUploadsHeldWithoutScanner(ctx context.Context, read healthadapter.BacklogReader) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	counted, err := read(ctx)
	if err != nil || counted.HeldUploadWorkspaces == 0 {
		return
	}
	slog.WarnContext(ctx, "uploads are held for a scan and no scanner is named; they stay undownloadable until one is",
		slog.String("error_code", healthadapter.UploadsHeldUnscannedCode),
		slog.Int64("workspaces", counted.HeldUploadWorkspaces),
		slog.Int64("oldest_minutes", int64(counted.HeldUploadOldestSeconds/60)))
}

// uploadScanner builds the scanner the instance file's `upload_scanner` names, the environment
// overriding it; none is a nil scanner. The guard is the installation's, opened to private networks
// because a daemon beside the server is the normal deployment and no person can repoint it.
func uploadScanner(cfg envport.Config) (storageport.Scanner, error) {
	address, timeout := cfg.Media.ScannerAddress, cfg.Media.ScannerTimeout
	if address == "" && cfg.InstanceFile != "" {
		document, found, err := instancefile.Read(cfg.InstanceFile)
		if err != nil {
			return nil, err
		}
		if found {
			named, err := instancefile.UploadScanner(document, cfg.InstanceFile)
			if err != nil {
				return nil, err
			}
			address = named.Address
			if named.Timeout > 0 {
				timeout = named.Timeout
			}
		}
	}
	if address == "" {
		return nil, nil
	}
	// The named host passes the egress allowlist (security.md §4): left off it, every upload would
	// be held for a refusal that reads as the scanner not answering.
	host := ""
	if !strings.HasPrefix(address, "unix:") {
		if named, _, err := net.SplitHostPort(address); err == nil {
			host = named
		}
	}
	return clamd.Scanner{
		Address: address, Timeout: timeout, ConnectTimeout: cfg.Outbound.ConnectTimeout,
		Guard: httpclient.NewGuard(cfg.Outbound).ForOperatorService(host), StreamMaxBytes: cfg.Media.ScannerStreamMaxBytes,
	}, nil
}

// scannableUploadLimit caps uploads to what the scanner accepts: above it every accepted file would
// be refused by the daemon for its size, so it is refused at the upload, where the person sees the
// limit, instead of after it.
func scannableUploadLimit(cfg envport.Config, scanning bool) int64 {
	limit, stream := cfg.Request.MaxUploadBytes, cfg.Media.ScannerStreamMaxBytes
	if !scanning || stream <= 0 || limit <= stream {
		return limit
	}
	slog.Warn("uploads are capped to the scanner's stream limit",
		slog.Int64("max_upload_bytes", limit), slog.Int64("scanner_stream_max_bytes", stream))
	return stream
}

// readInstallationCalendars reads the instance file's `business_calendars`; no file is none.
func readInstallationCalendars(path string) (map[string]servicedeskdomain.Calendar, error) {
	if path == "" {
		return nil, nil
	}
	document, found, err := instancefile.Read(path)
	if err != nil || !found {
		return nil, err
	}
	entries, err := instancefile.BusinessCalendars(document, path)
	if err != nil {
		return nil, err
	}
	return servicedeskservice.InstallationCalendars(entries, textadapter.Forms{})
}

// fileNamesPlatformSubscriptions reports whether the instance file names the subscriptions. An
// unreadable file answers no here; reading it at the start is what refuses it.
func fileNamesPlatformSubscriptions(path string) bool {
	if path == "" {
		return false
	}
	document, found, err := instancefile.Read(path)
	if err != nil || !found {
		return false
	}
	_, present := document["platform_subscriptions"]
	return present
}

// applyLevel writes the file's values of the level, once in `seed` and at every start in `enforce`.
func applyLevel(ctx context.Context, applying applyingInstanceFile, document map[string]any) error {
	// Through the use case, with the system actor: the file is a client of the API and meets every
	// refusal the other two doors meet.
	level, err := adminservice.InstanceLevelOf(document)
	if err != nil {
		return err
	}
	written, err := applying.write.ApplyFile(ctx, level, applying.mode == instancefile.ModeSeed, applying.path)
	if err != nil {
		return err
	}
	if !written {
		slog.Info("the instance level is already set; the file seeded it once", "source", applying.path)
		return nil
	}
	slog.Info("the instance level was written from the file",
		"source", applying.path, "mode", string(applying.mode))
	return nil
}

// wayInNoticesFor is how a person is told that a way into their account changed (ADR-0078 §6):
// only where there is a mail server to tell them with. Without one the change is only audited, and
// no job is queued that could only dead-letter.
func wayInNoticesFor(cfg envport.Config, jobs notification.Queue) identity.WayInNotices {
	if !cfg.Mail.Configured() {
		return nil
	}
	return notification.RecordWayInChanged{Jobs: jobs}
}

// calendarPushApps are the mailboxes' installation apps, offered to a calendar push.
func calendarPushApps(configured map[string]envport.OAuthApp) map[string]calendarpushservice.App {
	apps := make(map[string]calendarpushservice.App, len(configured))
	for provider, app := range configured {
		apps[provider] = calendarpushservice.App{ClientID: app.ClientID, ClientSecret: app.ClientSecret}
	}
	return apps
}

// fileStoreApps are the mailboxes' installation apps, offered to a file store connection.
func fileStoreApps(configured map[string]envport.OAuthApp) map[string]filestoreservice.App {
	apps := make(map[string]filestoreservice.App, len(configured))
	for provider, app := range configured {
		apps[provider] = filestoreservice.App{ClientID: app.ClientID, ClientSecret: app.ClientSecret}
	}
	return apps
}

// pushedFeedRows reads a pushed feed as the .ics route reads it.
type pushedFeedRows struct{ read work.ReadCalendarFeed }

func (p pushedFeedRows) ExecuteFeed(ctx context.Context, tenantID, feedID shared.ID) (calendarpushservice.FeedRows, error) {
	exported, err := p.read.ExecuteFeed(ctx, tenantID, feedID)
	return calendarpushservice.FeedRows{Items: exported.Items, TimeZone: exported.TimeZone}, err
}

// mailOAuthApps hands the installation's mailbox OAuth apps to the mail service.
func mailOAuthApps(configured map[string]envport.OAuthApp) map[string]mailservice.App {
	apps := make(map[string]mailservice.App, len(configured))
	for provider, app := range configured {
		apps[provider] = mailservice.App{ClientID: app.ClientID, ClientSecret: app.ClientSecret}
	}
	return apps
}

// heldBackgroundConns is what the background pool keeps beside the jobs: the job listener, the
// scheduler's and the mailbox watch's leader locks.
const heldBackgroundConns = 3

// jobConcurrency is HUBTASK_QUEUE_CONCURRENCY within what the background pool can serve: a job
// waiting for a connection holds its slot and its lease for nothing, so a pool too small for
// the setting runs fewer jobs at once rather than refusing to start.
func jobConcurrency(ctx context.Context, cfg envport.Config) int {
	fits := max(1, cfg.Database.MaxConns-heldBackgroundConns)
	if cfg.Queue.Concurrency <= fits {
		return cfg.Queue.Concurrency
	}
	slog.WarnContext(ctx, "fewer jobs run at once than configured: the database pool is smaller",
		slog.Int("configured", cfg.Queue.Concurrency), slog.Int("running", fits))
	return fits
}

// coverImagesClient is the guarded client for an image library: the outbound limits, with room for
// a cover-sized picture where the general limit holds a webhook's answer.
func coverImagesClient(outbound envport.OutboundConfig) *httpclient.GuardedClient {
	outbound.MaxResponseBytes = max(outbound.MaxResponseBytes, coverImageBytes)
	return httpclient.NewGuardedClient(outbound, httpclient.NewGuard(outbound))
}

// coverImageBytes is the largest picture a cover takes from an image library.
const coverImageBytes = 8 << 20
