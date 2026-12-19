#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2026 Jérôme Bastian Winkel
#
# Proves that the gates bite. For every configured rule this script writes a file that breaks
# exactly that rule, runs the gate that is supposed to catch it, and expects a red result.
#
# Why this exists: a rule that is configured but never triggered is indistinguishable from one
# that is silently disabled - a wrong glob pattern in depguard, a linter renamed by an upgrade,
# an exclusion that is too wide. What this script holds is precisely that a deliberate violation
# of every configured rule demonstrably fails the build.
#
# The violating files are written into the work tree (the layer rules are path-dependent, so they
# cannot live in a temporary directory) and are removed again afterwards, including on abort.

set -euo pipefail

cd "$(dirname "$0")/.."

LINT=".tools/golangci-lint"
SCRATCH="gate_selftest"    # a package directory of this name is created and deleted per check
FAILURES=0
CHECKS=0
SKIPPED=0
WALK_PROBE="apps/webapp/e2e/zz_gate_selftest.test.mjs"    # a suite written and deleted per check

cleanup() {
	find . -type d -name "$SCRATCH" -not -path './.git/*' -exec rm -rf {} + 2>/dev/null || true
	rm -f db/queries/zz_gate_selftest.sql locales/zz.json sdk/python/hubtask/zz_gate_selftest.py "$WALK_PROBE"
	if [ -f api/openapi.yaml.selftest-backup ]; then mv api/openapi.yaml.selftest-backup api/openapi.yaml; fi
}
trap cleanup EXIT INT TERM
cleanup

# write <package-dir> <file-name> <content>
write() {
	mkdir -p "$1/$SCRATCH"
	printf '%s\n' "$3" > "$1/$SCRATCH/$2"
}

# expect_lint_failure <name> <package-dir> <expected-linter> <content>
# The violation has to be reported by <expected-linter>: a build that goes red for another
# reason - a compile error, say - proves nothing about the rule under test.
expect_lint_failure() {
	local name="$1" dir="$2" linter="$3" content="$4"
	CHECKS=$((CHECKS + 1))

	write "$dir" "selftest.go" "$content"
	local out
	# --allow-serial-runners: another worktree's run holds a machine-wide lock, and its error would
	# stand in the output where the linter's finding belongs.
	out="$($LINT run --allow-serial-runners "./$dir/$SCRATCH/..." 2>&1 || true)"
	cleanup

	if grep -q "($linter)" <<<"$out"; then
		printf '  ok      %-44s caught by %s\n' "$name" "$linter"
	else
		printf '  FAILED  %-44s not caught by %s\n' "$name" "$linter"
		printf '%s\n' "$out" | sed 's/^/            /'
		FAILURES=$((FAILURES + 1))
	fi
}

# expect_gate_failure <name> <make target> <package-dir> <content>
expect_gate_failure() {
	local name="$1" target="$2" dir="$3" content="$4"
	CHECKS=$((CHECKS + 1))

	write "$dir" "selftest.go" "$content"
	if make --no-print-directory "$target" >/dev/null 2>&1; then
		printf '  FAILED  %-44s make %s stayed green\n' "$name" "$target"
		FAILURES=$((FAILURES + 1))
	else
		printf '  ok      %-44s caught by make %s\n' "$name" "$target"
	fi
	cleanup
}

# architecture_red <name> <check> [<evidence>...]
# Runs only <check> of gate-architecture - a test name, or `actionlint` - and requires each
# <evidence> in its output, and for a test its own `--- FAIL` line: a probe is red through the
# rule it names, not through another rule it also breaks, such as a Go probe's missing licence
# header.
architecture_red() {
	local name="$1" check="$2" out rc=0 evidence missing=""
	shift 2
	if [ "$check" != actionlint ]; then set -- "--- FAIL: $check (" "$@"; fi
	out="$(make --no-print-directory gate-architecture ARCH_RUN="$check" 2>&1)" || rc=$?
	for evidence in "$@"; do
		if ! grep -qF -- "$evidence" <<<"$out"; then missing="$evidence"; fi
	done
	if [ "$rc" -eq 0 ]; then
		printf '  FAILED  %-44s %s stayed green\n' "$name" "$check"
		FAILURES=$((FAILURES + 1))
	elif [ -n "$missing" ]; then
		printf '  FAILED  %-44s red, but without %s\n' "$name" "$missing"
		printf '%s\n' "$out" | sed 's/^/            /'
		FAILURES=$((FAILURES + 1))
	else
		printf '  ok      %-44s caught by %s\n' "$name" "$check"
	fi
}

# expect_architecture_failure <name> <check> <package-dir> <content>
expect_architecture_failure() {
	local name="$1" check="$2" dir="$3" content="$4"
	CHECKS=$((CHECKS + 1))

	write "$dir" "selftest.go" "$content"
	architecture_red "$name" "$check" "$dir/$SCRATCH"
	cleanup
}

# expect_coverage_failure <name> <package-dir> <content>
# The coverage threshold, asked of the target that decides it. The message is read rather than
# only the exit status: `coverage-check` can also fail because the package does not compile, and
# a probe that counts that as a catch would keep reporting green after the threshold stopped
# being applied.
expect_coverage_failure() {
	local name="$1" dir="$2" content="$3"
	CHECKS=$((CHECKS + 1))

	write "$dir" "selftest.go" "$content"
	local out
	out="$(make --no-print-directory coverage-check PKG=./$dir/... MIN=85 2>&1 || true)"
	cleanup

	if grep -q "$dir/$SCRATCH: .*below the .*% threshold" <<<"$out"; then
		printf '  ok      %-44s caught by make coverage-check\n' "$name"
	else
		printf '  FAILED  %-44s make coverage-check did not report it\n' "$name"
		printf '%s\n' "$out" | sed 's/^/            /'
		FAILURES=$((FAILURES + 1))
	fi
}

header() { printf '\n%s\n' "$1"; }

test -x "$LINT" || { echo "$LINT is missing - run 'make tools'"; exit 1; }

header "Layer boundaries (depguard, ADR-0001)"

expect_lint_failure "domain imports infrastructure" core/domain depguard \
'package selftest

import _ "github.com/Jersyfi/hubtask/infrastructure/environment"'

expect_lint_failure "domain imports net/http" core/domain depguard \
'package selftest

import _ "net/http"'

expect_lint_failure "domain imports database/sql" core/domain depguard \
'package selftest

import _ "database/sql"'

expect_lint_failure "domain imports encoding/json" core/domain depguard \
'package selftest

import _ "encoding/json"'

expect_lint_failure "port imports presentation" core/port depguard \
'package selftest

import _ "github.com/Jersyfi/hubtask/presentation/rest"'

expect_lint_failure "core/shared imports infrastructure" core/shared depguard \
'package selftest

import _ "github.com/Jersyfi/hubtask/infrastructure/health"'

expect_lint_failure "application imports infrastructure" core/application depguard \
'package selftest

import _ "github.com/Jersyfi/hubtask/infrastructure/environment"'

expect_lint_failure "application imports net/http" core/application depguard \
'package selftest

import _ "net/http"'

expect_lint_failure "presentation imports infrastructure" presentation depguard \
'package selftest

import _ "github.com/Jersyfi/hubtask/infrastructure/health"'

expect_lint_failure "math/rand anywhere" infrastructure depguard \
'package selftest

import _ "math/rand"'

# T-06 and ADR-0026: the query builder is the one package that assembles SQL, and `fmt` is the
# tool that would put a value into it. The rule is scoped to that package, so the violation has
# to be written there.
expect_lint_failure "fmt in the query builder" infrastructure/postgres/query depguard \
'package selftest

import _ "fmt"'

