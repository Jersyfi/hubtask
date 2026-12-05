// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build load

// Package load holds the runs that need capacity rather than a container: RT-6's overload, the
// automation storm, and the regression guard that compares a run against a stored baseline
// (observability-reliability.md §12, ci-cd.md §3).
//
// They are behind the `load` tag and out of the pull request path for the reason ci-cd.md states
// as a rule: a test that runs in minutes on a shared runner is a gate, a test that needs sustained
// load is nightly. The harness's own arithmetic is not - it lives untagged beside this and runs in
// gate-unit, because a guard that has quietly stopped working must redden a pull request rather
// than pass a nightly.
package load

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/Jersyfi/hubtask/core/application/catalogue"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/shared/secret"
	"github.com/Jersyfi/hubtask/infrastructure/security"
)

const (
	appPassword = "test-only-not-a-secret"
	// installationSecret is what the token hashes are peppered with. A fixed value, because the
	// stack and the credentials it mints come up together and neither outlives the run.
	installationSecret = "load-test-installation-secret-not-a-real-one"
	// encryptionKey is 32 bytes, base64, and fixed: it is the key ring of an installation that
	// lives for two minutes.
	encryptionKey = "bG9hZC10ZXN0LWtleS0zMi1ieXRlcy1sb25nLWFiY2Q="
	// shedLimit is the admission threshold the server under test runs with. Small on purpose:
	// RT-6 has to reach it on whatever hardware the nightly gets, and what is under test is that
	// the mechanism engages and holds the interactive path - not what the threshold's value
	// should be on real iron, which is the capacity ramp's question.
	shedLimit = 8
	// seedName is the dataset's seed. Named rather than derived from the run, because the
	// baseline the guard compares against was measured over exactly these rows.
	seedName = "hubtask-load"
)

// datasetSize is the dataset the nightly seeds. Two million rows is the figure of the per-release
// capacity ramp on named hardware, seeded by scripts/seed-load-dataset.sh against a real stack;
// carrying them into a container on a shared runner would spend the whole nightly on the COPY and
// measure the runner's disk. So the nightly seeds a scaled dataset and says so, and the two tiers
// stay what observability-reliability.md §13.2 asks for rather than one tier pretending to be
// both.
func datasetSize(t *testing.T) (tenants, items int) {
	t.Helper()
	return envInt(t, "HUBTASK_LOAD_TENANTS", 20), envInt(t, "HUBTASK_LOAD_ITEMS", 40_000)
}

func envInt(t *testing.T, name string, fallback int) int {
	t.Helper()
	raw := os.Getenv(name)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		t.Fatalf("%s = %q, which is not a number", name, raw)
	}
	return value
}

// stack is a running installation with a dataset behind it and credentials into it.
type stack struct {
	baseURL string
	// tenants are the workspaces, largest first - which is the order the dataset's long tail is
	// generated in, so tenants[0] is the one holding most of the items.
	tenants []tenant
	// serverPID is the process, so a run can look at what it is costing.
	serverPID int
	// serverLog is the server's own output, and database the container whose log is read at the
	// end: the run's errors are collected from both (accepted.md, "The owner's word on the
	// performance tests").
	serverLog string
	database  *tcpostgres.PostgresContainer
	// items is the dataset's size, which names the run's errors-<items>.json.
	items int
	// opsURL is the internal port, where the metrics are read.
	opsURL string
}

type tenant struct {
	id    string
	token string
	// walkToken is R3's: every scope a session carries, so the walk reads what the web app reads.
	walkToken  string
	collection string
	// hub is the tenant's one hub, whose level of collections is read with their figures.
	hub string
}

var (
	sharedStack *stack
	sharedOnce  sync.Once
	sharedErr   error
	// teardown is what the stack leaves behind, run by TestMain after every test in the package.
	// Not t.Cleanup: the stack is brought up by whichever test asks for it first, and cleanups
	// registered on that test's t would tear the installation down while the next test was still
	// using it - which is exactly what the first run of the storm found, in the shape of a rule
	// it could not arm because nothing was listening any more.
	teardown []func()
)

