// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package environment

import (
	"bytes"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	env "github.com/Jersyfi/hubtask/core/port/environment"
)

const validDSN = "postgres://hubtask@localhost:5432/hubtask?sslmode=disable"

// validKey is assembled rather than written out: a 32-character literal next to the word "key" is
// what the secret scan of SG-7 exists to find, and a fixture must not train anyone to ignore it.
var validKey = strings.Repeat("test-key", 4) // 32 characters, the minimum

// isolate clears every HUBTASK_ variable of the ambient environment. Without it a test would
// pass or fail depending on the shell it runs in - and CI does set HUBTASK_DB_DSN in some jobs.
func isolate(t *testing.T) {
	t.Helper()
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(name, "HUBTASK_") {
			t.Setenv(name, "")
		}
	}
}

// withRequiredSecrets is the smallest environment in which the process may start.
func withRequiredSecrets(t *testing.T) {
	t.Helper()
	isolate(t)
	t.Setenv("HUBTASK_DB_DSN", validDSN)
	t.Setenv("HUBTASK_SECRET_KEY", validKey)
}

func load(t *testing.T) (env.Config, error) {
	t.Helper()
	return New("1.2.3", "abc1234").Load()
}

// detailCodes collects the message codes of a failed load. A configuration error names its
// variable through a code, so a test can assert on it without matching on prose.
func detailCodes(t *testing.T, err error) []string {
	t.Helper()
	if err == nil {
		return nil
	}
	var joined interface{ Unwrap() []error }
	if !errors.As(err, &joined) {
		var single *shared.Error
		if errors.As(err, &single) {
			return []string{single.DetailCode}
		}
		t.Fatalf("the error is not a configuration error: %v", err)
	}
	var codes []string
	for _, e := range joined.Unwrap() {
		var domainErr *shared.Error
		if !errors.As(e, &domainErr) {
			t.Errorf("a configuration error is untyped: %v", e)
			continue
		}
		if domainErr.Category != shared.CategoryValidation || domainErr.Code != "config_invalid" {
			t.Errorf("classification = %s/%s, want VALIDATION/config_invalid",
				domainErr.Category, domainErr.Code)
		}
		codes = append(codes, domainErr.DetailCode)
	}
	return codes
}

func assertCode(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("the configuration was accepted, expected %s", want)
	}
	codes := detailCodes(t, err)
	for _, got := range codes {
		if got == want {
			return
		}
	}
	t.Errorf("codes = %v, want %s", codes, want)
}

// A missing required secret prevents startup.
func TestAMissingSecretPreventsStartup(t *testing.T) {
	cases := []struct {
		name    string
		set     map[string]string
		wantErr string
	}{
		{"no DSN", map[string]string{"HUBTASK_SECRET_KEY": validKey}, "config.db_dsn_missing"},
		{"no key", map[string]string{"HUBTASK_DB_DSN": validDSN}, "config.secret_key_missing"},
		{"neither", map[string]string{}, "config.db_dsn_missing"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			isolate(t)
			for k, v := range tc.set {
				t.Setenv(k, v)
			}

			_, err := load(t)

			assertCode(t, err, tc.wantErr)
		})
	}
}

// A key that is present but too short is worse than a missing one: it looks configured.
func TestATooShortSecretKeyIsRejectedWithoutRevealingIt(t *testing.T) {
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_SECRET_KEY", "too-short")

	_, err := load(t)

	assertCode(t, err, "config.secret_key_too_short")
	// T-18: the value must not appear in the error, which ends up in the startup log.
	if strings.Contains(err.Error(), "too-short") {
		t.Errorf("the error reveals the key: %v", err)
	}
	if !strings.Contains(err.Error(), "minimum=32") {
		t.Errorf("the error does not say what the minimum is: %v", err)
	}
}

// T-18 again, from the other side: a complete, valid configuration whose load fails for an
// unrelated reason must not carry any secret value into the message either.
func TestAConfigurationErrorNeverCarriesASecretValue(t *testing.T) {
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_SMTP_HOST", "smtp.example.org")
	t.Setenv("HUBTASK_SMTP_PASSWORD", "hunter2")
	t.Setenv("HUBTASK_SMTP_FROM", "") // the error this test provokes
	t.Setenv("HUBTASK_S3_ACCESS_KEY", "AKIAEXAMPLE")

	_, err := load(t)

	assertCode(t, err, "config.smtp_from_missing")
	for _, forbidden := range []string{"hunter2", "AKIAEXAMPLE", validKey, validDSN} {
		if strings.Contains(err.Error(), forbidden) {
			t.Errorf("the error reveals %q: %v", forbidden, err)
		}
	}
}

