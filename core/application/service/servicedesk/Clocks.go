// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package servicedesk

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/Jersyfi/hubtask/core/application/condition"
	identityrepo "github.com/Jersyfi/hubtask/core/application/repository/identity"
	"github.com/Jersyfi/hubtask/core/application/repository/outbox"
	repository "github.com/Jersyfi/hubtask/core/application/repository/servicedesk"
	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	calendarservice "github.com/Jersyfi/hubtask/core/application/service/calendar"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/event"
	"github.com/Jersyfi/hubtask/core/domain/model/calendar"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	domain "github.com/Jersyfi/hubtask/core/domain/model/servicedesk"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/eventbus"
)

// SLAClocksConsumer identifies the subscriber; stable, because renaming it makes every event it
// has seen look new.
const SLAClocksConsumer = "servicedesk-sla-clocks"

// SLAClocks keeps an entry's SLA clocks in step with what happens to it (UC-SVC-02 checks 2 to 4):
// armed when an entry of a type a policy covers appears or takes such a type, paused in a status
// the goal pauses in and resumed out of it, the first response met by a comment of somebody other
// than who raised it, every goal met by the completion, and the clocks stopped when the entry goes.
//
// An outbox subscriber rather than a hook in every writing use case, for RelativeDates' reason:
// every door that creates, moves or completes an entry already announces it, and the clocks and
// the record that the event was handled commit together in the dispatcher's transaction. Each
// change is counted at the event's own moment, so a delivery that comes later counts no time the
// entry did not spend.
//
// A policy takes effect for entries that appear after it: nothing walks the entries it would have
// covered. It never takes a replay (eventbus.TakesReplays): a restore's events are old states.
type SLAClocks struct {
	Calendars repository.Calendars
	// HubCalendars and Containers find the entry's hub's own version of the policy's calendar;
	// either nil counts on the workspace's alone.
	HubCalendars repository.HubCalendars
	Containers   workrepo.Containers
	Policies     repository.Policies
	Records      repository.Records
	Items        workrepo.Items
	Timers       calendarservice.Clocks
	IDs          clock.IDGenerator
	// Requesters tells the entries the mail intake filed for a requester without an account; nil
	// takes who raised an entry for its requester.
	Requesters RequesterAddresses
	// Accounts and Organisations name the requester's organisation for a policy that is for some
	// (UC-SVC-02 check 9); either nil reads every requester as of none.
	Accounts      identityrepo.Accounts
	Organisations repository.Organisations
	// Options asks the desk's Promises at the entry's hub before a clock starts; nil starts none.
	Options OptionsInUse
}

var _ eventbus.Subscriber = SLAClocks{}

// Name identifies the subscriber.
func (s SLAClocks) Name() string { return SLAClocksConsumer }

// Wants reports whether an event can move a clock.
func (s SLAClocks) Wants(eventType event.Type) bool {
	switch eventType {
	case event.ItemCreated, event.ItemUpdated, event.ItemCompleted, event.CommentCreated,
		event.ItemTrashed, event.ItemRestored, event.ItemPurged:
		return true
	}
	return false
}

// at is a clock fixed at one moment, so that Clocks counts a change at the event's own moment.
type at time.Time

func (a at) Now() time.Time { return time.Time(a) }