// TestMain owns the installation's lifetime, because it is the only thing here that outlives a
// test. It collects the run's errors once, after the last scenario and before the teardown ends
// the server and the container whose logs they are read from.
func TestMain(m *testing.M) {
	code := m.Run()
	if sharedStack != nil {
		if err := collectRunErrors(sharedStack); err != nil {
			fmt.Fprintln(os.Stderr, "collecting the run's errors:", err)
			code = max(code, 1)
		}
	}
	for i := len(teardown) - 1; i >= 0; i-- {
		teardown[i]()
	}
	os.Exit(code)
}

// runningStack brings the installation up once for the package. Every run in here wants the same
// dataset, and seeding it per test would spend the nightly on COPY.
func runningStack(t *testing.T) *stack {
	t.Helper()
	tenants, items := datasetSize(t)
	sharedOnce.Do(func() { sharedStack, sharedErr = startStack(tenants, items) })
	if sharedErr != nil {
		t.Fatalf("no installation to put load on: %v", sharedErr)
	}
	return sharedStack
}

func startStack(tenants, items int) (*stack, error) {
	// Twenty minutes for the nightly's dataset, and ten more per million entries: the COPY and the
	// index builds grow with the capacity run's 10⁶ and 10⁷.
	budget := 20*time.Minute + time.Duration(items/1_000_000)*10*time.Minute
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()

	container, appDSN, err := startDatabase(ctx)
	if err != nil {
		return nil, err
	}
	teardown = append(teardown, func() { _ = testcontainers.TerminateContainer(container) })

	if err := seed(ctx, container, tenants, items); err != nil {
		return nil, fmt.Errorf("seeding: %w", err)
	}

	// The credentials are written straight into access_token, the way the end-to-end session
	// bootstraps its own: there is no endpoint that issues a first one, and both halves come from
	// the real constructions so that a token this test hashed its own way could not pass.
	minted, err := mintTokens(ctx, container, tenants)
	if err != nil {
		return nil, fmt.Errorf("minting: %w", err)
	}

	url, opsURL, pid, serverLog, err := startServer(ctx, appDSN)
	if err != nil {
		return nil, err
	}

	return &stack{baseURL: url, tenants: minted, serverPID: pid, serverLog: serverLog, database: container,
		items: items, opsURL: opsURL}, nil
}

func postgresImage() string {
	if image := os.Getenv("HUBTASK_TEST_POSTGRES_IMAGE"); image != "" {
		return image
	}
	return "pgvector/pgvector:pg16"
}

// envExplain has PostgreSQL log the plan of every statement slower than explainAfter, which the
// capacity run keeps per query beside its figures. Not on by default: ANALYZE instruments every
// statement, so a run under it is a diagnosis, not a measurement.
const (
	envExplain   = "HUBTASK_LOAD_EXPLAIN"
	explainAfter = "100ms"
)

// explainArgs are auto_explain's settings for a diagnosing run. No parameter is logged (rule 10:
// a bound value could be content), and no timing per node: the buffers and row counts tell a plan
// switch apart, and the clock calls would slow every statement under it.
func explainArgs() []string {
	if os.Getenv(envExplain) == "" {
		return nil
	}
	return []string{
		"-c", "shared_preload_libraries=auto_explain",
		"-c", "auto_explain.log_min_duration=" + explainAfter,
		"-c", "auto_explain.log_analyze=on",
		"-c", "auto_explain.log_buffers=on",
		"-c", "auto_explain.log_timing=off",
		"-c", "auto_explain.log_parameter_max_length=0",
	}
}

func startDatabase(ctx context.Context) (*tcpostgres.PostgresContainer, string, error) {
	container, err := tcpostgres.Run(ctx, postgresImage(),
		testcontainers.WithCmdArgs(explainArgs()...),
		tcpostgres.WithDatabase("hubtask_load"),
		tcpostgres.WithUsername("postgres"),
		tcpostgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(2*time.Minute)),
	)
	if err != nil {
		return nil, "", fmt.Errorf("starting the container: %w", err)
	}

	adminDSN, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return nil, "", fmt.Errorf("connection string: %w", err)
	}
	if err := migrate(ctx, adminDSN); err != nil {
		return nil, "", err
	}
	if err := psql(ctx, container,
		"ALTER ROLE hubtask_app WITH LOGIN PASSWORD '"+appPassword+"'"); err != nil {
		return nil, "", fmt.Errorf("granting login: %w", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		return nil, "", err
	}
	port, err := container.MappedPort(ctx, "5432/tcp")
	if err != nil {
		return nil, "", err
	}
	appDSN := fmt.Sprintf("postgres://hubtask_app:%s@%s:%s/hubtask_load?sslmode=disable",
		appPassword, host, port.Port())
	return container, appDSN, nil
}