func TestTheDefaultsAreTheDocumentedOnes(t *testing.T) {
	withRequiredSecrets(t)

	cfg, err := load(t)
	if err != nil {
		t.Fatalf("the minimal configuration was rejected: %v", err)
	}

	checks := []struct {
		name string
		got  any
		want any
	}{
		{"HTTP address", cfg.HTTPAddr, ":8080"},
		{"ops address", cfg.OpsAddr, ":9090"},
		{"log format", cfg.LogFormat, "json"},
		{"tenancy", cfg.Tenancy, env.TenancySingle},
		{"workspace hosts", cfg.WorkspaceHosts, env.HostsSubdomain},
		{"shutdown grace", cfg.ShutdownGraceSeconds, 30},
		{"shutdown deregister", cfg.ShutdownDeregisterSeconds, 15},
		{"pool size", cfg.Database.MaxConns, 10},
		{"statement timeout", cfg.Database.StatementTimeout, 5 * time.Second},
		{"worker statement timeout", cfg.Database.WorkerStatementTimeout, 60 * time.Second},
		{"storage kind", cfg.Storage.Kind, env.StorageLocal},
		{"body limit", cfg.Request.MaxBodyBytes, int64(1 << 20)},
		{"request timeout", cfg.Request.Timeout, 30 * time.Second},
		{"outbound timeout", cfg.Outbound.Timeout, 10 * time.Second},
		{"outbound connect timeout", cfg.Outbound.ConnectTimeout, 5 * time.Second},
		{"outbound response limit", cfg.Outbound.MaxResponseBytes, int64(1 << 20)},
		{"outbound redirects", cfg.Outbound.MaxRedirects, 3},
		{"private networks", cfg.Outbound.AllowPrivateNetworks, false},
		{"cover image library", cfg.Outbound.CoverImagesURL, "https://api.openverse.org/v1"},
		{"anonymous rate limit", cfg.RateLimit.AnonymousPerMinute, 60},
		{"load shed threshold", cfg.LoadShed.Inflight, 64},
		{"load shed retry after", cfg.LoadShed.RetryAfter, 5 * time.Second},
		{"auth rate limit", cfg.RateLimit.AuthPerMinute, 10},
		{"default locale", cfg.Locale.DefaultLocale, "en"},
		{"default time zone", cfg.Locale.DefaultTimeZone, "UTC"},
		{"version", cfg.Version, "1.2.3"},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
	if len(cfg.Roles) != 4 {
		t.Errorf("roles = %v, want all four", cfg.Roles)
	}
}

// The image library a cover may take a picture from is configuration (PG-6): an operator points it
// at another instance, and an empty value keeps the default.
func TestTheCoverImageLibraryIsConfigured(t *testing.T) {
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_COVER_IMAGES_URL", "https://images.example.org/v1")
	cfg, err := load(t)
	if err != nil || cfg.Outbound.CoverImagesURL != "https://images.example.org/v1" {
		t.Fatalf("CoverImagesURL = %q, %v", cfg.Outbound.CoverImagesURL, err)
	}

	t.Setenv("HUBTASK_COVER_IMAGES_URL", "")
	cfg, err = load(t)
	if err != nil || cfg.Outbound.CoverImagesURL != "https://api.openverse.org/v1" {
		t.Fatalf("an empty value gave %q, %v", cfg.Outbound.CoverImagesURL, err)
	}
}

// The interactive path gets a short query budget, background work a long one
// (engineering-guidelines.md §4).
func TestTheStatementTimeoutDependsOnTheRole(t *testing.T) {
	withRequiredSecrets(t)
	cfg, err := load(t)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}

	if got := cfg.StatementTimeoutFor(env.RoleAPI); got != 5*time.Second {
		t.Errorf("API budget = %s, want 5s", got)
	}
	for _, role := range []env.Role{env.RoleWorker, env.RoleScheduler, env.RoleAutomation} {
		if got := cfg.StatementTimeoutFor(role); got != 60*time.Second {
			t.Errorf("%s budget = %s, want 60s", role, got)
		}
	}
}

func TestSecretsCanComeFromAFile(t *testing.T) {
	isolate(t)
	dir := t.TempDir()
	dsnFile := filepath.Join(dir, "dsn")
	// A trailing newline is what every editor and every kubectl create secret produces.
	if err := os.WriteFile(dsnFile, []byte(validDSN+"\n"), 0o600); err != nil {
		t.Fatalf("writing the fixture failed: %v", err)
	}
	t.Setenv("HUBTASK_DB_DSN_FILE", dsnFile)
	t.Setenv("HUBTASK_SECRET_KEY", validKey)

	cfg, err := load(t)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}

	if cfg.Database.DSN.Reveal() != validDSN {
		t.Errorf("the DSN was not read from the file, or the newline stayed: %q",
			cfg.Database.DSN.Reveal())
	}
}

func TestAnUnreadableSecretFileIsAStartupError(t *testing.T) {
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_SECRET_KEY_FILE", filepath.Join(t.TempDir(), "does-not-exist"))

	_, err := load(t)

	assertCode(t, err, "config.secret_file_unreadable")
}

