// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard_test

import (
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

func minter() func() string {
	n := 0
	return func() string { n++; return "link" + strconv.Itoa(n) }
}

func shapesByID(elements []whiteboard.Element) map[string]whiteboard.Element {
	out := map[string]whiteboard.Element{}
	for _, e := range elements {
		out[e.ID] = e
	}
	return out
}

func TestATreeIsLaidOutToTheRight(t *testing.T) {
	roots := []whiteboard.Tree{
		{ID: "root", Words: "Plan", Children: []whiteboard.Tree{
			{ID: "a", Words: "A", Children: []whiteboard.Tree{{ID: "a1", Words: "A1"}, {ID: "a2", Words: "A2"}}},
			{ID: "b", Words: strings.Repeat("long words ", 10)},
		}},
		{ID: "second", Words: "Second root"},
	}
	var report whiteboard.Report
	elements := whiteboard.LayOutTree(roots, &report, minter())
	at := shapesByID(elements)
	if len(elements) != 6+4 {
		t.Fatalf("six shapes and four connectors, got %d objects", len(elements))
	}
	root, a, a1, a2, b, second := at["root"], at["a"], at["a1"], at["a2"], at["b"], at["second"]
	for _, check := range []struct {
		name string
		got  float64
		want float64
	}{
		{"depth 0 at x 0", root.X, 0}, {"depth 1 at x 300", a.X, 300}, {"depth 2 at x 600", a1.X, 600},
		{"the first leaf on top", a1.Y, 0}, {"the next leaf 24 below", a2.Y, 56 + 24},
		{"a parent centred on its children", a.Y + a.Height/2, (a1.Y + a1.Height/2 + a2.Y + a2.Height/2) / 2},
		{"a leaf of many words is taller", b.Height, 56 + 20*4},
		{"the next sibling below the leaves", b.Y, a2.Y + 56 + 24},
		{"the second root 80 below the first", second.Y, b.Y + b.Height + 80},
		{"a node is 220 wide", root.Width, 220},
	} {
		if check.got != check.want {
			t.Errorf("%s: got %v, want %v", check.name, check.got, check.want)
		}
	}
	if root.Shape != whiteboard.ShapeRounded || root.TextSize != 18 || a.TextSize != 14 {
		t.Fatalf("root %+v, a %+v", root, a)
	}
	link := at["link1"]
	if link.Kind != whiteboard.KindConnector || link.FromSide != whiteboard.SideRight || link.ToSide != whiteboard.SideLeft ||
		link.Route != whiteboard.RouteCurved || link.End != whiteboard.HeadNone {
		t.Fatalf("connector %+v", link)
	}
	if child := at[link.To]; link.X != at[link.From].X+220 || link.X+link.Width != child.X {
		t.Fatalf("the connector runs from the parent's right to the child's left: %+v", link)
	}
	if report.Count(whiteboard.ReportDepthFlattened) != 0 {
		t.Fatal("nothing was flattened")
	}
}

func TestATallParentPushesTheNextSiblingDown(t *testing.T) {
	roots := []whiteboard.Tree{{ID: "r", Children: []whiteboard.Tree{
		{ID: "tall", Words: strings.Repeat("x", 22*10), Children: []whiteboard.Tree{{ID: "small"}}},
		{ID: "next"},
	}}}
	var report whiteboard.Report
	at := shapesByID(whiteboard.LayOutTree(roots, &report, minter()))
	tall, next := at["tall"], at["next"]
	if tall.Y < 0 || next.Y != tall.Y+tall.Height+24 {
		t.Fatalf("tall at %v (%v high), next at %v", tall.Y, tall.Height, next.Y)
	}
}

func TestLevelsBelowThirtyTwoAreAttachedThere(t *testing.T) {
	deepest := whiteboard.Tree{ID: "n40"}
	for depth := 39; depth >= 0; depth-- {
		deepest = whiteboard.Tree{ID: "n" + strconv.Itoa(depth), Children: []whiteboard.Tree{deepest}}
	}
	var report whiteboard.Report
	elements := whiteboard.LayOutTree([]whiteboard.Tree{deepest}, &report, minter())
	at := shapesByID(elements)
	if at["n40"].X != 32*300 || at["n33"].X != 32*300 || at["n32"].X != 32*300 {
		t.Fatalf("n32 %v, n33 %v, n40 %v", at["n32"].X, at["n33"].X, at["n40"].X)
	}
	if report.Count(whiteboard.ReportDepthFlattened) != 8 {
		t.Fatalf("flattened %d", report.Count(whiteboard.ReportDepthFlattened))
	}
	if len(elements) != 41+40 {
		t.Fatalf("every node keeps its connector: %d objects", len(elements))
	}
}

func TestALaidOutTreeIsAValidScene(t *testing.T) {
	roots := []whiteboard.Tree{{ID: "r", Words: "Root", Children: []whiteboard.Tree{{ID: "c", Words: "Child"}}}}
	var report whiteboard.Report
	scene := whiteboard.Scene{Elements: whiteboard.LayOutTree(roots, &report, minter())}
	if _, err := whiteboard.CheckScene(scene, asWritten{}); err != nil {
		t.Fatalf("CheckScene: %v", err)
	}
}

// TestAChainOfTheNodeBoundIsLaidOutInLinearMemory: a chain of 2,500 nodes is flattened below the
// deepest level node by node, never by copying the rest of the chain at each level.
func TestAChainOfTheNodeBoundIsLaidOutInLinearMemory(t *testing.T) {
	chain := whiteboard.Tree{ID: "n0", Words: "n"}
	for i := 1; i < whiteboard.MaxOutlineNodes; i++ {
		chain = whiteboard.Tree{ID: "n" + strconv.Itoa(i), Words: "n", Children: []whiteboard.Tree{chain}}
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	var report whiteboard.Report
	elements := whiteboard.LayOutTree([]whiteboard.Tree{chain}, &report, minter())
	runtime.ReadMemStats(&after)
	if len(elements) != 2*whiteboard.MaxOutlineNodes-1 {
		t.Fatalf("%d objects", len(elements))
	}
	const limit = 16 << 20
	if total := after.TotalAlloc - before.TotalAlloc; total > limit {
		t.Fatalf("allocated %d MiB; the bound is %d MiB", total>>20, limit>>20)
	}
}
