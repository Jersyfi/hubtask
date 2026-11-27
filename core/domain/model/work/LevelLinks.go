// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

// LevelLinks is what the entries of one level in one collection are linked to, each an effective
// level key once: what Move to of L-8 judges before they take another level.
type LevelLinks struct {
	Children, Parents []string
	// Standalone is true where one of them stands without a tree parent.
	Standalone bool
	// PartOf are the levels of their parents in other places, Parts of the parts naming them.
	PartOf, Parts []string
}
