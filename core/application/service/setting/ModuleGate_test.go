// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package setting_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	usecases "github.com/Jersyfi/hubtask/core/application/catalogue"
	settingrepo "github.com/Jersyfi/hubtask/core/application/repository/setting"
	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	domain "github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

var (
	ownLevelsKey = domain.Key("module.workflows.own_levels")
	sprint       = shared.MustParseID("018f0000-0000-7000-8000-0000000000b1")
	entry        = shared.MustParseID("018f0000-0000-7000-8000-0000000000e1")
	nowhere      = shared.MustParseID("018f0000-0000-7000-8000-0000000000fe")
)

func passes(context.Context, appshared.ActorContext, usecase.Input) (usecase.Output, error) {
	return usecase.Output{}, nil
}

// gateFixture is a workspace with Workflows on, a hub and a collection in it, and own levels stored
// as the case wants at the workspace and the hub.
func gateFixture(t *testing.T, workspace, atHub string, descriptors ...usecase.Descriptor) *usecase.Registry {
	t.Helper()
	modules, store, _ := fixture()
	if _, err := (settingservice.SetModule{Modules: modules}).Execute(context.Background(), actor(),
		settingservice.SetModuleCommand{Module: module.Workflows, Switch: settingservice.SwitchOn}); err != nil {
		t.Fatal(err)
	}
	put := func(place settingrepo.Place, value string) {
		if value == "" {
			return
		}
		if err := store.Put(context.Background(), "", place, ownLevelsKey, domain.Entry{Value: value, Hold: domain.HoldSet}, clock{}.Now()); err != nil {
			t.Fatal(err)
		}
	}
	put(settingrepo.Place{Level: domain.LevelWorkspace, ScopeID: tenant}, workspace)
	put(settingrepo.Place{Level: domain.LevelHub, ScopeID: hub}, atHub)
	gate := settingservice.ModuleGate{
		Modules: modules, Items: gateItems{entry: list},
		Objects: map[string]settingservice.GateObject{
			"sprint_id": func(_ context.Context, id shared.ID) (shared.ID, error) {
				if id == sprint {
					return list, nil
				}
				return "", shared.ErrNotFound
			},
			"goal_id": func(_ context.Context, id shared.ID) (shared.ID, error) {
				return "", errors.New("the store is gone")
			},
		},
	}
	registry, err := usecase.NewRegistry(gate.Wrap(nil), descriptors...)
	if err != nil {
		t.Fatal(err)
	}
	return registry
}

func ownLevelsOperation() usecase.Descriptor {
	return usecase.Descriptor{
		Name: "MakeLevel", Summary: "test", Module: module.Workflows, Option: module.OwnLevels,
		Input: []usecase.Field{
			{Name: "hub_id", Kind: usecase.KindID}, {Name: "item_id", Kind: usecase.KindID},
			{Name: "sprint_id", Kind: usecase.KindID}, {Name: "goal_id", Kind: usecase.KindID},
		},
		Handler: usecase.HandlerFunc(passes),
	}
}

