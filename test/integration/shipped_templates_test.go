// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/catalogue"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	automationservice "github.com/Jersyfi/hubtask/core/application/service/automation"
	cmdbservice "github.com/Jersyfi/hubtask/core/application/service/cmdb"
	configservice "github.com/Jersyfi/hubtask/core/application/service/config"
	goalservice "github.com/Jersyfi/hubtask/core/application/service/goal"
	"github.com/Jersyfi/hubtask/core/application/service/identity"
	knowledgeservice "github.com/Jersyfi/hubtask/core/application/service/knowledge"
	levelservice "github.com/Jersyfi/hubtask/core/application/service/level"
	"github.com/Jersyfi/hubtask/core/application/service/notification"
	servicedeskservice "github.com/Jersyfi/hubtask/core/application/service/servicedesk"
	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
	timeservice "github.com/Jersyfi/hubtask/core/application/service/timekeeping"
	"github.com/Jersyfi/hubtask/core/application/service/work"
	workflowservice "github.com/Jersyfi/hubtask/core/application/service/workflow"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	dbfiles "github.com/Jersyfi/hubtask/db"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	celexpression "github.com/Jersyfi/hubtask/infrastructure/expression"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	recurrenceadapter "github.com/Jersyfi/hubtask/infrastructure/recurrence"
	textadapter "github.com/Jersyfi/hubtask/infrastructure/text"
)

// Every template Hubtask ships, taken through the real application layer against PostgreSQL the
// way the template gallery takes it, types included: some refusals only the real use cases give.

const shippedDir = "../../core/application/service/config/shipped"

// shippedFile is a template file as shipped: its key, version and the parts a test asserts on.
type shippedFile struct {
	Key      string                    `json:"key"`
	Version  int                       `json:"version"`
	Document map[string]map[string]any `json:"document"`
	Hub      map[string]map[string]any `json:"hub"`
}

func (f shippedFile) forHubs() bool { return len(f.Hub) > 0 }

func shippedFiles(t *testing.T, dir string) []shippedFile {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("reading the shipped templates in %s: %v", dir, err)
	}
	files := make([]shippedFile, 0, len(paths))
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var file shippedFile
		if err := json.Unmarshal(raw, &file); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		files = append(files, file)
	}
	return files
}