// Deliver moves the entry's clocks.
func (s SLAClocks) Deliver(ctx context.Context, envelope event.Envelope) error {
	itemID := condition.ItemOf(envelope)
	if envelope.Type == event.CommentCreated {
		itemID = shared.ID(textAt(envelope.Payload, "item_id"))
	}
	if itemID.IsZero() {
		return nil
	}
	policies, err := s.Policies.List(ctx)
	if err != nil {
		return err
	}
	records, err := s.Records.OfItem(ctx, itemID)
	if err != nil {
		return err
	}
	if len(policies) == 0 && len(records) == 0 {
		// The common case in a workspace without a service desk: one indexed read each.
		return nil
	}
	clocks := s.Timers
	clocks.Clock = at(envelope.OccurredAt)
	now := envelope.OccurredAt

	if envelope.Type == event.ItemPurged {
		return s.stopAll(ctx, clocks, itemID, records, false, now)
	}
	item, err := s.Items.Find(ctx, itemID)
	if errors.Is(err, shared.ErrNotFound) {
		return s.stopAll(ctx, clocks, itemID, records, false, now)
	}
	if err != nil {
		return err
	}

	switch envelope.Type {
	case event.ItemCreated:
		return s.arm(ctx, clocks, item, policies, records, now)
	case event.ItemUpdated:
		if changed(envelope, "entry_type") {
			if err := s.arm(ctx, clocks, item, policies, records, now); err != nil {
				return err
			}
			if records, err = s.Records.OfItem(ctx, itemID); err != nil {
				return err
			}
		}
		if changed(envelope, work.FieldCustomFields) {
			if err := s.retarget(ctx, clocks, item, policies, records, now); err != nil {
				return err
			}
			if records, err = s.Records.OfItem(ctx, itemID); err != nil {
				return err
			}
		}
		return s.follow(ctx, clocks, item, policies, records, now)
	case event.ItemCompleted:
		return s.stopAll(ctx, clocks, itemID, records, true, now)
	case event.CommentCreated:
		// A note the requester never reads answers nothing and asks nothing.
		if envelope.Payload["internal"] == true {
			return nil
		}
		requester, err := s.fromRequester(ctx, envelope, item)
		if err != nil {
			return err
		}
		if requester {
			return s.awaitNext(ctx, clocks, item, policies, records, now)
		}
		if err := s.meet(ctx, clocks, records, domain.GoalFirstResponse, now); err != nil {
			return err
		}
		return s.meet(ctx, clocks, records, domain.GoalNextResponse, now)
	case event.ItemTrashed:
		return s.pauseAll(ctx, clocks, records, now)
	case event.ItemRestored:
		return s.follow(ctx, clocks, item, policies, records, now)
	}
	return nil
}

func textAt(payload map[string]any, key string) string {
	value, _ := payload[key].(string)
	return value
}

func changed(envelope event.Envelope, field string) bool {
	set, _ := envelope.Payload["change_set"].(map[string]any)
	_, ok := set[field]
	return ok
}

// calendarOf answers the calendar the policy counts on for the entry: its hub's own version of the
// policy's calendar where the hub keeps one (UC-SVC-01 check 5), the workspace's otherwise.
func (s SLAClocks) calendarOf(ctx context.Context, policy domain.SLAPolicy, item work.WorkItem) (calendar.BusinessCalendar, error) {
	if policy.CalendarKey == "" {
		return calendar.Continuous(), nil
	}
	if s.HubCalendars != nil && s.Containers != nil {
		collection, err := s.Containers.Find(ctx, item.CollectionID)
		if err != nil && !errors.Is(err, shared.ErrNotFound) {
			return calendar.BusinessCalendar{}, err
		}
		if err == nil && !collection.ParentID.IsZero() {
			own, err := s.HubCalendars.Find(ctx, collection.ParentID, policy.CalendarKey)
			if err == nil {
				return own.Calendar, nil
			}
			if !errors.Is(err, shared.ErrNotFound) {
				return calendar.BusinessCalendar{}, err
			}
		}
	}
	found, err := s.Calendars.Find(ctx, policy.CalendarKey)
	if err != nil {
		return calendar.BusinessCalendar{}, err
	}
	return found.Calendar, nil
}

// choose answers the policy the entry is measured against. The requester's organisation is read
// only when a policy is for some: who raised the entry, by their address's domain - none for an
// entry the mail intake filed for a requester without an account (UC-SVC-11 *Where it ends*).
func (s SLAClocks) choose(ctx context.Context, item work.WorkItem, policies []domain.SLAPolicy) (domain.SLAPolicy, bool, error) {
	organisation := ""
	if domain.ForOrganisations(policies) {
		filed := false
		if s.Requesters != nil {
			addresses, err := s.Requesters.AddressesOn(ctx, item.ID)
			if err != nil {
				return domain.SLAPolicy{}, false, err
			}
			filed = len(addresses) > 0
		}
		if !filed {
			found, held, err := organisationOf(ctx, s.Accounts, s.Organisations, item.CreatedBy)
			if err != nil {
				return domain.SLAPolicy{}, false, err
			}
			if held {
				organisation = found.Key
			}
		}
	}
	within, err := policiesFor(ctx, s.Containers, item, policies)
	if err != nil {
		return domain.SLAPolicy{}, false, err
	}
	policy, covered := domain.Choose(within, item.EntryType, organisation)
	return policy, covered, nil
}

