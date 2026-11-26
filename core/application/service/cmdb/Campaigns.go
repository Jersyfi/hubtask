// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package cmdb

import (
	"context"
	"errors"
	"slices"
	"time"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/cmdb"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
)

// The use case names (UC-AST-10).
const (
	ListCiCampaignsName  = "ListCiCampaigns"
	StartCiCampaignName  = "StartCiCampaign"
	ReadCiCampaignName   = "ReadCiCampaign"
	AttestCiName         = "AttestCi"
	CloseCiCampaignName  = "CloseCiCampaign"
	ConfirmCiName        = "ConfirmCi"
	RemindCiCampaignName = "RemindCiCampaign"
)

// The audit codes of certification. An attestation names the CI and the verdict, never a name.
const (
	CampaignStartedAction  audit.Action = "cmdb.campaign_started"
	CampaignClosedAction   audit.Action = "cmdb.campaign_closed"
	CIAttestedAction       audit.Action = "cmdb.ci_attested"
	CIConfirmedAction      audit.Action = "cmdb.ci_confirmed"
	CampaignRemindedAction audit.Action = "cmdb.campaign_reminded"
)

const campaignTarget = "cmdb_campaign"

func dayOf(in usecase.Input, field string) (*time.Time, error) {
	raw := in.String(field)
	if raw == "" {
		return nil, nil
	}
	d, err := time.Parse(time.DateOnly, raw)
	if err != nil {
		return nil, invalid("/"+field, "cmdb.day_malformed")
	}
	return &d, nil
}

func dayOrNil(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.Format(time.DateOnly)
}

// CampaignOutput is a campaign with its score (schema CiCampaign).
func CampaignOutput(c domain.Campaign, s domain.Score) usecase.Output {
	var closedAt any
	if c.ClosedAt != nil {
		closedAt = *c.ClosedAt
	}
	return usecase.Output{
		"id": c.ID.String(), "hub_id": c.HubID.String(), "name": c.Name, "classes": append([]string{}, c.Classes...),
		"due_by": dayOrNil(c.DueBy), "due_on": c.DueOn.Format(time.DateOnly), "review_months": c.ReviewMonths,
		"started_by": c.StartedBy.String(), "started_at": c.StartedAt, "closed_at": closedAt,
		"version": c.Version, "score": usecase.Output{
			"total": s.Total, "confirmed": s.Confirmed, "disputed": s.Disputed, "pending": s.Pending,
			"overdue": s.Overdue, "rate": s.Rate,
		},
	}
}

func scoreOf(c domain.Campaign, counts map[domain.Verdict]int, now time.Time) domain.Score {
	var as []domain.Attestation
	for v, n := range counts {
		for range n {
			as = append(as, domain.Attestation{Verdict: v})
		}
	}
	return c.Tally(as, now)
}

// ListCiCampaigns answers a hub's certification campaigns, the latest first.
type ListCiCampaigns struct{ Inventory Inventory }

// Descriptor is the catalogue entry.
func (h ListCiCampaigns) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: ListCiCampaignsName, Permission: service.PermissionRead,
		Summary: "Lists a hub's certification campaigns, the latest first, each with its score: how many objects were " +
			"asked, confirmed, disputed, pending and overdue, and the share answered.",
		SideEffects: "None. Reads only.", TokenScope: cisRead, ReadOnly: true,
		Input: []usecase.Field{
			{Name: "hub_id", Kind: usecase.KindID, Required: true, Description: "The hub."},
			{Name: "limit", Kind: usecase.KindInt, Description: "At most this many, 1 to 100; 50 when not given."},
		},
		Audit: usecase.AuditDeclaration{Action: CIReadAction, TargetType: campaignTarget, Severity: audit.SeverityInfo},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			hub, err := in.ID("hub_id")
			if err != nil {
				return nil, err
			}
			s := h.Inventory
			if err := s.authorizeHub(ctx, actor, hub, false, CIReadAction, campaignTarget, hub); err != nil {
				return nil, err
			}
			data := []usecase.Output{}
			err = s.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
				if err := s.hub(ctx, hub); err != nil {
					return err
				}
				cs, err := s.Assurance.Campaigns(ctx, hub, limitOf(in, 50, 100))
				if err != nil {
					return err
				}
				ids := make([]shared.ID, 0, len(cs))
				for _, c := range cs {
					ids = append(ids, c.ID)
				}
				tallies, err := s.Assurance.Tallies(ctx, ids)
				if err != nil {
					return err
				}
				for _, c := range cs {
					data = append(data, CampaignOutput(c, scoreOf(c, tallies[c.ID], s.Clock.Now())))
				}
				return nil
			})
			return usecase.Output{"data": data}, err
		}),
	})
}

