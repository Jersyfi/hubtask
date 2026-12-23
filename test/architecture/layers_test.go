// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package architecture enforces the rules no linter knows about.
//
// These tests are a CI gate (make gate-architecture). They are deliberately kept simple: they
// read the source rather than pulling in an analysis library. A rule that lives only in a
// document decays; a rule with a red build does not.
package architecture

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const module = "github.com/Jersyfi/hubtask"

// TestCoreStaysClean checks rule 1 (ADR-0001): the core must point neither
// outwards nor at third-party libraries. core/shared is included - the promise in go.mod covers
// the whole core.
func TestCoreStaysClean(t *testing.T) {
	forbiddenPrefixes := []string{
		module + "/infrastructure",
		module + "/presentation",
		module + "/cmd",
		module + "/core/application", // dependencies point inwards; the domain is innermost
	}

	forEachGoFile(t, []string{"../../core/domain", "../../core/port", "../../core/shared"}, func(path string, f *ast.File, fset *token.FileSet) {
		for _, imp := range f.Imports {
			importPath := strings.Trim(imp.Path.Value, `"`)

			for _, forbidden := range forbiddenPrefixes {
				if strings.HasPrefix(importPath, forbidden) {
					t.Errorf("%s: core imports outwards: %s (ADR-0001)", rel(path), importPath)
				}
			}

			// A third-party dependency is recognisable by its first segment containing a dot
			// (a hostname) while not belonging to our own module.
			first := strings.SplitN(importPath, "/", 2)[0]
			if strings.Contains(first, ".") && !strings.HasPrefix(importPath, module) {
				t.Errorf("%s: third-party dependency in the core: %s (ADR-0001)", rel(path), importPath)
			}
		}
	})
}

// TestNoBareGoroutines checks rule 5 (ADR-0016). A panic in an unguarded
// goroutine terminates the whole process.
func TestNoBareGoroutines(t *testing.T) {
	allowed := filepath.Clean("../../core/shared/concurrency")

	forEachGoFile(t, []string{"../../core", "../../infrastructure", "../../presentation", "../../cmd"},
		func(path string, f *ast.File, fset *token.FileSet) {
			if strings.HasPrefix(filepath.Clean(filepath.Dir(path)), allowed) {
				return
			}
			ast.Inspect(f, func(n ast.Node) bool {
				if g, ok := n.(*ast.GoStmt); ok {
					t.Errorf("%s:%d: bare `go` statement - use concurrency.Go (ADR-0016)",
						rel(path), fset.Position(g.Pos()).Line)
				}
				return true
			})
		})
}

// TestNoDirectTimeSource checks rule 4: the domain and application layers must not reach for the
// clock or for randomness themselves, otherwise they are not deterministically testable
// (arc42 §8.13).
func TestNoDirectTimeSource(t *testing.T) {
	forbidden := map[string][]string{
		"time":      {"Now"},
		"math/rand": {"Int", "Intn", "Float64", "Shuffle", "New"},
	}

	forEachGoFile(t, []string{"../../core/domain", "../../core/application"},
		func(path string, f *ast.File, fset *token.FileSet) {
			if strings.HasSuffix(path, "_test.go") {
				return
			}
			ast.Inspect(f, func(n ast.Node) bool {
				sel, ok := n.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				ident, ok := sel.X.(*ast.Ident)
				if !ok {
					return true
				}
				for pkg, funcs := range forbidden {
					short := pkg[strings.LastIndex(pkg, "/")+1:]
					if ident.Name != short {
						continue
					}
					for _, fn := range funcs {
						if sel.Sel.Name == fn {
							t.Errorf("%s:%d: %s.%s is forbidden - use the Clock/RandomSource port (arc42 §8.13)",
								rel(path), fset.Position(sel.Pos()).Line, short, fn)
						}
					}
				}
				return true
			})
		})
}

// TestCoreStaysTechnologyFree keeps transport and persistence out of the core (ADR-0001). The
// same boundary is configured for depguard; it is checked here as well because a linter can be
// reconfigured in a pull request, whereas a red test is visible in the review.
func TestCoreStaysTechnologyFree(t *testing.T) {
	// The domain must not serialise itself either: DTOs belong to the application layer
	// (project-structure.md §3).
	roots := map[string][]string{
		"../../core/domain":      {"net/http", "database/sql", "encoding/json"},
		"../../core/port":        {"net/http", "database/sql"},
		"../../core/shared":      {"net/http", "database/sql"},
		"../../core/application": {"net/http", "database/sql"},
	}

	for root, forbidden := range roots {
		forEachGoFile(t, []string{root}, func(path string, f *ast.File, fset *token.FileSet) {
			for _, imp := range f.Imports {
				importPath := strings.Trim(imp.Path.Value, `"`)
				for _, bad := range forbidden {
					if importPath == bad {
						t.Errorf("%s: %s belongs behind a port, not in the core (ADR-0001)", rel(path), bad)
					}
				}
			}
		})
	}
}