func TestInvalidValuesAreRejectedByCode(t *testing.T) {
	cases := []struct {
		variable string
		value    string
		want     string
	}{
		{"HUBTASK_TENANCY_MODE", "somewhat", "config.tenancy_invalid"},
		{"HUBTASK_WORKSPACE_HOSTS", "path", "config.workspace_hosts_invalid"},
		{"HUBTASK_LOG_FORMAT", "xml", "config.log_format_invalid"},
		{"HUBTASK_LOG_LEVEL", "chatty", "config.log_level_invalid"},
		{"HUBTASK_SHUTDOWN_GRACE_SECONDS", "0", "config.shutdown_grace_invalid"},
		{"HUBTASK_DB_MAX_CONNS", "0", "config.db_pool_invalid"},
		{"HUBTASK_DB_MIN_CONNS", "99", "config.db_pool_invalid"},
		{"HUBTASK_STORAGE_KIND", "dropbox", "config.storage_kind_invalid"},
		{"HUBTASK_RATE_LIMIT_AUTH_PER_MINUTE", "0", "config.rate_limit_invalid"},
		{"HUBTASK_MAX_BODY_BYTES", "0", "config.limit_invalid"},
		{"HUBTASK_DEFAULT_LOCALE", "not a locale", "config.locale_invalid"},
		{"HUBTASK_DEFAULT_TIMEZONE", "Mars/Olympus_Mons", "config.timezone_unknown"},
		{"HUBTASK_DEFAULT_TIMEZONE", "+02:00", "config.timezone_unknown"},
		{"HUBTASK_LOCALE_DIR", "/nowhere/such/directory", "config.locale_dir_missing"},
		{"HUBTASK_REQUEST_TIMEOUT", "30", "config.duration_invalid"},
		{"HUBTASK_DB_STATEMENT_TIMEOUT", "soon", "config.duration_invalid"},
		{"HUBTASK_HTTP_TIMEOUT", "10", "config.duration_invalid"},
		{"HUBTASK_HTTP_MAX_RESPONSE_BYTES", "0", "config.limit_invalid"},
		{"HUBTASK_HTTP_MAX_REDIRECTS", "-1", "config.redirects_invalid"},
		{"HUBTASK_HTTP_MAX_REDIRECTS", "50", "config.redirects_invalid"},
		{"HUBTASK_HTTP_ALLOWED_HOSTS", "https://hooks.example.org", "config.allowed_host_invalid"},
		{"HUBTASK_HTTP_ALLOWED_HOSTS", "hooks.example.org/path", "config.allowed_host_invalid"},
		{"HUBTASK_HTTP_CA_FILE", "/nowhere/such/roots.pem", "config.http_ca_file_unreadable"},
		{"HUBTASK_LOAD_SHED_INFLIGHT", "-1", "config.load_shed_invalid"},
		{"HUBTASK_LOAD_SHED_RETRY_AFTER", "0s", "config.duration_invalid"},
		{"HUBTASK_MAILBOX_WATCH_SHARDS", "0", "config.range_invalid"},
		{"HUBTASK_MAILBOX_WATCH_SHARDS", "65", "config.range_invalid"},
		{"HUBTASK_MAILBOX_WATCH_SHARDS_PER_WORKER", "2", "config.range_invalid"},
	}

	for _, tc := range cases {
		t.Run(tc.variable+"="+tc.value, func(t *testing.T) {
			withRequiredSecrets(t)
			t.Setenv(tc.variable, tc.value)

			_, err := load(t)

			assertCode(t, err, tc.want)
		})
	}
}

// Zero is the documented way to switch shedding off, and it has to survive validation - a check
// that treated it as "greater than zero, like every other limit" would make the off switch a
// startup failure.
func TestLoadSheddingCanBeSwitchedOff(t *testing.T) {
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_LOAD_SHED_INFLIGHT", "0")

	cfg, err := load(t)
	if err != nil {
		t.Fatalf("switching load shedding off was refused: %v", err)
	}
	if cfg.LoadShed.Inflight != 0 {
		t.Errorf("threshold = %d, want 0", cfg.LoadShed.Inflight)
	}
}

// A duration is Go syntax. A bare number is refused rather than guessed at: "30" as nanoseconds
// is a trap, and silently reading it as seconds is a different trap.
func TestDurationsAcceptGoSyntax(t *testing.T) {
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_REQUEST_TIMEOUT", "1m30s")

	cfg, err := load(t)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}

	if cfg.Request.Timeout != 90*time.Second {
		t.Errorf("timeout = %s, want 1m30s", cfg.Request.Timeout)
	}
}

func TestAnUnknownRoleIsRejected(t *testing.T) {
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_ROLES", "api,frontend")

	_, err := load(t)

	assertCode(t, err, "config.role_unknown")
	if !strings.Contains(err.Error(), "value=frontend") {
		t.Errorf("the error does not name the unknown role: %v", err)
	}
}

func TestRolesAreNormalised(t *testing.T) {
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_ROLES", " API , worker ")

	cfg, err := load(t)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}

	if !cfg.HasRole(env.RoleAPI) || !cfg.HasRole(env.RoleWorker) {
		t.Errorf("roles = %v", cfg.Roles)
	}
	if cfg.HasRole(env.RoleScheduler) {
		t.Errorf("roles = %v, scheduler was not configured", cfg.Roles)
	}
}

// Half-configured object storage fails at startup, not at the first upload.
func TestS3WithoutCredentialsIsAStartupError(t *testing.T) {
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_STORAGE_KIND", "s3")

	_, err := load(t)

	codes := detailCodes(t, err)
	var incomplete int
	for _, c := range codes {
		if c == "config.s3_incomplete" {
			incomplete++
		}
	}
	if incomplete != 3 {
		t.Errorf("codes = %v, want bucket, access key and secret key reported", codes)
	}
}

func TestS3WithCredentialsIsAccepted(t *testing.T) {
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_STORAGE_KIND", "s3")
	t.Setenv("HUBTASK_S3_BUCKET", "hubtask-media")
	t.Setenv("HUBTASK_S3_ACCESS_KEY", "AKIAEXAMPLE")
	t.Setenv("HUBTASK_S3_SECRET_KEY", "s3cr3t")
	t.Setenv("HUBTASK_S3_USE_PATH_STYLE", "false")

	cfg, err := load(t)
	if err != nil {
		t.Fatalf("the S3 configuration was rejected: %v", err)
	}

	if cfg.Storage.Bucket != "hubtask-media" || cfg.Storage.UsePathStyle {
		t.Errorf("storage = %+v", cfg.Storage)
	}
}