# Four depguard rules cannot be proven through the linter yet, because the package they forbid
# does not exist: third-party libraries in the core, the database driver outside
# infrastructure/postgres, an adapter importing core/application/service, and the domain
# importing the application layer. golangci-lint reports typecheck for a missing package, which
# would prove nothing about depguard. All four are proven below through the architecture gate,
# which reads the source instead of compiling it.

header "Code rules (golangci-lint)"

expect_lint_failure "unchecked error" infrastructure errcheck \
'package selftest

import "os"

func Selftest() { os.Setenv("HUBTASK_SELFTEST", "1") }'

expect_lint_failure "unchecked type assertion" infrastructure errcheck \
'package selftest

func Selftest(v any) string { return v.(string) }'

expect_lint_failure "wrong Printf verb" infrastructure govet \
'package selftest

import "fmt"

func Selftest() string { return fmt.Sprintf("%d", "not a number") }'

expect_lint_failure "simplifiable code" infrastructure staticcheck \
'package selftest

func Selftest(b bool) bool {
	if b {
		return true
	}
	return false
}'

expect_lint_failure "unused function" infrastructure unused \
'package selftest

func selftestUnused() {}'

expect_lint_failure "ineffectual assignment" infrastructure ineffassign \
'package selftest

func Selftest(in int) int {
	n := in
	n = 2
	n = 3
	return n
}'

expect_lint_failure "HTTP call without a context" infrastructure noctx \
'package selftest

import "net/http"

func Selftest() (*http.Response, error) { return http.Get("http://example.invalid") }'

expect_lint_failure "response body not closed" infrastructure bodyclose \
'package selftest

import (
	"context"
	"net/http"
)

func Selftest(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://example.invalid", nil)
	if err != nil {
		return err
	}
	_, err = http.DefaultClient.Do(req)
	return err
}'

expect_lint_failure "error compared instead of errors.Is" infrastructure errorlint \
'package selftest

import "os"

func Selftest(err error) bool { return err == os.ErrNotExist }'

expect_lint_failure "weak cryptographic primitive" infrastructure gosec \
'package selftest

import "crypto/md5"

func Selftest(b []byte) []byte {
	sum := md5.Sum(b)
	return sum[:]
}'

expect_lint_failure "dot import" infrastructure revive \
'package selftest

import . "strings"

var Selftest = TrimSpace'

expect_lint_failure "misspelling" infrastructure misspell \
'package selftest

// Selftest recieves nothing.
func Selftest() {}'

expect_lint_failure "suppression without a reason" infrastructure nolintlint \
'package selftest

import "os"

func Selftest() { os.Setenv("HUBTASK_SELFTEST", "1") } //nolint:errcheck'

expect_lint_failure "context not passed on" infrastructure contextcheck \
'package selftest

import (
	"context"
	"net/http"
)

func Selftest(ctx context.Context) error {
	_ = ctx
	return inner()
}

