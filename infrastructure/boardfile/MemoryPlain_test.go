// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build !race

package boardfile

// Outside the race build the decoders take what the rule grants (MemoryRace_test.go).
const (
	raceAllocated = 0
	raceHeld      = 0
)
