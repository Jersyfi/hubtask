// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build race

package reference_test

// raceSlowdown is how much slower the race build with atomic coverage, which gate-unit runs, reads
// a text of brackets: 1 MiB took 67 ms of CPU plain and 2.2 s there (2026-12-15, best of five), and
// 6.2 s on a CI runner, past the plain ceiling. The ceiling is the plain one in the plain build's
// time.
const raceSlowdown = 33
