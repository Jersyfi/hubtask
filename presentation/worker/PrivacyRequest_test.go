// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package worker

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/privacy"
	service "github.com/Jersyfi/hubtask/core/application/service/privacy"
	domain "github.com/Jersyfi/hubtask/core/domain/model/privacy"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/queue"
)

// The privacy job's two answers beyond success: a case this job sets waiting ends the job refused
// with its reason, never retried (UC-PRV-03 check 5); and the dead letter sets the case waiting
// with the attempts made (UC-PRV-03 check 15).

var dsrID = shared.MustParseID("0192f000-0000-7000-8000-0000000000e1")

// casesDouble is the privacy cases with the one case under test.
type casesDouble struct {
	repository.Requests
	request domain.Request
	blocked []domain.Request
}

func (c *casesDouble) Find(context.Context, shared.ID) (domain.Request, error) {
	return c.request, nil
}

func (c *casesDouble) Block(_ context.Context, request domain.Request) (bool, error) {
	if c.request.Status != domain.StatusInProgress {
		return false, nil
	}
	c.blocked = append(c.blocked, request)
	c.request = request
	return true, nil
}

type trailDouble struct{ entries []audit.Entry }

func (t *trailDouble) Append(_ context.Context, entry audit.Entry) error {
	t.entries = append(t.entries, entry)
	return nil
}

func privacyJob(attempts int) queue.Job {
	return queue.Job{
		ID: jobID, Kind: queue.KindPrivacyRequest, TenantID: tenantID,
		Payload:  map[string]any{"request_id": dsrID.String()},
		Attempts: attempts, MaxAttempts: attempts,
	}
}

// A case another writer set waiting before the job ran is not this job's to answer: the job did
// nothing and ends without the case's reason, which belongs to the job that met it.
func TestACaseFoundWaitingEndsTheJobWithNothingDone(t *testing.T) {
	refusal, err := domain.RefusalOf(domain.CodeErasureBlockedByRule, map[string]string{"rules": "2"}, now)
	if err != nil {
		t.Fatalf("refusal: %v", err)
	}
	cases := &casesDouble{request: domain.Request{
		ID: dsrID, Kind: domain.KindErasure, Status: domain.StatusBlocked, Refusal: refusal,
	}}
	handler := PrivacyRequest{Performer: service.Performer{
		Requests: cases, Audit: &trailDouble{}, UnitOfWork: passthroughWork{}, Clock: clock.Fixed(now),
	}}

	result, err := handler.Run(context.Background(), privacyJob(1))
	if err != nil {
		t.Fatalf("a waiting case failed the job: %v", err)
	}
	if result.Refusal != nil {
		t.Errorf("the job answered the case's own reason as its own: %+v", result.Refusal)
	}
}

// A case this job set waiting ends the job refused with its reason, never retried
// (UC-PRV-03 check 5).
func TestTheJobsOwnWaitEndsItRefusedWithItsReason(t *testing.T) {
	refusal, err := domain.RefusalOf(domain.CodeErasureBlockedByRule, map[string]string{"rules": "2"}, now)
	if err != nil {
		t.Fatalf("refusal: %v", err)
	}
	lines := logged(t)
	result := resultOf(context.Background(), service.Performed{
		Request: domain.Request{ID: dsrID, Kind: domain.KindErasure, Status: domain.StatusBlocked, Refusal: refusal},
		Acted:   true,
	})
	if result.Refusal == nil || result.Refusal.Code != domain.CodeErasureBlockedByRule ||
		result.Refusal.Params["rules"] != "2" {
		t.Errorf("the job ended with %+v", result.Refusal)
	}
	// The log says the case waits, with the refusal's code, and never that it was carried out.
	logLine := lines.String()
	if !strings.Contains(logLine, "code="+domain.CodeErasureBlockedByRule) ||
		strings.Contains(logLine, "carried out") {
		t.Errorf("logged %q", logLine)
	}
}

