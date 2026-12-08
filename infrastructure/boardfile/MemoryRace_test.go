// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build race

package boardfile

// What a JSON reader allocates more per byte in the race build, which packs no small objects and
// drops pooled decoders at random: each token's string or number costs up to twice its plain size.
// Measured over five runs of `go test -race -covermode=atomic -v ./infrastructure/boardfile/`
// (2026-12-08), growth from 1.75 to 7 MiB: only JSON Canvas files an edge names, read twice
// (10.61 bytes a byte in all, 7.76 plain) and an SVG's board of unknown members of whole numbers
// (9.42, 5.21 plain) pass the plain bound of 9; no shape holds more at once than the plain bound,
// and no XML reader passes either bound. Allocation in all varied by at most 0.01 between runs,
// so the next whole number covers it.
const raceTokens = 2
