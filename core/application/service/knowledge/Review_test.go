// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package knowledge

import (
	"context"
	"testing"
	"time"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/calendar"
	domain "github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// clocks keeps the live review timers by page.
type clocks struct {
	live    map[shared.ID]calendar.Timer
	stopped int
}

func (c *clocks) Arm(_ context.Context, tenant shared.ID, purpose calendar.Purpose, subject shared.ID, name string,
	cal calendar.BusinessCalendar, budget time.Duration) (calendar.Timer, error) {
	if _, ok := c.live[subject]; ok {
		return calendar.Timer{}, shared.ErrConflict.WithDetail("timer.already_running")
	}
	timer, err := calendar.Arm(subject, tenant, purpose, subject, name, cal, budget, start)
	if err == nil {
		c.live[subject] = timer
	}
	return timer, err
}

func (c *clocks) Stop(_ context.Context, _ calendar.Purpose, subject shared.ID, _ string) (calendar.Timer, error) {
	timer, ok := c.live[subject]
	if !ok {
		return calendar.Timer{}, shared.ErrNotFound
	}
	delete(c.live, subject)
	c.stopped++
	return timer, nil
}

// verifying holds the hubs that use the Wiki's Verification.
type verifying map[shared.ID]bool

func (d verifying) RequireOption(_ context.Context, _ appshared.ActorContext, hub, _ shared.ID, ref module.OptionRef) error {
	if ref != module.Verification || !d[hub] {
		return module.OptionRefusal(ref, module.OptionOffCode)
	}
	return nil
}

type told struct{ pages, tenants []shared.ID }

func (t *told) PageReviewDue(_ context.Context, page domain.Page) error {
	t.pages = append(t.pages, page.ID)
	t.tenants = append(t.tenants, page.TenantID)
	return nil
}

// UC-DOC-12 check 4: verifying a page arms its review clock to the date, verifying it again
// replaces the clock, taking the verification away stops it - and when it elapses the owner is told,
// unless the page is no longer verified.
func TestAPagesOwnerIsRemindedWhenItFallsDue(t *testing.T) {
	f := newFixture()
	timers := &clocks{live: map[shared.ID]calendar.Timer{}}
	f.space.Reviews = timers
	page := f.create(t, anna, hub, "", "VPN setup", "Connect first")
	verify := func(until *time.Time) {
		t.Helper()
		if _, err := (VerifyPage{Space: f.space}).Execute(context.Background(), as(anna), VerifyPageCommand{
			PageID: page.ID, OwnerID: bert, Until: until,
		}); err != nil {
			t.Fatalf("VerifyPage: %v", err)
		}
	}
	threeMonths := start.AddDate(0, 3, 0)
	verify(&threeMonths)
	timer, ok := timers.live[page.ID]
	if !ok || timer.Purpose != calendar.PurposePageReview || timer.TenantID != tenant || timer.DueAt == nil || !timer.DueAt.Equal(threeMonths) {
		t.Fatalf("the clock is %+v (armed %v), want one due %v", timer, ok, threeMonths)
	}
	later := start.AddDate(0, 6, 0)
	verify(&later)
	if timers.stopped != 1 || !timers.live[page.ID].DueAt.Equal(later) {
		t.Fatalf("verifying again left %+v after %d stops", timers.live[page.ID], timers.stopped)
	}

	notified := &told{}
	elapsed := PageReviewElapsed{Pages: f.store, Timers: timers, Notify: notified, Clock: f.clock, Options: verifying{hub: true}, Readers: f.space}
	f.clock.at = later
	delete(timers.live, page.ID)
	if err := elapsed.Elapsed(context.Background(), as(anna), calendar.Timer{TenantID: tenant, SubjectID: page.ID}); err != nil {
		t.Fatalf("Elapsed: %v", err)
	}
	if len(notified.pages) != 1 || notified.pages[0] != page.ID || notified.tenants[0] != tenant {
		t.Fatalf("told %v in %v, want the page in its tenant", notified.pages, notified.tenants)
	}

	verify(nil)
	if _, ok := timers.live[page.ID]; ok {
		t.Fatal("taking the verification away left the clock running")
	}
	if err := elapsed.Elapsed(context.Background(), as(anna), calendar.Timer{TenantID: tenant, SubjectID: page.ID}); err != nil || len(notified.pages) != 1 {
		t.Fatalf("an unverified page was told again: %v, %v", notified.pages, err)
	}
}

// A date beyond a timer's bound is reached in legs: the leg that elapses early arms the next.
func TestAReviewBeyondAYearIsReachedInLegs(t *testing.T) {
	f := newFixture()
	timers := &clocks{live: map[shared.ID]calendar.Timer{}}
	f.space.Reviews = timers
	page := f.create(t, anna, hub, "", "Policy", "Rules")
	twoYears := start.AddDate(2, 0, 0)
	if _, err := (VerifyPage{Space: f.space}).Execute(context.Background(), as(anna), VerifyPageCommand{
		PageID: page.ID, Until: &twoYears,
	}); err != nil {
		t.Fatalf("VerifyPage: %v", err)
	}
	if timers.live[page.ID].Budget != calendar.MaxBudget {
		t.Fatalf("the first leg is %v, want the bound", timers.live[page.ID].Budget)
	}
	delete(timers.live, page.ID)
	notified := &told{}
	f.clock.at = start.Add(calendar.MaxBudget)
	elapsed := PageReviewElapsed{Pages: f.store, Timers: timers, Notify: notified, Clock: f.clock, Options: verifying{hub: true}}
	if err := elapsed.Elapsed(context.Background(), as(anna), calendar.Timer{TenantID: tenant, SubjectID: page.ID}); err != nil {
		t.Fatalf("Elapsed: %v", err)
	}
	if len(notified.pages) != 0 {
		t.Fatal("the owner was told a year early")
	}
	if _, ok := timers.live[page.ID]; !ok {
		t.Fatal("the next leg was not armed")
	}
}

// A review falls due only where the page's hub uses Verification: out of use there, or
// without the port, its owner is not told (UC-DOC-12).
func TestAReviewIsToldOnlyWhereItsHubUsesVerification(t *testing.T) {
	f := newFixture()
	timers := &clocks{live: map[shared.ID]calendar.Timer{}}
	f.space.Reviews = timers
	page := f.create(t, anna, hub, "", "VPN setup", "Connect first")
	due := start.AddDate(0, 1, 0)
	if _, err := (VerifyPage{Space: f.space}).Execute(context.Background(), as(anna), VerifyPageCommand{
		PageID: page.ID, OwnerID: bert, Until: &due,
	}); err != nil {
		t.Fatalf("VerifyPage: %v", err)
	}
	f.clock.at = due
	for name, options := range map[string]OptionsInUse{"out of use": verifying{}, "no port": nil} {
		notified := &told{}
		elapsed := PageReviewElapsed{Pages: f.store, Timers: timers, Notify: notified, Clock: f.clock, Options: options}
		if err := elapsed.Elapsed(context.Background(), as(anna), calendar.Timer{TenantID: tenant, SubjectID: page.ID}); err != nil {
			t.Fatalf("%s: Elapsed: %v", name, err)
		}
		if len(notified.pages) != 0 {
			t.Errorf("%s: the owner was told %v", name, notified.pages)
		}
	}
}

// A review is told only to an owner who reads the page where it stands: a page moved to a hub its
// owner does not read names its title to nobody of the hub it left, nor does a restriction that
// keeps the owner out (UC-DOC-12, contract §8).
func TestAReviewIsToldOnlyToAnOwnerWhoReadsThePage(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	timers := &clocks{live: map[shared.ID]calendar.Timer{}}
	f.space.Reviews = timers
	moved := f.create(t, anna, hub, "", "Salaries", "Bands")
	closed := f.create(t, anna, hub, "", "Reviews", "Notes")
	due := start.AddDate(0, 1, 0)
	for _, page := range []domain.Page{moved, closed} {
		if _, err := (VerifyPage{Space: f.space}).Execute(ctx, as(anna), VerifyPageCommand{
			PageID: page.ID, OwnerID: bert, Until: &due,
		}); err != nil {
			t.Fatalf("VerifyPage: %v", err)
		}
	}
	if _, err := (MovePageToHub{Space: f.space}).Execute(ctx, as(anna), MovePageToHubCommand{PageID: moved.ID, TargetHubID: private}); err != nil {
		t.Fatal(err)
	}
	if _, err := (RestrictPage{Space: f.space}).Execute(ctx, as(anna), RestrictPageCommand{PageID: closed.ID, AccountIDs: []shared.ID{anna}}); err != nil {
		t.Fatal(err)
	}
	f.clock.at = due
	notified := &told{}
	elapsed := PageReviewElapsed{Pages: f.store, Timers: timers, Notify: notified, Clock: f.clock,
		Options: verifying{hub: true, private: true}, Readers: f.space}
	for _, page := range []domain.Page{moved, closed} {
		if err := elapsed.Elapsed(ctx, as(anna), calendar.Timer{TenantID: tenant, SubjectID: page.ID}); err != nil {
			t.Fatalf("Elapsed: %v", err)
		}
	}
	if len(notified.pages) != 0 {
		t.Errorf("Bert was told of %v, which he does not read", notified.pages)
	}
}