// upTo stops migrate at that version instead of the newest: the levels' run seeds the schema an
// upgrade starts from (levels_test.go).
var upTo string

func migrate(ctx context.Context, dsn string) error {
	goose := filepath.Join(repositoryRoot(), ".tools", "goose")
	if _, err := os.Stat(goose); err != nil {
		return fmt.Errorf("goose is missing - run 'make tools': %w", err)
	}
	args := []string{"-dir", filepath.Join(repositoryRoot(), "db", "migrations"), "postgres", dsn, "up"}
	if upTo != "" {
		args = append(args[:len(args)-1], "up-to", upTo)
	}
	cmd := exec.CommandContext(ctx, goose, args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("goose %s: %w: %s", args[len(args)-1], err, out)
	}
	return nil
}

// psql runs one statement inside the container, which is how this package stays free of a database
// driver: the tenant boundary is test/integration's subject, and a package that could open its own
// connection could quietly stop going through the application.
func psql(ctx context.Context, container *tcpostgres.PostgresContainer, statement string) error {
	code, reader, err := container.Exec(ctx, []string{
		"psql", "-U", "postgres", "-d", "hubtask_load", "-v", "ON_ERROR_STOP=1", "-c", statement,
	})
	if err != nil {
		return err
	}
	if code != 0 {
		out, _ := io.ReadAll(reader)
		return fmt.Errorf("psql exited %d: %s", code, out)
	}
	return nil
}

// seed writes the dataset with the same generator and the same columns the script uses, so that
// the nightly's scaled dataset and the release's two million are the same rows in different
// numbers rather than two different datasets.
func seed(ctx context.Context, container *tcpostgres.PostgresContainer, tenants, items int) error {
	tables := []struct{ name, columns string }{
		{"tenant", "id, slug, display_name"},
		{"account", "id, tenant_id, kind, display_name, status"},
		{"membership", "id, tenant_id, account_id, scope_type, role"},
		{"container", "id, tenant_id, type, parent_id, name, order_key, created_by, policies"},
		{"work_item", "id, tenant_id, collection_id, type, parent_id, path, depth, title, " +
			"is_completed, completed_at, order_key, due_at, created_by, created_at, number"},
	}

	for _, table := range tables {
		// Through a file rather than memory: at the capacity run's 10⁷ entries the work_item
		// stream is gigabytes, which a byte slice would hold twice.
		rows, err := generate(ctx, table.name, tenants, items)
		if err != nil {
			return err
		}
		// In parts, each its own statement: one COPY of 10⁷ rows holds every row's queued
		// after-trigger and foreign-key check in the backend's memory until it ends.
		parts, err := splitLines(rows, copyPart)
		_ = os.Remove(rows)
		if err != nil {
			return fmt.Errorf("splitting %s: %w", table.name, err)
		}
		for index, part := range parts {
			target := fmt.Sprintf("/tmp/%s-%d.tsv", table.name, index)
			// Readable by everyone inside the container on purpose: COPY FROM is read by the
			// server process, which runs as postgres, while the file arrives owned by root.
			err = container.CopyFileToContainer(ctx, part, target, 0o644)
			_ = os.Remove(part)
			if err != nil {
				return fmt.Errorf("copying %s: %w", table.name, err)
			}
			if err := psql(ctx, container,
				fmt.Sprintf("COPY %s (%s) FROM '%s'", table.name, table.columns, target)); err != nil {
				return fmt.Errorf("loading %s: %w", table.name, err)
			}
			if _, _, err := container.Exec(ctx, []string{"rm", "-f", target}); err != nil {
				return fmt.Errorf("removing %s: %w", target, err)
			}
		}
	}
	// The planner needs statistics over the new rows. A ramp against a table PostgreSQL believes
	// is empty measures the wrong plan rather than the hardware. VACUUM as well, as autovacuum
	// does to a table after a bulk insert: otherwise it does so in the middle of the measurement.
	// Without parallel workers, whose shared memory outgrows a container's default 64 MB /dev/shm.
	return psql(ctx, container, "VACUUM (ANALYZE, PARALLEL 0) tenant, account, membership, container, work_item")
}