// T-35: the option is judged where the input locates the call - a hub, an entry's collection, an
// object's collection - and every lookup that cannot resolve refuses instead of falling back to
// the workspace.
func TestTheGateJudgesAnOptionWhereTheInputLocatesIt(t *testing.T) {
	cases := []struct {
		name             string
		workspace, atHub string
		in               usecase.Input
		code             string
	}{
		{"at the workspace, allowed", "", "", usecase.Input{}, ""},
		{"at the workspace, not allowed", "OFF", "", usecase.Input{}, module.OptionOffCode},
		{"a hub that stores nothing has Hubtask's default, not in use", "", "", usecase.Input{"hub_id": hub.String()}, module.OptionOffCode},
		{"a hub that switched it on", "", "ON", usecase.Input{"hub_id": hub.String()}, ""},
		{"a hub under a workspace that does not allow it", "OFF", "ON", usecase.Input{"hub_id": hub.String()}, module.OptionOffCode},
		{"a collection's hub decides", "ON", "OFF", usecase.Input{"hub_id": list.String()}, module.OptionOffCode},
		{"an entry is judged at its collection's hub", "ON", "OFF", usecase.Input{"item_id": entry.String()}, module.OptionOffCode},
		{"an entry in a hub that has it", "", "ON", usecase.Input{"item_id": entry.String()}, ""},
		{"a sprint is judged at its collection's hub", "ON", "OFF", usecase.Input{"sprint_id": sprint.String()}, module.OptionOffCode},
		{"a sprint in a hub that has it", "", "ON", usecase.Input{"sprint_id": sprint.String()}, ""},
		{"closed: an unknown hub", "ON", "", usecase.Input{"hub_id": nowhere.String()}, module.OptionOffCode},
		{"closed: an unknown entry", "ON", "", usecase.Input{"item_id": nowhere.String()}, module.OptionOffCode},
		{"closed: an unknown sprint", "ON", "", usecase.Input{"sprint_id": nowhere.String()}, module.OptionOffCode},
		{"closed: an object lookup that fails", "ON", "", usecase.Input{"goal_id": nowhere.String()}, module.OptionOffCode},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			registry := gateFixture(t, c.workspace, c.atHub, ownLevelsOperation())
			_, err := registry.Invoke(context.Background(), "MakeLevel", actor(), c.in)
			if c.code == "" {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				return
			}
			if !refusedWith(err, c.code) || !errors.Is(err, shared.ErrForbidden) {
				t.Fatalf("%v, want %s", err, c.code)
			}
			var refusal *shared.Error
			if errors.As(err, &refusal) && (refusal.Params["option"] != "own_levels" || refusal.Params["module"] != "WORKFLOWS") {
				t.Errorf("params %v", refusal.Params)
			}
		})
	}
}

// The product comes first: an option of a product off at the place is refused module.off.
func TestAnOptionOfAProductOffIsRefusedAsTheProduct(t *testing.T) {
	modules, _, _ := fixture()
	registry, err := usecase.NewRegistry(settingservice.ModuleGate{Modules: modules}.Wrap(nil), ownLevelsOperation())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := registry.Invoke(context.Background(), "MakeLevel", actor(), usecase.Input{}); !refusedWith(err, module.OffCode) {
		t.Fatalf("%v, want %s", err, module.OffCode)
	}
}

// A part of an operation: a present field whose option is out of use is refused at its path; the
// operation without it passes, product or not.
func TestTheGateRefusesAFieldWhoseOptionIsOutOfUse(t *testing.T) {
	descriptor := usecase.Descriptor{
		Name: "MakeThing", Summary: "test",
		Input: []usecase.Field{
			{Name: "hub_id", Kind: usecase.KindID},
			{Name: "level", Kind: usecase.KindString, Option: module.OwnLevels},
		},
		Handler: usecase.HandlerFunc(passes),
	}
	registry := gateFixture(t, "", "OFF", descriptor)
	if _, err := registry.Invoke(context.Background(), "MakeThing", actor(), usecase.Input{"hub_id": hub.String()}); err != nil {
		t.Fatalf("without the field: %v", err)
	}
	_, err := registry.Invoke(context.Background(), "MakeThing", actor(), usecase.Input{"hub_id": hub.String(), "level": "epic"})
	var refusal *shared.Error
	if !errors.As(err, &refusal) || refusal.DetailCode != module.OptionOffCode ||
		len(refusal.Fields) != 1 || refusal.Fields[0].Path != "/level" {
		t.Fatalf("%v, want %s at /level", err, module.OptionOffCode)
	}
}

func TestTheGateReadsAnOptionInTheSameTransaction(t *testing.T) {
	modules, _, _ := fixture()
	work := &countingWork{}
	modules.UnitOfWork = work
	registry, err := usecase.NewRegistry(settingservice.ModuleGate{Modules: modules}.Wrap(nil), ownLevelsOperation())
	if err != nil {
		t.Fatal(err)
	}
	_, _ = registry.Invoke(context.Background(), "MakeLevel", actor(), usecase.Input{"hub_id": hub.String()})
	if work.opened != 1 {
		t.Errorf("the gate opened %d transactions, want one", work.opened)
	}
}