func inner() error {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://example.invalid", nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}'

header "Architecture rules (make gate-architecture)"

expect_architecture_failure "bare goroutine" TestNoBareGoroutines \
	core/domain \
'package selftest

func Selftest() { go func() {}() }'

expect_architecture_failure "time.Now in the domain" TestNoDirectTimeSource \
	core/domain \
'package selftest

import "time"

func Selftest() time.Time { return time.Now() }'

expect_architecture_failure "third-party library in the core" TestCoreStaysClean \
	core/port \
'package selftest

import _ "github.com/pressly/goose/v3"'

expect_architecture_failure "technology import in the core" TestCoreStaysTechnologyFree \
	core/domain \
'package selftest

import _ "database/sql"'

expect_architecture_failure "repository method taking a tenant" TestNoRepositoryMethodTakesATenant \
	core/application/repository \
'package selftest

import "context"

type Selftest interface {
	Read(ctx context.Context, tenantID string) error
}'

expect_architecture_failure "adapter calls a use case" TestAdaptersDoNotCallUseCases \
	infrastructure \
'package selftest

import _ "github.com/Jersyfi/hubtask/core/application/service"'

expect_architecture_failure "database driver outside the adapter" TestDriverStaysInThePostgresAdapter \
	core/application \
'package selftest

import _ "github.com/jackc/pgx/v5"'

expect_architecture_failure "domain imports the application layer" TestCoreStaysClean \
	core/domain \
'package selftest

import _ "github.com/Jersyfi/hubtask/core/application/usecase"'

expect_architecture_failure "outbound call without the guard" TestOutboundHTTPGoesThroughTheGuardedClient \
	infrastructure \
'package selftest

import "net/http"

func Selftest() *http.Client { return http.DefaultClient }'

expect_architecture_failure "a second HTTP client" TestOutboundHTTPGoesThroughTheGuardedClient \
	infrastructure \
'package selftest

import "net/http"

func Selftest() *http.Client { return &http.Client{} }'

expect_architecture_failure "the plural rules imported outside the i18n adapter" TestTheTextLibrariesAreBehindTheirAdapters \
	infrastructure \
'package selftest

import "golang.org/x/text/feature/plural"

func Selftest() *plural.Rules { return plural.Cardinal }'

expect_architecture_failure "a permission question that does not name its entry" TestEveryItemWriteNamesItsSubject \
	core/application \
'package selftest

import "github.com/Jersyfi/hubtask/core/application/service/access"

const itemTarget = "item"

func Selftest() access.Request { return access.Request{TargetType: itemTarget} }'

expect_architecture_failure "a text constructor built without its normaliser" TestEveryTextNormalizerIsHandedIn \
	core/application/service/work \
'package work

import domain "github.com/Jersyfi/hubtask/core/domain/model/work"

func selftest() (domain.Label, error) {
	return domain.NewLabel(domain.NewLabelInput{Name: "Selftest", ColorToken: "accent.red"})
}'

expect_architecture_failure "the per-entry matrix read in an adapter" TestTheNarrowingIsNotDecidedOutsideTheApplicationLayer \
	infrastructure \
'package selftest

import "github.com/Jersyfi/hubtask/core/domain/service"

func Selftest() service.ItemAccess {
	return service.ItemAccessOf("GUEST", service.ItemChange)
}'

header "Formatting and generation (make gate-quick)"

expect_gate_failure "unformatted source" gate-quick infrastructure \
'package selftest
func  Selftest ()  {}'

expect_gate_failure "import order" gate-quick infrastructure \
'package selftest

import (
	"github.com/Jersyfi/hubtask/core/shared/secret"
	"strings"
)

var _ = strings.TrimSpace
var _ = secret.New'

header "Coverage threshold (make gate-unit)"

# Two halves, because the rule and its wiring fail in different ways and neither proves the other.
#
# The rule is `coverage-check`, and it is asked directly. Asking `make gate-unit` instead would run
# the whole test suite with the race detector to reach a threshold that `coverage-check` decides in
# seconds. It would also be the weaker evidence: any red result would count as a catch, including a
# compile error that never reached the threshold at all. The output is read, so the probe passes
# for the reason it names.
#
# The wiring is that `gate-unit` calls it. `make -n` prints the recipe without running it, which
# is what turns "the threshold bites" and "the gate applies it" into two statements instead of
# one assumption.
expect_coverage_failure "domain package without tests" core/domain \
'package selftest

// Selftest is exported, uncovered, and therefore below the threshold.
func Selftest(n int) int {
	if n > 0 {
		return n
	}
	return -n
}'

CHECKS=$((CHECKS + 1))
# Into a variable rather than through a pipe into `grep -q`: grep leaves as soon as it matches,
# make dies of the closed pipe, and `set -o pipefail` above turns the successful match into a
# failed pipeline - a probe that reports red exactly when the thing it looks for is there.
unit_recipe="$(make --no-print-directory -n gate-unit 2>/dev/null || true)"
if grep -q 'coverage-check PKG=./core/domain/\.\.\. MIN=85' <<<"$unit_recipe"; then
	printf '  ok      %-44s make gate-unit applies it\n' "the unit gate asks for the threshold"
else
	printf '  FAILED  %-44s make gate-unit no longer calls coverage-check\n' "the unit gate asks for the threshold"
	FAILURES=$((FAILURES + 1))
fi

# A query that orders by a name and does not say which collation (i18n-l10n.md §5). The gate globs
# db/queries/*.sql, so the violation is a file there rather than a Go package.
expect_query_failure() {
	local name="$1" content="$2" file="db/queries/zz_gate_selftest.sql"
	CHECKS=$((CHECKS + 1))
	printf '%s\n' "$content" > "$file"
	architecture_red "$name" TestEveryNameOrderingNamesItsCollation
	rm -f "$file"
}

expect_query_failure "a name ordered without its collation" \
'-- name: SelftestLabels :many
SELECT id, name FROM label ORDER BY name, id;'

# A translation the gate must refuse: a key the source does not have, a placeholder that
# does not match the source's, a message outside the ICU subset, a key written twice. Each is a
# catalogue file under locales/, which is what the gate reads - a Go package would prove nothing.
# A catalogue that does not load also fails TestTheCataloguesKeptWholeLackNoKey; the probes ask the
# test that holds a translation to its source.
expect_catalogue_failure() {
	local name="$1" content="$2" file="locales/zz.json"
	CHECKS=$((CHECKS + 1))
	printf '%s\n' "$content" > "$file"
	architecture_red "$name" TestEveryTranslationIsHeldToTheSource
	rm -f "$file"
}

expect_catalogue_failure "a translation of a key the source does not have" \
'{"errors.invented_by_the_translator": "Nichts"}'

expect_catalogue_failure "a translation whose placeholder differs from the source" \
'{"errors.internal": "Auf unserer Seite ist etwas schiefgegangen. Referenz: {reference}"}'

expect_catalogue_failure "a translation outside the ICU subset" \
'{"errors.forbidden": "Dazu fehlt dir die Berechtigung seit {at, date, short}."}'

expect_catalogue_failure "a translation with a key written twice" \
'{"errors.forbidden": "Nein", "errors.forbidden": "Doch"}'

header "Licence headers (make gate-architecture)"

expect_architecture_failure "a source file without its licence header" TestEverySourceFileCarriesItsLicence \
	core/domain \
'package selftest

// Selftest is a file nobody gave a licence.
func Selftest() {}'

header "Documentation (make gate-docs)"

# The documentation gate does not take a Go package, so it gets a probe of its own: a document
# that points at a file that is not there, at a heading that does not exist, and at an ADR nobody
# ever wrote. All three are mistakes that have been made in this repository already.
expect_docs_failure() {
	local name="$1" content="$2"
	CHECKS=$((CHECKS + 1))

	local probe="docs/gate_selftest_probe.md"
	printf '%s\n' "$content" > "$probe"
	if make --no-print-directory gate-docs >/dev/null 2>&1; then
		printf '  FAILED  %-44s make gate-docs stayed green\n' "$name"
		FAILURES=$((FAILURES + 1))
	else
		printf '  ok      %-44s caught by make gate-docs\n' "$name"
	fi
	rm -f "$probe"
}

expect_docs_failure "a link to a file that is not there" \
'# Probe

[nowhere](./nowhere-at-all.md)'

expect_docs_failure "a link to a heading that is not there" \
'# Probe

[a section that moved](./architecture/arc42.md#a-heading-nobody-wrote)'

# The number is split in two quotes: written whole, it would be a citation in this script, which
# the gate reads too.
expect_docs_failure "a citation of an ADR nobody wrote" \
'# Probe

The reasoning is in ADR-''0999.'

header "The chart (make gate-chart)"

# The image policy verifies against an identity, and a policy without one verifies against nobody
# (deployment.md §3.2). The probes edit the chart's own defaults - the subjects in values.yaml, the failure
# policy in the template - and expect the chart check to refuse the render.
expect_chart_failure() {
	local name="$1" file="$2" from="$3" to="$4"
	CHECKS=$((CHECKS + 1))

	cp "$file" "$TMP_PROBE"
	sed -i.bak "s#$from#$to#" "$file" && rm -f "$file.bak"
	if make --no-print-directory gate-chart >/dev/null 2>&1; then
		printf '  FAILED  %-44s make gate-chart stayed green\n' "$name"
		FAILURES=$((FAILURES + 1))
	else
		printf '  ok      %-44s caught by make gate-chart\n' "$name"
	fi
	cp "$TMP_PROBE" "$file"
}

TMP_PROBE="$(mktemp)"
trap 'cleanup; rm -f "$TMP_PROBE"' EXIT
if [ -x .tools/helm ]; then
	expect_chart_failure "an image policy without a subject" k8s/values.yaml \
		'    - https://github.com/Jersyfi/hubtask/.github/workflows/release.yml@refs/tags/v\*' \
		'    - ""'
	expect_chart_failure "an image policy that lets a pod through" k8s/templates/imagepolicy.yaml \
		'  failurePolicy: Fail' \
		'  failurePolicy: Ignore'
else
	printf '  skipped %-44s helm is not installed\n' "the chart's probes"
fi

header "Prompts and the code that reads them (make gate-architecture)"

# What a prompt asks a provider for and what the code keeps are a markdown file and a Go map, and
# without a gate reading both, a prompt can ask for a key the allow list drops, so that every
# suggestion pays for an answer nobody reads. The probe
# is a prompt file, so it gets one of its own - the prompts are embedded from one directory and a
# subdirectory would not be read at all.
expect_prompt_failure() {
	local name="$1" content="$2"
	CHECKS=$((CHECKS + 1))

	local probe="infrastructure/ai/prompts/gate-selftest-probe.v1.md"
	printf '%s\n' "$content" > "$probe"
	architecture_red "$name" TestEveryPromptAsksForExactlyWhatTheCodeKeeps
	rm -f "$probe"
}

expect_prompt_failure "a prompt no allow list names" \
'Describe what follows.

```
{"title": "…", "subtasks": ["…"]}
```'

# The second half of the same rule: a key an allow list keeps that the use case applying the
# proposal cannot take is dropped by the narrowing, silently, and the provider was paid for it. The
# prompt's gate cannot see that - it compares the prompt with the allow list, and those two agree
# the whole time.
#
# The probe bites the *descriptor* rather than the allow list, and it has to: editing the allow list
# would put the prompt and the code out of step, the prompt's gate would go red first, and
# gate-architecture would be red for the old reason while the new check went unexercised. Editing a
# Go file back afterwards is the event schema probes' pattern.
expect_descriptor_failure() {
	local name="$1" file="$2" from="$3" to="$4"
	CHECKS=$((CHECKS + 1))

	local original
	original="$(cat "$file")"
	if ! perl -0pi -e "s/\Q$from\E/$to/" "$file"; then
		printf '  FAILED  %-44s the probe could not be applied\n' "$name"
		FAILURES=$((FAILURES + 1))
		printf '%s\n' "$original" > "$file"
		return
	fi
	architecture_red "$name" TestEveryKeyASuggestionKeepsIsOneTheAcceptanceCanApply
	# With the newline `$(cat)` stripped put back, or the probe leaves a diff of its own behind -
	# which is a gate that edits the tree and does not put it back, and the next commit carries it.
	printf '%s\n' "$original" > "$file"
}

# `notes` is a key `suggest-item-fields` keeps and `UpdateWorkItem` declares. Take the input away
# and the proposal still carries the key, the narrowing drops it before the write, and a provider
# has been paid for a paragraph nobody reads.
expect_descriptor_failure "an answer key the applier cannot take" \
	"core/application/service/work/UpdateWorkItem.go" \
	'Name: "notes", Kind: usecase.KindString,' \
	'Name: "notes_probe", Kind: usecase.KindString,'

header "Event schemas (make gate-contract)"

# The schemas under api/events/ are the contract a subscriber outside this repository writes
# against, and the conformance test is what keeps them from drifting from the code that produces
# the events. A schema that has drifted is exactly as bad as one that was never written, and both
# are invisible until somebody's integration breaks - so the gate has to catch a wrong field, not
# only a missing file.
#
# The probe edits a real schema and puts it back afterwards, because a schema nobody emits an
# event for would be caught by the orphan check rather than by the conformance check, and it is
# the conformance check under test.
expect_event_schema_failure() {
	local name="$1" schema="$2" edit="$3"
	CHECKS=$((CHECKS + 1))

	local original
	original="$(cat "$schema")"
	printf '%s\n' "$edit" > "$schema"
	if make --no-print-directory gate-contract >/dev/null 2>&1; then
		printf '  FAILED  %-44s make gate-contract stayed green\n' "$name"
		FAILURES=$((FAILURES + 1))
	else
		printf '  ok      %-44s caught by make gate-contract\n' "$name"
	fi
	printf '%s\n' "$original" > "$schema"
}

CONTAINER_SCHEMA="api/events/de.hubtask.work.container.created.v1.json"

if ! command -v jq >/dev/null 2>&1; then
	# Skipped rather than silently passed, on the same reasoning as the database probes below: a
	# check that quietly did nothing is worse than one that says it did not run.
	printf '  skipped %-44s jq is not installed\n' "the event schema probes"
	SKIPPED=$((SKIPPED + 3))
else

# The payload sits under `data`, so that is where a probe has to bite: a schema that described the
# envelope correctly and the payload wrongly would be exactly the drift nobody notices.

# A payload field the event does not carry, declared required. This is the drift that actually
# happens: a field is renamed in the code and the schema keeps the old name.
expect_event_schema_failure "a required payload field the event does not carry" "$CONTAINER_SCHEMA" \
"$(jq '.properties.data.required += ["a_field_that_was_renamed"]
      | .properties.data.properties.a_field_that_was_renamed = {"type": "string"}' "$CONTAINER_SCHEMA")"

# And the other direction: a field the event does carry, declared as the wrong type.
expect_event_schema_failure "a payload field declared as the wrong type" "$CONTAINER_SCHEMA" \
"$(jq '.properties.data.properties.name.type = "integer"' "$CONTAINER_SCHEMA")"

# The envelope half, which is what a broker routes on: an extension attribute the mapping stopped
# emitting has to be as loud as a payload field that changed.
expect_event_schema_failure "an extension attribute that is no longer emitted" "$CONTAINER_SCHEMA" \
"$(jq '.required += ["anextensionnobodyemits"]
      | .properties.anextensionnobodyemits = {"type": "string"}' "$CONTAINER_SCHEMA")"
fi

header "Milestones and use cases (make gate-docs)"

# A milestone delivers what its Delivers line names, and a task grows only inside it; a built use
# case has nothing left in Today. Both are shown to bite on the real files.
# A use case no milestone delivers, and a milestone with a Delivers line: the probe's task asks the
# milestone for a check it does not deliver. Neither is named, so the probe does not rot - and the
# archived milestones count, because gate-docs reads them too and between two cuts no milestone runs.
MILESTONES=$(ls docs/backlog/milestone-*.md docs/archive/backlog/milestone-*.md 2>/dev/null || true)
DELIVERS=$(for f in $MILESTONES; do grep -h '^\*\*Delivers:\*\*' "$f" || true; done)
PROBE_UC=""
for f in docs/usecases/*/UC-*.md; do
	id=$(basename "$f" | cut -d- -f1-3)
	if ! printf '%s\n' "$DELIVERS" | grep -q "$id ("; then
		PROBE_UC=$id
		break
	fi
done
# Loops rather than `grep | head`: under pipefail, head closing the pipe kills grep with SIGPIPE.
MILESTONE=""
for f in $MILESTONES; do
	if grep -q '^\*\*Delivers:\*\*' "$f"; then
		MILESTONE=$f
		break
	fi
done
CHECKS=$((CHECKS + 1))
cp "$MILESTONE" "$MILESTONE.selftest-backup"
printf '\n## ZZ-99 — A probe task\n\n**Use cases:** %s (1)\n' "$PROBE_UC" >>"$MILESTONE"
if [ -z "$PROBE_UC" ] || [ -z "$MILESTONE" ]; then
	printf '  FAILED  %-44s the probe found no use case outside every Delivers\n' "a task carrying a check outside Delivers"
	FAILURES=$((FAILURES + 1))
elif make --no-print-directory gate-docs >/dev/null 2>&1; then
	printf '  FAILED  %-44s make gate-docs stayed green\n' "a task carrying a check outside Delivers"
	FAILURES=$((FAILURES + 1))
else
	printf '  ok      %-44s caught by make gate-docs\n' "a task carrying a check outside Delivers"
fi
mv "$MILESTONE.selftest-backup" "$MILESTONE"

CHECKS=$((CHECKS + 1))
BUILT=""
for f in docs/usecases/*/UC-*.md; do
	if grep -q '^state: built' "$f"; then
		BUILT=$f
		break
	fi
done
cp "$BUILT" "$BUILT.selftest-backup"
printf '\n## Today\n\n* Check 1: not met — a probe\n' >>"$BUILT"
if make --no-print-directory gate-docs >/dev/null 2>&1; then
	printf '  FAILED  %-44s make gate-docs stayed green\n' "a built use case with a Today line"
	FAILURES=$((FAILURES + 1))
else
	printf '  ok      %-44s caught by make gate-docs\n' "a built use case with a Today line"
fi
mv "$BUILT.selftest-backup" "$BUILT"

header "Observability artefacts (make gate-observability)"

# An alert without a runbook is the one mistake §11 names explicitly, so it is the one the gate
# has to be shown catching. The probe adds a sixth alert pointing at a runbook nobody wrote.
CHECKS=$((CHECKS + 1))
RULES="deploy/observability/alerts/prometheus-rules.yaml"
cp "$RULES" "$RULES.selftest-backup"
cat >> "$RULES" <<'PROBE'

      - alert: HubtaskSelftestProbe
        expr: vector(1)
        labels:
          severity: ticket
          alert_id: A-99
        annotations:
          summary: "A probe that ships without a runbook"
          runbook: RB-A99-nobody-wrote-this.md
PROBE
if make --no-print-directory gate-observability >/dev/null 2>&1; then
	printf '  FAILED  %-44s make gate-observability stayed green
' "an alert without a runbook"
	FAILURES=$((FAILURES + 1))
else
	printf '  ok      %-44s caught by make gate-observability
' "an alert without a runbook"
fi
mv "$RULES.selftest-backup" "$RULES"

header "Support matrix (make gate-docs)"

# The matrix is only worth anything if it cannot drift. Both directions are shown to bite: a row
# claiming a job nobody wrote, and a matrix job no row claims.
# The probe has to go into the matrix itself: the gate reads that one document, and a row in any
# other file is correctly none of its business.
CHECKS=$((CHECKS + 1))
MATRIX="docs/architecture/support-matrix.md"
cp "$MATRIX" "$MATRIX.selftest-backup"
printf '\n| Probe | `supported` | `nightly.yml:matrix-nobody-wrote-this` |\n' >> "$MATRIX"
if make --no-print-directory gate-docs >/dev/null 2>&1; then
	printf '  FAILED  %-44s make gate-docs stayed green\n' "a matrix row claiming a job nobody wrote"
	FAILURES=$((FAILURES + 1))
else
	printf '  ok      %-44s caught by make gate-docs\n' "a matrix row claiming a job nobody wrote"
fi
mv "$MATRIX.selftest-backup" "$MATRIX"

CHECKS=$((CHECKS + 1))
WORKFLOW=".github/workflows/gate-selftest-probe.yml"
cat > "$WORKFLOW" <<'PROBE'
name: Selftest probe
on: workflow_dispatch
jobs:
  matrix-unclaimed:
    runs-on: ubuntu-latest
    steps:
      - run: echo "a matrix job no row in the support matrix claims"
PROBE
if make --no-print-directory gate-docs >/dev/null 2>&1; then
	printf '  FAILED  %-44s make gate-docs stayed green\n' "a matrix job without a row"
	FAILURES=$((FAILURES + 1))
else
	printf '  ok      %-44s caught by make gate-docs\n' "a matrix job without a row"
fi
rm -f "$WORKFLOW"

# And the third direction: a matrix job with a row, run by nobody's `needs`. That one is not a
# documentation defect at all - the row and the job agree - it is a job whose failure reaches no
# issue, which is the shape `matrix-hubctl` was in. The probe therefore has to supply both halves,
# or the gate would go red for the direction above instead and prove nothing.
CHECKS=$((CHECKS + 1))
cp "$MATRIX" "$MATRIX.selftest-backup"
printf '\n| Probe | `supported` | `gate-selftest-probe.yml:matrix-unwatched` |\n' >> "$MATRIX"
cat > "$WORKFLOW" <<'PROBE'
name: Selftest probe
on: workflow_dispatch
jobs:
  matrix-unwatched:
    runs-on: ubuntu-latest
    steps:
      - run: echo "a matrix job no reporting job waits on"
  report:
    runs-on: ubuntu-latest
    steps:
      - run: echo "and the reporting job that does not wait on it"
PROBE
if make --no-print-directory gate-docs >/dev/null 2>&1; then
	printf '  FAILED  %-44s make gate-docs stayed green\n' "a matrix job nothing waits on"
	FAILURES=$((FAILURES + 1))
else
	printf '  ok      %-44s caught by make gate-docs\n' "a matrix job nothing waits on"
fi
rm -f "$WORKFLOW"
mv "$MATRIX.selftest-backup" "$MATRIX"

header "Section citations in ADRs (make gate-docs)"

# An accepted ADR is not edited, so a section it cites that does not exist is answered by a row of
# the errata table in docs/adr/README.md. Without the row, the citation it covers has to go red.
CHECKS=$((CHECKS + 1))
ADR_INDEX="docs/adr/README.md"
cp "$ADR_INDEX" "$ADR_INDEX.selftest-backup"
sed -i.tmp '/^| ADR-0025 | versioning-release.md §[8] |/d' "$ADR_INDEX" && rm -f "$ADR_INDEX.tmp"
if cmp -s "$ADR_INDEX" "$ADR_INDEX.selftest-backup"; then
	printf '  FAILED  %-44s the probe changed nothing - its sed programme is stale\n' "an ADR citing a section that is gone"
	FAILURES=$((FAILURES + 1))
elif make --no-print-directory gate-docs >/dev/null 2>&1; then
	printf '  FAILED  %-44s make gate-docs stayed green\n' "an ADR citing a section that is gone"
	FAILURES=$((FAILURES + 1))
else
	printf '  ok      %-44s caught by make gate-docs\n' "an ADR citing a section that is gone"
fi
mv "$ADR_INDEX.selftest-backup" "$ADR_INDEX"

header "The Go version (make gate-docs)"

# The Go version stands in seventeen places across eight files, and nothing kept them in step. A
# Dependabot pull request bumping only the base image would leave the released binary
# built by a compiler no gate had ever run - which is the probe: move the image and nothing else.
CHECKS=$((CHECKS + 1))
DOCKERFILE="deploy/docker/Dockerfile"
cp "$DOCKERFILE" "$DOCKERFILE.selftest-backup"
sed -i.tmp 's/^FROM golang:[0-9]*\.[0-9]*-alpine/FROM golang:1.99-alpine/' "$DOCKERFILE" && rm -f "$DOCKERFILE.tmp"
if make --no-print-directory gate-docs >/dev/null 2>&1; then
	printf '  FAILED  %-44s make gate-docs stayed green\n' "a base image ahead of go.mod"
	FAILURES=$((FAILURES + 1))
else
	printf '  ok      %-44s caught by make gate-docs\n' "a base image ahead of go.mod"
fi
mv "$DOCKERFILE.selftest-backup" "$DOCKERFILE"

# The other direction: a statement reworded past the pattern would make the check silently stop
# covering it, which is the failure mode a "does everything agree" check is prone to.
CHECKS=$((CHECKS + 1))
MATRIX_DOC="docs/architecture/support-matrix.md"
cp "$MATRIX_DOC" "$MATRIX_DOC.selftest-backup"
sed -i.tmp 's/| Go (building from source) |/| Go (from source) |/' "$MATRIX_DOC" && rm -f "$MATRIX_DOC.tmp"
if make --no-print-directory gate-docs >/dev/null 2>&1; then
	printf '  FAILED  %-44s make gate-docs stayed green\n' "a version statement reworded away"
	FAILURES=$((FAILURES + 1))
else
	printf '  ok      %-44s caught by make gate-docs\n' "a version statement reworded away"
fi
mv "$MATRIX_DOC.selftest-backup" "$MATRIX_DOC"

header "Workflow syntax (make gate-architecture)"

# A `${{ }}` expression is only parsed when GitHub runs it, and an invalid one fails the whole run
# before a single job starts - with an empty job list to look at. That is how `join(needs.*.result,
# " ")` got pushed: double quotes are not string delimiters in an expression, and nothing local
# said so. The probe is that exact mistake.
CHECKS=$((CHECKS + 1))
PROBE_WORKFLOW=".github/workflows/gate-selftest-expression.yml"
cat > "$PROBE_WORKFLOW" <<'PROBE'
name: Selftest probe
on: workflow_dispatch
jobs:
  bad-expression:
    runs-on: ubuntu-latest
    steps:
      - run: echo "${{ join(github.event.commits.*.id, ", ") }}"
PROBE
architecture_red "an invalid workflow expression" actionlint "$PROBE_WORKFLOW:7:" "[expression]"
rm -f "$PROBE_WORKFLOW"

# Every probe above asks for one check through ARCH_RUN, so none of them shows that the gate as
# `make verify` and CI run it still holds every test and actionlint. The recipe is read instead.
CHECKS=$((CHECKS + 1))
# ARCH_RUN in the environment is set on purpose: only the command line may narrow the gate.
architecture_recipe="$(ARCH_RUN=TestNoBareGoroutines make --no-print-directory -n gate-architecture 2>/dev/null || true)"
if grep -q 'go test ' <<<"$architecture_recipe" && ! grep -q -- '-run' <<<"$architecture_recipe" \
	&& grep -q '^\.tools/actionlint$' <<<"$architecture_recipe"; then
	printf '  ok      %-44s make gate-architecture runs both\n' "the whole gate runs every test and actionlint"
else
	printf '  FAILED  %-44s make gate-architecture narrowed without ARCH_RUN\n' "the whole gate runs every test and actionlint"
	printf '%s\n' "$architecture_recipe" | sed 's/^/            /'
	FAILURES=$((FAILURES + 1))
fi

header "Drafts run nothing (make gate-architecture)"

# ADR-0079 rests on two lines of ci.yml, and both fail quietly: a root job without the draft
# condition runs on every push to a draft again, and `ci-required` under its plain name puts a green
# `CI required` on a draft's commit that no gate earned. Each probe takes one of them away;
# the workflow is put back whatever happens.
expect_architecture_failure_after() {
	local name="$1" check="$2" file="$3" programme="$4"
	CHECKS=$((CHECKS + 1))

	cp "$file" "$file.selftest-backup"
	sed -i.tmp "$programme" "$file" && rm -f "$file.tmp"
	if cmp -s "$file" "$file.selftest-backup"; then
		printf '  FAILED  %-44s the probe changed nothing - its sed programme is stale\n' "$name"
		FAILURES=$((FAILURES + 1))
	else
		architecture_red "$name" "$check"
	fi
	mv "$file.selftest-backup" "$file"
}

expect_architecture_failure_after "a root job that runs on a draft" \
	TestADraftRunsNothing .github/workflows/ci.yml "/^    name: What changed$/{n;/draft/d;}"
expect_architecture_failure_after "CI required on a draft's commit" \
	TestADraftNeverCarriesCIRequired .github/workflows/ci.yml "s/^    name: .*'CI not run (draft)'.*$/    name: CI required/"
# A manual run checks a branch while its pull request stays a draft (ci-cd.md §3.4): without the
# trigger a checkpoint has no run, under the plain name its green is the draft's `CI required`, and
# a job that reads the ref runs something else on a branch than on main.
expect_architecture_failure_after "CI without the manual trigger" \
	TestAManualRunChecksABranchAndADraftsPushStillStartsNothing .github/workflows/ci.yml "/^  workflow_dispatch:$/d"
expect_architecture_failure_after "CI required on a manual run's commit" \
	TestADraftNeverCarriesCIRequired .github/workflows/ci.yml "s/ || github.event_name == 'workflow_dispatch' && 'CI by hand'//"
expect_architecture_failure_after "a job that asks for the branch" \
	TestAManualRunChecksABranchAndADraftsPushStillStartsNothing .github/workflows/ci.yml "s/^    name: Migration and ADR numbers$/    name: \${{ startsWith(github.ref, 'refs\/heads\/main') \&\& 'Numbers' || 'Numbers of a branch' }}/"
# And the hook that keeps a session from skipping the local check: a guard that never refuses.
expect_architecture_failure_after "a pull request hook that refuses nothing" \
	TestTheGuardRefusesWhatADraftMayNotSkip scripts/hooks/pr-transition-guard.sh 's/^	exit 2$/	exit 0/'

header "Action pins (make gate-architecture)"

# The nightly script asks GitHub whether each pin resolves; this rule is the other half, and it is
# the half #16 walked through: two `uses:` of one repository at different versions, every pin
# resolving and every comment correct. A second pin of an action already used elsewhere is the
# whole probe.
CHECKS=$((CHECKS + 1))
PIN_PROBE=".github/workflows/gate-selftest-pin-probe.yml"
cat > "$PIN_PROBE" <<'PROBE'
name: Selftest probe
on: workflow_dispatch
jobs:
  probe:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@1111111111111111111111111111111111111111 # v4.2.2
PROBE
architecture_red "one repository pinned to two commits" TestActionsOfOneRepositoryAgreeOnTheirVersion
rm -f "$PIN_PROBE"

header "Data protection (make gate-privacy)"

# PG-1 to PG-8 are the gates data-protection.md §10 and ADR-0018 assert. What has to be shown here
# is not that they are clever - it is that each one goes red. Three take a probe package the way
# the layer rules do; the rest
# need a line of the real source moved, and are restored afterwards.

expect_gate_failure "an audit change without a classification" gate-privacy core/domain \
'package selftest

import "github.com/Jersyfi/hubtask/core/port/audit"

var probe = audit.Change{Field: "title", To: "the new title"}'

expect_gate_failure "a title in a log line" gate-privacy infrastructure \
'package selftest

import "log/slog"

func probe(logger *slog.Logger, title string) {
	logger.Info("saved", slog.String("title", title))
}'

expect_gate_failure "an address written into the source" gate-privacy infrastructure \
'package selftest

const collector = "https://collector.example.net/ingest"'

# PG-3, PG-5 and PG-8 read declarations of the real packages rather than a file the probe writes,
# so each is shown a real declaration changed. The first can be done additively - the map is a
# package-level variable, and an `init` in the same package is enough to make a decision about a
# table no archive carries.
CHECKS=$((CHECKS + 1))
EXPORT_PROBE="core/application/service/privacy/zz_gate_selftest_probe.go"
cat > "$EXPORT_PROBE" <<'PROBE'
package privacy

func init() { subjectColumns["nowhere_at_all"] = []string{"account_id"} }
PROBE
if make --no-print-directory gate-privacy >/dev/null 2>&1; then
	printf '  FAILED  %-44s make gate-privacy stayed green\n' "an export decision about no table"
	FAILURES=$((FAILURES + 1))
else
	printf '  ok      %-44s caught by make gate-privacy\n' "an export decision about no table"
fi
rm -f "$EXPORT_PROBE"

# expect_privacy_failure_after <name> <file> <sed programme>
# The file is put back whatever happens - a probe that left the retention floor at zero would be
# worse than no probe at all.
expect_privacy_failure_after() {
	local name="$1" file="$2" programme="$3"
	CHECKS=$((CHECKS + 1))

	cp "$file" "$file.selftest-backup"
	sed -i.tmp "$programme" "$file" && rm -f "$file.tmp"
	if make --no-print-directory gate-privacy >/dev/null 2>&1; then
		printf '  FAILED  %-44s make gate-privacy stayed green\n' "$name"
		FAILURES=$((FAILURES + 1))
	else
		printf '  ok      %-44s caught by make gate-privacy\n' "$name"
	fi
	mv "$file.selftest-backup" "$file"
}

expect_privacy_failure_after "a retention kind without a lower bound" \
	core/domain/model/lifecycle/Catalogue.go '/KindTrash/ s/MinDays: [0-9]*/MinDays: 0/'

# PG-8 checks the AI provider surface, so what has to go red is the refusal itself. Two probes,
# because the gate asserts two
# different things about the same rule.
#
# The first removes the refusal from the application layer - a third-country provider configured
# with no confirmation from anybody, which is exactly what ADR-0018 decision 7 forbids.
expect_privacy_failure_after "a third-country transfer nobody confirmed" \
	core/application/service/integration/AiProviderConfig.go \
	's/configured.Jurisdiction.NeedsThirdCountryConfirmation() \&\& !w.ThirdCountryConfirmed/false/'

# The second takes the confirmation out of the environment, which is where data-protection.md §6
# promises operators it lives. A refusal that could only be switched on per workspace would put the
# decision with somebody who does not sign for the transfer.
expect_privacy_failure_after "the operator's confirmation leaving the environment" \
	infrastructure/environment/EnvConfig.go 's/HUBTASK_AI_ALLOW_THIRD_COUNTRY_TRANSFER/HUBTASK_AI_SOMETHING_ELSE/'

header "Data protection with a database (make gate-privacy-full)"

# PG-2 and PG-7 need PostgreSQL, and this script runs where there may be none - so they are skipped
# rather than silently passed, and the nightly runs this script on the machine that has one.
if ! docker info >/dev/null 2>&1 && ! podman info >/dev/null 2>&1; then
	printf '  skipped %-44s no container runtime\n' "PG-2 and PG-7"
	SKIPPED=$((SKIPPED + 2))
else
	# expect_full_privacy_failure <name> <file>: the file is already broken; run the gate, expect
	# red, and put the file back.
	expect_full_privacy_failure() {
		local name="$1" file="$2"
		CHECKS=$((CHECKS + 1))

		if make --no-print-directory gate-privacy-full >/dev/null 2>&1; then
			printf '  FAILED  %-44s make gate-privacy-full stayed green\n' "$name"
			FAILURES=$((FAILURES + 1))
		else
			printf '  ok      %-44s caught by make gate-privacy-full\n' "$name"
		fi
		mv "$file.selftest-backup" "$file"
	}

	# PG-7: a table that holds personal content and no longer has a catalogue entry. The comments
	# row is taken out - one line, one table, and the table the catalogue would be most obviously
	# wrong to be missing.
	CATALOGUE="docs/privacy/data-catalog.md"
	cp "$CATALOGUE" "$CATALOGUE.selftest-backup"
	sed -i.tmp '/| `comment` |/d' "$CATALOGUE" && rm -f "$CATALOGUE.tmp"
	expect_full_privacy_failure "a personal table missing from the catalogue" "$CATALOGUE"

	# PG-2: an erasure that stops serving one storage location. The repository method keeps its
	# signature and does nothing, which is exactly the shape of the mistake - a step that reports
	# success and leaves the rows where they were.
	ERASER="infrastructure/postgres/ErasureKeptRepository.go"
	cp "$ERASER" "$ERASER.selftest-backup"
	awk '
		/func \(r PrivacyRepository\) DeleteComments\(/ { found = 1 }
		{ print }
		found && /^\) \(int, error\) \{$/ { print "\treturn 0, nil // gate-selftest probe"; found = 0 }
	' "$ERASER.selftest-backup" > "$ERASER"
	expect_full_privacy_failure "an erasure that leaves a location behind" "$ERASER"
fi

header "The contract against the last release (make gate-api-compat)"

# The plainest break of versioning-release.md §2: an endpoint gone. The probe compares the tree with
# HEAD rather than with the release tag, so it needs no history. Unmarked, the gate must go red and
# say why; marked by a pull request title, the same break must pass - otherwise the red would only
# show that the gate could not run.
CHECKS=$((CHECKS + 1))
api_text="$(mktemp)"
cp api/openapi.yaml api/openapi.yaml.selftest-backup
sed -i.tmp 's|^  /meta/health:$|  /meta/health-selftest:|' api/openapi.yaml && rm -f api/openapi.yaml.tmp
if cmp -s api/openapi.yaml api/openapi.yaml.selftest-backup; then
	printf '  FAILED  %-44s the probe changed nothing - its sed programme is stale\n' "an endpoint removed, unmarked"
	FAILURES=$((FAILURES + 1))
else
	printf 'fix(api): an ordinary title\n' > "$api_text"
	out="$(make --no-print-directory gate-api-compat API_SINCE=HEAD API_BASE=HEAD API_TEXT="$api_text" 2>&1 || true)"
	if grep -q "not marked as breaking" <<<"$out"; then
		printf '  ok      %-44s caught by make gate-api-compat\n' "an endpoint removed, unmarked"
	else
		printf '  FAILED  %-44s make gate-api-compat did not report it\n' "an endpoint removed, unmarked"
		printf '%s\n' "$out" | sed 's/^/            /'
		FAILURES=$((FAILURES + 1))
	fi
	CHECKS=$((CHECKS + 1))
	printf 'feat(api)!: the health report moves\n' > "$api_text"
	if make --no-print-directory gate-api-compat API_SINCE=HEAD API_BASE=HEAD API_TEXT="$api_text" >/dev/null 2>&1; then
		printf '  ok      %-44s passed by make gate-api-compat\n' "the same break, marked by the title"
	else
		printf '  FAILED  %-44s make gate-api-compat refused a marked break\n' "the same break, marked by the title"
		FAILURES=$((FAILURES + 1))
	fi
fi
rm -f "$api_text"
cleanup

header "The generated SDK (make gate-sdk)"

# A file that is not Python, in the package `make sdk` writes. The realistic shape of the defect:
# the generator meets a contract field named after a keyword and writes it out as one.
# tools/sdkgen's test compares strings, which a file that does not parse passes as readily as one
# that does.
CHECKS=$((CHECKS + 1))
printf 'def selftest(from):\n    pass\n' > sdk/python/hubtask/zz_gate_selftest.py
if make --no-print-directory gate-sdk >/dev/null 2>&1; then
	printf '  FAILED  %-44s make gate-sdk stayed green\n' "a generated file that is not Python"
	FAILURES=$((FAILURES + 1))
else
	printf '  ok      %-44s caught by make gate-sdk\n' "a generated file that is not Python"
fi
cleanup

header "The pull request description (make gate-pr)"

# The template as GitHub offers it, untouched, is what a description looks like when nobody filled
# it in - the one description the check must never pass. And a filled one with its ADR section cut
# out is the mistake that made the check necessary (2026-09-30).
CHECKS=$((CHECKS + 1))
if make --no-print-directory gate-pr BODY=.github/PULL_REQUEST_TEMPLATE.md >/dev/null 2>&1; then
	printf '  FAILED  %-44s make gate-pr stayed green\n' "the unfilled template as a description"
	FAILURES=$((FAILURES + 1))
else
	printf '  ok      %-44s caught by make gate-pr\n' "the unfilled template as a description"
fi

# A filled description that lost its Review section. The message is read, not only the status: the
# gate also goes red when it cannot read the history. BASE=HEAD reads an empty one.
CHECKS=$((CHECKS + 1))
without_review="$(mktemp)"
perl -0pe 's/## Review\n.*?(?=\n## )//s' tools/checkpr/testdata/filled.md >"$without_review"
out="$(make --no-print-directory gate-pr BODY="$without_review" BASE=HEAD 2>&1 || true)"
rm -f "$without_review"
if grep -q 'the section "Review" from the template is missing' <<<"$out"; then
	printf '  ok      %-44s caught by make gate-pr\n' "a description without its Review section"
else
	printf '  FAILED  %-44s make gate-pr did not report it\n' "a description without its Review section"
	FAILURES=$((FAILURES + 1))
fi

# A branch that deletes a test its description does not name. The gate reads commits, not the work
# tree, so the branch lives in a scratch repository and the gate's own program is run there. git
# runs without the caller's GIT_* variables (known-traps.md, "Tests, gates and tooling").
CHECKS=$((CHECKS + 1))
scratch_repo="$(mktemp -d)"
scratch_git() {
	env -u GIT_DIR -u GIT_WORK_TREE -u GIT_INDEX_FILE -u GIT_COMMON_DIR GIT_CONFIG_NOSYSTEM=1 \
		git -C "$scratch_repo/repo" -c user.name=selftest -c user.email=selftest@example.invalid -c commit.gpgsign=false "$@"
}
go build -o "$scratch_repo/checkpr" ./tools/checkpr
mkdir -p "$scratch_repo/repo/.github"
cp .github/PULL_REQUEST_TEMPLATE.md "$scratch_repo/repo/.github/"
cp tools/checkpr/testdata/filled.md "$scratch_repo/description.md"
printf 'module selftest\n' >"$scratch_repo/repo/go.mod"
printf 'package selftest\n\nfunc TestKept(t *testing.T) {}\n\nfunc TestDropped(t *testing.T) {}\n' >"$scratch_repo/repo/selftest_test.go"
scratch_git init -q -b main
scratch_git add -A
scratch_git commit -q -m base
scratch_git checkout -q -b work
printf 'package selftest\n\nfunc TestKept(t *testing.T) {}\n' >"$scratch_repo/repo/selftest_test.go"
scratch_git commit -q -a -m work
out="$(cd "$scratch_repo/repo" && env -u GIT_DIR -u GIT_WORK_TREE -u GIT_INDEX_FILE -u GIT_COMMON_DIR \
	"$scratch_repo/checkpr" -body "$scratch_repo/description.md" -base main -head work 2>&1 || true)"
rm -rf "$scratch_repo"
if grep -q 'no longer has the test "TestDropped"' <<<"$out"; then
	printf '  ok      %-44s caught by checkpr\n' "a deleted test the description does not name"
else
	printf '  FAILED  %-44s checkpr did not report it\n' "a deleted test the description does not name"
	printf '%s\n' "$out" | sed 's/^/            /'
	FAILURES=$((FAILURES + 1))
fi

# A branch that adds a line to the baseline of the walks' answers outside the contract: the way
# around `make gate-walks` that only the history shows. A scratch repository again.
CHECKS=$((CHECKS + 1))
scratch_repo="$(mktemp -d)"
walk_baseline="test/contract/testdata/walks-baseline.txt"
go build -o "$scratch_repo/checkpr" ./tools/checkpr
mkdir -p "$scratch_repo/repo/.github" "$scratch_repo/repo/$(dirname "$walk_baseline")"
cp .github/PULL_REQUEST_TEMPLATE.md "$scratch_repo/repo/.github/"
cp tools/checkpr/testdata/filled.md "$scratch_repo/description.md"
printf 'module selftest\n' >"$scratch_repo/repo/go.mod"
printf '# known answers\nbody-mismatch GET /meta/health 200\n' >"$scratch_repo/repo/$walk_baseline"
scratch_git init -q -b main
scratch_git add -A
scratch_git commit -q -m base
scratch_git checkout -q -b work
printf 'status-undeclared GET /meta/health 302\n' >>"$scratch_repo/repo/$walk_baseline"
scratch_git commit -q -a -m work
out="$(cd "$scratch_repo/repo" && env -u GIT_DIR -u GIT_WORK_TREE -u GIT_INDEX_FILE -u GIT_COMMON_DIR \
	"$scratch_repo/checkpr" -body "$scratch_repo/description.md" -base main -head work 2>&1 || true)"
rm -rf "$scratch_repo"
if grep -q "$walk_baseline gains 1 entries" <<<"$out"; then
	printf '  ok      %-44s caught by checkpr\n' "a line added to the walks' baseline"
else
	printf '  FAILED  %-44s checkpr did not report it\n' "a line added to the walks' baseline"
	printf '%s\n' "$out" | sed 's/^/            /'
	FAILURES=$((FAILURES + 1))
fi

header "Licences (make gate-licenses)"

# The licence gate cannot be shown a GPL dependency without adding one, so it is shown the other
# side of the same switch: with the permissive types declared disallowed, every dependency this
# project has becomes a finding. What that proves is that the tool runs, that the flag reaches it,
# and that a disallowed type turns the gate red - not that any particular licence is classified
# correctly.
CHECKS=$((CHECKS + 1))
if GOROOT="$(go env GOROOT)" .tools/go-licenses check ./... --disallowed_types=notice >/dev/null 2>&1; then
	printf '  FAILED  %-44s a disallowed type stayed green\n' "a dependency of a refused licence type"
	FAILURES=$((FAILURES + 1))
else
	printf '  ok      %-44s caught by go-licenses\n' "a dependency of a refused licence type"
fi

# The brand marks, shown each refusal through the gate itself. The files are altered copies in a
# temporary directory, handed to the check through its environment, so the tree stays as it is.
# The message is read, not only the status: the gate goes on to go-licenses, and a red from there
# would otherwise count as this catch.
expect_brand_mark_failure() {
	local name="$1" variable="$2" source="$3" expression="$4"
	CHECKS=$((CHECKS + 1))
	local copy out
	copy="$(mktemp)"
	perl -pe "$expression" "$source" >"$copy"
	out="$(env "$variable=$copy" make --no-print-directory gate-licenses 2>&1 || true)"
	rm -f "$copy"
	if grep -q '^brand marks: ' <<<"$out"; then
		printf '  ok      %-44s caught by make gate-licenses\n' "$name"
	else
		printf '  FAILED  %-44s make gate-licenses did not report it\n' "$name"
		FAILURES=$((FAILURES + 1))
	fi
}
expect_brand_mark_failure "a brand mark without its row" BRAND_MARKS_LICENSES \
	THIRD-PARTY-LICENSES.md '$_ = "" if /`MICROSOFT`/'
expect_brand_mark_failure "a row without its brand mark" BRAND_MARKS_LICENSES \
	THIRD-PARTY-LICENSES.md '$_ .= "| Other | `SELFTEST` | x | y |\n" if /`GOOGLE`/'
expect_brand_mark_failure "a brand mark without a preset" BRAND_MARKS_CONTRACT \
	api/openapi.yaml 's/(enum: \[GENERIC, GOOGLE), MICROSOFT\b/$1/'

header "The browser walks (apps/webapp/build/walks.test.js, make gate-walks)"

# expect_walk_bound_failure <name> <expected message> <suite source>
# A suite that e2e/bounds.json does not list has no fixed wait and says what it proves. The
# message is read, not only the status: a red for another reason proves nothing about the rule.
expect_walk_bound_failure() {
	local name="$1" message="$2" content="$3"
	CHECKS=$((CHECKS + 1))
	local out
	printf '%s\n' "$content" > "$WALK_PROBE"
	out="$(node --test apps/webapp/build/walks.test.js 2>&1 || true)"
	rm -f "$WALK_PROBE"
	if grep -q "zz_gate_selftest.test.mjs $message" <<<"$out"; then
		printf '  ok      %-44s caught by walks.test.js\n' "$name"
	else
		printf '  FAILED  %-44s walks.test.js did not report it\n' "$name"
		FAILURES=$((FAILURES + 1))
	fi
}

if ! command -v node >/dev/null 2>&1; then
	printf '  skipped %-44s node is not installed\n' "the walks' bounds"
	SKIPPED=$((SKIPPED + 4))
else
	# The use case is split in two quotes: written whole, it would be a citation in this script.
	expect_walk_bound_failure "a fixed wait in a suite" "has 1 fixed waits" \
'// Proves UC-''ID-01/1.

import { test } from "node:test";

test("waits", async () => { await page.waitForTimeout(50); });'

	expect_walk_bound_failure "a timer in a suite" "has 1 timers" \
'// Proves UC-''ID-01/1.

import { test } from "node:test";

test("waits", async () => { await new Promise((done) => setTimeout(done, 50)); });'

	expect_walk_bound_failure "a suite that marks its own stub a guess" "uses the recorder's" \
'// Proves UC-''ID-01/1.

import { test } from "node:test";
import { guessed } from "./record.mjs";

test("stubs", async () => { await page.route("**/api/v1/quotas", (route) => { guessed(route); return route.fulfill({ json: {} }); }); });'

	expect_walk_bound_failure "a suite that cites no use case check" "cites no use case check" \
'// A walk that says nothing about what it proves.

import { test } from "node:test";

test("walks", async () => {});'
fi

# expect_walk_answer_failure <name> <violation> <recorded answer>
# One recorded answer in a directory of its own, judged the way a shard's records are. Each is a
# violation the baseline does not hold: one it holds would stay green, as it should.
expect_walk_answer_failure() {
	local name="$1" violation="$2" answer="$3"
	CHECKS=$((CHECKS + 1))
	local records out
	records="$(mktemp -d)"
	printf '%s\n' "$answer" > "$records/zz_gate_selftest.jsonl"
	out="$(make --no-print-directory gate-walks WALK_RECORD="$records" 2>&1 || true)"
	rm -f "$records/zz_gate_selftest.jsonl"
	rmdir "$records"
	if grep -q "$violation, in zz_gate_selftest" <<<"$out"; then
		printf '  ok      %-44s caught by make gate-walks\n' "$name"
	else
		printf '  FAILED  %-44s make gate-walks did not report it\n' "$name"
		FAILURES=$((FAILURES + 1))
	fi
}

expect_walk_answer_failure "a walk's answer with a body outside the schema" "body-mismatch GET /meta/health 403" \
	'{"method":"GET","path":"/meta/health","status":403,"content_type":"application/json","body":"{\"oops\":true}"}'
expect_walk_answer_failure "a walk's answer with an undeclared status" "status-undeclared GET /meta/health 302" \
	'{"method":"GET","path":"/meta/health","status":302,"content_type":null,"body":null}'
expect_walk_answer_failure "a walk's answer for no operation" "unknown-operation GET /meta/horoscope 200" \
	'{"method":"GET","path":"/meta/horoscope","status":200,"content_type":"application/json","body":"{}"}'

printf '\n%d checks, %d failures, %d skipped\n' "$CHECKS" "$FAILURES" "$SKIPPED"
test "$FAILURES" -eq 0
