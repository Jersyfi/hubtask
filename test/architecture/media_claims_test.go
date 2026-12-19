// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package architecture

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// Every claim of a file goes through the ordering helper (core/application/repository/media,
// Order.go), which claims in ascending id order: a use case that called Claim itself, file by file,
// could take two files in the opposite order of another claim or of the clean-up's batch, and
// deadlock (data-protection.md §5). A media claim is a method Claim of two arguments, a context
// and the file; core's other Claim methods take more.
func TestEveryFileIsClaimedThroughTheOrderingHelper(t *testing.T) {
	const helper = "core/application/repository/media/Order.go"
	root := "../.."
	var bypass []string
	err := filepath.WalkDir(filepath.Join(root, "core"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		relative, _ := filepath.Rel(root, path)
		if filepath.ToSlash(relative) == helper {
			return nil
		}
		files := token.NewFileSet()
		parsed, err := parser.ParseFile(files, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(parsed, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			if selector, ok := call.Fun.(*ast.SelectorExpr); ok && selector.Sel.Name == "Claim" && len(call.Args) == 2 {
				bypass = append(bypass, files.Position(call.Pos()).String())
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, at := range bypass {
		t.Errorf("%s claims a file itself; claim through mediarepo.ClaimInOrder", at)
	}
}
