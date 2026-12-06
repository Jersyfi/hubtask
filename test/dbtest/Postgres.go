// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

// Package dbtest starts the PostgreSQL every suite that needs a real one runs against.
//
// More than one suite needs it - the retention evidence runs the whole deletion path, and it
// belongs beside the RE catalogue rather than among the repository tests. A copy per suite would
// be two places for the migration step, the role grant and the type registration to drift - and
// the third of those is the one that fails as a scan error nobody connects to the setup.
//
// One container per test binary, not per test: starting PostgreSQL per test would cost minutes, and
// the suites keep to their own tenants instead.
package dbtest

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// AppPassword is the login the tests grant the application role. The migration creates the role
// without one, because a credential has no business being in a migration.
const AppPassword = "test-only-not-a-secret"

type Database struct {
	// adminDSN connects as the superuser: the fixtures need to write across tenants, which is
	// exactly what the application role must not be able to do.
	AdminDSN string
	// appDSN connects as hubtask_app - no BYPASSRLS, not an owner. Everything under test uses
	// this one.
	AppDSN string
}

var (
	sharedDB   Database
	sharedOnce sync.Once
	sharedErr  error
)

// Start returns the container for this test binary, starting it on first use. Starting PostgreSQL per test would
// cost minutes; the tests keep to their own tenants instead.
func Start(t *testing.T) Database {
	t.Helper()
	sharedOnce.Do(func() { sharedDB, sharedErr = startDatabase() })
	if sharedErr != nil {
		t.Fatalf("no test database: %v", sharedErr)
	}
	return sharedDB
}

// postgresImage is the database the suite runs against. Configurable so that the support matrix
// can vary it (docs/architecture/support-matrix.md): the default is the supported floor, and the
// nightly matrix job sets it to every other major the table claims.
func postgresImage() string {
	if image := os.Getenv("HUBTASK_TEST_POSTGRES_IMAGE"); image != "" {
		return image
	}
	// pgvector rather than plain postgres: a gate that never runs the semantic half is a gate that
	// cannot make support-matrix.md §1's claim (ADR-0050). The absence path has its own test, which
	// overrides this.
	return "pgvector/pgvector:pg16"
}

func startDatabase() (Database, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	container, err := tcpostgres.Run(ctx, postgresImage(),
		tcpostgres.WithDatabase("hubtask_test"),
		tcpostgres.WithUsername("postgres"),
		tcpostgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(2*time.Minute)),
	)
	if err != nil {
		return Database{}, fmt.Errorf("starting the container: %w", err)
	}

	adminDSN, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return Database{}, fmt.Errorf("connection string: %w", err)
	}

	if err := requirePgvector(ctx, adminDSN); err != nil {
		return Database{}, err
	}

	if err := Migrate(ctx, adminDSN); err != nil {
		return Database{}, err
	}

	appDSN, err := grantLoginToApp(ctx, container, adminDSN)
	if err != nil {
		return Database{}, err
	}

	return Database{AdminDSN: adminDSN, AppDSN: appDSN}, nil
}

