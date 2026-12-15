// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package architecture

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"
	"testing"
)

// TestTheBoardFileReadersFetchNothing holds the readers of foreign whiteboard files to what
// docs/backlog/whiteboard/specification.md §6.1 and §10.5 admit: the standard library, the core's
// own packages and golang.org/x/net/html, and of net/http only the sniffing of a type. A reader that
// could open a connection would follow an address a hostile file names (§6.5, rule 6).
func TestTheBoardFileReadersFetchNothing(t *testing.T) {
	forEachGoFile(t, []string{"../../infrastructure/boardfile"}, func(path string, f *ast.File, _ *token.FileSet) {
		if strings.HasSuffix(path, "_test.go") {
			return
		}
		httpName := ""
		for _, imp := range f.Imports {
			importPath, _ := strconv.Unquote(imp.Path.Value)
			first, _, _ := strings.Cut(importPath, "/")
			switch {
			case importPath == "golang.org/x/net/html":
			case strings.HasPrefix(importPath, "github.com/Jersyfi/hubtask/core/"):
			case importPath == "net" || strings.HasPrefix(importPath, "net/") && importPath != "net/http":
				t.Errorf("%s imports %s: a board file's reader opens no connection", rel(path), importPath)
			case importPath == "net/http":
				httpName = "http"
				if imp.Name != nil {
					httpName = imp.Name.Name
				}
			case strings.Contains(first, "."):
				t.Errorf("%s imports %s: only the standard library and golang.org/x/net/html read a board file", rel(path), importPath)
			}
		}
		if httpName == "" {
			return
		}
		ast.Inspect(f, func(n ast.Node) bool {
			selector, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if pkg, ok := selector.X.(*ast.Ident); ok && pkg.Name == httpName && selector.Sel.Name != "DetectContentType" {
				t.Errorf("%s uses http.%s: of net/http a reader only sniffs a type", rel(path), selector.Sel.Name)
			}
			return true
		})
	})
}
