// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package architecture

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Every claim and release of a file goes through the ordering helper (core/application/repository/
// media, Order.go), which takes them in ascending id order and, in a transaction the unit of work
// holds work for, together just before the commit: a use case that moved a counter itself could
// take two files in the opposite order of another transaction or of the clean-up's batch, and
// deadlock (data-protection.md §5).
//
// A move of the counter is AdjustRefCount, used nowhere but in the helper and the media repository.
// A media claim is a method Claim of two arguments, a context and the file: in core, the other
// Claim methods take more, so every such call and every method value Claim is one; outside core,
// the job queue's and the outbox's claims take two as well and are named by their receiver, and a
// field named Claim cannot be told from a method value there without types, so only calls are
// held. The generated statements that move the counter are used by the media repository alone.
func TestEveryFileIsClaimedAndReleasedThroughTheOrderingHelper(t *testing.T) {
	skipped := map[string]bool{
		"core/application/repository/media/Order.go": true,
		"infrastructure/postgres/MediaRepository.go": true,
	}
	// An import run's end releases its one file at once, because it marks the file next in the
	// same transaction, which a release held for the commit would leave counted.
	const runner, runnerRelease = "core/application/service/importer/Runner.go", "release"
	statements := map[string]bool{"ClaimMediaObject": true, "AdjustMediaRefCount": true}
	otherClaims := map[string]bool{"d.Events": true, "r.Queue": true}

	root := "../.."
	var bypass []string
	for _, dir := range []string{"core", "infrastructure", "presentation", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			relative, _ := filepath.Rel(root, path)
			relative = filepath.ToSlash(relative)
			inCore := dir == "core"
			if skipped[relative] {
				return nil
			}
			files := token.NewFileSet()
			parsed, err := parser.ParseFile(files, path, nil, 0)
			if err != nil {
				return err
			}
			// The argument count of every selector that is called; one not called is a method value.
			called := map[*ast.SelectorExpr]int{}
			ast.Inspect(parsed, func(node ast.Node) bool {
				if call, ok := node.(*ast.CallExpr); ok {
					if selector, ok := call.Fun.(*ast.SelectorExpr); ok {
						called[selector] = len(call.Args)
					}
				}
				return true
			})
			for _, decl := range parsed.Decls {
				function := ""
				if fn, ok := decl.(*ast.FuncDecl); ok {
					function = fn.Name.Name
				}
				ast.Inspect(decl, func(node ast.Node) bool {
					selector, ok := node.(*ast.SelectorExpr)
					if !ok {
						return true
					}
					name := selector.Sel.Name
					args, isCall := called[selector]
					claim := name == "Claim" && ((inCore && (!isCall || args == 2)) ||
						(!inCore && isCall && args == 2 && !otherClaims[receiverOf(selector)]))
					switch {
					case name == "AdjustRefCount" && relative == runner && function == runnerRelease:
					case claim, name == "AdjustRefCount", statements[name]:
						bypass = append(bypass, files.Position(selector.Pos()).String()+" "+name)
					}
					return true
				})
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, at := range bypass {
		t.Errorf("%s moves a file's count itself; go through mediarepo (ClaimInOrder, Replace, Release)", at)
	}
}

// receiverOf spells a selector's receiver when it is a name or a field of one, "" otherwise.
func receiverOf(selector *ast.SelectorExpr) string {
	switch receiver := selector.X.(type) {
	case *ast.Ident:
		return receiver.Name
	case *ast.SelectorExpr:
		if base, ok := receiver.X.(*ast.Ident); ok {
			return base.Name + "." + receiver.Sel.Name
		}
	}
	return ""
}

// What writes a file's count: an INSERT naming the column, or an assignment to it.
var (
	countAssigned = regexp.MustCompile(`(?is)(\bSET\b|,)\s*ref_count\s*=`)
	countInserted = regexp.MustCompile(`(?is)INSERT\s+INTO\s+media_object\s*\([^)]*\bref_count\b`)
)

func writesTheCount(sql string) bool {
	return countAssigned.MatchString(sql) || countInserted.MatchString(sql)
}

// The statements that write a file's count are a named list, so that a new one is seen and routed
// through the ordering helper (data-protection.md §5); raw SQL outside the generated statements
// writes none.
func TestOnlyTheNamedStatementsWriteAFilesCount(t *testing.T) {
	named := map[string]string{
		"InsertMediaObject":      "a new upload's row, counted zero",
		"InsertReadyMediaObject": "a new row of a file written by the server, counted zero",
		"ClaimMediaObject":       "a placement's claim, through mediarepo",
		"AdjustMediaRefCount":    "a release, through mediarepo",
		"RecountMediaReferences": "the clean-up's recount, under its batch's lock",
		"ImportMediaObject":      "a backup import's row, with the archive's count, before any placement in the workspace",
	}
	root := "../.."
	queries, err := filepath.Glob(filepath.Join(root, "db", "queries", "*.sql"))
	if err != nil || len(queries) == 0 {
		t.Fatalf("no queries: %v", err)
	}
	var found []string
	for _, path := range queries {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		parts := regexp.MustCompile(`(?m)^-- name: `).Split(string(content), -1)
		for _, part := range parts[1:] {
			lines := strings.Split(part, "\n")
			name := strings.Fields(lines[0])[0]
			var body strings.Builder
			for _, line := range lines[1:] {
				code, _, _ := strings.Cut(line, "--")
				body.WriteString(code + "\n")
			}
			if writesTheCount(body.String()) {
				found = append(found, name)
			}
		}
	}
	for _, name := range found {
		if _, ok := named[name]; !ok {
			t.Errorf("the statement %s writes a file's count and is not named here", name)
		}
	}
	for name := range named {
		if !slices.Contains(found, name) {
			t.Errorf("%s is named but writes no file's count; take it off the list", name)
		}
	}

	for _, dir := range []string{"core", "infrastructure", "presentation", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				if filepath.ToSlash(path) == filepath.ToSlash(filepath.Join(root, "infrastructure", "postgres", "sqlc")) {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			files := token.NewFileSet()
			parsed, err := parser.ParseFile(files, path, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(parsed, func(node ast.Node) bool {
				literal, ok := node.(*ast.BasicLit)
				if !ok || literal.Kind != token.STRING {
					return true
				}
				text, err := strconv.Unquote(literal.Value)
				if err == nil && writesTheCount(text) {
					t.Errorf("%s writes a file's count in raw SQL", files.Position(literal.Pos()))
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