// compose.yaml passes the region and the addressing as ${VAR:-}, so an operator who sets neither
// hands the server empty strings: those must mean the defaults, not an empty region.
func TestEmptyS3RegionAndPathStyleKeepTheDefaults(t *testing.T) {
	cases := []struct {
		name, region, pathStyle string
		wantRegion              string
		wantPathStyle           bool
	}{
		{"empty", "", "", "us-east-1", true},
		{"set", "eu-central-003", "false", "eu-central-003", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withRequiredSecrets(t)
			t.Setenv("HUBTASK_STORAGE_KIND", "s3")
			t.Setenv("HUBTASK_S3_BUCKET", "hubtask-media")
			t.Setenv("HUBTASK_S3_ACCESS_KEY", "AKIAEXAMPLE")
			t.Setenv("HUBTASK_S3_SECRET_KEY", "s3cr3t")
			t.Setenv("HUBTASK_S3_REGION", tc.region)
			t.Setenv("HUBTASK_S3_USE_PATH_STYLE", tc.pathStyle)

			cfg, err := load(t)
			if err != nil {
				t.Fatalf("the S3 configuration was rejected: %v", err)
			}
			if cfg.Storage.Region != tc.wantRegion || cfg.Storage.UsePathStyle != tc.wantPathStyle {
				t.Errorf("region %q, path style %v; want %q, %v",
					cfg.Storage.Region, cfg.Storage.UsePathStyle, tc.wantRegion, tc.wantPathStyle)
			}
		})
	}
}

// Without SMTP nothing breaks: notifications are caught up later (ADR-0016). It is a warning,
// not an error - and which warning it is depends on whether this installation fires anything.
func TestNoSMTPIsAWarningNotAnError(t *testing.T) {
	withRequiredSecrets(t)

	t.Run("an installation that sends nothing", func(t *testing.T) {
		t.Setenv("HUBTASK_ROLES", "api")
		cfg, err := load(t)
		if err != nil {
			t.Fatalf("load failed: %v", err)
		}

		if !hasWarning(New("v", "c").Warnings(cfg), "config.smtp_missing") {
			t.Error("a missing SMTP configuration produces no warning")
		}
	})

	// The warning observability-reliability.md §7 promises: the reminders will fire, the records
	// will exist, and nobody will be told until somebody configures a mail server.
	t.Run("an installation that fires reminders", func(t *testing.T) {
		t.Setenv("HUBTASK_ROLES", "api,worker,scheduler")
		cfg, err := load(t)
		if err != nil {
			t.Fatalf("load failed: %v", err)
		}

		warnings := New("v", "c").Warnings(cfg)
		if !hasWarning(warnings, "config.smtp_missing_with_reminders") {
			t.Error("an installation that fires reminders is not warned about missing SMTP")
		}
		if hasWarning(warnings, "config.smtp_missing") {
			t.Error("both warnings were reported for one missing mail server")
		}
	})
}

// An address only this machine reaches - the example's localhost left in place on a server - is
// never empty, so config.base_url_missing stays quiet while every invitation, reset mail and
// redirect URI points at a dead link. It is warned about by name; a real host is not.
func TestABaseURLOnlyThisMachineReachesIsAWarning(t *testing.T) {
	withRequiredSecrets(t)
	for address, want := range map[string]bool{
		"http://localhost:8080":         true,
		"http://127.0.0.1:8080":         true,
		"http://[::1]:8080":             true,
		"http://hubtask.localhost":      true,
		"https://tasks.example.org":     false,
		"https://localhost.example.org": false,
	} {
		t.Setenv("HUBTASK_BASE_URL", address)
		cfg, err := load(t)
		if err != nil {
			t.Fatalf("%s: load failed: %v", address, err)
		}
		if got := hasWarning(New("v", "c").Warnings(cfg), "config.base_url_loopback"); got != want {
			t.Errorf("%s: warned %v, want %v", address, got, want)
		}
	}
}

func TestConfiguredSMTPMustBeComplete(t *testing.T) {
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_SMTP_HOST", "smtp.example.org")
	t.Setenv("HUBTASK_SMTP_PORT", "70000")

	_, err := load(t)

	assertCode(t, err, "config.smtp_port_invalid")
	assertCode(t, err, "config.smtp_from_missing")
}

func TestWarningsReportWhatTheOperatorIsMissing(t *testing.T) {
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_TENANCY_MODE", "multi")
	t.Setenv("HUBTASK_SMTP_HOST", "smtp.example.org")
	t.Setenv("HUBTASK_SMTP_FROM", "hubtask@example.org")
	t.Setenv("HUBTASK_SMTP_SECURITY", "none")

	cfg, err := load(t)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	warnings := New("v", "c").Warnings(cfg)

	for _, want := range []string{
		"config.base_url_missing",         // links in emails would be wrong
		"config.egress_allowlist_missing", // mandatory in provider operation (T-07)
		"config.smtp_without_tls",
		"config.encryption_keys_missing", // no webhook, target or connector secret can be kept
	} {
		if !hasWarning(warnings, want) {
			t.Errorf("the warning %s is missing from %v", want, warnings)
		}
	}
	if hasWarning(warnings, "config.smtp_missing") {
		t.Error("SMTP is configured, so the warning must not appear")
	}

	// config.backup_not_configured is deliberately not derived from the environment: no
	// environment variable says whether a backup target exists - a target is a row in a tenant's
	// database. The question is answered by the repository's coverage count instead, and the
	// surface that asks it is the health report, served at /api/v1/meta/health as well, to
	// whoever may read that much of it.
	if hasWarning(warnings, "config.backup_not_configured") {
		t.Error("a warning about backup targets is being derived from the environment again")
	}
}

// A warning is machine readable: a code plus parameters, never a sentence (ADR-0011).
func TestWarningsCarryCodesNotProse(t *testing.T) {
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_SMTP_HOST", "smtp.example.org")
	t.Setenv("HUBTASK_SMTP_FROM", "hubtask@example.org")
	t.Setenv("HUBTASK_SMTP_SECURITY", "none")

	cfg, err := load(t)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}

	for _, w := range New("v", "c").Warnings(cfg) {
		if strings.Contains(w.Code, " ") {
			t.Errorf("the warning code reads like prose: %q", w.Code)
		}
		switch w.Severity {
		case "info", "warn", "critical":
		default:
			t.Errorf("severity = %q for %s", w.Severity, w.Code)
		}
		if w.Code == "config.smtp_without_tls" && w.Params["host"] != "smtp.example.org" {
			t.Errorf("the parameters of %s are missing the host: %v", w.Code, w.Params)
		}
	}
}