// StartCiCampaign asks the owners of a hub's CIs to attest them.
type StartCiCampaign struct{ Inventory Inventory }

// Descriptor is the catalogue entry.
func (h StartCiCampaign) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: StartCiCampaignName, Permission: service.PermissionWriteItems,
		Summary: "Starts a certification campaign in a hub: every active object of the object types named (all when none) " +
			"- and, with due_by, only those whose review falls due by then or was never set - is asked once, of " +
			"its owning person when it has one. Answers are due on due_on; a confirmed object's next review moves " +
			"review_months on (12 when not given). The set is fixed when it starts.",
		SideEffects: "Writes the campaign, one pending attestation per CI asked and an audit entry.", TokenScope: cisWrite,
		Input: []usecase.Field{
			{Name: "hub_id", Kind: usecase.KindID, Required: true, Description: "The hub."},
			{Name: "name", Kind: usecase.KindString, Required: true, Description: "What it is called."},
			{Name: "classes", Kind: usecase.KindList, Description: "The classes asked, with those below them."},
			{Name: "due_by", Kind: usecase.KindString, Description: "Only CIs whose review falls due by this day, YYYY-MM-DD."},
			{Name: "due_on", Kind: usecase.KindString, Required: true, Description: "The day answers are due, YYYY-MM-DD."},
			{Name: "review_months", Kind: usecase.KindInt, Description: "How far a confirmed CI's review moves, 1 to 60."},
		},
		Audit: usecase.AuditDeclaration{Action: CampaignStartedAction, TargetType: campaignTarget, Severity: audit.SeverityInfo, Required: true},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			hub, err := in.ID("hub_id")
			if err != nil {
				return nil, err
			}
			s := h.Inventory
			if err := s.authorizeHub(ctx, actor, hub, true, CampaignStartedAction, campaignTarget, hub); err != nil {
				return nil, err
			}
			dueBy, err := dayOf(in, "due_by")
			if err != nil {
				return nil, err
			}
			dueOn, err := dayOf(in, "due_on")
			if err != nil {
				return nil, err
			}
			if dueOn == nil {
				return nil, invalid("/due_on", "cmdb.day_malformed")
			}
			classes, err := in.StringList("classes")
			if err != nil {
				return nil, err
			}
			var out usecase.Output
			err = s.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
				if err := s.hub(ctx, hub); err != nil {
					return err
				}
				reg, err := s.registry(ctx)
				if err != nil {
					return err
				}
				now := s.Clock.Now()
				c, err := domain.NewCampaign(s.IDs.NewID(), actor.TenantID, hub, actor.AccountID, domain.CampaignInput{
					Name: in.String("name"), Classes: classes, DueBy: dueBy, DueOn: *dueOn,
					ReviewMonths: in.Int("review_months"),
				}, reg.classes, now)
				if err != nil {
					return err
				}
				// Read until one more than a campaign may ask: past that it is refused all the same.
				var asked []domain.Attestation
				if err := s.eachCI(ctx, hub, func(ci domain.CI) bool {
					if c.InScope(ci, reg.classes) {
						asked = append(asked, domain.Attestation{CampaignID: c.ID, CIID: ci.ID, Owner: ci.Compliance.OwnerAccount, Verdict: domain.VerdictPending})
					}
					return len(asked) <= domain.MaxCampaignCIs
				}); err != nil {
					return err
				}
				if len(asked) == 0 {
					return invalid("/classes", "cmdb.campaign_asks_nothing")
				}
				if len(asked) > domain.MaxCampaignCIs {
					return invalid("/classes", "cmdb.campaign_too_large")
				}
				if err := s.Assurance.InsertCampaign(ctx, c, asked); err != nil {
					return err
				}
				out = CampaignOutput(c, c.Tally(asked, now))
				return s.record(ctx, actor, CampaignStartedAction, campaignTarget, c.ID,
					audit.Change{Field: "name", Classification: audit.Sensitive, To: c.Name},
					audit.Change{Field: "asked", Classification: audit.Open, To: itoa(len(asked))})
			})
			return out, err
		}),
	})
}