// A use case whose place the gate cannot read from its input asks the same question itself.
func TestAUseCaseAsksForAnOptionAtAHub(t *testing.T) {
	modules, store, _ := fixture()
	ctx := context.Background()
	if _, err := (settingservice.SetModule{Modules: modules}).Execute(ctx, actor(),
		settingservice.SetModuleCommand{Module: module.Workflows, Switch: settingservice.SwitchOn}); err != nil {
		t.Fatal(err)
	}
	if err := modules.RequireOption(ctx, actor(), "", "", module.OwnLevels); err != nil {
		t.Fatalf("at the workspace: %v", err)
	}
	if err := modules.RequireOption(ctx, actor(), hub, "", module.OwnLevels); !refusedWith(err, module.OptionOffCode) {
		t.Fatalf("at a hub storing nothing: %v", err)
	}
	if err := store.Put(ctx, "", settingrepo.Place{Level: domain.LevelHub, ScopeID: hub}, ownLevelsKey,
		domain.Entry{Value: "ON", Hold: domain.HoldSet}, clock{}.Now()); err != nil {
		t.Fatal(err)
	}
	if err := modules.RequireOption(ctx, actor(), hub, "", module.OwnLevels); err != nil {
		t.Fatalf("at a hub that switched it on: %v", err)
	}
}

func TestTheRegistryRefusesAnOptionOfAnotherModule(t *testing.T) {
	for name, descriptor := range map[string]usecase.Descriptor{
		"of another module": {Name: "Wrong", Summary: "test", Module: module.Planning, Option: module.OwnLevels, Handler: usecase.HandlerFunc(passes)},
		"unknown":           {Name: "Wrong", Summary: "test", Module: module.Workflows, Option: module.OptionRef{Module: module.Workflows, Option: "nope"}, Handler: usecase.HandlerFunc(passes)},
		"on a field":        {Name: "Wrong", Summary: "test", Input: []usecase.Field{{Name: "x", Kind: usecase.KindString, Option: module.OptionRef{Module: module.Time, Option: "nope"}}}, Handler: usecase.HandlerFunc(passes)},
	} {
		if _, err := usecase.NewRegistry(nil, descriptor); err == nil {
			t.Errorf("%s: registered", name)
		}
	}
}

