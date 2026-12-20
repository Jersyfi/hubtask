// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build race

package reference_test

// raceSlowdown is how much slower Extract runs in the race build with atomic coverage (gate-unit):
// 1 MiB of brackets took 67 ms of CPU plain and 2.2 s in it, locally, best of five (2026-12-15).
// It scales the whole ceiling; the ratio check, which it leaves alone, proves linear time there.
const raceSlowdown = 33