// Every problem at once, not one per restart: an operator setting up an installation wants the
// whole list.
func TestAllProblemsAreReportedTogether(t *testing.T) {
	isolate(t)
	t.Setenv("HUBTASK_TENANCY_MODE", "somewhat")
	t.Setenv("HUBTASK_LOG_FORMAT", "xml")

	_, err := load(t)

	codes := detailCodes(t, err)
	if len(codes) < 4 {
		t.Errorf("codes = %v, want DSN, key, tenancy and log format at once", codes)
	}
}

// %+v over the config struct is the classic way a secret reaches a log (T-18).
func TestFormattingTheWholeConfigRevealsNoSecret(t *testing.T) {
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_SMTP_HOST", "smtp.example.org")
	t.Setenv("HUBTASK_SMTP_FROM", "hubtask@example.org")
	t.Setenv("HUBTASK_SMTP_PASSWORD", "hunter2")
	t.Setenv("HUBTASK_S3_ACCESS_KEY", "AKIAEXAMPLE")
	t.Setenv("HUBTASK_S3_SECRET_KEY", "s3cr3t")

	cfg, err := load(t)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}

	for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
		rendered := fmt.Sprintf(format, cfg)
		for _, forbidden := range []string{validKey, "hunter2", "AKIAEXAMPLE", "s3cr3t", validDSN} {
			if strings.Contains(rendered, forbidden) {
				t.Errorf("%s reveals %q", format, forbidden)
			}
		}
	}
}

func hasWarning(warnings []env.Warning, code string) bool {
	for _, w := range warnings {
		if w.Code == code {
			return true
		}
	}
	return false
}

// The pool size reaches the driver as an int32, and a value parsed from the environment without an
// upper bound would wrap rather than fail.
func TestAnAbsurdPoolSizeIsRejected(t *testing.T) {
	for _, value := range []string{"2147483648", "99999999999", "1001"} {
		t.Run(value, func(t *testing.T) {
			withRequiredSecrets(t)
			t.Setenv("HUBTASK_DB_MAX_CONNS", value)

			_, err := load(t)

			assertCode(t, err, "config.db_pool_invalid")
		})
	}
}

// A host name is case-insensitive, and an allowlist that misses "API.Example.COM" is one that
// fails open at the worst moment.
func TestTheEgressAllowlistIsNormalised(t *testing.T) {
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_HTTP_ALLOWED_HOSTS", " Hooks.Example.ORG , api.partner.test ,, ")

	cfg, err := load(t)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}

	want := []string{"hooks.example.org", "api.partner.test"}
	if len(cfg.Outbound.AllowedHosts) != len(want) {
		t.Fatalf("allowed hosts = %v, want %v", cfg.Outbound.AllowedHosts, want)
	}
	for i, host := range want {
		if cfg.Outbound.AllowedHosts[i] != host {
			t.Errorf("allowed hosts = %v, want %v", cfg.Outbound.AllowedHosts, want)
			break
		}
	}
}

// Following nothing is the strictest setting, not a mistake.
func TestZeroRedirectsIsAValidSetting(t *testing.T) {
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_HTTP_MAX_REDIRECTS", "0")

	cfg, err := load(t)
	if err != nil {
		t.Fatalf("zero redirects was rejected: %v", err)
	}
	if cfg.Outbound.MaxRedirects != 0 {
		t.Errorf("redirects = %d, want 0", cfg.Outbound.MaxRedirects)
	}
}

// The switch that turns a webhook into a port scanner of the host network says so in
// /meta/health, rather than only in whoever set it remembering that they did.
func TestOpeningPrivateNetworksWarns(t *testing.T) {
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_HTTP_ALLOW_PRIVATE_NETWORKS", "true")

	cfg, err := load(t)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if !cfg.Outbound.AllowPrivateNetworks {
		t.Fatal("the setting did not reach the configuration")
	}
	if !hasWarning(New("v", "c").Warnings(cfg), "config.egress_private_networks_allowed") {
		t.Error("opening private networks produces no warning")
	}
}

// Self-hosting is the one profile where an empty allowlist is the sensible default: a private
// installation calls whatever webhook its owner sets up, and there is no operator to maintain
// a list.
func TestAnEmptyAllowlistOnlyWarnsInProviderOperation(t *testing.T) {
	withRequiredSecrets(t)

	cfg, err := load(t)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if hasWarning(New("v", "c").Warnings(cfg), "config.egress_allowlist_missing") {
		t.Error("self-hosting warned about a missing allowlist")
	}
}

// The browser side stays closed unless somebody opens it (security.md §9).
func TestCrossOriginIsEmptyByDefault(t *testing.T) {
	withRequiredSecrets(t)

	cfg, err := load(t)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if len(cfg.CORS.AllowedOrigins) != 0 {
		t.Errorf("allowed origins = %v by default", cfg.CORS.AllowedOrigins)
	}
}