// ReadCiCampaign answers a campaign with every CI asked and its answer.
type ReadCiCampaign struct{ Inventory Inventory }

// Descriptor is the catalogue entry.
func (h ReadCiCampaign) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name:              ReadCiCampaignName,
		JudgedAtWorkspace: "names a campaign, which the gate does not locate: judged at the workspace.", Permission: service.PermissionRead,
		Summary: "Reads a certification campaign with its score and every object asked: its name and object type, the person " +
			"asked, the verdict, who gave it and when.",
		SideEffects: "None. Reads only.", TokenScope: cisRead, ReadOnly: true,
		Input: []usecase.Field{{Name: "campaign_id", Kind: usecase.KindID, Required: true, Description: "The campaign."}},
		Audit: usecase.AuditDeclaration{Action: CIReadAction, TargetType: campaignTarget, Severity: audit.SeverityInfo},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("campaign_id")
			if err != nil {
				return nil, err
			}
			s := h.Inventory
			c, err := s.campaign(ctx, actor, id)
			if err != nil {
				return nil, err
			}
			if err := s.authorizeHub(ctx, actor, c.HubID, false, CIReadAction, campaignTarget, id); err != nil {
				return nil, err
			}
			var out usecase.Output
			err = s.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
				as, err := s.Assurance.Attestations(ctx, id)
				if err != nil {
					return err
				}
				ids := make([]shared.ID, 0, len(as))
				for _, a := range as {
					ids = append(ids, a.CIID)
				}
				cis, err := s.Store.CIsByID(ctx, ids)
				if err != nil {
					return err
				}
				byID := map[shared.ID]domain.CI{}
				for _, ci := range cis {
					byID[ci.ID] = ci
				}
				rows := make([]usecase.Output, 0, len(as))
				for _, a := range as {
					ci := byID[a.CIID]
					var at any
					if a.AttestedAt != nil {
						at = *a.AttestedAt
					}
					rows = append(rows, usecase.Output{
						"ci_id": a.CIID.String(), "name": ci.Name, "class": ci.Class, "owner_id": idOrNil(a.Owner),
						"verdict": string(a.Verdict), "attested_by": idOrNil(a.AttestedBy), "attested_at": at,
					})
				}
				out = CampaignOutput(c, c.Tally(as, s.Clock.Now()))
				out["attestations"] = rows
				return nil
			})
			return out, err
		}),
	})
}

func (s Inventory) campaign(ctx context.Context, actor appshared.ActorContext, id shared.ID) (domain.Campaign, error) {
	var c domain.Campaign
	err := s.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		c, err = s.Assurance.FindCampaign(ctx, id)
		return err
	})
	return c, err
}

// AttestCi answers a campaign's question about one CI.
type AttestCi struct{ Inventory Inventory }

