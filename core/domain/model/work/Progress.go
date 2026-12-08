// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

// Progress is how many of an entry's children in the tree and its parts in other places, one level
// down, are done (UC-WRK-48 check 3). Computed at the read from rows already filtered for the
// reader; never stored or synchronised.
type Progress struct {
	Done  int
	Total int
}

// Combine adds the tree's count and the parts' count.
func Combine(tree, parts Progress) Progress {
	return Progress{Done: tree.Done + parts.Done, Total: tree.Total + parts.Total}
}