// A browser compares the Origin header byte for byte. An entry that cannot match one is a
// configuration mistake worth failing on, not one to discover when the frontend stays blocked.
func TestAnOriginWithoutASchemeIsRefused(t *testing.T) {
	cases := map[string]string{
		"a bare host":        "app.example.com",
		"a trailing slash":   "https://app.example.com/",
		"a path":             "https://app.example.com/api",
		"an unknown scheme":  "ftp://app.example.com",
		"the wildcard mixed": "https://app.example.com,*",
	}

	for name, origins := range cases {
		t.Run(name, func(t *testing.T) {
			withRequiredSecrets(t)
			t.Setenv("HUBTASK_CORS_ALLOWED_ORIGINS", origins)

			if _, err := load(t); err == nil {
				t.Fatal("the configuration was accepted")
			} else if !strings.Contains(err.Error(), "config.cors_origin_invalid") {
				t.Errorf("error = %v", err)
			}
		})
	}
}

func TestACompleteOriginIsAccepted(t *testing.T) {
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_CORS_ALLOWED_ORIGINS", "https://app.example.com, http://localhost:5173")

	cfg, err := load(t)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	want := []string{"https://app.example.com", "http://localhost:5173"}
	for i, origin := range want {
		if i >= len(cfg.CORS.AllowedOrigins) || cfg.CORS.AllowedOrigins[i] != origin {
			t.Fatalf("allowed origins = %v, want %v", cfg.CORS.AllowedOrigins, want)
		}
	}
}

// "*" is a legitimate self-hosting choice for a read-only public API, and it is safe only
// because this API never answers with credentials.
func TestTheWildcardIsAcceptedOnItsOwn(t *testing.T) {
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_CORS_ALLOWED_ORIGINS", "*")

	cfg, err := load(t)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if !cfg.CORS.AllowsAnyOrigin() {
		t.Errorf("allowed origins = %v", cfg.CORS.AllowedOrigins)
	}
}

// The keyring. Two variables: one naming the keys in order, one per key holding the
// material - so that no key material appears in the variable an operator pastes into a support
// ticket, and so that every key can be its own mounted secret.

var otherKey = strings.Repeat("other-ke", 4) // 32 characters, the minimum

func TestAnInstallationWithNoKeyringStarts(t *testing.T) {
	withRequiredSecrets(t)

	cfg, err := load(t)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if len(cfg.Encryption.Keys) != 0 || cfg.Encryption.ActiveKeyID() != "" {
		t.Fatalf("an unconfigured installation reports %d keys", len(cfg.Encryption.Keys))
	}
}

// The order is the configuration's statement of which key is current. A second setting for it
// would be a second place for the two to disagree.
func TestTheKeyringKeepsItsOrderAndTheFirstKeyIsCurrent(t *testing.T) {
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_ENCRYPTION_KEYS", "k2026, k2025")
	t.Setenv("HUBTASK_ENCRYPTION_KEY_K2026", validKey)
	t.Setenv("HUBTASK_ENCRYPTION_KEY_K2025", otherKey)

	cfg, err := load(t)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}

	if len(cfg.Encryption.Keys) != 2 {
		t.Fatalf("%d keys", len(cfg.Encryption.Keys))
	}
	if cfg.Encryption.ActiveKeyID() != "k2026" {
		t.Fatalf("the current key is %q", cfg.Encryption.ActiveKeyID())
	}
	if cfg.Encryption.Keys[1].ID != "k2025" {
		t.Fatalf("the predecessor is %q", cfg.Encryption.Keys[1].ID)
	}
	if cfg.Encryption.Keys[0].Material.Reveal() != validKey {
		t.Error("the material did not reach the key it belongs to")
	}
}

func TestEachKeyCanBeItsOwnMountedSecret(t *testing.T) {
	withRequiredSecrets(t)
	dir := t.TempDir()
	file := filepath.Join(dir, "k2026")
	if err := os.WriteFile(file, []byte(validKey+"\n"), 0o600); err != nil {
		t.Fatalf("writing the fixture failed: %v", err)
	}
	t.Setenv("HUBTASK_ENCRYPTION_KEYS", "k2026")
	t.Setenv("HUBTASK_ENCRYPTION_KEY_K2026_FILE", file)

	cfg, err := load(t)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if len(cfg.Encryption.Keys) != 1 || cfg.Encryption.Keys[0].Material.Reveal() != validKey {
		t.Fatal("the key was not read from its file, or the newline stayed")
	}
}

// Every one of these is a process that does not start, which is the right outcome for all of
// them: a keyring that is wrong is discovered now rather than at the first backup.
func TestTheKeyringRefusesWhatItCannotStandBehind(t *testing.T) {
	cases := map[string]struct {
		env  map[string]string
		code string
	}{
		"an identifier with a hyphen": {
			map[string]string{"HUBTASK_ENCRYPTION_KEYS": "key-1"},
			"config.encryption_key_id_invalid",
		},
		"the same identifier twice": {
			map[string]string{
				"HUBTASK_ENCRYPTION_KEYS":  "a,a",
				"HUBTASK_ENCRYPTION_KEY_A": validKey,
			},
			"config.encryption_key_id_duplicate",
		},
		"a key named and not supplied": {
			map[string]string{"HUBTASK_ENCRYPTION_KEYS": "a"},
			"config.encryption_key_missing",
		},
		"material somebody could have typed from memory": {
			map[string]string{
				"HUBTASK_ENCRYPTION_KEYS":  "a",
				"HUBTASK_ENCRYPTION_KEY_A": "too short",
			},
			"config.encryption_key_too_short",
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			withRequiredSecrets(t)
			for variable, value := range c.env {
				t.Setenv(variable, value)
			}

			_, err := load(t)
			if err == nil {
				t.Fatal("the process started anyway")
			}
			if !slices.Contains(detailCodes(t, err), c.code) {
				t.Fatalf("codes %v, want %s", detailCodes(t, err), c.code)
			}
			// The refusal names the variable and never the material.
			if strings.Contains(err.Error(), "too short") && strings.Contains(err.Error(), validKey) {
				t.Fatal("the refusal quoted the material")
			}
		})
	}
}