// requirePgvector refuses a database that cannot offer the `vector` extension.
//
// `db/schema.sql` says of the embedding table that "it is mirrored here because every gate that
// starts a PostgreSQL runs one that has the extension, which is what lets support-matrix.md call
// semantic search supported at all". That sentence is a comment, and nothing enforces it: a job
// that composes a plain `postgres:17-alpine` dies on `db/schema.sql does not apply: extension
// "vector" is not available` - a message about a reference file, three steps away from the image
// that is wrong.
//
// So the premise is checked where the suite's database is made, and says what to do about it. The
// absence path is not weakened by this: ADR-0050 has the extension detected rather than demanded,
// and `TestTheMigrationsApplyWithoutPgvector` proves it by starting a plain PostgreSQL of its own,
// through `HUBTASK_TEST_PLAIN_POSTGRES_IMAGE` and not through this one.
func requirePgvector(ctx context.Context, adminDSN string) error {
	pool, err := pgxpool.New(ctx, adminDSN)
	if err != nil {
		return fmt.Errorf("connecting to check for pgvector: %w", err)
	}
	defer pool.Close()

	var available bool
	if err := pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM pg_available_extensions WHERE name = 'vector')`,
	).Scan(&available); err != nil {
		return fmt.Errorf("asking for pgvector: %w", err)
	}
	if !available {
		return fmt.Errorf(
			"the test database %q does not offer the 'vector' extension, and this suite needs it: "+
				"db/schema.sql creates it unconditionally and the semantic half of the support matrix "+
				"rests on it. Use an image that carries it (pgvector/pgvector:pg16, :pg17) in "+
				"HUBTASK_TEST_POSTGRES_IMAGE. The path without the extension is a separate test with "+
				"its own image variable, HUBTASK_TEST_PLAIN_POSTGRES_IMAGE",
			postgresImage())
	}
	return nil
}

// Migrate applies db/migrations the way production does: cmd/migrate alone, not schema.sql, and not
// goose first. On a fresh database the harness then starts as an installation's first run does -
// the release gate open (cmd/migrate raises a new installation's floor) - and the migrator finishes
// what a file cannot: the ON ONLY indexes of a partitioned table built on each partition and
// attached (partitionindex.go). After MigrateTo it is an upgrade, as in production. A migration
// that only works when applied by a test is not a migration.
func Migrate(ctx context.Context, dsn string) error {
	return migrator(ctx, dsn)
}

var migratorBuild struct {
	once   sync.Once
	binary string
	err    error
}

// migrator runs cmd/migrate's up against the database, built once per test binary.
func migrator(ctx context.Context, dsn string) error {
	root, err := RepositoryRoot()
	if err != nil {
		return err
	}
	migratorBuild.once.Do(func() {
		dir, err := os.MkdirTemp("", "hubtask-migrate-")
		if err != nil {
			migratorBuild.err = err
			return
		}
		migratorBuild.binary = filepath.Join(dir, "migrate")
		//nolint:gosec // G204: the package and output path are the repository's and this process's own
		build := exec.CommandContext(ctx, "go", "build", "-o", migratorBuild.binary, "./cmd/migrate")
		build.Dir = root
		if out, err := build.CombinedOutput(); err != nil {
			migratorBuild.err = fmt.Errorf("building cmd/migrate: %w: %s", err, out)
		}
	})
	if migratorBuild.err != nil {
		return migratorBuild.err
	}
	//nolint:gosec // G204: the binary was built above, the DSN is this package's
	run := exec.CommandContext(ctx, migratorBuild.binary, "up")
	run.Env = append(os.Environ(), "HUBTASK_DB_DSN="+dsn)
	if out, err := run.CombinedOutput(); err != nil {
		return fmt.Errorf("cmd/migrate up: %w: %s", err, out)
	}
	return nil
}

// goose runs the binary `make tools` installed, on the repository's own migration directory.
func goose(ctx context.Context, dsn string, arguments ...string) error {
	root, err := RepositoryRoot()
	if err != nil {
		return err
	}
	binary := filepath.Join(root, ".tools", "goose")
	if _, err := os.Stat(binary); err != nil {
		return fmt.Errorf("goose is missing - run 'make tools': %w", err)
	}

	// The binary is the one `make tools` installed, under the repository this file is in, and the
	// arguments are the repository's own migration directory and a DSN this package produced. There
	// is nothing here a caller supplies.
	//nolint:gosec // G204: every argument is derived from the repository, not from a caller
	cmd := exec.CommandContext(ctx, binary,
		append([]string{"-dir", filepath.Join(root, "db", "migrations"), "postgres", dsn}, arguments...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("goose %s: %w: %s", strings.Join(arguments, " "), err, out)
	}
	return nil
}

// MigrateTo applies the migrations up to one version and stops there.
//
// What it is for is the state *before* a migration: a test that has to prove what a migration does
// to a populated table has to populate the table with the schema of the version before it, which
// `up` cannot leave it in.
func MigrateTo(ctx context.Context, dsn string, version int) error {
	return goose(ctx, dsn, "up-to", strconv.Itoa(version))
}

func grantLoginToApp(ctx context.Context, container *tcpostgres.PostgresContainer, adminDSN string) (string, error) {
	admin, err := pgxpool.New(ctx, adminDSN)
	if err != nil {
		return "", fmt.Errorf("admin pool: %w", err)
	}
	defer admin.Close()

	// The role exists without a login; the operator grants one. Here the test is the operator.
	if _, err := admin.Exec(ctx,
		fmt.Sprintf("ALTER ROLE hubtask_app WITH LOGIN PASSWORD %s", quoteLiteral(AppPassword))); err != nil {
		return "", fmt.Errorf("granting login: %w", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		return "", fmt.Errorf("host: %w", err)
	}
	port, err := container.MappedPort(ctx, "5432/tcp")
	if err != nil {
		return "", fmt.Errorf("port: %w", err)
	}
	return fmt.Sprintf("postgres://hubtask_app:%s@%s:%s/hubtask_test?sslmode=disable",
		AppPassword, host, port.Port()), nil
}

// quoteLiteral is for the one statement that cannot take a placeholder: ALTER ROLE has no
// parameters. The value is a constant in this file, and it is quoted anyway - the habit is what
// keeps rule 9 intact when someone later makes it a variable.
func quoteLiteral(s string) string {
	return "'" + string([]rune(s)) + "'"
}

func RepositoryRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found above %s", dir)
		}
		dir = parent
	}
}

// openPool builds a pool the way the server does. The configuration NewPool applies is the
// server's business, but the type registration is not optional: without it a query returning
// item_type[] fails to scan, so a test opening a raw pgxpool.New would be testing a connection
// the server never uses.
func openPool(ctx context.Context, t *testing.T, dsn, role string) *pgxpool.Pool {
	t.Helper()
	key := poolKey{test: t, dsn: dsn}
	pools.mu.Lock()
	defer pools.mu.Unlock()
	if pool, ok := pools.byTest[key]; ok {
		return pool
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("%s pool configuration: %v", role, err)
	}
	cfg.AfterConnect = postgres.RegisterSchemaTypes

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("%s pool: %v", role, err)
	}
	pools.byTest[key] = pool
	t.Cleanup(func() {
		pools.mu.Lock()
		delete(pools.byTest, key)
		pools.mu.Unlock()
		pool.Close()
	})
	return pool
}

// One pool per test and role, closed when the test ends. A pool per call opened a backend per
// call, each reading the catalogue afresh; one for the whole binary would keep an earlier test's
// goroutines writing into the next test.
var pools = struct {
	mu     sync.Mutex
	byTest map[poolKey]*pgxpool.Pool
}{byTest: map[poolKey]*pgxpool.Pool{}}

type poolKey struct {
	test *testing.T
	dsn  string
}

// AppPool connects as the application role, the way the server does.
func AppPool(ctx context.Context, t *testing.T) *pgxpool.Pool {
	t.Helper()
	return openPool(ctx, t, Start(t).AppDSN, "application")
}

// AdminPool connects as the superuser, for fixtures and for catalogue queries.
func AdminPool(ctx context.Context, t *testing.T) *pgxpool.Pool {
	t.Helper()
	return openPool(ctx, t, Start(t).AdminDSN, "admin")
}