// Descriptor is the catalogue entry.
func (h AttestCi) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: AttestCiName, Permission: service.PermissionRead,
		Summary: "Answers a campaign's question about an object: CONFIRMED - it is as recorded, and its next review " +
			"moves the campaign's period on -, or DISPUTED - the record is wrong or the object gone, and its review " +
			"falls due today. The person asked answers with READ on the hub; anybody else needs WRITE_ITEMS. A " +
			"closed campaign takes no answer; a later answer replaces an earlier one.",
		SideEffects: "Writes the attestation, the CI's review day, an audit entry and the change log.", TokenScope: cisWrite,
		Input: []usecase.Field{
			{Name: "campaign_id", Kind: usecase.KindID, Required: true, Description: "The campaign."},
			{Name: "ci_id", Kind: usecase.KindID, Required: true, Description: "The configuration item."},
			{Name: "verdict", Kind: usecase.KindString, Required: true, Enum: []string{"CONFIRMED", "DISPUTED"}, Description: "The answer."},
		},
		Audit: usecase.AuditDeclaration{Action: CIAttestedAction, TargetType: ciTarget, Severity: audit.SeverityInfo, Required: true},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("campaign_id")
			if err != nil {
				return nil, err
			}
			ciID, err := in.ID("ci_id")
			if err != nil {
				return nil, err
			}
			s := h.Inventory
			c, err := s.campaign(ctx, actor, id)
			if err != nil {
				return nil, err
			}
			var asked domain.Attestation
			err = s.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
				as, err := s.Assurance.Attestations(ctx, id)
				for _, a := range as {
					if a.CIID == ciID {
						asked = a
					}
				}
				return err
			})
			if err != nil {
				return nil, err
			}
			owner := !asked.Owner.IsZero() && asked.Owner == actor.AccountID
			if err := s.authorizeHub(ctx, actor, c.HubID, !owner, CIAttestedAction, ciTarget, ciID); err != nil {
				return nil, err
			}
			var out usecase.Output
			err = s.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
				a, err := s.Assurance.FindAttestation(ctx, id, ciID)
				if err != nil {
					return err
				}
				now := s.Clock.Now()
				a, err = c.Answer(a, domain.Verdict(in.String("verdict")), actor.AccountID, now)
				if err != nil {
					return err
				}
				if err := s.Assurance.Answer(ctx, a); err != nil {
					return err
				}
				ci, err := s.Store.FindCI(ctx, ciID, true)
				if err != nil {
					return err
				}
				// Review days are the workspace's, as the reader's zone resolves to it.
				local := now.In(zoneOf(actor))
				next := c.NextReview(local)
				if a.Verdict == domain.VerdictDisputed {
					next = domain.Today(local)
				}
				updated := ci
				updated.Compliance.ReviewDue = &next
				updated.UpdatedBy, updated.UpdatedAt = actor.AccountID, now
				if a.Verdict == domain.VerdictConfirmed {
					updated.ConfirmedAt, updated.ConfirmedBy = &now, actor.AccountID
				}
				if err := s.Store.UpdateCI(ctx, updated, ci.Version); err != nil {
					return err
				}
				updated.Version++
				if err := s.announce(ctx, actor, updated); err != nil {
					return err
				}
				if err := s.chronicle(ctx, actor, ciID, domain.VerbAttested, map[string]domain.Moved{
					"verdict": {To: string(a.Verdict)}, "review_due": {To: next.Format(time.DateOnly)},
				}); err != nil {
					return err
				}
				out = usecase.Output{
					"campaign_id": id.String(), "ci_id": ciID.String(), "verdict": string(a.Verdict),
					"attested_by": actor.AccountID.String(), "attested_at": now, "review_due": next.Format(time.DateOnly),
				}
				return s.record(ctx, actor, CIAttestedAction, ciTarget, ciID,
					audit.Change{Field: "campaign_id", Classification: audit.Open, To: id.String()},
					audit.Change{Field: "verdict", Classification: audit.Open, To: string(a.Verdict)})
			})
			return out, err
		}),
	})
}

// ConfirmCi is a person's word that an object is as recorded, outside a campaign or answering one.
type ConfirmCi struct{ Inventory Inventory }

