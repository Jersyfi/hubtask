// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package view

import "github.com/Jersyfi/hubtask/core/domain/model/shared"

// GoalPlaces are the places whose goals the reader reads: the hubs, and the workspace for the goals
// of no hub. A goal stands for an entry - heads a group, matches a goals leaf - only where its
// place is one of them, as the goal list decides who reads a goal.
type GoalPlaces struct {
	Hubs      []shared.ID
	Workspace bool
}

// NamesGoals reports whether the query reads goals: grouped by them, or a goals leaf.
func (s Spec) NamesGoals() bool {
	if s.GroupBy.Field.Name == FieldGoals {
		return true
	}
	var named func(*Node) bool
	named = func(n *Node) bool {
		if n == nil {
			return false
		}
		if n.IsLeaf() {
			return n.Field.Name == FieldGoals
		}
		for index := range n.Nodes {
			if named(&n.Nodes[index]) {
				return true
			}
		}
		return false
	}
	return named(s.Filter)
}

// AnswerGoals puts the places the reader reads goals in on the query; nil hubs read none.
func (s Spec) AnswerGoals(places GoalPlaces) Spec {
	if places.Hubs == nil {
		places.Hubs = []shared.ID{}
	}
	s.Goals = places
	return s
}