// shippedTemplateCatalogue is the registry the configuration desk applies a document through,
// wired as cmd/server/main.go wires it, as far as a shipped template reaches: every use case a
// template's block or its plan's reach invokes, behind the server's module gate.
func shippedTemplateCatalogue(ctx context.Context, t *testing.T) *usecase.Registry {
	t.Helper()
	unitOfWork := postgres.NewUnitOfWork(appPool(ctx, t))
	clock := clockadapter.System{}
	ids := clockadapter.NewUUIDv7(clock)
	hybrid, err := clockadapter.NewHybridClock(clock, "shipped-templates")
	if err != nil {
		t.Fatalf("building the clock: %v", err)
	}
	levelsMigration, err := dbfiles.LevelsMigration()
	if err != nil {
		t.Fatal(err)
	}
	floor := postgres.SchemaLedger{UnitOfWork: unitOfWork}
	cursors := pageCursors()
	sink := postgres.NewAuditSink(ids)
	forms := textadapter.Forms{}
	jobs := jobQueue(t)
	outbox := postgres.NewOutbox(jobs)
	changes := postgres.NewChangeLog()
	containers, items := containerRepo(), itemRepo()
	groups := postgres.NewGroupRepository(cursors)
	accounts := postgres.NewAccountRepository()
	profiles := postgres.NewCapabilityProfileRepository()
	entryTypes := postgres.NewEntryTypeRepository()
	customFields := postgres.NewCustomFieldRepository()
	workflows := postgres.NewWorkflowRepository()
	buckets := postgres.NewBucketRepository()
	labels := postgres.NewLabelRepository()
	savedViews := postgres.NewSavedViewRepository()
	entryLinks := postgres.NewEntryLinkRepository()
	presets := postgres.NewPresetRepository()
	installationPresets := postgres.NewInstallationPresetRepository()
	history := historyRepo()
	journal := work.ActivityJournal{Entries: history, IDs: ids}
	authorizer := access.Service{
		Memberships: postgres.NewMembershipRepository(), UnitOfWork: unitOfWork, Audit: sink, Clock: clock,
	}
	// The desk's catalogue is the registry below, completed once it is built.
	desk := &shippedDeskCatalogue{}

	structures := work.StructureResolver{
		Containers: containers, Structures: postgres.NewStructureRepository(), Profiles: profiles,
		Presets: presets, Installation: installationPresets,
		Levels: postgres.NewLevelRepository(), Settings: postgres.SettingRepository{},
	}
	starter := work.Starter{
		Starts: postgres.NewStarterRepository(), Permits: authorizer, Authorizer: authorizer,
		Audit: sink, UnitOfWork: unitOfWork, Clock: clock,
	}
	fieldSight := work.FieldSight{Hidings: customFields, Containers: containers, Roles: authorizer, Compiler: celexpression.New()}
	entryGate := work.EntryGate{Structure: structures, Types: items, EntryTypes: entryTypes, Forms: work.FormGate{
		Types: entryTypes, Fields: customFields, Compiler: celexpression.New(), Roles: authorizer,
	}, Sight: fieldSight, Release: work.LadderGate{Floor: floor, GateMigration: levelsMigration}}
	workflowGate := work.WorkflowGate{Workflows: workflows, Compiler: celexpression.New(), Roles: authorizer, Groups: groups}
	boards := work.Boards{
		Buckets: buckets, Statuses: postgres.NewBucketStatusRepository(),
		Containers: containers, Ladders: work.Ladders{Profiles: profiles, Structure: structures},
	}
	completion := work.CompletionWriter{
		Workflow: workflowGate, Boards: boards, Gate: entryGate,
		Items: items, Containers: containers, Profiles: profiles, Authorizer: authorizer,
		Events: outbox, Changes: changes, Audit: sink, Activity: journal, Jobs: jobs,
		UnitOfWork: unitOfWork, Clock: clock, IDs: ids, HLC: hybrid,
		Structure: structures, Milestones: postgres.NewMilestoneRepository(), EntryTypes: entryTypes,
	}
	flowGate := work.FlowGate{Buckets: buckets, Fields: customFields}
	placement := work.PlacementWriter{
		Gate: entryGate, Levels: items, Flow: flowGate, Workflow: workflowGate,
		Statuses:   work.StatusMover{Workflows: workflows, Activity: journal, Changes: changes, HLC: hybrid, Boards: boards},
		Completion: completion,
		Items:      items, Buckets: buckets, Containers: containers, Profiles: profiles,
		Authorizer: authorizer, Events: outbox, Changes: changes, Audit: sink,
		Activity: journal, UnitOfWork: unitOfWork, Clock: clock, IDs: ids, HLC: hybrid,
	}
	containerWriter := work.ContainerWriter{
		Queue: jobs, Containers: containers, Policies: postgres.AutoAssignPolicyRepository{}, Authorizer: authorizer,
		Events: outbox, Changes: changes, Audit: sink, UnitOfWork: unitOfWork,
		Clock: clock, IDs: ids, HLC: hybrid, Text: forms,
	}
	boardPlacement := work.BoardPlacement{
		Boards: boards, Structure: structures, Items: items, Events: outbox, Changes: changes,
		HLC: hybrid, IDs: ids, Jobs: jobs,
	}
	applyLadderChange := work.ApplyLadderChange{
		Ladders: work.Ladders{Profiles: profiles, Structure: structures}, Levels: items, Items: items,
		Events: outbox, Changes: changes, HLC: hybrid, IDs: ids, Activity: journal, Jobs: jobs,
		Placement: boardPlacement,
	}
	bucketWriter := work.BucketWriter{
		Boards: boards, Buckets: buckets, Containers: containers, Authorizer: authorizer,
		Events: outbox, Changes: changes, Audit: sink, UnitOfWork: unitOfWork,
		Clock: clock, IDs: ids, HLC: hybrid, Text: forms, Activity: journal,
	}
	createLabel := work.CreateLabel{
		Labels: labels, Containers: containers, Authorizer: authorizer, Events: outbox, Changes: changes,
		Audit: sink, UnitOfWork: unitOfWork, Clock: clock, IDs: ids, HLC: hybrid, Text: forms,
	}
	itemLabelWriter := work.ItemLabelWriter{
		Gate: entryGate, Items: items, ItemLabels: postgres.NewItemLabelRepository(), Labels: labels, Containers: containers,
		Profiles: profiles, Authorizer: authorizer, Events: outbox, Changes: changes,
		Audit: sink, Activity: journal, UnitOfWork: unitOfWork, Clock: clock, IDs: ids, HLC: hybrid,
	}
	revocations := access.Revocations{
		Permits: authorizer, Grants: postgres.NewMembershipGrantRepository(cursors), Groups: groups,
		Containers: containers, Items: items, Changes: changes, HLC: hybrid,
	}
	customRoles := identity.Roles{
		Store: postgres.NewCustomRoleRepository(), Authorizer: authorizer, Reach: authorizer, Held: authorizer,
		Revocations: revocations, Audit: sink, UnitOfWork: unitOfWork,
		Clock: clock, IDs: ids, Changes: changes, HLC: hybrid,
		Rules: automationservice.RulesNaming{Rules: postgres.NewAutomationRuleRepository(cursors)},
	}
	ruleWriter := automationservice.Writer{
		Rules: postgres.NewAutomationRuleRepository(cursors), Schedules: postgres.NewAutomationRuleRepository(cursors),
		Accounts: accounts, Catalogue: desk,
		References: postgres.NewAutomationReferenceRepository(), CustomRoles: postgres.NewCustomRoleRepository(),
		Conditions: celexpression.New(), Expander: recurrenceadapter.New(), Jobs: jobs,
		Authorizer: authorizer, Audit: sink, UnitOfWork: unitOfWork, Clock: clock, IDs: ids, Text: forms,
	}
	modules := settingservice.Modules{
		Settings: postgres.SettingRepository{}, Containers: containers, Authorizer: authorizer,
		Audit: sink, UnitOfWork: unitOfWork, Clock: clock, IDs: ids,
		Epochs: postgres.NewEpochRepository(), Hold: postgres.NewConfigRepository(),
		Changes: changes, HLC: hybrid, Hubs: postgres.SettingRepository{},
		Drafts:  postgres.NewPageDraftRepository(),
		Bundles: configservice.TakenTemplates{Store: postgres.NewConfigRepository()},
	}
	ladderGate := work.LadderGate{Options: modules, Floor: floor, GateMigration: levelsMigration}
	configDesk := configservice.Desk{
		Catalogue: desk, Store: postgres.NewConfigRepository(), Samples: postgres.SampleEntryRepository{},
		SampleMarks: postgres.SampleObjectRepository{}, TemplatePages: postgres.TemplatePageRepository{},
		GoalSets: postgres.GoalSetRepository{}, Drafts: postgres.ConfigDraftRepository{},
		Settings: postgres.SettingRepository{}, Authorizer: authorizer, Audit: sink, UnitOfWork: unitOfWork,
		Clock: clock, IDs: ids, Words: catalogueRenderer(t), Workspaces: postgres.NewWorkspaceSettingsRepository(),
		Floor: floor,
	}
	starter.Baseline = configservice.StarterTemplates{Desk: configDesk}
	entryTypeRegistry := workflowservice.Registry{
		Types: entryTypes, Authorizer: authorizer, Changes: changes, Audit: sink,
		UnitOfWork: unitOfWork, Clock: clock, IDs: ids, HLC: hybrid, Text: forms,
		Hubs: containers, Visibility: authorizer, Levels: postgres.NewLevelRepository(),
	}
	levelRegistry := levelservice.Registry{
		Levels: postgres.NewLevelRepository(), Authorizer: authorizer, Visibility: authorizer, Hubs: containers,
		Changes: changes, Audit: sink, UnitOfWork: unitOfWork, Clock: clock, IDs: ids,
		HLC: hybrid, Text: forms, Floor: floor, GateMigration: levelsMigration, Options: modules,
		Settings: postgres.SettingRepository{},
	}
	workflowDesk := workflowservice.Desk{
		Workflows: workflows, Containers: containers, Items: items,
		Mover: work.StatusMover{Workflows: workflows, Activity: journal, Changes: changes, HLC: hybrid, Boards: boards},
		Gate:  workflowGate, Compiler: celexpression.New(), Authorizer: authorizer, Changes: changes,
		Audit: sink, UnitOfWork: unitOfWork, Clock: clock, IDs: ids, HLC: hybrid, Text: forms,
		Roles: customRoles.Store, Groups: groups, Visibility: authorizer,
		Boards: work.SchemeBoards{Columns: bucketWriter, Types: entryTypes}, Options: modules,
	}
	linkTypes := work.LinkTypeRegistry{
		Types: postgres.NewLinkTypeRepository(), Authorizer: authorizer, Audit: sink,
		UnitOfWork: unitOfWork, Clock: clock, IDs: ids, Text: forms, Changes: changes, HLC: hybrid,
	}
	pageSpace := knowledgeservice.Space{
		Pages: postgres.NewPageRepository(), Containers: containers, Entries: entryLinks,
		Authorizer: authorizer, Reader: authorizer, Audit: sink, UnitOfWork: unitOfWork,
		Clock: clock, IDs: ids, Text: forms, Changes: changes, HLC: hybrid,
		Workspaces: postgres.NewWorkspaceSettingsRepository(), Marks: postgres.TemplatePageRepository{}, Options: modules,
		Drafting: knowledgeservice.Drafting{Drafts: postgres.NewPageDraftRepository(), Settings: postgres.SettingRepository{}},
	}
	serviceDeskStore := postgres.NewServiceDeskRepository()
	serviceDesk := servicedeskservice.Desk{
		Calendars: serviceDeskStore.Calendars(), Policies: serviceDeskStore.Policies(),
		Records: serviceDeskStore.Records(), Replies: serviceDeskStore.Replies(),
		OLAs: serviceDeskStore.Records(), Groups: servicedeskservice.HeldGroups{Groups: groups},
		Ratings: serviceDeskStore.Ratings(), Organisations: serviceDeskStore.Organisations(),
		HubCalendars: serviceDeskStore.HubCalendars(), Containers: containers, Authorizer: authorizer, Audit: sink,
		UnitOfWork: unitOfWork, Clock: clock, IDs: ids, Text: forms, Visibility: authorizer, Domains: textadapter.Domains{},
		Rules:   automationservice.RulesNaming{Rules: postgres.NewAutomationRuleRepository(cursors)},
		Options: modules,
	}
	planning := postgres.NewPlanningRepository()
	keeper := timeservice.Keeper{
		Store: postgres.NewTimeRepository(), Resources: postgres.NewTimeResourceRepository(), Roles: authorizer,
		Calendars: servicedeskservice.WithInstallation{Calendars: serviceDeskStore.Calendars()},
		Items:     items, Containers: containers, References: entryLinks,
		Plans: planning, Estimates: planning.Sprints(), Authorizer: authorizer, Reader: authorizer,
		Audit: sink, UnitOfWork: unitOfWork, Clock: clock, IDs: ids, Changes: changes, HLC: hybrid,
		Settings: postgres.SettingRepository{},
	}
	steward := goalservice.Steward{
		Store: postgres.NewGoalRepository(), References: entryLinks, Containers: containers, Workflows: workflows,
		Authorizer: authorizer, Reader: authorizer, Audit: sink, UnitOfWork: unitOfWork,
		Clock: clock, IDs: ids, Text: forms, Jobs: jobs, Changes: changes, HLC: hybrid,
		Groups: postgres.NewSnapshotRepository(), Products: modules,
	}
	inventory := cmdbservice.Inventory{
		Store: postgres.NewCmdbRepository(), Containers: containers, Authorizer: authorizer, Audit: sink,
		UnitOfWork: unitOfWork, Clock: clock, IDs: ids, Changes: changes, HLC: hybrid,
		Assurance: postgres.NewCmdbAssuranceRepository(), Reader: authorizer,
		History: postgres.NewCmdbHistoryRepository(cursors),
	}
	createContainer := work.CreateContainer{
		Containers: containers, Authorizer: authorizer, OwnHubs: authorizer, PrivateHubs: privateHubsRule(unitOfWork),
		Grants: postgres.NewMembershipGrantRepository(cursors), Events: outbox, Changes: changes, Audit: sink,
		UnitOfWork: unitOfWork, Clock: clock, IDs: ids, HLC: hybrid, Text: forms, Structure: structures,
		Buckets: buckets, Workspaces: postgres.NewWorkspaceSettingsRepository(), Renderer: catalogueRenderer(t),
		Workflow: workflowGate, Statuses: boards.Statuses,
	}
	workspaceWriter := identity.WorkspaceWriter{
		Workspaces: postgres.NewWorkspaceSettingsRepository(), People: postgres.NewPrivateHubRepository(),
		Structure: work.WorkspaceStructureAnswer{Resolver: structures, UnitOfWork: unitOfWork}, Starter: starter,
		Authorizer: authorizer, Audit: sink, UnitOfWork: unitOfWork, Clock: clock, Text: forms,
		Resolver: privateHubsRule(unitOfWork), Permits: authorizer,
	}
	templates := configservice.StarterTemplates{Desk: configDesk}

	registry, err := usecase.NewRegistry(settingservice.ModuleGate{Modules: modules, Items: items}.Wrap(nil),
		// The configuration desk and the gallery's doors.
		configservice.ListConfigTemplates{Desk: configDesk}.Descriptor(),
		configservice.PlanConfigTemplate{Desk: configDesk}.Descriptor(),
		configservice.PlanConfig{Desk: configDesk}.Descriptor(),
		configservice.ApplyConfig{Desk: configDesk}.Descriptor(),
		configservice.ExportConfig{Desk: configDesk}.Descriptor(),
		configservice.ListSampleEntries{Desk: configDesk}.Descriptor(),
		configservice.AddSampleEntry{Desk: configDesk}.Descriptor(),
		configservice.ListHubTemplatePages{Desk: configDesk}.Descriptor(),
		configservice.AddHubTemplatePage{Desk: configDesk}.Descriptor(),
		configservice.ListGoalSets{Desk: configDesk}.Descriptor(),
		configservice.AddGoalSet{Desk: configDesk}.Descriptor(),
		work.CreateHubFromTemplate{Containers: createContainer, Templates: templates}.Descriptor(),
		createContainer.Descriptor(),
		identity.ReadWorkspace{Writer: workspaceWriter}.Descriptor(),
		// Modules.
		settingservice.ListModules{Modules: modules}.Descriptor(),
		settingservice.SetModule{Modules: modules}.Descriptor(),
		settingservice.ListModuleOptions{Modules: modules}.Descriptor(),
		settingservice.SetModuleOption{Modules: modules}.Descriptor(),
		settingservice.PreviewModuleReach{
			Modules: modules, People: postgres.NewMembershipRepository(),
			Rules: postgres.NewAutomationRuleRepository(cursors), Actions: desk,
		}.Descriptor(),
		// Roles and their groups.
		identity.ListRoles{Roles: customRoles}.Descriptor(),
		identity.CreateRole{Roles: customRoles}.Descriptor(),
		identity.ChangeRole{Roles: customRoles}.Descriptor(),
		identity.DeleteRole{Roles: customRoles}.Descriptor(),
		identity.GrantRole{Roles: customRoles, Grants: identity.GrantMembership{
			Accounts: accounts, Groups: groups, Hubs: postgres.NewHubLockRepository(),
		}}.Descriptor(),
		identity.RevokeRoleGrant{Roles: customRoles}.Descriptor(),
		// Link types, entry types, levels and workflows.
		work.ListLinkTypes{Registry: linkTypes}.Descriptor(),
		work.CreateLinkType{Registry: linkTypes}.Descriptor(),
		work.ChangeLinkType{Registry: linkTypes}.Descriptor(),
		work.DeleteLinkType{Registry: linkTypes}.Descriptor(),
		workflowservice.ListEntryTypes{Registry: entryTypeRegistry}.Descriptor(),
		workflowservice.CreateEntryType{Registry: entryTypeRegistry}.Descriptor(),
		workflowservice.ChangeEntryType{Registry: entryTypeRegistry}.Descriptor(),
		workflowservice.DeleteEntryType{Registry: entryTypeRegistry}.Descriptor(),
		workflowservice.SetEntryTypeForm{Registry: entryTypeRegistry, Desk: workflowservice.FormDesk{
			Fields: customFields, Compiler: celexpression.New(),
			Portal: servicedeskservice.PortalForms{
				Collections: postgres.SettingRepository{}, Containers: containers, Modules: modules, Gate: entryGate,
			},
		}}.Descriptor(),
		levelservice.ListLevels{Registry: levelRegistry}.Descriptor(),
		levelservice.CreateLevel{Registry: levelRegistry}.Descriptor(),
		levelservice.ChangeLevel{Registry: levelRegistry}.Descriptor(),
		levelservice.DeleteLevel{Registry: levelRegistry}.Descriptor(),
		workflowservice.ListWorkflows{Desk: workflowDesk}.Descriptor(),
		workflowservice.CreateWorkflow{Desk: workflowDesk}.Descriptor(),
		workflowservice.SaveWorkflowDraft{Desk: workflowDesk}.Descriptor(),
		workflowservice.PreviewWorkflowPublish{Desk: workflowDesk}.Descriptor(),
		workflowservice.PublishWorkflow{Desk: workflowDesk}.Descriptor(),
		workflowservice.DeleteWorkflow{Desk: workflowDesk}.Descriptor(),
		workflowservice.PreviewWorkflowScheme{Desk: workflowDesk}.Descriptor(),
		workflowservice.SetWorkflowScheme{Desk: workflowDesk}.Descriptor(),
		// Custom fields.
		work.DefineCustomField{
			Fields: customFields, Containers: containers, Profiles: profiles,
			Authorizer: authorizer, Audit: sink, UnitOfWork: unitOfWork,
			Clock: clock, IDs: ids, Text: forms, Compiler: celexpression.New(), Jobs: jobs,
			Changes: work.FieldChanges{Changes: changes, HLC: hybrid},
		}.Descriptor(),
		work.ListCustomFields{Fields: customFields, Containers: containers, Authorizer: authorizer, UnitOfWork: unitOfWork}.Descriptor(),
		// Structure, the workspace's and a container's.
		work.SetWorkspaceStructure{
			Structure: structures, Authorizer: authorizer, Changes: changes,
			Epochs: postgres.NewEpochRepository(), Audit: sink, UnitOfWork: unitOfWork,
			Clock: clock, HLC: hybrid, Text: forms, Ladders: ladderGate,
			Placement: boardPlacement, Apply: applyLadderChange,
		}.Descriptor(),
		work.PreviewWorkspaceStructure{
			Set: work.SetWorkspaceStructure{
				Structure: structures, Authorizer: authorizer, UnitOfWork: unitOfWork, Text: forms, Ladders: ladderGate,
				Apply: applyLadderChange,
			},
			Shapes: items, Reader: authorizer,
		}.Descriptor(),
		work.SetContainerStructure{
			Writer: containerWriter, Structure: structures, Epochs: postgres.NewEpochRepository(),
			Labels: labels, Ladders: ladderGate, Placement: boardPlacement, Apply: applyLadderChange,
			Flatten: work.StructureFlattener{
				Placement: placement, Labels: itemLabelWriter, NewLabels: createLabel, Shapes: items, Flat: items,
			},
		}.Descriptor(),
		work.PreviewContainerStructure{
			Set: work.SetContainerStructure{
				Writer: containerWriter, Structure: structures, Labels: labels, Ladders: ladderGate,
				Apply: applyLadderChange,
			},
			Shapes: items, Reader: authorizer,
		}.Descriptor(),
		work.GetContainer{
			Containers: containers, Authorizer: authorizer, UnitOfWork: unitOfWork, Structure: structures,
			Levels: work.StateModes{Boards: boards, Workflow: workflowGate, EntryTypes: entryTypes, Entries: entryGate},
		}.Descriptor(),
		work.ListContainers{
			Containers: containers, Authorizer: authorizer, Reader: authorizer, UnitOfWork: unitOfWork, Structure: structures,
		}.Descriptor(),
		work.ListPresets{
			Profiles: profiles, Presets: presets, Installation: installationPresets, Authorizer: authorizer,
			UnitOfWork: unitOfWork,
		}.Descriptor(),
		// A hub's furniture: views, sample entries, template pages, rules.
		work.CreateSavedView{
			Views: savedViews, Containers: containers, Authorizer: authorizer,
			Audit: sink, UnitOfWork: unitOfWork, Clock: clock, IDs: ids, Text: forms,
		}.Descriptor(),
		work.ListSavedViews{Views: savedViews, Containers: containers, Authorizer: authorizer, UnitOfWork: unitOfWork}.Descriptor(),
		work.CreateWorkItem{
			Options: modules, Workflow: workflowGate, Gate: entryGate, Items: items, Buckets: buckets,
			Containers: containers, Profiles: profiles, Authorizer: authorizer, Ownership: authorizer,
			Events: outbox, Changes: changes, Audit: sink, Activity: journal, UnitOfWork: unitOfWork,
			Clock: clock, IDs: ids, HLC: hybrid, EntryTypes: entryTypes, Text: forms, Structure: structures,
			Flow: flowGate, Boards: boards,
		}.Descriptor(),
		knowledgeservice.CreatePage{Space: pageSpace}.Descriptor(),
		automationservice.CreateRule{Writer: ruleWriter}.Descriptor(),
		// The actions a shipped rule names, checked when the rule is saved.
		work.AddComment{Writer: work.CommentWriter{
			Gate: entryGate, Comments: postgres.NewCommentRepository(cursors), Items: items, Containers: containers,
			Profiles: profiles, Authorizer: authorizer, Moderation: authorizer, Events: outbox, Changes: changes,
			Audit: sink, Activity: journal, UnitOfWork: unitOfWork, Clock: clock, IDs: ids, HLC: hybrid, Text: forms,
			Holds: postgres.NewLifecycleRepository(),
		}}.Descriptor(),
		work.SetCustomField{
			Gate: entryGate, Items: items, Containers: containers, Profiles: profiles, Fields: customFields,
			Authorizer: authorizer, Visibility: authorizer, Events: outbox, Changes: changes,
			Audit: sink, Activity: journal, UnitOfWork: unitOfWork, Clock: clock, IDs: ids, HLC: hybrid, Text: forms,
			Compiler: celexpression.New(), Groups: groups, Attachments: postgres.NewMediaRepository(cursors),
		}.Descriptor(),
		work.TakeStep{Completion: completion, Options: modules}.Descriptor(),
		notification.NotifyRole{Desk: notification.NoticeDesk{
			Notifications: postgres.NewNotificationRepository(), Preferences: postgres.NewNotificationPreferenceRepository(),
			Accounts: accounts, Items: items, Containers: containers, Groups: groups,
			Holders: postgres.NewMembershipRepository(), CustomRoles: postgres.NewCustomRoleRepository(),
			Restricted: accounts, Authorizer: authorizer, Audit: sink, Jobs: jobs, UnitOfWork: unitOfWork, Clock: clock, IDs: ids,
		}}.Descriptor(),
		automationservice.ListRules{Writer: ruleWriter}.Descriptor(),
		automationservice.UpdateRule{Writer: ruleWriter}.Descriptor(),
		automationservice.EnableRule{Writer: ruleWriter}.Descriptor(),
		automationservice.DisableRule{Writer: ruleWriter}.Descriptor(),
		automationservice.DeleteRule{Writer: ruleWriter}.Descriptor(),
		// The service desk's calendars, policies and replies.
		servicedeskservice.ListBusinessCalendars{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.DefineBusinessCalendar{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.ListHubCalendars{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.DefineHubCalendar{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.ListSlaPolicies{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.DefineSlaPolicy{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.ListReplyTemplates{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.DefineReplyTemplate{Desk: serviceDesk}.Descriptor(),
		servicedeskservice.ListRequesterOrganisations{Desk: serviceDesk}.Descriptor(),
		// Time, goals and assets.
		timeservice.ListWorkTypes{Keeper: keeper}.Descriptor(),
		timeservice.DefineWorkType{Keeper: keeper}.Descriptor(),
		goalservice.ListGoalPeriods{Steward: steward}.Descriptor(),
		goalservice.DefineGoalPeriod{Steward: steward}.Descriptor(),
		goalservice.CreateGoal{Steward: steward}.Descriptor(),
		cmdbservice.ListCiClasses{Inventory: inventory}.Descriptor(),
		cmdbservice.DefineCiClass{Inventory: inventory}.Descriptor(),
	)
	if err != nil {
		t.Fatalf("building the catalogue: %v", err)
	}
	desk.registry = registry
	return registry
}

// shippedDeskCatalogue is the registry, and a read this test does not wire - a section no shipped
// template names, a setting area - answered as one the reader may not read, which the desk leaves
// out of the document. A write it does not wire stays the registry's unknown use case.
type shippedDeskCatalogue struct{ registry *usecase.Registry }

func (c *shippedDeskCatalogue) Invoke(ctx context.Context, name string, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
	if _, found := c.registry.Lookup(name); !found && isRead(name) {
		return nil, shared.ErrForbidden.WithDetail("config.section_withheld")
	}
	return c.registry.Invoke(ctx, name, actor, in)
}

func (c *shippedDeskCatalogue) Lookup(name string) (usecase.Descriptor, bool) {
	return c.registry.Lookup(name)
}

func (c *shippedDeskCatalogue) ByAutomationAction(kind string) (usecase.Descriptor, bool) {
	return c.registry.ByAutomationAction(kind)
}

func isRead(name string) bool {
	return strings.HasPrefix(name, "List") || strings.HasPrefix(name, "Read") || strings.HasPrefix(name, "Preview")
}

// gallery takes templates as the template gallery's person does: a session's scopes, the plan
// first, then its apply with the plan's hash, document and provenance.
type gallery struct {
	registry *usecase.Registry
	actor    appshared.ActorContext
}

func newGallery(ctx context.Context, t *testing.T, registry *usecase.Registry) gallery {
	t.Helper()
	_, owner := freshWorkspace(ctx, t, "OWNER")
	owner.Scopes = catalogue.SessionScopes()
	return gallery{registry: registry, actor: owner}
}

// take plans the template version (0 the newest) for the workspace, or for the hub where one is
// named, and applies the plan; it answers every refusal of either.
func (g gallery) take(ctx context.Context, key string, version int, hub string, moduleHubs ...string) []string {
	in := usecase.Input{"key": key}
	if version > 0 {
		in["version"] = version
	}
	if hub != "" {
		in["hub_id"] = hub
	}
	plan, err := g.registry.Invoke(ctx, configservice.PlanConfigTemplateName, g.actor, in)
	if err != nil {
		return takeRefusals("plan", err)
	}
	if refusals, _ := plan["refusals"].([]usecase.Output); len(refusals) > 0 {
		out := make([]string, 0, len(refusals))
		for _, r := range refusals {
			out = append(out, fmt.Sprintf("plan refused %v at %v %v", r["code"], r["path"], r["params"]))
		}
		return out
	}
	apply := usecase.Input{
		"document": plan["document"], "mode": plan["mode"], "plan_hash": plan["plan_hash"],
		"template": plan["template"], "acknowledge": true,
	}
	if hub != "" {
		apply["hub_id"] = hub
	} else if len(moduleHubs) > 0 {
		hubs := make([]any, 0, len(moduleHubs))
		for _, id := range moduleHubs {
			hubs = append(hubs, id)
		}
		apply["module_hub_ids"] = hubs
	}
	applied, err := g.registry.Invoke(ctx, configservice.ApplyConfigName, g.actor, apply)
	if err != nil {
		return takeRefusals("apply", err)
	}
	if applied["state"] != "APPLIED" {
		return []string{fmt.Sprintf("apply answered %v", applied["state"])}
	}
	return nil
}

// hubFromTemplate makes a hub from the template as the hub dialog does, its samples taken.
func (g gallery) hubFromTemplate(ctx context.Context, file shippedFile) []string {
	_, err := g.registry.Invoke(ctx, work.CreateHubFromTemplateName, g.actor, usecase.Input{
		"name": "Hub " + file.Key, "template": file.Key, "samples": len(file.Hub["samples"]) > 0, "acknowledge": true,
	})
	if err != nil {
		return takeRefusals("hub from template", err)
	}
	return nil
}

func (g gallery) plainHub(ctx context.Context, t *testing.T, name string) string {
	t.Helper()
	made, err := g.registry.Invoke(ctx, work.CreateContainerName, g.actor, usecase.Input{"type": "HUB", "name": name})
	if err != nil {
		t.Fatalf("making the hub: %v", err)
	}
	id, _ := made["id"].(string)
	return id
}

// everyProductOff switches every module off at the workspace, a module before the one it needs.
func (g gallery) everyProductOff(ctx context.Context, t *testing.T) {
	t.Helper()
	keys := slices.Clone(module.Keys())
	slices.Reverse(keys)
	for _, key := range keys {
		if _, err := g.registry.Invoke(ctx, settingservice.SetModuleName, g.actor,
			usecase.Input{"module": string(key), "switch": "OFF"}); err != nil {
			t.Fatalf("switching %s off: %v", key, err)
		}
	}
}

// holdsBlocks checks that the template's types and levels are the workspace's afterwards.
func (g gallery) holdsBlocks(ctx context.Context, t *testing.T, file shippedFile) {
	t.Helper()
	for section, list := range map[string]struct {
		name string
		in   usecase.Input
	}{
		"types":  {"ListEntryTypes", usecase.Input{}},
		"levels": {"ListLevels", usecase.Input{"limit": 100, "include_archived": true}},
	} {
		if len(file.Document[section]) == 0 {
			continue
		}
		answer, err := g.registry.Invoke(ctx, list.name, g.actor, list.in)
		if err != nil {
			t.Errorf("%s after the template: %v", list.name, err)
			continue
		}
		held := heldKeys(answer)
		for key := range file.Document[section] {
			if !held[key] {
				t.Errorf("%s.%s is missing after the template (held: %v)", section, key, held)
			}
		}
	}
}

func heldKeys(answer usecase.Output) map[string]bool {
	held := map[string]bool{}
	for _, value := range answer {
		rows, _ := value.([]usecase.Output)
		for _, row := range rows {
			if key, ok := row["key"].(string); ok {
				held[key] = true
			}
		}
	}
	return held
}

func takeRefusals(step string, err error) []string {
	var refusal *shared.Error
	if !errors.As(err, &refusal) {
		return []string{fmt.Sprintf("%s failed: %v", step, err)}
	}
	if len(refusal.Fields) == 0 {
		return []string{fmt.Sprintf("%s refused %s %v", step, refusal.DetailCode, refusal.Params)}
	}
	out := make([]string, 0, len(refusal.Fields))
	for _, field := range refusal.Fields {
		out = append(out, fmt.Sprintf("%s refused %s at %s %v (%s %v)", step, field.Code, field.Path, field.Params,
			refusal.DetailCode, refusal.Params))
	}
	return out
}

func reportRefusals(t *testing.T, what string, refusals []string) {
	t.Helper()
	for _, refusal := range refusals {
		t.Errorf("%s: %s", what, refusal)
	}
}

// UC-INS-21 and configuration.md §9: every shipped template, its newest version, is taken on a
// fresh workspace without a refusal - a hub made from it where it has a hub part, the workspace's
// part planned and applied where it has none - once as the workspace is made and once with every
// product switched off first, and its types and levels are the workspace's afterwards.
func TestEveryShippedTemplateAppliesOnAFreshWorkspace(t *testing.T) {
	ctx := context.Background()
	registry := shippedTemplateCatalogue(ctx, t)
	for _, variant := range []struct {
		name string
		off  bool
	}{{"as provisioned", false}, {"every product off", true}} {
		t.Run(variant.name, func(t *testing.T) {
			for _, file := range shippedFiles(t, shippedDir) {
				t.Run(file.Key, func(t *testing.T) {
					g := newGallery(ctx, t, registry)
					if variant.off {
						g.everyProductOff(ctx, t)
					}
					taken := fmt.Sprintf("%s v%d", file.Key, file.Version)
					if file.forHubs() {
						reportRefusals(t, taken+" as a hub", g.hubFromTemplate(ctx, file))
					} else {
						reportRefusals(t, taken, g.take(ctx, file.Key, 0, ""))
					}
					if !t.Failed() {
						g.holdsBlocks(ctx, t, file)
					}
				})
			}
		})
	}
}

// configuration.md §8: a workspace and a hub that took the version before of a reworked template
// upgrade to its newest version through the gallery's update without a refusal.
func TestEachReworkedTemplateUpgradesFromItsPreviousVersion(t *testing.T) {
	ctx := context.Background()
	registry := shippedTemplateCatalogue(ctx, t)
	newest := map[string]shippedFile{}
	for _, file := range shippedFiles(t, shippedDir) {
		newest[file.Key] = file
	}
	for _, previous := range shippedFiles(t, filepath.Join(shippedDir, "previous")) {
		t.Run(previous.Key, func(t *testing.T) {
			current, found := newest[previous.Key]
			if !found {
				t.Fatalf("no newest version beside the previous one")
			}
			g := newGallery(ctx, t, registry)
			var hubs []string
			if previous.forHubs() {
				hubs = append(hubs, g.plainHub(ctx, t, "Hub "+previous.Key))
			}
			from := fmt.Sprintf("%s v%d", previous.Key, previous.Version)
			reportRefusals(t, from, g.take(ctx, previous.Key, previous.Version, "", hubs...))
			for _, hub := range hubs {
				reportRefusals(t, from+" for the hub", g.take(ctx, previous.Key, previous.Version, hub))
			}
			if t.Failed() {
				return
			}
			to := fmt.Sprintf("%s v%d over v%d", current.Key, current.Version, previous.Version)
			reportRefusals(t, to, g.take(ctx, current.Key, 0, "", hubs...))
			if current.forHubs() {
				for _, hub := range hubs {
					reportRefusals(t, to+" for the hub", g.take(ctx, current.Key, 0, hub))
				}
			}
			if !t.Failed() {
				g.holdsBlocks(ctx, t, current)
			}
		})
	}
}

// configuration.md, a module's block: taking a template keeps the options the workspace set itself
// that the template's block does not name. Scrum names Planning's estimates and sprints; the
// workspace's Releases stays as it set it.
func TestTakingATemplateKeepsTheOptionsItDoesNotName(t *testing.T) {
	ctx := context.Background()
	registry := shippedTemplateCatalogue(ctx, t)
	g := newGallery(ctx, t, registry)
	if _, err := registry.Invoke(ctx, settingservice.SetModuleOptionName, g.actor,
		usecase.Input{"module": "PLANNING", "option": "releases", "value": "ON"}); err != nil {
		t.Fatalf("switching Releases on: %v", err)
	}
	reportRefusals(t, "scrum_team", g.take(ctx, "scrum_team", 0, ""))
	listed, err := registry.Invoke(ctx, settingservice.ListModuleOptionsName, g.actor, usecase.Input{"module": "PLANNING"})
	if err != nil {
		t.Fatalf("listing Planning's options: %v", err)
	}
	held := map[string]string{}
	for _, option := range listed["data"].([]usecase.Output) {
		held[fmt.Sprint(option["option"])] = fmt.Sprint(option["value"]) + " " + fmt.Sprint(option["source"])
	}
	if held["releases"] != "ON WORKSPACE" || held["sprints"] != "ON WORKSPACE" {
		t.Errorf("Planning's options are %v, want releases and sprints ON at the workspace", held)
	}
}

// UC-WRK-50 check 12: every shipped template with a hub part adds to a hub made plain, as the
// hub's *Add a package* takes it - the workspace's part first, naming the hub, then the hub's own
// part planned with add_only and applied - without a refusal. The options its parts need are
// switched on by the take itself; the hub had none of them.
func TestEveryShippedBundleAddsToAPlainHub(t *testing.T) {
	ctx := context.Background()
	registry := shippedTemplateCatalogue(ctx, t)
	for _, file := range shippedFiles(t, shippedDir) {
		if !file.forHubs() {
			continue
		}
		t.Run(file.Key, func(t *testing.T) {
			g := newGallery(ctx, t, registry)
			hub := g.plainHub(ctx, t, "Plain "+file.Key)
			taken := fmt.Sprintf("%s v%d", file.Key, file.Version)
			if len(file.Document) > 0 {
				reportRefusals(t, taken+" for the workspace", g.take(ctx, file.Key, 0, "", hub))
			}
			if t.Failed() {
				return
			}
			reportRefusals(t, taken+" added to the hub", g.add(ctx, file.Key, hub))
		})
	}
}

// add plans the template's hub part for the hub with add_only, as a bundle is planned, and
// applies the plan; it answers every refusal of either.
func (g gallery) add(ctx context.Context, key, hub string) []string {
	plan, err := g.registry.Invoke(ctx, configservice.PlanConfigTemplateName, g.actor,
		usecase.Input{"key": key, "hub_id": hub, "add_only": true})
	if err != nil {
		return takeRefusals("plan", err)
	}
	if refusals, _ := plan["refusals"].([]usecase.Output); len(refusals) > 0 {
		out := make([]string, 0, len(refusals))
		for _, r := range refusals {
			out = append(out, fmt.Sprintf("plan refused %v at %v %v", r["code"], r["path"], r["params"]))
		}
		return out
	}
	applied, err := g.registry.Invoke(ctx, configservice.ApplyConfigName, g.actor, usecase.Input{
		"document": plan["document"], "mode": plan["mode"], "plan_hash": plan["plan_hash"],
		"template": plan["template"], "acknowledge": true, "hub_id": hub,
	})
	if err != nil {
		return takeRefusals("apply", err)
	}
	if applied["state"] != "APPLIED" {
		return []string{fmt.Sprintf("apply answered %v", applied["state"])}
	}
	return nil
}