// copyPart is how many rows one COPY statement loads.
const copyPart = 500_000

// splitLines cuts a COPY file into files of at most lines rows each and answers their paths.
func splitLines(path string, lines int) ([]string, error) {
	source, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = source.Close() }()

	var parts []string
	var part *os.File
	var writer *bufio.Writer
	closePart := func() error {
		if part == nil {
			return nil
		}
		if err := writer.Flush(); err != nil {
			return err
		}
		return part.Close()
	}
	scanner := bufio.NewScanner(source)
	scanner.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for count := 0; scanner.Scan(); count++ {
		if count%lines == 0 {
			if err := closePart(); err != nil {
				return parts, err
			}
			if part, err = os.CreateTemp("", "hubtask-load-part-*.tsv"); err != nil {
				return parts, err
			}
			parts = append(parts, part.Name())
			writer = bufio.NewWriter(part)
		}
		if _, err := writer.Write(append(scanner.Bytes(), '\n')); err != nil {
			return parts, err
		}
	}
	if err := scanner.Err(); err != nil {
		return parts, err
	}
	return parts, closePart()
}

// generate writes one table's COPY text into a temporary file and answers its path.
func generate(ctx context.Context, table string, tenants, items int) (string, error) {
	file, err := os.CreateTemp("", "hubtask-load-"+table+"-*.tsv")
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	cmd := exec.CommandContext(ctx, "go", "run", "./test/load/seed",
		"--table", table,
		"--tenants", strconv.Itoa(tenants),
		"--items", strconv.Itoa(items),
		"--seed", seedName)
	cmd.Dir = repositoryRoot()
	cmd.Stdout = file
	if err := cmd.Run(); err != nil {
		_ = os.Remove(file.Name())
		return "", fmt.Errorf("generating %s: %w", table, err)
	}
	return file.Name(), nil
}

// loadScopes are the measured runs' token's: automation:manage is here for the storm, which arms a
// rule and a webhook subscription on the storming tenant; everything else in this package needs
// only the first three.
var loadScopes = []string{"items:read", "items:write", "containers:read", "automation:manage"}

// scopeArray is a scope list as a SQL array literal. The scopes are the catalogue's own words, never
// a request's, so quoting them is enough.
func scopeArray(scopes []string) string {
	quoted := make([]string, len(scopes))
	for i, scope := range scopes {
		quoted[i] = "'" + strings.ReplaceAll(scope, "'", "''") + "'"
	}
	return "ARRAY[" + strings.Join(quoted, ",") + "]"
}

// mintTokens gives the first few tenants a credential each. Several, because the load is spread
// over them: one credential driving the whole run would meet the per-token budget rather than the
// admission threshold, and would measure the rate limiter.
//
// Each tenant gets a second credential for R3's walk, carrying every scope a session carries: the
// web app reads far more than the measured paths, and a walk under the load token sees only the
// refusals of its other reads.
func mintTokens(ctx context.Context, container *tcpostgres.PostgresContainer, tenants int) ([]tenant, error) {
	credentialled := min(tenants, 8)
	minted := make([]tenant, 0, credentialled)
	hasher := security.NewTokenHasher(secret.New(installationSecret))

	for rank := range credentialled {
		tenantID := derived(ctx, "tenant", rank)
		accountID := derived(ctx, "account", rank)

		parsed, err := shared.ParseID(tenantID)
		if err != nil {
			return nil, err
		}
		mint := func(kind string, scopes []string) (string, error) {
			material := make([]byte, identity.TokenSecretBytes)
			if _, err := rand.Read(material); err != nil {
				return "", err
			}
			token, err := identity.NewToken(parsed, material)
			if err != nil {
				return "", err
			}
			return token.Secret(), psql(ctx, container, fmt.Sprintf(
				`INSERT INTO access_token (id, tenant_id, account_id, name, token_hash, token_prefix, scopes, expires_at)
				 VALUES ('%s', '%s', '%s', 'the load run', decode('%x', 'hex'), 'hbt_pat_',
				         %s, now() + interval '2 hours')`,
				derived(ctx, kind, rank), tenantID, accountID, hasher.Hash(token.Secret()), scopeArray(scopes),
			))
		}
		loadToken, err := mint("load-token", loadScopes)
		if err != nil {
			return nil, err
		}
		walkToken, err := mint("walk-token", catalogue.SessionScopes())
		if err != nil {
			return nil, err
		}

		minted = append(minted, tenant{
			id:         tenantID,
			token:      loadToken,
			walkToken:  walkToken,
			collection: derived(ctx, "collection", rank, 0),
			hub:        derived(ctx, "hub", rank),
		})
	}
	return minted, nil
}