// HUBTASK_OPERATORS (UC-INS-02 check 4): `workspace:address` everywhere, a bare address in single
// mode only, and a malformed entry stops the start.
func TestTheOperatorsVariableNamesAWorkspaceAndAnAddress(t *testing.T) {
	cases := []struct {
		name    string
		tenancy string
		value   string
		want    []env.OperatorEntry
		refused bool
	}{
		{name: "unset", tenancy: "multi", value: "", want: nil},
		{
			name: "two named entries", tenancy: "multi", value: "acme:ada@acme.example, Demo:bob@x.eu",
			want: []env.OperatorEntry{{Workspace: "acme", Email: "ada@acme.example"}, {Workspace: "demo", Email: "bob@x.eu"}},
		},
		{
			name: "a bare address in single mode", tenancy: "single", value: "jerome@example.eu",
			want: []env.OperatorEntry{{Email: "jerome@example.eu"}},
		},
		{name: "a bare address in multi mode", tenancy: "multi", value: "jerome@example.eu", refused: true},
		{name: "no address", tenancy: "multi", value: "acme:", refused: true},
		{name: "no workspace", tenancy: "multi", value: ":ada@acme.example", refused: true},
		{name: "not an address", tenancy: "single", value: "acme:ada", refused: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withRequiredSecrets(t)
			t.Setenv("HUBTASK_TENANCY_MODE", tc.tenancy)
			t.Setenv("HUBTASK_OPERATORS", tc.value)
			if tc.tenancy == "multi" {
				t.Setenv("HUBTASK_HTTP_ALLOWED_HOSTS", "example.org")
			}
			cfg, err := load(t)
			if tc.refused {
				if !slices.Contains(detailCodes(t, err), "config.operators_invalid") {
					t.Fatalf("%q was accepted: %v", tc.value, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("loading: %v", err)
			}
			if !reflect.DeepEqual(cfg.Operators, tc.want) {
				t.Errorf("operators = %+v, want %+v", cfg.Operators, tc.want)
			}
		})
	}
}

// HUBTASK_UI_FRAME_SOURCES is empty by default and takes complete https origins only: an http
// frame on an https interface would be mixed content, and a wildcard frames the whole web.
func TestTheFrameSourcesAreCompleteHTTPSOriginsOnly(t *testing.T) {
	withRequiredSecrets(t)
	cfg, err := load(t)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if len(cfg.UI.FrameSources) != 0 {
		t.Fatalf("frame sources by default = %v", cfg.UI.FrameSources)
	}

	t.Setenv("HUBTASK_UI_FRAME_SOURCES", "https://dashboards.example.org, https://video.example.org:8443")
	cfg, err = load(t)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if len(cfg.UI.FrameSources) != 2 || cfg.UI.FrameSources[1] != "https://video.example.org:8443" {
		t.Fatalf("frame sources = %v", cfg.UI.FrameSources)
	}

	for _, refused := range []string{"*", "https://*.example.org", "dashboards.example.org",
		"http://dashboards.example.org", "https://dashboards.example.org/path", "https://a.example.org; script-src *"} {
		t.Setenv("HUBTASK_UI_FRAME_SOURCES", refused)
		if _, err := load(t); err == nil || !strings.Contains(err.Error(), "config.frame_source_invalid") {
			t.Errorf("%q answered %v", refused, err)
		}
	}
}

// HUBTASK_UI_FRAME_ANCESTORS is empty by default, takes complete origins, and refuses a wildcard
// or anything that would add a directive.
func TestTheFrameAncestorsAreCompleteOriginsOnly(t *testing.T) {
	withRequiredSecrets(t)
	cfg, err := load(t)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if len(cfg.UI.FrameAncestors) != 0 {
		t.Fatalf("frame ancestors by default = %v", cfg.UI.FrameAncestors)
	}

	t.Setenv("HUBTASK_UI_FRAME_ANCESTORS", "https://portal.example.org, https://chat.example.org:8443")
	cfg, err = load(t)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if len(cfg.UI.FrameAncestors) != 2 || cfg.UI.FrameAncestors[1] != "https://chat.example.org:8443" {
		t.Fatalf("frame ancestors = %v", cfg.UI.FrameAncestors)
	}

	for _, refused := range []string{"*", "https://*.example.org", "portal.example.org",
		"https://portal.example.org/path", "https://a.example.org; script-src *"} {
		t.Setenv("HUBTASK_UI_FRAME_ANCESTORS", refused)
		if _, err := load(t); err == nil || !strings.Contains(err.Error(), "config.frame_ancestor_invalid") {
			t.Errorf("%q answered %v", refused, err)
		}
	}
}

// HUBTASK_TRUSTED_PROXIES: empty by default, a network or an address accepted, anything else a
// startup error rather than a proxy silently not trusted.
func TestTrustedProxiesAreValidated(t *testing.T) {
	withRequiredSecrets(t)
	cfg, err := load(t)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if len(cfg.Request.TrustedProxies) != 0 {
		t.Errorf("trusted proxies by default = %v, want none", cfg.Request.TrustedProxies)
	}

	t.Setenv("HUBTASK_TRUSTED_PROXIES", "10.42.0.0/16, 192.0.2.1, fd00::/8")
	if cfg, err = load(t); err != nil {
		t.Fatalf("load failed: %v", err)
	} else if len(cfg.Request.TrustedProxies) != 3 {
		t.Errorf("trusted proxies = %v", cfg.Request.TrustedProxies)
	}

	t.Setenv("HUBTASK_TRUSTED_PROXIES", "10.42.0.0/16, traefik")
	if _, err := load(t); err == nil || !strings.Contains(err.Error(), "config.trusted_proxy_invalid") {
		t.Errorf("error = %v, want config.trusted_proxy_invalid", err)
	}
}

// The per-workspace walls default by mode (multi-tenancy.md §4): single mode has no request wall
// of its own and a stream cap equal to the process's, so the one company is never refused below
// the process; multi mode keeps a wall per workspace.
func TestTheWorkspaceWallsDefaultByMode(t *testing.T) {
	for _, tc := range []struct {
		mode                          string
		token, tenant, streams, procs int
	}{
		{"single", 6000, 0, 1024, 1024},
		{"multi", 600, 3000, 512, 1024},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			withRequiredSecrets(t)
			t.Setenv("HUBTASK_TENANCY_MODE", tc.mode)
			cfg, err := load(t)
			if err != nil {
				t.Fatal(err)
			}
			got := []int{cfg.RateLimit.TokenPerMinute, cfg.RateLimit.TenantPerMinute,
				cfg.LoadShed.StreamsPerTenant, cfg.LoadShed.StreamsPerProcess}
			want := []int{tc.token, tc.tenant, tc.streams, tc.procs}
			if !slices.Equal(got, want) {
				t.Errorf("token, tenant, streams per tenant, per process = %v, want %v", got, want)
			}
		})
	}
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_STREAM_PER_PROCESS", "2000")
	if cfg, err := load(t); err != nil || cfg.LoadShed.StreamsPerTenant != 2000 {
		t.Errorf("single mode with a larger process cap: per tenant %d, %v", cfg.LoadShed.StreamsPerTenant, err)
	}
}

