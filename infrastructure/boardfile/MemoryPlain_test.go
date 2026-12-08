// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build !race

package boardfile

// Outside the race build a JSON reader is held to the rule alone (MemoryRace_test.go).
const raceTokens = 0