// startServer builds and runs the real binary rather than wiring the adapters by hand. RT-6 asks
// whether the process holds - its memory, its garbage collector, its pool - and a stack assembled
// in a test is a different process from the one that is deployed.
func startServer(ctx context.Context, dsn string) (string, string, int, string, error) {
	home, err := os.MkdirTemp("", "hubtask-load")
	if err != nil {
		return "", "", 0, "", err
	}
	teardown = append(teardown, func() { _ = os.RemoveAll(home) })

	// S6's source serves https on loopback under a root the server is told to trust, as a
	// self-hoster's private CA is (HUBTASK_HTTP_CA_FILE, security.md §10).
	roots, err := mintSourceCertificate(home)
	if err != nil {
		return "", "", 0, "", err
	}

	binary := filepath.Join(home, "hubtask-server")
	build := exec.CommandContext(ctx, "go", "build", "-trimpath", "-o", binary, "./cmd/server")
	build.Dir = repositoryRoot()
	if out, err := build.CombinedOutput(); err != nil {
		return "", "", 0, "", fmt.Errorf("building the server: %w: %s", err, out)
	}

	httpPort, err := freePort(ctx)
	if err != nil {
		return "", "", 0, "", err
	}
	opsPort, err := freePort(ctx)
	if err != nil {
		return "", "", 0, "", err
	}

	// Started with its own context rather than the caller's: the stack outlives the function that
	// brought it up, and TestMain's teardown is what ends it. Detached from ctx on purpose, which
	// is why contextcheck is answered here rather than silenced - inheriting the start-up
	// deadline would kill the installation twenty minutes into the suite.
	serverCtx, stop := context.WithCancel(context.WithoutCancel(ctx))
	server := exec.CommandContext(serverCtx, binary)
	server.Env = append(os.Environ(),
		// Every role in one process, which is what the storm needs: a bulk write that fans into
		// rules, webhooks and the outbox produces nothing visible if nothing is dispatching them.
		// It is also the harsher shape for RT-6 - the background work competes for the same pool
		// as the requests, which is the situation the bulkheads exist for (ADR-0014, ADR-0016).
		"HUBTASK_ROLES=api,worker,scheduler,automation",
		"HUBTASK_DB_DSN="+dsn,
		"HUBTASK_SECRET_KEY="+installationSecret,
		// The storm's webhook subscription carries a signing secret, and the application never
		// stores a plaintext one (security.md §8): without a key ring, creating one answers 503 rather than
		// silently storing something readable. Fixed material, because the installation and
		// everything sealed under it end together.
		"HUBTASK_ENCRYPTION_KEYS=k1",
		"HUBTASK_ENCRYPTION_KEY_K1="+encryptionKey,
		"HUBTASK_HTTP_ADDR=127.0.0.1:"+strconv.Itoa(httpPort),
		"HUBTASK_OPS_ADDR=127.0.0.1:"+strconv.Itoa(opsPort),
		"HUBTASK_TENANCY_MODE=multi",
		"HUBTASK_LOG_LEVEL=warn",
		"HUBTASK_UI_ENABLED=false",
		// The rate limits are raised out of the way on purpose. They are admission control of a
		// different kind, they are proved by their own tests, and traffic that runs into them
		// never reaches the threshold this run is about: a 429 is a correct answer that measures
		// the limiter. What is deliberately *not* raised is the pool, which is the capacity the
		// shedding stands in front of.
		"HUBTASK_RATE_LIMIT_ANONYMOUS_PER_MINUTE=1000000",
		"HUBTASK_RATE_LIMIT_TOKEN_PER_MINUTE=1000000",
		"HUBTASK_RATE_LIMIT_TENANT_PER_MINUTE=1000000",
		"HUBTASK_RATE_LIMIT_AUTH_PER_MINUTE=1000000",
		"HUBTASK_RATE_LIMIT_BURST=100000",
		// A limit rather than none, because "no OOM" is only a claim if there is a ceiling to
		// hold: the run asserts the process stays under it (observability-reliability.md §6).
		"GOMEMLIMIT="+strconv.Itoa(memoryLimitBytes),
		// The storm points a webhook subscription at a sink inside the test process, which is a
		// private address the egress guard refuses by default and rightly so (T-07). Opened here
		// by exact host, for a target this run brought up itself.
		"HUBTASK_HTTP_ALLOW_PRIVATE_NETWORKS=true",
		"HUBTASK_HTTP_ALLOWED_HOSTS=127.0.0.1",
		"HUBTASK_HTTP_CA_FILE="+roots,
	)
	server.Env = append(server.Env, shedEnv(os.Getenv(envCapacity) != "")...)
	// Kept beside the evidence, where one is named, so the run's errors outlive the process.
	logDir := os.Getenv(envEvidence)
	if logDir == "" {
		logDir = home
	} else if err := os.MkdirAll(logDir, 0o750); err != nil {
		stop()
		return "", "", 0, "", err
	}
	serverLog := filepath.Join(logDir, "server.log")
	logFile, err := os.Create(serverLog)
	if err != nil {
		stop()
		return "", "", 0, "", err
	}
	teardown = append(teardown, func() { _ = logFile.Close() })
	server.Stdout = io.MultiWriter(os.Stderr, logFile)
	server.Stderr = server.Stdout
	if err := server.Start(); err != nil {
		stop()
		return "", "", 0, "", fmt.Errorf("starting the server: %w", err)
	}
	teardown = append(teardown, func() {
		stop()
		_ = server.Wait()
	})

	url := "http://127.0.0.1:" + strconv.Itoa(httpPort)
	opsURL := "http://127.0.0.1:" + strconv.Itoa(opsPort)
	if err := waitReady(ctx, opsURL+"/readyz"); err != nil {
		return "", "", 0, "", err
	}
	return url, opsURL, server.Process.Pid, serverLog, nil
}

