// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package postgres

import (
	"context"

	settingrepo "github.com/Jersyfi/hubtask/core/application/repository/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// OptionReachRepository counts what an option holds at a place (CountOptionReach, specification
// "levels", data §8.2): one statement per option that holds objects, counting each kind.
type OptionReachRepository struct{}

var _ settingrepo.OptionReach = OptionReachRepository{}

// CountOptionReach answers the option's objects per kind at the workspace, a hub or a collection;
// an option without a statement of its own holds none.
func (OptionReachRepository) CountOptionReach(
	ctx context.Context, option module.OptionRef, hubID, _ shared.ID,
) (map[string]int, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	hub, err := optionalUUID(hubID)
	if err != nil {
		return nil, err
	}
	switch option {
	case module.OwnLevels:
		row, err := queries.CountOwnLevelReach(ctx, hub)
		if err != nil {
			return nil, queryFailed("counting what own levels hold", err)
		}
		return map[string]int{"levels": int(row.Levels), "entries": int(row.Entries)}, nil
	case module.Approvals:
		row, err := queries.CountApprovalsReach(ctx, hub)
		if err != nil {
			return nil, queryFailed("counting what approvals hold", err)
		}
		return map[string]int{"approvals": int(row.Approvals), "pending": int(row.Pending)}, nil
	case module.TypesForms:
		row, err := queries.CountTypesFormsReach(ctx, hub)
		if err != nil {
			return nil, queryFailed("counting what types and forms hold", err)
		}
		return map[string]int{"types": int(row.Types), "entries": int(row.Entries)}, nil
	case module.Releases:
		row, err := queries.CountReleasesReach(ctx, hub)
		if err != nil {
			return nil, queryFailed("counting what releases hold", err)
		}
		return map[string]int{"releases": int(row.Releases), "entries": int(row.Entries)}, nil
	case module.Estimates:
		estimates, err := queries.CountEstimatesReach(ctx, hub)
		if err != nil {
			return nil, queryFailed("counting what estimates hold", err)
		}
		return map[string]int{"estimates": int(estimates)}, nil
	case module.Sprints:
		row, err := queries.CountSprintsReach(ctx, hub)
		if err != nil {
			return nil, queryFailed("counting what sprints hold", err)
		}
		return map[string]int{"sprints": int(row.Sprints), "entries": int(row.Entries)}, nil
	case module.WhiteboardComments:
		comments, err := queries.CountWhiteboardCommentsReach(ctx, hub)
		if err != nil {
			return nil, queryFailed("counting what board comments hold", err)
		}
		return map[string]int{"comments": int(comments)}, nil
	case module.Promises:
		row, err := queries.CountPromisesReach(ctx, hub)
		if err != nil {
			return nil, queryFailed("counting what promises hold", err)
		}
		return map[string]int{"policies": int(row.Policies), "entries": int(row.Entries)}, nil
	case module.ReplyTemplates:
		templates, err := queries.CountReplyTemplatesReach(ctx)
		if err != nil {
			return nil, queryFailed("counting what reply templates hold", err)
		}
		return map[string]int{"templates": int(templates)}, nil
	case module.Satisfaction:
		ratings, err := queries.CountSatisfactionReach(ctx, hub)
		if err != nil {
			return nil, queryFailed("counting what satisfaction holds", err)
		}
		return map[string]int{"ratings": int(ratings)}, nil
	case module.PublicForms:
		forms, err := queries.CountPublicFormsReach(ctx, hub)
		if err != nil {
			return nil, queryFailed("counting what public forms hold", err)
		}
		return map[string]int{"forms": int(forms)}, nil
	case module.RequesterOrganisations:
		organisations, err := queries.CountRequesterOrganisationsReach(ctx)
		if err != nil {
			return nil, queryFailed("counting what requester organisations hold", err)
		}
		return map[string]int{"organisations": int(organisations)}, nil
	case module.Discovery:
		row, err := queries.CountDiscoveryReach(ctx, hub)
		if err != nil {
			return nil, queryFailed("counting what discovery holds", err)
		}
		return map[string]int{
			"connectors": int(row.Connectors), "runs": int(row.Runs), "holds": int(row.Holds), "duplicates": int(row.Duplicates),
		}, nil
	case module.Attestation:
		row, err := queries.CountAttestationReach(ctx, hub)
		if err != nil {
			return nil, queryFailed("counting what attestation holds", err)
		}
		return map[string]int{"campaigns": int(row.Campaigns), "open": int(row.Open)}, nil
	case module.PageComments:
		row, err := queries.CountPageCommentsReach(ctx, hub)
		if err != nil {
			return nil, queryFailed("counting what page comments hold", err)
		}
		return map[string]int{"comments": int(row.Comments), "open": int(row.Open)}, nil
	case module.Drafts:
		drafts, err := queries.CountDraftsReach(ctx, hub)
		if err != nil {
			return nil, queryFailed("counting what drafts hold", err)
		}
		return map[string]int{"drafts": int(drafts)}, nil
	case module.Verification:
		verified, err := queries.CountVerificationReach(ctx, hub)
		if err != nil {
			return nil, queryFailed("counting what verification holds", err)
		}
		return map[string]int{"verified": int(verified)}, nil
	case module.PublicLinks:
		links, err := queries.CountPublicLinksReach(ctx, hub)
		if err != nil {
			return nil, queryFailed("counting what sharing outside holds", err)
		}
		return map[string]int{"links": int(links)}, nil
	case module.Translations:
		variants, err := queries.CountTranslationsReach(ctx, hub)
		if err != nil {
			return nil, queryFailed("counting what translations hold", err)
		}
		return map[string]int{"variants": int(variants)}, nil
	case module.HelpArticles:
		row, err := queries.CountHelpArticlesReach(ctx, hub)
		if err != nil {
			return nil, queryFailed("counting what help articles hold", err)
		}
		return map[string]int{"articles": int(row.Articles), "ratings": int(row.Ratings)}, nil
	case module.Register:
		records, err := queries.CountRegisterReach(ctx, hub)
		if err != nil {
			return nil, queryFailed("counting what the register holds", err)
		}
		return map[string]int{"records": int(records)}, nil
	case module.Software:
		aliases, err := queries.CountSoftwareReach(ctx)
		if err != nil {
			return nil, queryFailed("counting what software holds", err)
		}
		return map[string]int{"aliases": int(aliases)}, nil
	case module.Timesheets:
		timesheets, err := queries.CountTimesheetsReach(ctx)
		if err != nil {
			return nil, queryFailed("counting what timesheets hold", err)
		}
		return map[string]int{"timesheets": int(timesheets)}, nil
	case module.Capacity:
		row, err := queries.CountCapacityReach(ctx)
		if err != nil {
			return nil, queryFailed("counting what capacity holds", err)
		}
		return map[string]int{"capacities": int(row.Capacities), "absences": int(row.Absences)}, nil
	case module.RatesBudgets:
		row, err := queries.CountRatesBudgetsReach(ctx, hub)
		if err != nil {
			return nil, queryFailed("counting what rates and budgets hold", err)
		}
		return map[string]int{
			"cost_rates": int(row.CostRates), "billing_rates": int(row.BillingRates), "budgets": int(row.Budgets),
		}, nil
	case module.Portfolios:
		portfolios, err := queries.CountPortfoliosReach(ctx)
		if err != nil {
			return nil, queryFailed("counting what portfolios hold", err)
		}
		return map[string]int{"portfolios": int(portfolios)}, nil
	case module.PublicRoadmaps:
		links, err := queries.CountPublicRoadmapsReach(ctx)
		if err != nil {
			return nil, queryFailed("counting what public roadmaps hold", err)
		}
		return map[string]int{"links": int(links)}, nil
	case module.Baselines:
		baselines, err := queries.CountBaselinesReach(ctx, hub)
		if err != nil {
			return nil, queryFailed("counting what baselines hold", err)
		}
		return map[string]int{"baselines": int(baselines)}, nil
	}
	return map[string]int{}, nil
}