func TestTheDeadLetterSetsTheErasureWaiting(t *testing.T) {
	cases := &casesDouble{request: domain.Request{
		ID: dsrID, Kind: domain.KindErasure, Status: domain.StatusInProgress,
	}}
	trail := &trailDouble{}
	handler := PrivacyRequest{Performer: service.Performer{
		Requests: cases, Audit: trail, UnitOfWork: passthroughWork{}, Clock: clock.Fixed(now),
	}}
	var _ queue.Releaser = handler

	handler.Release(context.Background(), privacyJob(5))

	if len(cases.blocked) != 1 {
		t.Fatalf("blocked %d times, want once", len(cases.blocked))
	}
	got := cases.blocked[0].Refusal
	if got.Code != domain.CodeErasureGaveUp || got.Params["attempts"] != 5 {
		t.Errorf("the case waits with %+v", got)
	}
	if len(trail.entries) != 1 || trail.entries[0].Action != service.BlockedAction {
		t.Errorf("the trail holds %+v", trail.entries)
	}
}

// logged captures what the handler writes to the log while the test runs.
func logged(t *testing.T) *bytes.Buffer {
	t.Helper()
	var lines bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&lines, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &lines
}

// failingCases refuses every read, with a message that must not reach the log (rule 10).
type failingCases struct{ repository.Requests }

func (failingCases) Find(context.Context, shared.ID) (domain.Request, error) {
	return domain.Request{}, shared.ErrUnavailable.WithCause(errors.New("anna@example.org"))
}

// A release that fails logs the problem's code, never the error's text.
func TestAFailedReleaseLogsOnlyItsCode(t *testing.T) {
	lines := logged(t)
	handler := PrivacyRequest{Performer: service.Performer{
		Requests: failingCases{}, Audit: &trailDouble{}, UnitOfWork: passthroughWork{},
		Clock: clock.Fixed(now),
	}}

	handler.Release(context.Background(), privacyJob(5))

	if strings.Contains(lines.String(), "anna@example.org") ||
		!strings.Contains(lines.String(), "error=dependency_unavailable") {
		t.Errorf("the log reads %s", lines.String())
	}
}

// A job that finds its case already moved on logs that it did nothing, with the case's state;
// never "carried out", and never the case's reason as its own.
func TestACaseFoundMovedOnIsLoggedAsLeftAlone(t *testing.T) {
	lines := logged(t)
	refusal, _ := domain.RefusalOf(domain.CodeErasureGaveUp, map[string]string{"attempts": "1"}, now)
	cases := &casesDouble{request: domain.Request{
		ID: dsrID, Kind: domain.KindErasure, Status: domain.StatusBlocked, Refusal: refusal,
	}}
	handler := PrivacyRequest{Performer: service.Performer{
		Requests: cases, Audit: &trailDouble{}, UnitOfWork: passthroughWork{}, Clock: clock.Fixed(now),
	}}

	if _, err := handler.Run(context.Background(), privacyJob(1)); err != nil {
		t.Fatalf("running: %v", err)
	}
	if strings.Contains(lines.String(), "carried out") || strings.Contains(lines.String(), "waits") ||
		!strings.Contains(lines.String(), "had moved on") ||
		!strings.Contains(lines.String(), "status="+string(domain.StatusBlocked)) {
		t.Errorf("the log reads %s", lines.String())
	}
}

// A job reclaimed after its worker died goes to the dead letter one attempt past its budget; the
// case says the attempts the budget allowed, not one more.
func TestAReclaimedJobSetsTheCaseWaitingWithItsBudget(t *testing.T) {
	cases := &casesDouble{request: domain.Request{
		ID: dsrID, Kind: domain.KindErasure, Status: domain.StatusInProgress,
	}}
	handler := PrivacyRequest{Performer: service.Performer{
		Requests: cases, Audit: &trailDouble{}, UnitOfWork: passthroughWork{}, Clock: clock.Fixed(now),
	}}
	job := privacyJob(5)
	job.Attempts = job.MaxAttempts + 1

	handler.Release(context.Background(), job)

	if len(cases.blocked) != 1 || cases.blocked[0].Refusal.Params["attempts"] != 5 {
		t.Errorf("the case waits with %+v", cases.blocked)
	}
}