// optionRows is application §3.1's last column, one row per option attached: the operations of the
// catalogue the option gates whole, and as "Operation.field" an input it gates where present.
var optionRows = map[module.OptionRef][]string{
	module.TypesForms: {
		"ListEntryTypes", "CreateEntryType", "ChangeEntryType", "DeleteEntryType", "CopyEntryTypeHere",
		"SetEntryTypeForm", "SetItemEntryType",
	},
	module.OwnLevels: {"CreateLevel", "DeleteLevel"},
	module.Approvals: {
		"DecideApproval", "ListMyApprovals", "ReadEntryApprovals", "SetApprovalDelegation",
		"ReadApprovalDelegation", "EndApprovalDelegation",
	},
	module.Releases: {
		"ListReleases", "ReadRelease", "CreateRelease", "UpdateRelease", "DeleteRelease", "RestoreRelease", "ListReleaseHistory",
		"PublishRelease", "AddReleaseEntries", "RemoveReleaseEntries",
	},
	module.Baselines: {
		"TakeBaseline", "ListBaselines", "CompareBaseline", "DeleteBaseline", "ReadPlanTolerance", "SetPlanTolerance",
		"ReadWorkspaceTolerance", "SetWorkspaceTolerance",
	},
	module.Estimates: {"SetEntryEstimate", "ClearEntryEstimate", "ReadEstimatesVsActuals.plan_id"},
	module.WhiteboardComments: {
		"AddWhiteboardComment", "ListWhiteboardComments", "ChangeWhiteboardComment", "DeleteWhiteboardComment",
	},
	module.Promises: {
		"ListSlaPolicies", "DefineSlaPolicy", "DeleteSlaPolicy", "CopySlaPolicyHere", "ReadEntrySla", "ReportSla",
		"ReadMyDeadlinesKept",
	},
	module.RequesterOrganisations: {
		"ListRequesterOrganisations", "DefineRequesterOrganisation", "DeleteRequesterOrganisation",
	},
	module.Discovery: {
		"ListCiSources", "DefineCiSource", "ListCiConnectors", "DefineCiConnector", "SetCiConnectorCredential",
		"RunCiConnector", "ListCiAlerts", "ReconcileCis", "ListCiRuns", "ReadCiRun", "ListCiHolds", "DismissCiHold",
		"ListCiDuplicates", "ResolveCiDuplicate",
	},
	module.Attestation: {
		"ListCiCampaigns", "StartCiCampaign", "ReadCiCampaign", "AttestCi", "ConfirmCi", "RemindCiCampaign",
		"CloseCiCampaign",
	},
	module.Register: {"ListCiAssets", "ReadCiAsset", "RegisterCiAsset", "MoveCiAsset"},
	module.Software: {"ListSoftwareAliases", "DefineSoftwareAlias", "RemoveSoftwareAlias", "ListSoftwareProducts"},
	module.Capacity: {
		"ListCapacities", "SetCapacity", "RemoveCapacity", "ListAbsences", "RecordAbsence", "UpdateAbsence",
		"RemoveAbsence", "ReadWorkload",
	},
	module.Portfolios: {
		"ListPortfolios", "ReadPortfolio", "CreatePortfolio", "UpdatePortfolio", "DeletePortfolio",
		"ReportPortfolioStatus", "ListPortfolioUpdates", "ReadPortfolioRoadmap",
	},
	module.PublicRoadmaps: {"ReadPortfolioPublicLink", "CreatePortfolioPublicLink", "DeletePortfolioPublicLink"},
	module.Translations:   {"ListPageLanguageVariants", "LinkPageLanguageVariant", "UnlinkPageLanguageVariant"},
	module.PageComments:   {"AddPageComment", "ListPageComments", "ChangePageComment", "DeletePageComment"},
	module.Drafts:         {"PublishPage", "DiscardPageDraft"},
	module.Verification:   {"VerifyPage"},
	module.PublicLinks:    {"CreatePagePublicLink", "DeletePagePublicLink"},
	module.HelpArticles: {
		"PublishPageToPortal", "UnpublishPageFromPortal", "SuggestArticles", "ReadArticle", "RateArticle",
		"ListPortalKnowledge",
	},
	module.RatesBudgets: {
		"ListBillingRates", "SetBillingRate", "RemoveBillingRate", "ListCostRates", "SetCostRate", "RemoveCostRate",
		"ReadBudget", "SetBudget", "RemoveBudget", "ExportTimeRecords.costs",
	},
	module.Timesheets: {
		"ReadTimesheet", "CopyTimesheetWeek", "SubmitTimesheet", "WithdrawTimesheet", "ApproveTimesheet",
		"RejectTimesheet", "ListTimesheets",
	},
	module.ReplyTemplates: {"ListReplyTemplates", "DefineReplyTemplate", "DeleteReplyTemplate", "RenderReplyTemplate"},
	module.Satisfaction:   {"RateMyRequest"},
	module.PublicForms:    {"CreatePublicForm", "ReadPublicForm", "DeletePublicForm"},
	module.Sprints: {
		"CreateSprint", "UpdateSprint", "ListSprints", "ReadSprint", "ListMyRunningSprints", "DeleteSprint",
		"RestoreSprint", "ListSprintHistory", "AddSprintEntries", "RemoveSprintEntries", "StartSprint", "CloseSprint", "ReadSprintBacklog",
		"ReadVelocity",
	},
}

