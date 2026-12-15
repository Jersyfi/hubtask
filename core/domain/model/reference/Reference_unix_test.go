// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build unix

package reference_test

import (
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/reference"
)

// A text of brackets is read in linear time: eight times the brackets take about eight times as
// long, where a search that read each bracket's label to the text's end takes sixty-four; the bar
// of twenty-four leaves three times the room either way. The text holds a reference, so that its
// labels past the bound are searched on (shortLabel). The process's own CPU time is measured, not
// the clock, so that other processes on a loaded machine do not count, and each size is judged by
// its best of five runs, taken in turn. Written into RE2's pattern, the bound took 10 s of CPU for
// 1 MiB, linear but slow; the ceiling of 3 s, some forty times today's, holds that, in the race
// build as many times longer as that build is slower (raceSlowdown).
func TestExtractReadsBracketsInLinearTime(t *testing.T) {
	address := "](hubtask:entry/" + entry.String() + ")"
	small, large := strings.Repeat("[", 1<<17)+address, strings.Repeat("[", 1<<20)+address
	took := func(text string) time.Duration {
		start := cpuTime(t)
		reference.Extract(text)
		return cpuTime(t) - start
	}
	bestSmall, bestLarge := time.Duration(1<<62), time.Duration(1<<62)
	for range 5 {
		bestSmall, bestLarge = min(bestSmall, took(small)), min(bestLarge, took(large))
	}
	if bestLarge > 24*bestSmall || bestLarge > raceSlowdown*3*time.Second {
		t.Errorf("1 MiB of brackets took %v of CPU, an eighth of it %v", bestLarge, bestSmall)
	}
}

// cpuTime is the CPU time this process has spent in user mode; Getrusage is why the file is unix only.
func cpuTime(t *testing.T) time.Duration {
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		t.Fatal(err)
	}
	return time.Duration(usage.Utime.Nano())
}
