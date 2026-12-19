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

// Every claim and release of a file goes through the ordering helper (core/application/repository/
// media, Order.go), which takes them in ascending id order and, in a transaction the unit of work
// holds work for, together just before the commit: a use case that moved a counter itself could
// take two files in the opposite order of another transaction or of the clean-up's batch, and
// deadlock (data-protection.md §5).
//
// In core, a media claim is a method Claim of two arguments, a context and the file (core's other
// Claim methods take more), and a move of the counter is AdjustRefCount. Outside core, the
// generated statements that move the counter are called by the media repository alone.
func TestEveryFileIsClaimedAndReleasedThroughTheOrderingHelper(t *testing.T) {
	const helper = "core/application/repository/media/Order.go"
	// An import run's end releases its one file at once, because it marks the file next in the
	// same transaction, which a release held for the commit would leave counted.
	allowed := map[string]bool{helper: true, "core/application/service/importer/Runner.go": true}
	statements := map[string]bool{"ClaimMediaObject": true, "AdjustMediaRefCount": true}
	const repository = "infrastructure/postgres/MediaRepository.go"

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
			if (inCore && allowed[relative]) || (!inCore && relative == repository) {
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
				selector, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				name := selector.Sel.Name
				switch {
				case inCore && name == "Claim" && len(call.Args) == 2,
					inCore && name == "AdjustRefCount",
					!inCore && statements[name]:
					bypass = append(bypass, files.Position(call.Pos()).String()+" "+name)
				}
				return true
			})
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
