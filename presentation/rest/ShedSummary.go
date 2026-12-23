// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package rest

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

// ShedSummary writes what load shedding refused as one line per scope, workspace and minute,
// with the count, instead of a line per refused call: a storm is refused thousands of times a
// second, and a line each would be the load the refusal avoids (observability-reliability.md
// §3.1, §6). A refused call's request ID leads to its minute's line by time.
//
// The workspace is its ID, never a bearer or a path: the line holds no user content (rule 10).
type ShedSummary struct {
	now    func() time.Time
	mutex  sync.Mutex
	minute time.Time
	counts map[shedKey]int
	// ended holds the lines of minutes a refusal closed, until Flush writes them.
	ended []shedLine
}

type shedKey struct{ scope, workspace string }

// NewShedSummary takes the server's clock, so a test sets the time.
func NewShedSummary(now func() time.Time) *ShedSummary {
	return &ShedSummary{now: now, counts: map[shedKey]int{}}
}

// refused counts one refusal; workspace is empty where the stage does not know it.
func (s *ShedSummary) refused(scope, workspace string) {
	if s == nil {
		return
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.ended = append(s.ended, s.turn(s.now())...)
	s.counts[shedKey{scope: scope, workspace: workspace}]++
}

// Flush writes the lines of every minute that has ended. The server calls it on a timer, so a
// refused call never writes, and a minute is written although no refusal follows it.
func (s *ShedSummary) Flush(ctx context.Context) {
	if s == nil {
		return
	}
	s.mutex.Lock()
	ended := append(s.ended, s.turn(s.now())...)
	s.ended = nil
	s.mutex.Unlock()
	writeShedLines(ctx, ended)
}

// Close writes the ended minutes and the open one. The server calls it once its API has drained,
// so the refusals of the last minute leave a line too.
func (s *ShedSummary) Close(ctx context.Context) {
	if s == nil {
		return
	}
	s.mutex.Lock()
	lines := append(s.ended, s.turn(s.now())...)
	for key, count := range s.counts {
		lines = append(lines, shedLine{minute: s.minute, key: key, count: count})
	}
	s.ended = nil
	clear(s.counts)
	s.mutex.Unlock()
	writeShedLines(ctx, lines)
}

type shedLine struct {
	minute time.Time
	key    shedKey
	count  int
}

// turn closes the counted minute when now is past it and hands its lines back to be written
// outside the lock.
func (s *ShedSummary) turn(now time.Time) []shedLine {
	minute := now.Truncate(time.Minute)
	if minute.Equal(s.minute) {
		return nil
	}
	if len(s.counts) == 0 {
		s.minute = minute
		return nil
	}
	ended := make([]shedLine, 0, len(s.counts))
	for key, count := range s.counts {
		ended = append(ended, shedLine{minute: s.minute, key: key, count: count})
	}
	s.minute = minute
	clear(s.counts)
	return ended
}

func writeShedLines(ctx context.Context, lines []shedLine) {
	for _, line := range lines {
		attrs := []slog.Attr{
			slog.String("scope", line.key.scope),
			slog.String("minute", line.minute.UTC().Format(time.RFC3339)),
			slog.Int("refused", line.count),
		}
		if line.key.workspace != "" {
			attrs = append(attrs, slog.String("tenant_id", line.key.workspace))
		}
		slog.LogAttrs(ctx, slog.LevelWarn, "load shedding refused calls", attrs...)
	}
}