// Descriptor is the catalogue entry.
func (h ConfirmCi) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: ConfirmCiName, Permission: service.PermissionRead,
		Summary: "Confirms an object is as recorded: its next review moves review_months on from today (12 when not " +
			"given) and it keeps who confirmed it and when. A pending question of an open campaign about it is " +
			"answered CONFIRMED at the same time. The owning person confirms with READ on the hub; anybody else " +
			"needs WRITE_ITEMS.",
		SideEffects: "Writes the CI, any open campaign's answer about it, an audit entry and the change log.", TokenScope: cisWrite,
		Input: []usecase.Field{
			{Name: "ci_id", Kind: usecase.KindID, Required: true, Description: "The configuration item."},
			{Name: "review_months", Kind: usecase.KindInt, Description: "How far its next review moves on from today, 1 to 60."},
		},
		Audit: usecase.AuditDeclaration{Action: CIConfirmedAction, TargetType: ciTarget, Severity: audit.SeverityInfo, Required: true},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("ci_id")
			if err != nil {
				return nil, err
			}
			s := h.Inventory
			placed, err := s.placeOf(ctx, actor, id)
			if err != nil {
				return nil, err
			}
			owner := !placed.Compliance.OwnerAccount.IsZero() && placed.Compliance.OwnerAccount == actor.AccountID
			if err := s.authorizeHub(ctx, actor, placed.HubID, !owner, CIConfirmedAction, ciTarget, id); err != nil {
				return nil, err
			}
			var out usecase.Output
			err = s.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
				ci, err := s.Store.FindCI(ctx, id, true)
				if err != nil {
					return err
				}
				now := s.Clock.Now()
				confirmed, err := ci.Confirm(actor.AccountID, now, now.In(zoneOf(actor)), in.Int("review_months"))
				if err != nil {
					return err
				}
				answered, err := s.answerOpenCampaigns(ctx, actor, ci, owner, now)
				if err != nil {
					return err
				}
				if err := s.Store.UpdateCI(ctx, confirmed, ci.Version); err != nil {
					return err
				}
				confirmed.Version++
				if err := s.announce(ctx, actor, confirmed); err != nil {
					return err
				}
				out = CIOutput(confirmed, nil)
				if err := s.chronicle(ctx, actor, id, domain.VerbConfirmed, map[string]domain.Moved{
					"review_due": {To: confirmed.Compliance.ReviewDue.Format(time.DateOnly)},
				}); err != nil {
					return err
				}
				return s.record(ctx, actor, CIConfirmedAction, ciTarget, id,
					audit.Change{Field: "review_due", Classification: audit.Open, To: confirmed.Compliance.ReviewDue.Format(time.DateOnly)},
					audit.Change{Field: "campaigns_answered", Classification: audit.Open, To: itoa(answered)})
			})
			return out, err
		}),
	})
}

// answerOpenCampaigns answers CONFIRMED every open campaign of the CI's hub still waiting for it,
// so that the round counts the object's own confirmation; it answers how many it answered. An
// owner admitted with READ answers only what was asked of them, as AttestCi would let them.
func (s Inventory) answerOpenCampaigns(ctx context.Context, actor appshared.ActorContext, ci domain.CI, asOwner bool, now time.Time) (int, error) {
	cs, err := s.Assurance.Campaigns(ctx, ci.HubID, 100)
	if err != nil {
		return 0, err
	}
	answered := 0
	for _, c := range cs {
		if c.Closed() {
			continue
		}
		a, err := s.Assurance.FindAttestation(ctx, c.ID, ci.ID)
		if errors.Is(err, shared.ErrNotFound) {
			continue
		}
		if err != nil {
			return 0, err
		}
		if a.Verdict != domain.VerdictPending || asOwner && a.Owner != actor.AccountID {
			continue
		}
		if a, err = c.Answer(a, domain.VerdictConfirmed, actor.AccountID, now); err != nil {
			return 0, err
		}
		if err := s.Assurance.Answer(ctx, a); err != nil {
			return 0, err
		}
		answered++
	}
	return answered, nil
}

// RemindCiCampaign tells the owners of objects an open campaign still waits for.
type RemindCiCampaign struct{ Inventory Inventory }