// PriorityOf reads the option an entry holds in the policy's priority field.
func PriorityOf(item work.WorkItem, policy domain.SLAPolicy) string {
	if policy.PriorityField == "" {
		return ""
	}
	switch value := item.CustomFields[policy.PriorityField].(type) {
	case string:
		return value
	case nil:
		return ""
	default:
		return fmt.Sprint(value)
	}
}

// arm starts the goals of the entry's policy that it does not carry yet.
func (s SLAClocks) arm(
	ctx context.Context, clocks calendarservice.Clocks, item work.WorkItem, policies []domain.SLAPolicy,
	records []domain.EntrySLA, now time.Time,
) error {
	if item.Completion.IsCompleted || item.DeletedAt != nil {
		return nil
	}
	policy, covered, err := s.choose(ctx, item, policies)
	if err != nil || !covered {
		return err
	}
	if inUse, err := promisesInUse(ctx, s.Containers, s.Options, item); err != nil || !inUse {
		return err
	}
	cal, err := s.calendarOf(ctx, policy, item)
	if errors.Is(err, shared.ErrNotFound) {
		// The calendar is gone - an instance file no longer offering its key. The entry is kept and
		// its goals are not armed, rather than an entry refused for a calendar nobody holds.
		return nil
	}
	if err != nil {
		return err
	}
	for _, goal := range policy.Goals {
		if holds(records, goal.Kind) || goal.Kind.WaitsForRequester() {
			continue
		}
		record := domain.EntrySLA{
			ID: s.IDs.NewID(), TenantID: item.TenantID, ItemID: item.ID, Goal: goal.Kind, PolicyKey: policy.Key,
			Target: goal.Target(PriorityOf(item, policy)), ArmedAt: now,
		}
		if err := s.start(ctx, clocks, item, goal, PriorityOf(item, policy), cal, record, now); err != nil {
			return err
		}
	}
	return nil
}

