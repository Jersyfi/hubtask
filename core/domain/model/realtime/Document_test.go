// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package realtime

import (
	"errors"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

func TestARefNeedsAKindAndAnIdentifier(t *testing.T) {
	id := shared.MustParseID("01936f2a-7c1e-7000-8000-000000000001")
	cases := []struct {
		name string
		kind string
		id   shared.ID
		ok   bool
	}{
		{"a page", "page", id, true},
		{"a two-word kind", "white_board", id, true},
		{"upper case", "Page", id, false},
		{"one letter", "p", id, false},
		{"a digit", "page2", id, false},
		{"no identifier", "page", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := NewRef(c.kind, c.id)
			if (err == nil) != c.ok {
				t.Errorf("NewRef(%q) = %v, want ok %v", c.kind, err, c.ok)
			}
		})
	}
}

func TestAnUpdateIsBounded(t *testing.T) {
	cases := []struct {
		name string
		size int
		code string
	}{
		{"empty", 0, "realtime.update_empty"},
		{"one byte", 1, ""},
		{"at the bound", MaxUpdateBytes, ""},
		{"past the bound", MaxUpdateBytes + 1, "realtime.update_too_large"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := CheckUpdate(make([]byte, c.size))
			if got := detail(err); got != c.code {
				t.Errorf("CheckUpdate(%d bytes) = %q, want %q", c.size, got, c.code)
			}
		})
	}
}

func TestASnapshotCoversOnlyWhatWasThereAndOnlyMoreThanBefore(t *testing.T) {
	state := []byte{1}
	cases := []struct {
		name    string
		snap    Snapshot
		head    int64
		current int64
		code    string
	}{
		{"the head", Snapshot{UpToSeq: 10, State: state}, 10, 0, ""},
		{"behind the head", Snapshot{UpToSeq: 4, State: state}, 10, 2, ""},
		{"past the head", Snapshot{UpToSeq: 11, State: state}, 10, 0, "realtime.snapshot_beyond_head"},
		{"nothing", Snapshot{UpToSeq: 0, State: state}, 10, 0, "realtime.snapshot_beyond_head"},
		{"the one held", Snapshot{UpToSeq: 5, State: state}, 10, 5, "realtime.snapshot_superseded"},
		{"older than the one held", Snapshot{UpToSeq: 3, State: state}, 10, 5, "realtime.snapshot_superseded"},
		{"empty", Snapshot{UpToSeq: 3}, 10, 0, "realtime.snapshot_empty"},
		{"too large", Snapshot{UpToSeq: 3, State: make([]byte, MaxSnapshotBytes+1)}, 10, 0, "realtime.snapshot_too_large"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := detail(CheckSnapshot(c.snap, c.head, c.current)); got != c.code {
				t.Errorf("CheckSnapshot = %q, want %q", got, c.code)
			}
		})
	}
}

// Of two documents' words only those of one generation are joined; a client of an earlier release
// writes documents of generation 0 alone.
func TestADocumentIsAdmittedToItsOwnGeneration(t *testing.T) {
	missing := Head{}
	old := Head{Exists: true, Seq: 4}
	fresh := Head{Exists: true, Generation: 7, SeedOwed: true}
	seeded := Head{Exists: true, Generation: 7, Seq: 1, SnapshotSeq: 1}
	reset := Head{Exists: true, Generation: 9, Seq: 5, BaseSeq: 5, SeedOwed: true, Cause: CauseRestore}
	resetEmpty := Head{Exists: true, Generation: 9, SeedOwed: true, Cause: CauseErasure}
	reseeded := Head{Exists: true, Generation: 9, Seq: 6, SnapshotSeq: 6, BaseSeq: 5, Cause: CauseRestore}
	cases := []struct {
		name   string
		stated Stated
		head   Head
		text   bool
		want   bool
	}{
		{"none, no row", StatedNone(), missing, false, true},
		{"none, generation 0", StatedNone(), old, true, true},
		{"none, a seed owed", StatedNone(), reset, true, true},
		{"none, seeded", StatedNone(), reseeded, true, true},
		{"known, its generation", StatedKnown(7), seeded, true, true},
		{"known, generation 0", StatedKnown(0), old, true, true},
		{"known, no row", StatedKnown(0), missing, false, false},
		{"known, a seed owed", StatedKnown(7), fresh, false, false},
		{"known, another generation", StatedKnown(7), reseeded, true, false},
		{"legacy, generation 0", StatedLegacy(), old, true, true},
		{"legacy, no row", StatedLegacy(), missing, true, true},
		{"legacy, a blank page never written", StatedLegacy(), fresh, false, true},
		{"legacy, a page with a text", StatedLegacy(), fresh, true, false},
		{"legacy, seeded", StatedLegacy(), seeded, false, false},
		{"legacy, reset", StatedLegacy(), reset, false, false},
		{"legacy, reset before its first update", StatedLegacy(), resetEmpty, false, false},
		{"unannounced, generation 0", Stated{}, old, true, true},
		{"unannounced, no row", Stated{}, missing, false, true},
		{"unannounced, a drawn generation", Stated{}, seeded, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.head.Admits(c.stated, !c.text); got != c.want {
				t.Errorf("Admits = %t, want %t", got, c.want)
			}
		})
	}
	if StatedNone().Unannounced() || StatedKnown(0).Unannounced() || StatedLegacy().Unannounced() || !(Stated{}).Unannounced() {
		t.Error("only a client that says nothing is unannounced")
	}
}