// shedEnv is the admission threshold the server runs with: RT-6's small one, except for the
// capacity run, which measures the read paths at the installation's default. Under shedLimit one
// workspace's deferrable calls are capped at two in flight, so eight callers of a query would
// measure the shedder, not the query.
func shedEnv(capacity bool) []string {
	if capacity {
		return nil
	}
	return []string{"HUBTASK_LOAD_SHED_INFLIGHT=" + strconv.Itoa(shedLimit)}
}

// memoryLimitBytes is the ceiling the run holds the process to. 768 MiB is the chart's own limit
// for the API role rounded down (k8s/values.yaml), so the number under test is a number somebody
// deploys rather than one invented here.
const memoryLimitBytes = 768 << 20

func freePort(ctx context.Context) (int, error) {
	var config net.ListenConfig
	listener, err := config.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer func() { _ = listener.Close() }()
	return listener.Addr().(*net.TCPAddr).Port, nil
}

func waitReady(ctx context.Context, url string) error {
	deadline := time.Now().Add(90 * time.Second)
	client := &http.Client{Timeout: 2 * time.Second}
	for time.Now().Before(deadline) {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		response, err := client.Do(request)
		if err == nil {
			_, _ = io.Copy(io.Discard, response.Body)
			_ = response.Body.Close()
			if response.StatusCode == http.StatusOK {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
	return fmt.Errorf("the server was not ready within the deadline")
}

// derived mirrors the generator's derivation, so that the test can address a row the generator
// wrote without a lookup. It shells out to the generator rather than reimplementing the hash: two
// implementations of the same derivation is exactly how a dataset and the credentials into it
// drift apart.
func derived(ctx context.Context, kind string, index ...int) string {
	args := []string{"run", "./test/load/seed", "--derive", kind}
	for _, n := range index {
		args = append(args, strconv.Itoa(n))
	}
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = repositoryRoot()
	out, err := cmd.Output()
	if err != nil {
		panic(fmt.Sprintf("deriving %s: %v", kind, err))
	}
	return strings.TrimSpace(string(out))
}

func repositoryRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			panic("go.mod not found above the working directory")
		}
		dir = parent
	}
}

