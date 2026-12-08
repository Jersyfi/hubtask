// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import "github.com/Jersyfi/hubtask/core/domain/model/shared"

// Subtree is the shape below an entry that moves or is copied with it, read with the entry on the
// level it lands on: how many levels it spans, itself counted, and each kind of parent-child link.
type Subtree struct {
	Height int
	Links  []SubtreeLink
}

// SubtreeLink is one kind of parent-child link below the entry, by effective level keys.
type SubtreeLink struct {
	Parent, Child string
	// Direct is a link whose parent is the entry itself.
	Direct bool
	// Run is, where Child is Parent's level, how many consecutive ancestors of the child within the
	// subtree, the parent first, stand on that level - the most among the links of this kind.
	Run int
	// FromRoot is a run that reaches the entry itself, so the destination's run adds to it.
	FromRoot bool
}

// SubtreeOf reads the shape below root from its descendants, root standing on level.
func SubtreeOf(root WorkItem, level string, below []WorkItem) Subtree {
	type at struct {
		level    string
		run      int
		fromRoot bool
	}
	children := map[shared.ID][]WorkItem{}
	for _, item := range below {
		children[item.ParentID] = append(children[item.ParentID], item)
	}
	kinds := map[SubtreeLink]int{}
	shape := Subtree{Height: 1}
	var walk func(parent shared.ID, above at, height int)
	walk = func(parent shared.ID, above at, height int) {
		for _, child := range children[parent] {
			here := at{level: child.EffectiveLevel()}
			if here.level == above.level {
				here.run, here.fromRoot = above.run+1, above.fromRoot
			}
			kind := SubtreeLink{Parent: above.level, Child: here.level, Direct: parent == root.ID, FromRoot: here.fromRoot}
			kinds[kind] = max(kinds[kind], here.run)
			shape.Height = max(shape.Height, height+1)
			walk(child.ID, here, height+1)
		}
	}
	walk(root.ID, at{level: level, fromRoot: true}, 1)
	for kind, run := range kinds {
		kind.Run = run
		shape.Links = append(shape.Links, kind)
	}
	return shape
}