// A signed-in token takes a page load at once (a third of its minute) while the sign-in keeps the
// shallow burst, in either mode, and a raised burst is never cut by the token's depth.
func TestATokenIsDeeperThanTheSignIn(t *testing.T) {
	for _, tc := range []struct {
		mode         string
		depth, burst int
	}{
		{"single", 2000, 60},
		{"multi", 200, 60},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			withRequiredSecrets(t)
			t.Setenv("HUBTASK_TENANCY_MODE", tc.mode)
			cfg, err := load(t)
			if err != nil {
				t.Fatal(err)
			}
			if got := []int{cfg.RateLimit.TokenDepth(), cfg.RateLimit.Burst}; !slices.Equal(got, []int{tc.depth, tc.burst}) {
				t.Errorf("token depth, burst = %v, want %v", got, []int{tc.depth, tc.burst})
			}
		})
	}
	withRequiredSecrets(t)
	t.Setenv("HUBTASK_TENANCY_MODE", "multi")
	t.Setenv("HUBTASK_RATE_LIMIT_BURST", "600")
	if cfg, err := load(t); err != nil || cfg.RateLimit.TokenDepth() != 600 {
		t.Errorf("a burst of 600: token depth %d, %v", cfg.RateLimit.TokenDepth(), err)
	}
}

// A restore-drill record named where the process cannot read it - a Compose path no volume
// mounts - kept A-20 silent for good; it is said instead (A-14). A missing file in a directory
// that exists is a drill not yet run, the honest absence, and says nothing.
func TestAnUnreadableRestoreDrillRecordIsWarned(t *testing.T) {
	withRequiredSecrets(t)
	dir := t.TempDir()
	cases := map[string]struct {
		path string
		want bool
	}{
		"not set":             {"", false},
		"no drill yet":        {filepath.Join(dir, "last_success_unix"), false},
		"directory unmounted": {filepath.Join(dir, "restore-drill", "last_success_unix"), true},
		"a directory":         {dir, true},
	}
	for name, tc := range cases {
		t.Setenv("HUBTASK_RESTORE_DRILL_RECORD_FILE", tc.path)
		cfg, err := load(t)
		if err != nil {
			t.Fatalf("%s: load failed: %v", name, err)
		}
		if got := hasWarning(New("v", "c").Warnings(cfg), "config.restore_drill_record_unreadable"); got != tc.want {
			t.Errorf("%s: warned %v, want %v", name, got, tc.want)
		}
	}
}

// HUBTASK_HTTP_CA_FILE (security.md §10): a file without one certificate refuses the start, one
// with a certificate is read once into the configuration, and none named adds nothing.
func TestTheOutboundRootsFileIsReadOnceAndRefusedWithoutACertificate(t *testing.T) {
	withRequiredSecrets(t)
	junk := filepath.Join(t.TempDir(), "junk.pem")
	if err := os.WriteFile(junk, []byte("not a certificate"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HUBTASK_HTTP_CA_FILE", junk)
	_, err := load(t)
	assertCode(t, err, "config.http_ca_file_invalid")

	server := httptest.NewTLSServer(http.NotFoundHandler())
	defer server.Close()
	roots := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	good := filepath.Join(t.TempDir(), "roots.pem")
	if err := os.WriteFile(good, roots, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HUBTASK_HTTP_CA_FILE", good)
	cfg, err := load(t)
	if err != nil {
		t.Fatalf("a file of one certificate was refused: %v", err)
	}
	if !bytes.Equal(cfg.Outbound.CARoots, roots) || cfg.Outbound.CAFile != good {
		t.Errorf("the roots were not read: %q from %q", cfg.Outbound.CARoots, cfg.Outbound.CAFile)
	}

	t.Setenv("HUBTASK_HTTP_CA_FILE", "")
	if cfg, err = load(t); err != nil || cfg.Outbound.CARoots != nil {
		t.Errorf("no file named still added roots: %v, %q", err, cfg.Outbound.CARoots)
	}
}
