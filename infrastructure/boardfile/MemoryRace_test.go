// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build race

package boardfile

// What a JSON reader allocates more per byte in the race build, which packs no small objects and
// drops pooled decoders at random: each token's string or number costs up to twice its plain size.
// Measured over three runs of the two TestEvery…ReaderStaysWithinItsMemory tests under
// `go test -race -covermode=atomic -v` (2026-12-15), growth from small to large, 448 KiB to
// 1.75 MiB for most shapes: only JSON Canvas files an edge names, read twice (10.83 bytes a byte in
// all, 7.62 plain), and an SVG's board of unknown members of whole numbers (9.42, 5.21 plain) pass
// the plain bound of 9 in all; no XML reader passes its 8 (6.32 at most). Allocation in all varied
// by at most 0.01 between runs, so the next whole number covers it.
const raceTokens = 2
