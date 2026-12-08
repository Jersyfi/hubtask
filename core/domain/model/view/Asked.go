// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package view

import (
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// Asked is what a use case learnt of the asker for a key the statement cannot answer alone: whose
// time `time_logged` counts, which entries are `critical` and what each `level` key stands for.
// The permission questions behind it are the application layer's (rule 2); the statement only
// binds the answer.
type Asked struct {
	// Sight is whose time a time_logged leaf counts.
	Sight TimeSight
	// Critical are the entries on the critical path of the plan the query reaches.
	Critical []shared.ID
	// Levels are the workspace's levels in rank order, which a level leaf looks its keys up in.
	Levels []LevelRef
	// Readable are the parents among a parent leaf's values that the reader may read, asked per
	// entry as S1 asks it: a part matches its parent in another place only then (UC-WRK-48).
	// Nil on a parent leaf is no answer; empty reads none.
	Readable []shared.ID
	// Collections are the collections the reader reads: an ancestor leaf follows a part to its
	// parent in another place only in one of them. Nil reads none.
	Collections []shared.ID
	// Due are the reader's moments a due_bucket leaf compares against.
	Due DueMoments
}

// LevelRef is a level as a statement compares it: an entry stands on it when its shape is Shape
// and its stored level is Stored - empty for a system level, which an entry stores as no level.
type LevelRef struct {
	Key    string
	Shape  work.ItemType
	Stored string
}

// LevelRefOf is the reference of a level definition.
func LevelRefOf(level work.LevelDefinition) LevelRef {
	ref := LevelRef{Key: level.Key, Shape: level.Shape}
	if !level.System {
		ref.Stored = level.Key
	}
	return ref
}

// Level looks a key up; a key no level has is no reference, and matches nothing.
func (a Asked) Level(key string) (LevelRef, bool) {
	for _, ref := range a.Levels {
		if ref.Key == key {
			return ref, true
		}
	}
	return LevelRef{}, false
}

// Needs is what a tree asks of the use case before it can be compiled.
type Needs struct {
	Time     bool
	Critical bool
	// Levels is whether a level leaf needs the workspace's levels.
	Levels bool
	// Readable is whether a parent leaf needs the parents the reader may read.
	Readable bool
	// Collections is whether an ancestor leaf needs the collections the reader reads;
	// CollectionsFor names the first such leaf's field.
	Collections    bool
	CollectionsFor string
	// Due is whether a due_bucket leaf needs the reader's moments.
	Due bool
	// Groups are the group placeholders the tree names, each once.
	Groups []Placeholder
}

// Any reports whether the tree needs anything.
func (n Needs) Any() bool {
	return n.Time || n.Critical || n.Levels || n.Readable || n.Collections || n.Due || len(n.Groups) > 0
}

// NeedsOf walks a tree, resolved or not, for what it asks.
func NeedsOf(node *Node) Needs {
	var needs Needs
	if node == nil {
		return needs
	}
	seen := map[string]bool{}
	var walk func(Node)
	walk = func(n Node) {
		if !n.IsLeaf() {
			for _, child := range n.Nodes {
				walk(child)
			}
			return
		}
		switch n.Field.Name {
		case FieldTimeLogged:
			needs.Time = true
		case FieldCritical:
			needs.Critical = true
		case FieldLevel:
			needs.Levels = true
		case FieldParent:
			needs.Readable = true
		case FieldDueBucket:
			needs.Due = true
		}
		if _, ancestor := AncestorField(n.Field.Name); ancestor {
			if !needs.Collections {
				needs.CollectionsFor = n.Field.Name
			}
			needs.Levels, needs.Collections = true, true
		}
		for _, value := range n.Values {
			kind := value.Placeholder.Kind
			if (kind == PlaceholderMyGroups || kind == PlaceholderGroup) && !seen[value.Placeholder.GroupKey()] {
				seen[value.Placeholder.GroupKey()] = true
				needs.Groups = append(needs.Groups, value.Placeholder)
			}
		}
	}
	walk(*node)
	return needs
}

// Answer fills every time_logged, critical and level leaf with what the use case learnt; a tree
// without one comes back unchanged. A critical leaf becomes a question of membership in the path:
// `critical = true` keeps the entries on it, `critical = false` (or NEQ true) the others.
func (n Node) Answer(asked Asked) Node {
	if !n.IsLeaf() {
		answered := Node{Op: n.Op, Nodes: make([]Node, 0, len(n.Nodes))}
		for _, child := range n.Nodes {
			answered.Nodes = append(answered.Nodes, child.Answer(asked))
		}
		return answered
	}
	_, ancestor := AncestorField(n.Field.Name)
	switch {
	case n.Field.Name == FieldTimeLogged, n.Field.Name == FieldCritical, n.Field.Name == FieldLevel, ancestor:
		answer := asked
		n.Asked = &answer
	}
	return n
}

// answerCollections fills every ancestor leaf with the collections the reader reads, keeping what
// the leaf was answered before.
func (n Node) answerCollections(readable []shared.ID) Node {
	if !n.IsLeaf() {
		answered := Node{Op: n.Op, Nodes: make([]Node, 0, len(n.Nodes))}
		for _, child := range n.Nodes {
			answered.Nodes = append(answered.Nodes, child.answerCollections(readable))
		}
		return answered
	}
	if _, ancestor := AncestorField(n.Field.Name); ancestor {
		answer := Asked{}
		if n.Asked != nil {
			answer = *n.Asked
		}
		answer.Collections = append([]shared.ID{}, readable...)
		n.Asked = &answer
	}
	return n
}

// NeedsCollections reports whether the query follows a part to its parent in another place: an
// ancestor leaf, or a grouping by parent or by ancestor.
func (s Spec) NeedsCollections() bool { return s.CollectionsAskedBy() != "" }

// CollectionsAskedBy names the field that asks for the readable collections, the grouping before
// a leaf, or is empty where none does - so a door that cannot answer names what it refuses.
func (s Spec) CollectionsAskedBy() string {
	if _, ancestor := AncestorField(s.GroupBy.Field.Name); ancestor || s.GroupBy.Field.Name == FieldParent {
		return s.GroupBy.Field.Name
	}
	return NeedsOf(s.Filter).CollectionsFor
}

// AnswerCollections fills every ancestor leaf and a grouping by parent or by ancestor with the
// collections the reader reads.
func (s Spec) AnswerCollections(readable []shared.ID) Spec {
	if NeedsOf(s.Filter).Collections {
		answered := s.Filter.answerCollections(readable)
		s.Filter = &answered
	}
	if _, ancestor := AncestorField(s.GroupBy.Field.Name); ancestor || s.GroupBy.Field.Name == FieldParent {
		s.GroupBy.Readable = append([]shared.ID{}, readable...)
	}
	return s
}

// ParentsNamed are the parents the tree's parent leaves name, each once.
func ParentsNamed(node *Node) []shared.ID {
	var named []shared.ID
	if node == nil {
		return named
	}
	seen := map[shared.ID]bool{}
	var walk func(Node)
	walk = func(n Node) {
		for _, child := range n.Nodes {
			walk(child)
		}
		if !n.IsLeaf() || n.Field.Name != FieldParent {
			return
		}
		for _, value := range n.Values {
			if !value.ID.IsZero() && !seen[value.ID] {
				seen[value.ID] = true
				named = append(named, value.ID)
			}
		}
	}
	walk(*node)
	return named
}

// AnswerReadable fills every parent leaf with the parents the reader may read, and nothing else.
func (n Node) AnswerReadable(readable []shared.ID) Node {
	if !n.IsLeaf() {
		answered := Node{Op: n.Op, Nodes: make([]Node, 0, len(n.Nodes))}
		for _, child := range n.Nodes {
			answered.Nodes = append(answered.Nodes, child.AnswerReadable(readable))
		}
		return answered
	}
	if n.Field.Name == FieldParent {
		n.Asked = &Asked{Readable: append([]shared.ID{}, readable...)}
	}
	return n
}

// CriticalWanted reports whether a critical leaf keeps the entries on the path.
func (n Node) CriticalWanted() bool {
	on := len(n.Values) == 1 && n.Values[0].Bool
	if n.Op == OpNeq {
		return !on
	}
	return on
}

// NeedsLevels reports whether the query names a level, as a leaf or as its grouping.
func (s Spec) NeedsLevels() bool {
	_, ancestor := AncestorField(s.GroupBy.Field.Name)
	return NeedsOf(s.Filter).Levels || s.GroupBy.Field.Name == FieldLevel || ancestor
}

// AnswerLevels fills every level leaf of the filter with all the workspace's levels and a grouping
// by level with grouped, the levels in rank order whose entries the scope can hold.
func (s Spec) AnswerLevels(all, grouped []LevelRef) Spec {
	if NeedsOf(s.Filter).Levels {
		answered := s.Filter.Answer(Asked{Levels: all})
		s.Filter = &answered
	}
	if s.GroupBy.Field.Name == FieldLevel {
		s.GroupBy.Levels = grouped
	}
	if key, ancestor := AncestorField(s.GroupBy.Field.Name); ancestor {
		s.GroupBy.Levels = nil
		if ref, found := (Asked{Levels: all}).Level(key); found {
			s.GroupBy.Levels = []LevelRef{ref}
		}
	}
	return s
}

// ChoosesLevel reports whether the filter keeps only entries of named levels - a level leaf with
// EQ or IN, alone or beside others under AND. A collection's list then reads that level at every
// depth instead of its top entries.
func ChoosesLevel(filter *Node) bool {
	if filter == nil {
		return false
	}
	chosen := func(n Node) bool {
		return n.IsLeaf() && n.Field.Name == FieldLevel && (n.Op == OpEq || n.Op == OpIn)
	}
	if chosen(*filter) {
		return true
	}
	if filter.IsLeaf() || filter.Op != OpAnd {
		return false
	}
	for _, child := range filter.Nodes {
		if chosen(child) {
			return true
		}
	}
	return false
}