// retarget moves each live goal to the target of the entry's priority now (UC-SVC-02 check 2):
// the working time counted stays, the budget is the new priority's - a target already spent
// breaches at once. A warning that already fired is not raised again.
func (s SLAClocks) retarget(
	ctx context.Context, clocks calendarservice.Clocks, item work.WorkItem, policies []domain.SLAPolicy,
	records []domain.EntrySLA, now time.Time,
) error {
	for _, record := range records {
		if !live(record) {
			continue
		}
		at := slices.IndexFunc(policies, func(p domain.SLAPolicy) bool { return p.Key == record.PolicyKey })
		if at < 0 || policies[at].PriorityField == "" {
			continue
		}
		policy := policies[at]
		goal, wanted := policy.Goal(record.Goal)
		priority := PriorityOf(item, policy)
		if !wanted || goal.Target(priority) == record.Target {
			continue
		}
		cal, err := s.calendarOf(ctx, policy, item)
		if errors.Is(err, shared.ErrNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		timer, rebuilt, err := s.rebuild(ctx, clocks, item, cal, goal.Kind.TimerName(), goal.Target(priority), now)
		if err != nil || !rebuilt {
			return err
		}
		if warning, ok := goal.Warning(priority); ok {
			if _, _, err := s.rebuild(ctx, clocks, item, cal, goal.Kind.WarnTimerName(), warning, now); err != nil {
				return err
			}
		}
		record.Target = goal.Target(priority)
		if err := s.Records.Save(ctx, record.Follow(timer, now), now); err != nil {
			return err
		}
	}
	return nil
}

// rebuild gives a live timer a new budget, keeping the time it counted and whether it runs; a
// timer no longer live is left as it is.
func (s SLAClocks) rebuild(
	ctx context.Context, clocks calendarservice.Clocks, item work.WorkItem, cal calendar.BusinessCalendar,
	name string, budget time.Duration, now time.Time,
) (calendar.Timer, bool, error) {
	current, err := clocks.Timers.FindLive(ctx, calendar.PurposeSLA, item.ID, name)
	if errors.Is(err, shared.ErrNotFound) {
		return calendar.Timer{}, false, nil
	}
	if err != nil {
		return calendar.Timer{}, false, err
	}
	timer, err := clocks.Rebuild(ctx, item.TenantID, calendar.PurposeSLA, item.ID, name, cal, budget,
		current.Spent(now), current.State == calendar.TimerRunning)
	return timer, err == nil, err
}

// start runs a goal's timers from now and saves its record in step with them.
func (s SLAClocks) start(
	ctx context.Context, clocks calendarservice.Clocks, item work.WorkItem, goal domain.SLAGoal, priority string,
	cal calendar.BusinessCalendar, record domain.EntrySLA, now time.Time,
) error {
	timer, err := clocks.Arm(ctx, item.TenantID, calendar.PurposeSLA, item.ID, goal.Kind.TimerName(), cal, record.Target)
	if err != nil {
		return err
	}
	if warning, ok := goal.Warning(priority); ok {
		if _, err := clocks.Arm(ctx, item.TenantID, calendar.PurposeSLA, item.ID, goal.Kind.WarnTimerName(), cal, warning); err != nil {
			return err
		}
	}
	if goal.Pauses(item.Status) {
		if timer, err = s.pause(ctx, clocks, item.ID, goal.Kind); err != nil {
			return err
		}
	}
	return s.Records.Save(ctx, record.Follow(timer, now), now)
}

// awaitNext arms the next response on the requester's words (UC-SVC-02 check 8): once the first
// response is met, and again after each met round.
func (s SLAClocks) awaitNext(
	ctx context.Context, clocks calendarservice.Clocks, item work.WorkItem, policies []domain.SLAPolicy,
	records []domain.EntrySLA, now time.Time,
) error {
	if item.Completion.IsCompleted || item.DeletedAt != nil {
		return nil
	}
	policy, covered, err := s.choose(ctx, item, policies)
	if err != nil || !covered {
		return err
	}
	goal, wanted := policy.Goal(domain.GoalNextResponse)
	if !wanted {
		return nil
	}
	if inUse, err := promisesInUse(ctx, s.Containers, s.Options, item); err != nil || !inUse {
		return err
	}
	record := domain.EntrySLA{
		ID: s.IDs.NewID(), TenantID: item.TenantID, ItemID: item.ID, Goal: goal.Kind, PolicyKey: policy.Key,
		Target: goal.Target(PriorityOf(item, policy)), ArmedAt: now,
	}
	for _, held := range records {
		switch {
		case held.Goal == domain.GoalFirstResponse && live(held):
			// The first answer is still owed; the next one starts after it.
			return nil
		case held.Goal == domain.GoalNextResponse:
			again, ok := held.Rearm(record.Target, now)
			if !ok {
				return nil
			}
			again.PolicyKey = policy.Key
			record = again
		}
	}
	cal, err := s.calendarOf(ctx, policy, item)
	if errors.Is(err, shared.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return s.start(ctx, clocks, item, goal, PriorityOf(item, policy), cal, record, now)
}

// fromRequester reports whether a comment is the requester's own words: written by who raised the
// entry, or filed by the mail intake for a requester without an account. The administrator who
// opened the intake raised what it filed, so their own comment on it is the team's.
func (s SLAClocks) fromRequester(ctx context.Context, envelope event.Envelope, item work.WorkItem) (bool, error) {
	if envelope.Payload["by_requester"] == true {
		return true, nil
	}
	if shared.ID(textAt(envelope.Payload, "author_id")) != item.CreatedBy {
		return false, nil
	}
	if s.Requesters == nil {
		return true, nil
	}
	filed, err := s.Requesters.AddressesOn(ctx, item.ID)
	return len(filed) == 0, err
}

func holds(records []domain.EntrySLA, kind domain.GoalKind) bool {
	for _, record := range records {
		if record.Goal == kind {
			return true
		}
	}
	return false
}

func live(record domain.EntrySLA) bool {
	return record.Standing == domain.StandingRunning || record.Standing == domain.StandingPaused
}

// follow pauses or resumes each live goal by the status the entry is in.
func (s SLAClocks) follow(
	ctx context.Context, clocks calendarservice.Clocks, item work.WorkItem, policies []domain.SLAPolicy,
	records []domain.EntrySLA, now time.Time,
) error {
	for _, record := range records {
		if !live(record) {
			continue
		}
		var goal domain.SLAGoal
		measured := false
		for _, policy := range policies {
			if policy.Key == record.PolicyKey {
				goal, _ = policy.Goal(record.Goal)
				measured = true
			}
		}
		if !measured {
			// Its policy was deleted: the clock stands as it stood, neither paused nor resumed by
			// a policy that no longer says (UC-SVC-02); the completion still stops it.
			continue
		}
		var (
			timer calendar.Timer
			err   error
		)
		if goal.Pauses(item.Status) {
			timer, err = s.pause(ctx, clocks, item.ID, record.Goal)
		} else {
			timer, err = s.resume(ctx, clocks, item.ID, record.Goal)
		}
		if errors.Is(err, shared.ErrNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		if next := record.Follow(timer, now); next.Standing != record.Standing || !sameMoment(next.DueAt, record.DueAt) {
			if err := s.Records.Save(ctx, next, now); err != nil {
				return err
			}
		}
	}
	return nil
}

func sameMoment(a, b *time.Time) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && a.Equal(*b))
}

func (s SLAClocks) pause(ctx context.Context, clocks calendarservice.Clocks, item shared.ID, kind domain.GoalKind) (calendar.Timer, error) {
	if _, err := clocks.Pause(ctx, calendar.PurposeSLA, item, kind.WarnTimerName()); err != nil && !errors.Is(err, shared.ErrNotFound) {
		return calendar.Timer{}, err
	}
	return clocks.Pause(ctx, calendar.PurposeSLA, item, kind.TimerName())
}

func (s SLAClocks) resume(ctx context.Context, clocks calendarservice.Clocks, item shared.ID, kind domain.GoalKind) (calendar.Timer, error) {
	if _, err := clocks.Resume(ctx, calendar.PurposeSLA, item, kind.WarnTimerName()); err != nil && !errors.Is(err, shared.ErrNotFound) {
		return calendar.Timer{}, err
	}
	return clocks.Resume(ctx, calendar.PurposeSLA, item, kind.TimerName())
}

// meet stops one goal's clocks: met, if it was still live.
func (s SLAClocks) meet(
	ctx context.Context, clocks calendarservice.Clocks, records []domain.EntrySLA, kind domain.GoalKind, now time.Time,
) error {
	for _, record := range records {
		if record.Goal != kind || !live(record) {
			continue
		}
		if _, err := clocks.Stop(ctx, calendar.PurposeSLA, record.ItemID, kind.WarnTimerName()); err != nil && !errors.Is(err, shared.ErrNotFound) {
			return err
		}
		timer, err := clocks.Stop(ctx, calendar.PurposeSLA, record.ItemID, kind.TimerName())
		if errors.Is(err, shared.ErrNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		if err := s.Records.Save(ctx, record.Follow(timer, now), now); err != nil {
			return err
		}
	}
	return nil
}

// stopAll ends every live goal: met by a completion, or only stopped when the entry is gone - its
// records go with it.
func (s SLAClocks) stopAll(
	ctx context.Context, clocks calendarservice.Clocks, item shared.ID, records []domain.EntrySLA, met bool, now time.Time,
) error {
	for _, kind := range domain.GoalKinds() {
		if met {
			if err := s.meet(ctx, clocks, records, kind, now); err != nil {
				return err
			}
			continue
		}
		for _, name := range []string{kind.WarnTimerName(), kind.TimerName()} {
			if _, err := clocks.Stop(ctx, calendar.PurposeSLA, item, name); err != nil && !errors.Is(err, shared.ErrNotFound) {
				return err
			}
		}
	}
	return nil
}

// pauseAll stands every live goal still while the entry is in the trash.
func (s SLAClocks) pauseAll(ctx context.Context, clocks calendarservice.Clocks, records []domain.EntrySLA, now time.Time) error {
	for _, record := range records {
		if !live(record) {
			continue
		}
		timer, err := s.pause(ctx, clocks, record.ItemID, record.Goal)
		if errors.Is(err, shared.ErrNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		if err := s.Records.Save(ctx, record.Follow(timer, now), now); err != nil {
			return err
		}
	}
	return nil
}

// SLAElapsed is what an SLA timer running out means (UC-SVC-02 check 5): a warning timer marks
// the goal at risk, the goal's own marks it breached; each is announced once, so that a rule
// escalates - notifies, reassigns, raises the priority.
type SLAElapsed struct {
	Records repository.Records
	Items   workrepo.Items
	Events  outbox.Events
	IDs     clock.IDGenerator
	// Containers and Options ask the desk's Promises at the entry's hub before a goal runs out:
	// out of use, or without them, nothing is recorded or announced.
	Containers workrepo.Containers
	Options    OptionsInUse
}

var _ calendarservice.TimerElapsed = SLAElapsed{}

// Elapsed records and announces the moment.
func (e SLAElapsed) Elapsed(ctx context.Context, _ appshared.ActorContext, timer calendar.Timer) error {
	kind, warn, ok := domain.GoalOfTimer(timer.Name)
	if !ok {
		return nil
	}
	records, err := e.Records.OfItem(ctx, timer.SubjectID)
	if err != nil {
		return err
	}
	var record domain.EntrySLA
	for _, r := range records {
		if r.Goal == kind {
			record = r
		}
	}
	if record.ID.IsZero() || !live(record) {
		// The entry is gone, or the goal was met in the same moment: nothing to announce.
		return nil
	}
	now := timer.FiredAt
	if now == nil {
		return nil
	}
	item, err := e.Items.Find(ctx, record.ItemID)
	if errors.Is(err, shared.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if inUse, err := promisesInUse(ctx, e.Containers, e.Options, item); err != nil || !inUse {
		return err
	}
	if warn {
		if record.AtRiskAt != nil {
			return nil
		}
		record.AtRiskAt = now
	} else {
		record = record.Follow(timer, *now)
	}
	if err := e.Records.Save(ctx, record, *now); err != nil {
		return err
	}
	moment := event.SLAMoment{
		ItemID: item.ID, CollectionID: item.CollectionID, PolicyKey: record.PolicyKey, Goal: string(kind),
		TargetSecs: int64(record.Target / time.Second), DueAt: record.DueAt,
	}
	announce := event.NewItemSLABreached
	if warn {
		announce = event.NewItemSLAAtRisk
	}
	envelope, err := announce(e.IDs.NewID(), timer.TenantID, moment, *now, event.Cause{})
	if err != nil {
		return err
	}
	return e.Events.Append(ctx, envelope)
}

// promisesInUse asks the desk's Promises at the entry's collection and its hub as the system, as
// a reminder of an approval asks Approvals: a clock is the workspace's, not a reader's. A refusal,
// or a collection gone, is no failure; without the ports nothing is in use.
func promisesInUse(ctx context.Context, containers workrepo.Containers, options OptionsInUse, item work.WorkItem) (bool, error) {
	if containers == nil || options == nil {
		return false, nil
	}
	collection, err := containers.Find(ctx, item.CollectionID)
	if errors.Is(err, shared.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	system := appshared.ActorContext{Kind: appshared.ActorSystem, TenantID: item.TenantID}
	err = options.RequireOption(ctx, system, collection.ParentID, collection.ID, module.Promises)
	if errors.Is(err, shared.ErrForbidden) {
		return false, nil
	}
	return err == nil, err
}