// Every option gates the operations its row names and no other, through the one gate every door
// comes through: not allowed at the workspace, each is refused module.option_off with the option's
// name, wherever its input points.
func TestEveryOptionGatesTheOperationsOfItsRow(t *testing.T) {
	gated := map[module.OptionRef][]string{}
	descriptors := map[string]usecase.Descriptor{}
	for _, descriptor := range usecases.Descriptors() {
		if !descriptor.Option.IsZero() {
			gated[descriptor.Option] = append(gated[descriptor.Option], descriptor.Name)
			descriptors[descriptor.Name] = descriptor
		}
		for _, field := range descriptor.Input {
			if field.Option.Option != "" {
				name := descriptor.Name + "." + field.Name
				gated[field.Option] = append(gated[field.Option], name)
				descriptors[name] = descriptor
			}
		}
	}
	for ref, want := range optionRows {
		if got := gated[ref]; !slices.Equal(slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(want))) {
			t.Errorf("%s gates %v, want %v", ref, got, want)
		}
	}
	for ref := range gated {
		if _, held := optionRows[ref]; !held {
			t.Errorf("%s gates %v and has no row here", ref, gated[ref])
		}
	}
	for ref, names := range optionRows {
		option, _ := module.LookupOption(ref)
		modules, store, _ := fixture()
		off := any(module.ValueOff)
		if option.IsFlag() {
			off = false
		}
		store.rows[workspaceAt] = map[domain.Key]domain.Entry{
			ref.Module.SettingKey(): {Value: true, Hold: domain.HoldSet},
			option.SettingKey():     {Value: off, Hold: domain.HoldSet},
		}
		wrap := settingservice.ModuleGate{Modules: modules}.Wrap(nil)
		for _, name := range names {
			descriptor := descriptors[name]
			if descriptor.Module != "" {
				store.rows[workspaceAt][descriptor.Module.SettingKey()] = domain.Entry{Value: true, Hold: domain.HoldSet}
			}
			in := usecase.Input{}
			if _, field, ok := strings.Cut(name, "."); ok {
				in[field] = hub.String()
			}
			_, err := wrap(descriptor, usecase.HandlerFunc(passes)).Invoke(context.Background(), actor(), in)
			var refusal *shared.Error
			if !refusedWith(err, module.OptionOffCode) || !errors.As(err, &refusal) || refusal.Params["option"] != ref.Option {
				t.Errorf("%s with %s not allowed = %v, want module.option_off", name, ref, err)
			}
		}
	}
}

// A flag option is read under its flag's own key, outside the module area, and a hub only narrows
// it: the workspace off and the hub on is refused, the workspace on and the hub storing nothing
// admitted, the hub's false refused (choice 213).
func TestTheGateReadsAFlagOptionByItsFlagAndAHubOnlyNarrowsIt(t *testing.T) {
	descriptor := usecase.Descriptor{
		Name: "MakeAForm", Summary: "test", Option: module.PublicForms,
		Input: []usecase.Field{{Name: "collection_id", Kind: usecase.KindID, Required: true}},
	}
	in := usecase.Input{"collection_id": list.String()}
	cases := []struct {
		name           string
		workspace, hub any
		admitted       bool
	}{
		{"the workspace off, the hub on", false, true, false},
		{"nothing at the workspace, the hub on", nil, true, false},
		{"the workspace on, the hub storing nothing", true, nil, true},
		{"the workspace on, the hub on", true, true, true},
		{"the workspace on, the hub off", true, false, false},
	}
	for _, c := range cases {
		modules, store, _ := fixture()
		store.rows[workspaceAt] = map[domain.Key]domain.Entry{module.ServiceDesk.SettingKey(): {Value: true, Hold: domain.HoldSet}}
		store.rows[hubAt] = map[domain.Key]domain.Entry{}
		if c.workspace != nil {
			store.rows[workspaceAt]["servicedesk.public_forms"] = domain.Entry{Value: c.workspace, Hold: domain.HoldSet}
		}
		if c.hub != nil {
			store.rows[hubAt]["servicedesk.public_forms"] = domain.Entry{Value: c.hub, Hold: domain.HoldSet}
		}
		wrap := settingservice.ModuleGate{Modules: modules}.Wrap(nil)
		_, err := wrap(descriptor, usecase.HandlerFunc(passes)).Invoke(context.Background(), actor(), in)
		if c.admitted != (err == nil) || (err != nil && !refusedWith(err, module.OptionOffCode)) {
			t.Errorf("%s: %v, admitted want %v", c.name, err, c.admitted)
		}
	}
}