// TestAdaptersDoNotCallUseCases checks the dependency rule from project-structure.md §2: an
// outbound adapter implements ports, it does not drive the application layer. Repository
// interfaces (core/application/repository) are fine - those are exactly what it implements.
func TestAdaptersDoNotCallUseCases(t *testing.T) {
	forEachGoFile(t, []string{"../../infrastructure"}, func(path string, f *ast.File, fset *token.FileSet) {
		for _, imp := range f.Imports {
			importPath := strings.Trim(imp.Path.Value, `"`)
			if strings.HasPrefix(importPath, module+"/core/application/service") {
				t.Errorf("%s: adapter calls a use case: %s (project-structure.md §2)", rel(path), importPath)
			}
			if strings.HasPrefix(importPath, module+"/presentation") {
				t.Errorf("%s: adapters do not know each other: %s (project-structure.md §2)", rel(path), importPath)
			}
		}
	})
}

// TestDriverStaysInThePostgresAdapter checks rule 3: every query goes through the transaction
// wrapper, which is the only place in the application that sets `SET LOCAL app.tenant_id`
// (ADR-0010); the database's own exception, the trail's drop and move functions, is bounded in
// multi-tenancy.md §2.1. Anything holding the driver itself can bypass that wrapper - so nothing
// else may hold it.
func TestDriverStaysInThePostgresAdapter(t *testing.T) {
	allowed := []string{
		filepath.Clean("../../infrastructure/postgres"),
		filepath.Clean("../../cmd/migrate"),
		// The restore drill connects to the restored instance as the raw owner and application
		// roles: T-20's checks are about what the database itself enforces, and going through
		// the wrapper would be testing the wrapper (RT-9).
		filepath.Clean("../../cmd/restore-drill"),
		// The suites that run against a real database connect as the raw application role,
		// without the wrapper - that is how they prove the database enforces the boundary rather
		// than the code. Testing the wrapper through the wrapper would prove nothing.
		//
		// Named one by one rather than as `test/`: a suite that reaches for the driver should have
		// to say so here, which is a line in a review rather than a silent inheritance.
		filepath.Clean("../../test/dbtest"),
		filepath.Clean("../../test/integration"),
		filepath.Clean("../../test/retention"),
		filepath.Clean("../../test/sync"),
	}

	forEachGoFile(t, []string{"../../core", "../../infrastructure", "../../presentation", "../../cmd", "../../test"},
		func(path string, f *ast.File, fset *token.FileSet) {
			dir := filepath.Clean(filepath.Dir(path))
			for _, a := range allowed {
				if strings.HasPrefix(dir, a) {
					return
				}
			}
			for _, imp := range f.Imports {
				importPath := strings.Trim(imp.Path.Value, `"`)
				if strings.HasPrefix(importPath, "github.com/jackc/pgx") {
					t.Errorf("%s: the driver belongs to infrastructure/postgres - go through the transaction wrapper (ADR-0010)",
						rel(path))
				}
			}
		})
}