// residentBytes is what the process is costing right now: from /proc where there is one, else
// from ps, and reported as unknown where neither answers - a number this cannot read is better
// said than guessed.
func residentBytes(ctx context.Context, pid int) (int64, bool) {
	status, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "status"))
	if err != nil {
		return residentBytesByPs(ctx, pid)
	}
	for _, line := range strings.Split(string(status), "\n") {
		if !strings.HasPrefix(line, "VmRSS:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			return 0, false
		}
		kilobytes, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			return 0, false
		}
		return kilobytes * 1024, true
	}
	return 0, false
}

// residentBytesByPs asks ps for the resident set, in kilobytes on every platform that has it.
func residentBytesByPs(ctx context.Context, pid int) (int64, bool) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "ps", "-o", "rss=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return 0, false
	}
	kilobytes, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
	if err != nil {
		return 0, false
	}
	return kilobytes * 1024, true
}

// envEvidence is where a run leaves its numbers. The nightly points it at a directory it uploads
// as an artefact; without it the finding goes to the test's own temporary directory and the path
// is logged.
//
// Not docs/evidence/ directly, and that is deliberate: a test that writes into the repository
// leaves the working tree dirty, and a dirty tree is how a gate that compares generated output
// against the checkout goes red for a reason nobody can find. What belongs in docs/evidence/ is a
// run somebody chose to record, put there by hand with the sentences that make it evidence.
const envEvidence = "HUBTASK_LOAD_EVIDENCE_DIR"

// writeEvidence puts the run's own numbers somewhere they survive the process, so that a nightly
// failure is read from the artefact rather than reconstructed from a log.
func writeEvidence(t *testing.T, name string, finding any) {
	t.Helper()
	directory := os.Getenv(envEvidence)
	if directory == "" {
		directory = t.TempDir()
	}
	path, err := writeEvidenceFile(directory, name, finding)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("the run is in %s", path)
}

func writeEvidenceFile(directory, name string, finding any) (string, error) {
	encoded, err := json.MarshalIndent(finding, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encoding the finding: %w", err)
	}
	if err := os.MkdirAll(directory, 0o750); err != nil {
		return "", fmt.Errorf("making %s: %w", directory, err)
	}
	path := filepath.Join(directory, name)
	if err := os.WriteFile(path, append(encoded, '\n'), 0o600); err != nil {
		return "", fmt.Errorf("writing %s: %w", path, err)
	}
	return path, nil
}

// The walk's credential carries every scope a session does, so R3 sees what a person's web app
// sees rather than the refusals of the load token's narrow set.
func TestTheCapacityRunMeasuresAtTheDefaultShedThreshold(t *testing.T) {
	if got := shedEnv(true); got != nil {
		t.Errorf("the capacity run sets %v", got)
	}
	if got := shedEnv(false); len(got) != 1 || got[0] != "HUBTASK_LOAD_SHED_INFLIGHT=8" {
		t.Errorf("RT-6's run sets %v", got)
	}
}

func TestWalkTokenCarriesEverySessionScope(t *testing.T) {
	array := scopeArray(catalogue.SessionScopes())
	for _, scope := range catalogue.SessionScopes() {
		if !strings.Contains(array, "'"+scope+"'") {
			t.Errorf("the walk's scopes lack %s: %s", scope, array)
		}
	}
	if got := scopeArray([]string{"a:b", "c'd"}); got != "ARRAY['a:b','c''d']" {
		t.Errorf("scopeArray = %s", got)
	}
}