// Application §3.3: notes are the base, and a part of a note that is the Wiki's core - the page
// tree, templates, a cover - is refused module.off at its path where the Wiki is off, while the
// rest of the operation passes.
func TestTheWikisInputsOfANoteAreRefusedWhereTheWikiIsOff(t *testing.T) {
	wiki := module.OptionRef{Module: module.Knowledge}
	want := []string{
		"CreatePage.parent_id", "CreatePage.subpages", "CreatePage.template", "CreatePage.template_id",
		"CreatePage.with_subpages", "ListPages.templates", "MovePage.parent_id", "UpdatePage.cover",
		"UpdatePage.template",
	}
	descriptors := map[string]usecase.Descriptor{}
	var got []string
	for _, descriptor := range usecases.Descriptors() {
		descriptors[descriptor.Name] = descriptor
		for _, field := range descriptor.Input {
			if field.Option == wiki {
				got = append(got, descriptor.Name+"."+field.Name)
			}
		}
	}
	if slices.Sort(got); !slices.Equal(got, want) {
		t.Errorf("the Wiki's inputs are %v, want %v", got, want)
	}
	for _, name := range []string{"CreatePage", "ReadPage", "ListPages", "UpdatePage", "MovePage", "TrashPage", "SearchPages", "ExportPage", "CopyPage", "OpenDailyNote"} {
		if d := descriptors[name]; d.Module != "" || !d.Option.IsZero() {
			t.Errorf("%s is gated by %s %s, want the base", name, d.Module, d.Option)
		}
	}
	for _, name := range []string{"SharePage", "RestrictPage", "ReadPageAccess", "ListSharedPages", "SearchCoverImages"} {
		if d := descriptors[name]; d.Module != module.Knowledge || !d.Option.IsZero() {
			t.Errorf("%s is gated by %s %s, want the Wiki's core", name, d.Module, d.Option)
		}
	}
	modules, store, _ := fixture()
	store.rows[workspaceAt] = map[domain.Key]domain.Entry{module.Knowledge.SettingKey(): {Value: false, Hold: domain.HoldSet}}
	wrap := settingservice.ModuleGate{Modules: modules}.Wrap(nil)
	for _, name := range want {
		operation, field, _ := strings.Cut(name, ".")
		descriptor := descriptors[operation]
		_, err := wrap(descriptor, usecase.HandlerFunc(passes)).Invoke(context.Background(), actor(), usecase.Input{field: hub.String()})
		var refusal *shared.Error
		if !refusedWith(err, module.OffCode) || !errors.As(err, &refusal) || len(refusal.Fields) != 1 || refusal.Fields[0].Path != "/"+field {
			t.Errorf("%s with the Wiki off = %v, want module.off at /%s", name, err, field)
		}
		if _, err := wrap(descriptor, usecase.HandlerFunc(passes)).Invoke(context.Background(), actor(), usecase.Input{}); err != nil {
			t.Errorf("%s without its Wiki input, the Wiki off = %v, want it through", operation, err)
		}
	}
}