// Descriptor is the catalogue entry.
func (h RemindCiCampaign) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name:              RemindCiCampaignName,
		JudgedAtWorkspace: "names a campaign, which the gate does not locate: judged at the workspace.", Permission: service.PermissionWriteItems,
		Summary: "Reminds each owning person of an object a certification campaign still waits for, once per call, " +
			"naming how many of their objects wait. Refused when no pending object has an owning person, and on a " +
			"closed campaign.",
		SideEffects: "Records a reminder for each owner and writes an audit entry naming how many, never whom.", TokenScope: cisWrite,
		Input: []usecase.Field{{Name: "campaign_id", Kind: usecase.KindID, Required: true, Description: "The campaign."}},
		Audit: usecase.AuditDeclaration{Action: CampaignRemindedAction, TargetType: campaignTarget, Severity: audit.SeverityInfo, Required: true},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("campaign_id")
			if err != nil {
				return nil, err
			}
			s := h.Inventory
			c, err := s.campaign(ctx, actor, id)
			if err != nil {
				return nil, err
			}
			if err := s.authorizeHub(ctx, actor, c.HubID, true, CampaignRemindedAction, campaignTarget, id); err != nil {
				return nil, err
			}
			if c.Closed() {
				return nil, shared.ErrConflict.WithDetail("cmdb.campaign_closed")
			}
			var waiting []shared.ID
			err = s.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
				as, err := s.Assurance.Attestations(ctx, id)
				if err != nil {
					return err
				}
				for owner := range domain.Waiting(as, actor.AccountID) {
					waiting = append(waiting, owner)
				}
				return nil
			})
			if err != nil {
				return nil, err
			}
			owners, err := s.stillReading(ctx, actor.TenantID, c.HubID, waiting)
			if err != nil {
				return nil, err
			}
			if len(owners) == 0 {
				return nil, shared.ErrConflict.WithDetail("cmdb.nobody_to_remind")
			}
			slices.SortFunc(owners, compareIDs)
			err = s.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
				if s.Notify != nil {
					if err := s.Notify.AttestationReminder(ctx, actor.TenantID, actor.AccountID, id, owners); err != nil {
						return err
					}
				}
				return s.record(ctx, actor, CampaignRemindedAction, campaignTarget, id,
					audit.Change{Field: "reminded", Classification: audit.Open, To: itoa(len(owners))})
			})
			if err != nil {
				return nil, err
			}
			return usecase.Output{"reminded": len(owners)}, nil
		}),
	})
}

// CloseCiCampaign stops a campaign taking answers; its score stays as it stood.
type CloseCiCampaign struct{ Inventory Inventory }

// Descriptor is the catalogue entry.
func (h CloseCiCampaign) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name:              CloseCiCampaignName,
		JudgedAtWorkspace: "names a campaign, which the gate does not locate: judged at the workspace.", Permission: service.PermissionWriteItems,
		Summary: "Closes a certification campaign: it takes no more answers and its score stays as it stood, the " +
			"unanswered ones counted as pending.",
		SideEffects: "Writes the campaign and an audit entry.", TokenScope: cisWrite,
		Input: []usecase.Field{
			{Name: "campaign_id", Kind: usecase.KindID, Required: true, Description: "The campaign."},
			{Name: "expected_version", Kind: usecase.KindInt, CallerOnly: true, Description: "The version last read."},
		},
		Audit: usecase.AuditDeclaration{Action: CampaignClosedAction, TargetType: campaignTarget, Severity: audit.SeverityInfo, Required: true},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("campaign_id")
			if err != nil {
				return nil, err
			}
			s := h.Inventory
			c, err := s.campaign(ctx, actor, id)
			if err != nil {
				return nil, err
			}
			if err := s.authorizeHub(ctx, actor, c.HubID, true, CampaignClosedAction, campaignTarget, id); err != nil {
				return nil, err
			}
			if c.Closed() {
				return nil, shared.ErrConflict.WithDetail("cmdb.campaign_closed")
			}
			expected := c.Version
			if in.Present("expected_version") {
				expected = in.Int("expected_version")
			}
			var out usecase.Output
			err = s.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
				now := s.Clock.Now()
				if err := s.Assurance.CloseCampaign(ctx, id, now, actor.AccountID, expected); err != nil {
					return err
				}
				tallies, err := s.Assurance.Tallies(ctx, []shared.ID{id})
				if err != nil {
					return err
				}
				c.ClosedAt, c.ClosedBy, c.Version = &now, actor.AccountID, c.Version+1
				out = CampaignOutput(c, scoreOf(c, tallies[id], now))
				return s.record(ctx, actor, CampaignClosedAction, campaignTarget, id)
			})
			return out, err
		}),
	})
}

// zoneOf is the zone the actor's days are counted in - the account's, else the workspace's -,
// UTC where it names none the server knows.
func zoneOf(actor appshared.ActorContext) *time.Location {
	if actor.TimeZone == "" {
		return time.UTC
	}
	if zone, err := time.LoadLocation(actor.TimeZone); err == nil {
		return zone
	}
	return time.UTC
}