// TestCryptographyStaysInItsAdapter checks the seam core/port/crypto is: a cipher is named in
// exactly one package, and everything inwards of it sees the port.
//
// The point is not purity. It is that where the master key lives (security.md §8.1) is an
// adapter's answer, and changing it changes an adapter rather than the system - which stops being
// true the moment an application service constructs a cipher of its own. A second implementation of AES-GCM
// in this repository is also a second place to get a nonce wrong.
//
// crypto/subtle is deliberately not on the list: a constant-time comparison is how a secret is
// compared safely, not cryptography implemented in the wrong layer, and core/shared/secret
// provides it so that no caller reaches for bytes.Equal instead.
func TestCryptographyStaysInItsAdapter(t *testing.T) {
	forbidden := []string{"crypto/aes", "crypto/cipher", "crypto/hkdf", "golang.org/x/crypto"}

	// The two adapters that may use a cipher at all: the envelope, and the hashing shelf that
	// peppers tokens.
	allowed := []string{
		filepath.Clean("../../infrastructure/crypto"),
		filepath.Clean("../../infrastructure/security"),
	}

	// And one narrow exception, named here rather than hidden behind a nolint. golang.org/x/crypto
	// /ssh is a transport rather than a cipher: the SFTP target speaks SSH the way the WebDAV one
	// speaks TLS, and neither is a second implementation of anything infrastructure/crypto does.
	// What the rule is actually about - one AES-GCM, one nonce discipline, one place where "where
	// does the master key live" changes - is untouched by it.
	transports := map[string]string{
		filepath.Clean("../../infrastructure/backupstorage"): "golang.org/x/crypto/ssh",
	}

	forEachGoFile(t, []string{"../../core", "../../presentation", "../../cmd", "../../infrastructure"},
		func(path string, f *ast.File, _ *token.FileSet) {
			directory := filepath.Clean(filepath.Dir(path))
			if slices.Contains(allowed, directory) {
				return
			}
			for _, imp := range f.Imports {
				importPath := strings.Trim(imp.Path.Value, `"`)
				if allowedHere, named := transports[directory]; named && importPath == allowedHere {
					continue
				}
				for _, banned := range forbidden {
					if importPath == banned || strings.HasPrefix(importPath, banned+"/") {
						t.Errorf("%s: %s outside infrastructure/crypto - the port is the seam (security.md §8)",
							rel(path), importPath)
					}
				}
			}
		})
}

func forEachGoFile(t *testing.T, roots []string, fn func(string, *ast.File, *token.FileSet)) {
	t.Helper()
	fset := token.NewFileSet()

	for _, root := range roots {
		if _, err := os.Stat(root); os.IsNotExist(err) {
			continue
		}
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
				return err
			}
			f, perr := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
			if perr != nil {
				t.Errorf("%s is not parseable: %v", path, perr)
				return nil
			}
			fn(path, f, fset)
			return nil
		})
		if err != nil {
			t.Fatalf("directory %s is not readable: %v", root, err)
		}
	}
}

func rel(p string) string {
	c := filepath.Clean(p)
	return strings.TrimPrefix(c, "../../")
}

// The NATS client lives in exactly one package, and this is the gate that says so.
//
// ADR-0042 could choose a library for the same reason ADR-0009 could: nothing outside the adapter
// depends on the choice. The core describes an event and a subscriber, and a bus swapped tomorrow
// changes no event anybody publishes. The confinement is what makes that true rather than intended,
// and it is the sentence the ADR would otherwise only be asserting.
func TestTheNATSClientIsBehindOneAdapter(t *testing.T) {
	const client = "github.com/nats-io"
	const adapter = "infrastructure/eventbus"

	forEachGoFile(t, []string{"../../core", "../../infrastructure", "../../presentation", "../../cmd"},
		func(path string, f *ast.File, fset *token.FileSet) {
			for _, imp := range f.Imports {
				if !strings.HasPrefix(strings.Trim(imp.Path.Value, `"`), client) {
					continue
				}
				if !strings.Contains(filepath.ToSlash(path), adapter) {
					t.Errorf("%s imports the NATS client: it belongs in %s and nowhere else "+
						"(ADR-0042, ADR-0001)", rel(path), adapter)
				}
			}
		})
}

// The expression engine lives in exactly one package, and this is the gate that says so.
//
// The reason ADR-0009 could choose a library at all is that nothing outside its adapter depends on
// the choice: the core describes what a condition is, and an engine swapped tomorrow changes no
// rule anybody wrote.
//
// TestCoreStaysTechnologyFree already refuses any third-party import in `core/`. What this adds is
// the other side of the same sentence - the adapter is one package rather than "somewhere in
// infrastructure" - so that a second import of it is a decision somebody makes deliberately rather
// than one that happens.
func TestTheExpressionEngineIsBehindOneAdapter(t *testing.T) {
	const engine = "cel.dev/cel-go"
	const adapter = "infrastructure/expression"

	forEachGoFile(t, []string{"../../core", "../../infrastructure", "../../presentation", "../../cmd"},
		func(path string, f *ast.File, fset *token.FileSet) {
			for _, imp := range f.Imports {
				if !strings.HasPrefix(strings.Trim(imp.Path.Value, `"`), engine) {
					continue
				}
				if !strings.Contains(filepath.ToSlash(path), adapter) {
					t.Errorf("%s imports %s: the expression engine belongs in %s and nowhere "+
						"else (ADR-0009, ADR-0001)", rel(path), engine, adapter)
				}
			}
		})
}