// An option needing a product is out of use where that product is off, whatever the option's own
// value: help articles in use at the workspace with the desk off are refused module.off with the
// desk's name, and admitted once the desk is on (choice 255).
func TestAnOptionNeedingAProductIsRefusedWhereThatProductIsOff(t *testing.T) {
	descriptor := usecase.Descriptor{Name: "ReadAnArticle", Summary: "test", Module: module.Knowledge, Option: module.HelpArticles}
	for _, desk := range []bool{false, true} {
		modules, store, _ := fixture()
		store.rows[workspaceAt] = map[domain.Key]domain.Entry{
			module.Knowledge.SettingKey():    {Value: true, Hold: domain.HoldSet},
			module.ServiceDesk.SettingKey():  {Value: desk, Hold: domain.HoldSet},
			module.Workflows.SettingKey():    {Value: true, Hold: domain.HoldSet},
			"module.knowledge.help_articles": {Value: module.ValueOn, Hold: domain.HoldSet},
		}
		wrap := settingservice.ModuleGate{Modules: modules}.Wrap(nil)
		_, err := wrap(descriptor, usecase.HandlerFunc(passes)).Invoke(context.Background(), actor(), usecase.Input{})
		if desk {
			if err != nil {
				t.Errorf("with the desk on: %v", err)
			}
			continue
		}
		var refusal *shared.Error
		if !refusedWith(err, module.OffCode) || !errors.As(err, &refusal) || refusal.Params["module"] != string(module.ServiceDesk) {
			t.Errorf("with the desk off: %v, want module.off naming the desk", err)
		}
	}
}

// An option no operation carries is asked by the use case where the act's input places it, as the
// gate reads a place (application §3.6): Every act approved at the act's hub, the workspace's value
// for an act of the workspace, and located false where the input names a place nobody can find.
func TestAnOptionIsAskedWhereAnActsInputPlacesIt(t *testing.T) {
	cases := []struct {
		name             string
		workspace, atHub string
		in               usecase.Input
		inUse, located   bool
	}{
		{"allowed at the workspace, a hub storing nothing", "AVAILABLE", "", usecase.Input{"hub_id": hub.String()}, false, true},
		{"a hub that switched it on", "AVAILABLE", "ON", usecase.Input{"hub_id": hub.String()}, true, true},
		{"an entry is asked at its collection's hub", "AVAILABLE", "ON", usecase.Input{"item_id": entry.String()}, true, true},
		{"an act of the workspace, in use there", "ON", "", usecase.Input{}, true, true},
		{"an act of the workspace, allowed there", "AVAILABLE", "", usecase.Input{}, false, true},
		{"an unknown hub", "ON", "ON", usecase.Input{"hub_id": nowhere.String()}, false, false},
	}
	key := module.ApproveEveryAct.Module.SettingKey()
	option, _ := module.LookupOption(module.ApproveEveryAct)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			modules, store, _ := fixture()
			put := func(place settingrepo.Place, k domain.Key, value any) {
				if err := store.Put(context.Background(), "", place, k, domain.Entry{Value: value, Hold: domain.HoldSet}, clock{}.Now()); err != nil {
					t.Fatal(err)
				}
			}
			workspace := settingrepo.Place{Level: domain.LevelWorkspace, ScopeID: tenant}
			put(workspace, key, true)
			put(workspace, option.SettingKey(), c.workspace)
			if c.atHub != "" {
				put(settingrepo.Place{Level: domain.LevelHub, ScopeID: hub}, option.SettingKey(), c.atHub)
			}
			gate := settingservice.ModuleGate{Modules: modules, Items: gateItems{entry: list}}
			inUse, located, err := gate.OptionAtPlace(context.Background(), actor(), ownLevelsOperation(), c.in, module.ApproveEveryAct)
			if err != nil || inUse != c.inUse || located != c.located {
				t.Fatalf("in use %v, located %v, %v; want %v, %v", inUse, located, err, c.inUse, c.located)
			}
		})
	}
}

// An operation that reaches the trash names an object the gate can find there: otherwise its
// option would be refused as a place nobody could find.
func TestEveryOperationInTheTrashNamesAnObjectTheGateFindsThere(t *testing.T) {
	for _, descriptor := range usecases.Descriptors() {
		if !descriptor.InTrash {
			continue
		}
		if !slices.ContainsFunc(descriptor.Input, func(field usecase.Field) bool {
			return slices.Contains(settingservice.GateTrashFields(), field.Name)
		}) {
			t.Errorf("%s reaches the trash and names no object of %v", descriptor.Name, settingservice.GateTrashFields())
		}
	}
}