func TestASeedIsBounded(t *testing.T) {
	cases := []struct {
		name  string
		state []byte
		code  string
	}{
		{"nothing", nil, "realtime.snapshot_empty"},
		{"an empty document", []byte{0, 0}, ""},
		{"at the bound", make([]byte, MaxSnapshotBytes), ""},
		{"past the bound", make([]byte, MaxSnapshotBytes+1), "realtime.snapshot_too_large"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := detail(CheckSeed(c.state)); got != c.code {
				t.Errorf("CheckSeed = %q, want %q", got, c.code)
			}
		})
	}
}

func TestAnUpdateOfNothingIsTwoZeroBytes(t *testing.T) {
	for _, c := range []struct {
		data []byte
		want bool
	}{
		{[]byte{0, 0}, true}, {nil, false}, {[]byte{0}, false}, {[]byte{0, 1}, false}, {[]byte{1, 0}, false}, {[]byte{0, 0, 0}, false},
	} {
		if got := IsEmptyUpdate(c.data); got != c.want {
			t.Errorf("IsEmptyUpdate(%v) = %t, want %t", c.data, got, c.want)
		}
	}
}

// The log of the generations before is no backlog of this one.
func TestABacklogIsTheGenerationsOwn(t *testing.T) {
	head := Head{Seq: 5000, SnapshotSeq: 10, BaseSeq: 5000, Generation: 9}
	if head.Backlog() != 0 || head.CompactionDue() || head.Overdue() || head.CheckAppend() != nil || head.Covered() != 5000 {
		t.Errorf("a new generation starts with a backlog of %d", head.Backlog())
	}
	head.Seq, head.SnapshotSeq = 5600, 5001
	if head.Backlog() != 599 || !head.CompactionDue() || head.Covered() != 5001 {
		t.Errorf("a generation past its seed has a backlog of %d, want 599", head.Backlog())
	}
}

func TestCompactionIsDueAfterEnoughUpdates(t *testing.T) {
	if (Head{Seq: CompactAfter - 1}).CompactionDue() {
		t.Error("compaction is due before the bound")
	}
	if !(Head{Seq: CompactAfter + 7, SnapshotSeq: 7}).CompactionDue() {
		t.Error("compaction is not due at the bound past the snapshot")
	}
}

func TestAwarenessIsBounded(t *testing.T) {
	if CheckAwareness(nil) == nil || CheckAwareness(make([]byte, MaxAwarenessBytes+1)) == nil {
		t.Error("an empty or oversized awareness message passed")
	}
	if err := CheckAwareness(make([]byte, MaxAwarenessBytes)); err != nil {
		t.Errorf("an awareness message at the bound was refused: %v", err)
	}
}

func detail(err error) string {
	if err == nil {
		return ""
	}
	var coded *shared.Error
	if errors.As(err, &coded) {
		return coded.DetailCode
	}
	return err.Error()
}

// A log no writer compacts is watched past five rounds of compaction and refuses new updates past
// ten, so it cannot grow without bound; a snapshot is always taken and lifts the refusal.
func TestALogNobodyCompactsIsBounded(t *testing.T) {
	cases := []struct {
		name          string
		head          Head
		due, overdue  bool
		appendRefused bool
	}{
		{"fresh", Head{Seq: 10}, false, false, false},
		{"due", Head{Seq: CompactAfter}, true, false, false},
		{"past the alarm", Head{Seq: 120 + BacklogAlarm, SnapshotSeq: 120}, true, true, false},
		{"at the ceiling", Head{Seq: 7 + MaxUncompacted, SnapshotSeq: 7}, true, true, true},
		{"compacted again", Head{Seq: 7 + MaxUncompacted, SnapshotSeq: MaxUncompacted}, false, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.head.CompactionDue() != c.due || c.head.Overdue() != c.overdue {
				t.Errorf("due %v overdue %v, want %v %v", c.head.CompactionDue(), c.head.Overdue(), c.due, c.overdue)
			}
			err := c.head.CheckAppend()
			if (err != nil) != c.appendRefused {
				t.Fatalf("CheckAppend = %v, want refused %v", err, c.appendRefused)
			}
			var coded *shared.Error
			if err != nil && (!errors.Is(err, shared.ErrConflict) || !errors.As(err, &coded) || coded.DetailCode != "realtime.compaction_overdue") {
				t.Errorf("refused with %v", err)
			}
		})
	}
	if c := (Head{Seq: 900, SnapshotSeq: 100}); c.Backlog() != 800 {
		t.Errorf("backlog %d", c.Backlog())
	}
}

// A save of the owner's text is held to the generation it was written under; a first-party client
// that names none is one of before generations were kept, and a script writes as it always did.
func TestASaveIsHeldToItsGeneration(t *testing.T) {
	named := func(generation int64) Save { return Save{Generation: &generation, FirstParty: true} }
	seven := Head{Exists: true, Generation: 7}
	owed := Head{Exists: true, Generation: 7, SeedOwed: true}
	old := Head{Exists: true}
	for name, c := range map[string]struct {
		head Head
		save Save
		want bool
	}{
		"its own generation":                  {seven, named(7), true},
		"the generation before":               {seven, named(6), false},
		"generation 0 after a reset":          {seven, named(0), false},
		"a generation that owes its seed":     {owed, named(7), false},
		"a document that is gone":             {Head{}, named(0), false},
		"generation 0 while it stands":        {old, named(0), true},
		"a first party naming none, reset":    {seven, Save{FirstParty: true}, false},
		"a first party naming none, before":   {old, Save{FirstParty: true}, true},
		"a first party naming none, no row":   {Head{}, Save{FirstParty: true}, true},
		"a script on a reset document":        {seven, Save{}, true},
		"a script while the seed is owed":     {owed, Save{}, true},
		"a script naming a generation before": {seven, Save{Generation: named(6).Generation}, false},
	} {
		if got := c.head.AdmitsSave(c.save); got != c.want {
			t.Errorf("%s: %t, want %t", name, got, c.want)
		}
	}
}
