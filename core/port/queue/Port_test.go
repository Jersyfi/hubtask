// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package queue

import (
	"fmt"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// The one decision the port makes on its own: whether a failure now is the last one. It sits here
// rather than in the runner because the dead letter and the retry read the same answer, and two
// readings of "have the attempts run out" that disagree is how a job is retried forever.
func TestTheLastAttemptIsTheOneThatUsesUpTheBudget(t *testing.T) {
	cases := []struct {
		name        string
		attempts    int
		maxAttempts int
		want        bool
	}{
		{"the first of eight", 1, 8, false},
		{"the seventh of eight", 7, 8, false},
		{"the eighth of eight", 8, 8, true},
		// A job whose budget was lowered while it was waiting is over its allowance, not owed
		// another round.
		{"beyond the budget", 9, 8, true},
		// One attempt means no retry, which is the honest reading of a job that may not be
		// repeated at all.
		{"a single attempt", 1, 1, true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			job := Job{Attempts: c.attempts, MaxAttempts: c.maxAttempts}
			if got := job.LastAttempt(); got != c.want {
				t.Errorf("LastAttempt() = %v for attempt %d of %d, want %v",
					got, c.attempts, c.maxAttempts, c.want)
			}
		})
	}
}

// A ladder change at the workspace may leave out a level used in hundreds of collections; the
// dedupe key goes into a unique btree whose tuples PostgreSQL bounds at 2 704 bytes, so it stays
// short however many steps the job carries, and still tells two different jobs apart.
func TestALevelMoveKeyStaysBoundedAndDistinct(t *testing.T) {
	tenant, layer := shared.ID("00000000-0000-0000-0000-00000000000a"), shared.ID("")
	steps := func(n int, to string) []LevelMoveStep {
		out := make([]LevelMoveStep, 0, n)
		for i := range n {
			out = append(out, LevelMoveStep{
				Collection: shared.ID(fmt.Sprintf("00000000-0000-0000-0000-%012d", i)),
				Shape:      "TASK", From: "phase", To: to,
			})
		}
		return out
	}
	many := LevelMove(tenant, layer, steps(400, "task"), nil)
	if len(many.DedupeKey) > 200 {
		t.Fatalf("a move of 400 collections keys %d bytes, want at most 200", len(many.DedupeKey))
	}
	if again := LevelMove(tenant, layer, steps(400, "task"), nil); again.DedupeKey != many.DedupeKey {
		t.Fatal("the same move keys differently twice")
	}
	if other := LevelMove(tenant, layer, steps(400, "story"), nil); other.DedupeKey == many.DedupeKey {
		t.Fatal("two different moves share a key")
	}
	if fewer := LevelMove(tenant, layer, steps(399, "task"), nil); fewer.DedupeKey == many.DedupeKey {
		t.Fatal("a move of fewer collections shares the key")
	}
}