// The relying party lives in exactly one package, and this is the gate ADR-0036 promised.
//
// It is the same sentence as the expression engine's above, for a dependency with a sharper
// edge: go-oidc and go-jose parse hostile input on the authentication path of every workspace
// that enables single sign-on. Accepting them was a supply chain decision, and what made it
// acceptable is that nothing outside `infrastructure/oidc` depends on the choice - the
// application layer holds a port with four plain structs, so the library can be replaced without
// a use case changing.
//
// Three module prefixes rather than one: `x/oauth2` carries the code exchange, go-jose comes in
// underneath go-oidc, and an import of either from somewhere else would be the same leak by a
// different name.
func TestTheIdentityProviderLibraryIsBehindOneAdapter(t *testing.T) {
	libraries := []string{
		"github.com/coreos/go-oidc",
		"github.com/go-jose/go-jose",
		"golang.org/x/oauth2",
	}
	const adapter = "infrastructure/oidc"

	forEachGoFile(t, []string{"../../core", "../../infrastructure", "../../presentation", "../../cmd"},
		func(path string, f *ast.File, fset *token.FileSet) {
			for _, imp := range f.Imports {
				for _, library := range libraries {
					if !strings.HasPrefix(strings.Trim(imp.Path.Value, `"`), library) {
						continue
					}
					if !strings.Contains(filepath.ToSlash(path), adapter) {
						t.Errorf("%s imports %s: the relying party belongs in %s and nowhere "+
							"else (ADR-0036, ADR-0001)", rel(path), library, adapter)
					}
				}
			}
		})
}

// The SAML service provider's XML signature library and the LDAP client are each behind one adapter
// (ADR-0099), for the reason go-oidc is: replacing one is an edit to one directory.
func TestTheSAMLAndLDAPLibrariesAreBehindOneAdapterEach(t *testing.T) {
	confined := map[string]string{
		"github.com/russellhaering/goxmldsig": "infrastructure/saml",
		"github.com/beevik/etree":             "infrastructure/saml",
		"github.com/go-ldap/ldap":             "infrastructure/ldap",
		"github.com/go-asn1-ber/asn1-ber":     "infrastructure/ldap",
	}
	forEachGoFile(t, []string{"../../core", "../../infrastructure", "../../presentation", "../../cmd"},
		func(path string, f *ast.File, fset *token.FileSet) {
			for _, imp := range f.Imports {
				for library, adapter := range confined {
					if strings.HasPrefix(strings.Trim(imp.Path.Value, `"`), library) &&
						!strings.Contains(filepath.ToSlash(path), adapter) {
						t.Errorf("%s imports %s: it belongs in %s and nowhere else (ADR-0099)", rel(path), library, adapter)
					}
				}
			}
		})
}

// The text libraries live in exactly the packages ADR-0056 names, and this is the gate it promised.
// golang.org/x/text and golang.org/x/net/idna are in the module graph anyway; what the ADR decides
// is which four packages of them the binary imports and from where - the matcher and
// the plural rules from the i18n adapter, the normaliser and the domain encoder from the text
// adapter. An import from anywhere else is the decision being made twice.
//
// `x/net` as a whole is not confined: `x/net/http2` and its neighbours arrive underneath the
// telemetry exporters and are nobody's import here. The gate names the one package the ADR does.
func TestTheTextLibrariesAreBehindTheirAdapters(t *testing.T) {
	allowed := map[string][]string{
		"golang.org/x/text/language":       {"infrastructure/i18n"},
		"golang.org/x/text/feature/plural": {"infrastructure/i18n"},
		"golang.org/x/text/unicode/norm":   {"infrastructure/text"},
		"golang.org/x/net/idna":            {"infrastructure/text"},
	}

	forEachGoFile(t, []string{"../../core", "../../infrastructure", "../../presentation", "../../cmd"},
		func(path string, f *ast.File, fset *token.FileSet) {
			for _, imp := range f.Imports {
				importPath := strings.Trim(imp.Path.Value, `"`)
				isText := strings.HasPrefix(importPath, "golang.org/x/text/")
				isIDNA := importPath == "golang.org/x/net/idna"
				if !isText && !isIDNA {
					continue
				}
				adapters, known := allowed[importPath]
				if !known {
					t.Errorf("%s imports %s: not one of the four packages ADR-0056 admits", rel(path), importPath)
					continue
				}
				permitted := false
				for _, adapter := range adapters {
					if strings.Contains(filepath.ToSlash(path), adapter) {
						permitted = true
					}
				}
				if !permitted {
					t.Errorf("%s imports %s: it belongs in %v and nowhere else (ADR-0056, ADR-0001)",
						rel(path), importPath, adapters)
				}
			}
		})
}
