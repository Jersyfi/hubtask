// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build !race

package reference_test

// Outside the race build the ceiling is the plain one (ReferenceRace_test.go).
const raceSlowdown = 1
