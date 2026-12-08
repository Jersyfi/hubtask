// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build race

package boardfile

// What encoding/xml and encoding/json alone take more per byte in the race build, which turns off
// the allocator's packing of small objects and compiles `append(s, make(…)...)` without its
// optimisation, measured with the decoders alone over the shapes of the memory tests at 1 and 4 MiB.
// Allocated in all: encoding/xml up to 4 more (a name or an HTML value of the whole size: 5 a byte,
// 9 in the race build; a carried board 3 more a walk), encoding/json's tokens 3 (a JSON Canvas read
// twice: 5.4, 8.4). Held at once: encoding/xml up to 3.3 more (an outline's HTML of the whole size:
// 3.0, 6.3).
const (
	raceAllocated = 4
	raceHeld      = 4
)
