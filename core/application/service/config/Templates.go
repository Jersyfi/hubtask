// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package config

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"

	configrepo "github.com/Jersyfi/hubtask/core/application/repository/config"
	"github.com/Jersyfi/hubtask/core/application/service/identity"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/config"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
)

const (
	ListConfigTemplatesName   = "ListConfigTemplates"
	PublishConfigTemplateName = "PublishConfigTemplate"
	PlanConfigTemplateName    = "PlanConfigTemplate"
)

// taken is the template an apply records as the workspace's provenance - or a hub's, for the
// template's hub part, or a collection's, for its collection part - if it names one.
type taken struct {
	label      string
	template   *domain.Template
	hub        shared.ID
	collection shared.ID
}

// provenance reads `key@version`, refusing a template the workspace does not have, for a hub one
// without a hub part and for a collection one without a collection part.
func (d Desk) provenance(ctx context.Context, actor appshared.ActorContext, label string, hub, collection shared.ID) (taken, error) {
	if label == "" {
		return taken{}, nil
	}
	key, raw, _ := strings.Cut(label, "@")
	version, err := strconv.Atoi(raw)
	if err != nil || version < 1 {
		return taken{}, domain.ErrTemplateUnknown(label)
	}
	template, found, err := d.presetTemplateOf(ctx, actor, key, version)
	if err != nil {
		return taken{}, err
	}
	if !found {
		if template, err = d.Store.FindTemplate(ctx, key, version); err != nil {
			return taken{}, err
		}
	}
	if err := requireRelease(ctx, d.releaseGate(), template); err != nil {
		return taken{}, err
	}
	switch {
	case !collection.IsZero():
		if !template.ForCollections() {
			return taken{}, refused("config.template_not_for_collections", "/template", map[string]string{"template": label})
		}
	case !hub.IsZero() && !template.ForHubs():
		return taken{}, refused("config.template_not_for_hubs", "/template", map[string]string{"template": label})
	}
	return taken{label: template.Provenance(), template: &template, hub: hub, collection: collection}, nil
}

// releaseGate answers whether a template version is one every server can take: one that needs
// no migration, or one the compatibility floor reached (data.md §7). Asked once per migration a
// call meets; without the port nothing that needs one is reached.
func (d Desk) releaseGate() func(context.Context, domain.Template) (bool, error) {
	reached := map[int]bool{}
	return func(ctx context.Context, t domain.Template) (bool, error) {
		if t.RequiresFloor <= 0 {
			return true, nil
		}
		if d.Floor == nil {
			return false, nil
		}
		if known, asked := reached[t.RequiresFloor]; asked {
			return known, nil
		}
		ok, err := d.Floor.Reached(ctx, int64(t.RequiresFloor))
		if err != nil {
			return false, err
		}
		reached[t.RequiresFloor] = ok
		return ok, nil
	}
}

// requireRelease refuses a template version named by its key and version that waits for the
// release gate.
func requireRelease(ctx context.Context, reaches func(context.Context, domain.Template) (bool, error), t domain.Template) error {
	ready, err := reaches(ctx, t)
	if err != nil {
		return err
	}
	if !ready {
		return shared.ErrConflict.WithDetail("levels.release_incomplete")
	}
	return nil
}

// record keeps the template version taken, with its document then: the base of the next upgrade.
func (t taken) record(ctx context.Context, d Desk) error {
	if t.template == nil {
		return nil
	}
	document, place := t.template.Document, t.hub
	switch {
	case !t.collection.IsZero():
		document, place = t.template.Collection, t.collection
	case !t.hub.IsZero():
		document = t.template.Hub
	}
	return d.Store.PutTemplateUse(ctx, domain.TemplateUse{
		HubID: place, TemplateKey: t.template.Key, Version: t.template.Version, Document: document, At: d.Clock.Now(),
	})
}

// TemplateOutput is a template version as every door answers it.
func TemplateOutput(t domain.Template, taken *domain.TemplateUse) usecase.Output {
	out := usecase.Output{
		"key": t.Key, "version": t.Version, "name": t.Name, "origin": string(t.Origin),
		"provenance": t.Provenance(), "document": documentMap(t.Document), "created_at": t.CreatedAt,
		"taken_version": nil, "update_available": false, "hub_document": nil, "collection_document": nil,
		"requires_floor": nil, "update_waiting": false,
	}
	if t.RequiresFloor > 0 {
		out["requires_floor"] = t.RequiresFloor
	}
	if t.ForHubs() {
		out["hub_document"] = documentMap(t.Hub)
	}
	if t.ForCollections() {
		out["collection_document"] = documentMap(t.Collection)
	}
	questions := make([]any, 0, len(t.Questions))
	for _, q := range t.Questions {
		options := make([]any, 0, len(q.Options))
		for _, option := range q.Options {
			options = append(options, option)
		}
		var preset any
		if q.Default != "" {
			preset = q.Default
		}
		questions = append(questions, map[string]any{
			"key": q.Key, "kind": string(q.Kind), "required": q.Required, "default": preset, "options": options,
		})
	}
	out["questions"] = questions
	if taken != nil {
		out["taken_version"] = taken.Version
		out["update_available"] = taken.Version < t.Version
	}
	return out
}

// ListConfigTemplates answers the workspace's templates: the newest version of each, the version
// the workspace took and whether an update is available.
type ListConfigTemplates struct{ Desk Desk }

func (h ListConfigTemplates) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       ListConfigTemplatesName,
		Permission: service.PermissionStructure,
		Summary: "The templates the reader may take - bundles of building blocks, each version kept - with the " +
			"newest version of each, the version the workspace took and whether an update is available. " +
			"Every preset is among them as a template of its structure part: Hubtask's by its key (list, " +
			"tasks, project, flow), the installation's, the workspace's and the reader's own by identifier - and " +
			"Hubtask's own document templates (itil_service_desk). With hub_id, the templates a hub can take - " +
			"those with a hub part - with the version that hub took; with collection_id, those with a " +
			"collection part, with the version that collection took, and whether the workspace has to take " +
			"the template's workspace part first. A version that needs a newer release than every server " +
			"runs waits: the version before it is listed with update_waiting.",
		SideEffects: "None. Reads only.",
		TokenScope:  scopeRead,
		ReadOnly:    true,
		Input:       []usecase.Field{hubField(), collectionField()},
		Audit:       usecase.AuditDeclaration{Action: ReadAction, TargetType: target, Severity: audit.SeverityInfo},
		Activity:    usecase.ActivityDeclaration{Exempt: "a read changes nothing."},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			_, hub, collection, err := h.Desk.scopeOf(ctx, actor, in)
			if err != nil {
				return nil, err
			}
			if err := h.Desk.authorizeAt(ctx, actor, hub, ReadAction, scopeRead, true); err != nil {
				return nil, err
			}
			place := hub
			if !collection.IsZero() {
				place = collection
			}
			rows := []usecase.Output{}
			err = h.Desk.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
				templates, err := h.Desk.Store.ListTemplates(ctx)
				if err != nil {
					return err
				}
				uses, err := h.Desk.Store.TemplateUses(ctx, place)
				if err != nil {
					return err
				}
				byKey := map[string]*domain.TemplateUse{}
				for i := range uses {
					byKey[uses[i].TemplateKey] = &uses[i]
				}
				// At a place, what the workspace took decides whether the place may take a template
				// at all (hubTemplate, collectionTemplate); the gallery says so before the choice.
				var workspace []domain.TemplateUse
				if !place.IsZero() {
					if workspace, err = h.Desk.Store.TemplateUses(ctx, ""); err != nil {
						return err
					}
				}
				newest := map[string]domain.Template{}
				waiting := map[string]bool{}
				var order []string
				presets, err := h.Desk.presetTemplates(ctx, actor)
				if err != nil {
					return err
				}
				reaches := h.Desk.releaseGate()
				for _, t := range append(presets, templates...) {
					ready, err := reaches(ctx, t)
					if err != nil {
						return err
					}
					if !ready {
						waiting[t.Key] = true
						continue
					}
					held, seen := newest[t.Key]
					if !seen {
						order = append(order, t.Key)
					}
					if !seen || t.Version > held.Version {
						newest[t.Key] = t
					}
				}
				for _, key := range order {
					if !collection.IsZero() && !newest[key].ForCollections() || collection.IsZero() && !hub.IsZero() && !newest[key].ForHubs() {
						continue
					}
					shown := newest[key]
					shown.Document = resolvedGoalSets(shown.Document, h.Desk.Clock.Now().UTC())
					row := TemplateOutput(shown, byKey[key])
					row["update_waiting"] = waiting[key]
					if !place.IsZero() {
						row["workspace_first"] = len(newest[key].Document) > 0 &&
							!slices.ContainsFunc(workspace, func(u domain.TemplateUse) bool { return u.TemplateKey == key })
					}
					rows = append(rows, row)
				}
				return nil
			})
			return usecase.Output{"data": rows}, err
		}),
	}
}

// PublishConfigTemplate publishes the next version of a template.
type PublishConfigTemplate struct{ Desk Desk }

func (h PublishConfigTemplate) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       PublishConfigTemplateName,
		Permission: service.PermissionStructure,
		Summary: "Publishes the next version of a workspace template: a configuration document in " +
			"MERGE form that taking it applies. It is checked first - every block must be one its " +
			"section's operations would accept - and a template that does not pass is not published. " +
			"A published version never changes; omitted, the document is the configuration in force " +
			"(save as template). A hub part - hub_document, or with hub_id that hub's own document in force - " +
			"makes it a hub template: a hub taking it applies that part to itself. A collection part - " +
			"collection_document, the collection sections of a hub's document with each block keyed " +
			"without a handle - makes it a collection template.",
		SideEffects: "Stores the template version and writes an audit entry.",
		TokenScope:  scopeApply,
		Input: []usecase.Field{
			{Name: "key", Kind: usecase.KindString, Required: true, Description: "The template's stable key."},
			{Name: "name", Kind: usecase.KindString, Required: true, Description: "Up to 120 characters, on one line."},
			{Name: "document", Kind: usecase.KindObject, Description: "The blocks the template sets up; omitted takes the configuration in force."},
			{Name: "hub_id", Kind: usecase.KindID, Description: "A hub whose own document in force is the template's hub part, unless hub_document names it."},
			{Name: "hub_document", Kind: usecase.KindObject, Description: "The hub part: a hub's document - modules, structure, scheme, business_calendars - that a hub taking the template applies to itself."},
			{Name: "collection_document", Kind: usecase.KindObject, Description: "The collection part: collection sections, each block keyed without a handle, that a collection taking the template applies to itself."},
		},
		Audit:    usecase.AuditDeclaration{Action: TemplateAction, TargetType: target, Severity: audit.SeverityInfo, Required: true},
		Activity: usecase.ActivityDeclaration{Exempt: "a template is configuration, not an item."},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			if err := h.Desk.authorize(ctx, actor, TemplateAction, scopeApply, false); err != nil {
				return nil, err
			}
			return h.Desk.publish(ctx, actor, in)
		}),
	}
}

// templateDocument is what a template keeps of a workspace's document: neither its settings nor
// what only this workspace holds - its organisations, which name its own customers by their mail
// domains, and its own preset, named by an identifier no other workspace holds.
func templateDocument(document domain.Document) domain.Document {
	delete(document, sectionSettings)
	delete(document, sectionOrganisations)
	if preset := document[sectionStructure][structureDefaultPreset]; preset != nil && preset[presetIDAttribute] != nil {
		delete(document[sectionStructure], structureDefaultPreset)
	}
	return document
}

func (d Desk) publish(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
	key, name := in.String("key"), strings.TrimSpace(in.String("name"))
	if !domain.ValidKey(key) {
		return nil, domain.ErrRefused([]shared.FieldError{{Path: "/key", Code: "config.key_invalid"}})
	}
	if reservedKey(key) {
		return nil, domain.ErrRefused([]shared.FieldError{{Path: "/key", Code: "config.template_key_shipped"}})
	}
	if name == "" || len([]rune(name)) > 120 || !domain.OneLine(name) {
		return nil, domain.ErrRefused([]shared.FieldError{{Path: "/name", Code: "config.name_invalid"}})
	}
	var out usecase.Output
	err := d.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		now, err := d.export(ctx, actor, "")
		if err != nil {
			return err
		}
		document := now.Document
		if in.Present("document") {
			var refusals []shared.FieldError
			if document, refusals = documentOf(in["document"]); len(refusals) > 0 {
				return domain.ErrRefused(refusals)
			}
		}
		document = templateDocument(document)
		// Linted as if taken by an empty workspace: every block must be one its create accepts.
		// A goal set's span is linted as the period it names today.
		lint := d.planOf(current{Document: lintBase()}, withoutRemovals(resolvedGoalSets(document, d.Clock.Now().UTC())), domain.ModeMerge)
		if len(lint.Refusals) > 0 {
			return domain.ErrRefused(lint.Refusals)
		}
		hubPart, err := d.hubPart(ctx, actor, in)
		if err != nil {
			return err
		}
		if err := checkTemplate(document, hubPart); err != nil {
			return err
		}
		collectionPart, err := d.collectionPart(in)
		if err != nil {
			return err
		}
		templates, err := d.Store.ListTemplates(ctx)
		if err != nil {
			return err
		}
		version := 1
		for _, t := range templates {
			if t.Key == key && t.Version >= version {
				version = t.Version + 1
			}
		}
		at := d.Clock.Now()
		template := domain.Template{
			ID: d.IDs.NewID(), TenantID: actor.TenantID, Key: key, Version: version, Name: name,
			Origin: domain.OriginWorkspace, Document: document, Hub: hubPart, Collection: collectionPart, CreatedBy: actor.AccountID, CreatedAt: at,
		}
		if err := d.Store.InsertTemplate(ctx, template); err != nil {
			return err
		}
		out = TemplateOutput(template, nil)
		return d.trail(ctx, actor, TemplateAction, at,
			audit.Change{Field: "template", Classification: audit.Open, To: template.Provenance()})
	})
	return out, err
}

// lintHub stands for the hub a hub part is linted against: no operation of the lint runs.
const lintHub shared.ID = "00000000-0000-7000-8000-000000000000"

// hubPart reads a template's hub part: the document named, or the hub's own in force - linted as
// if an empty hub took it. Neither named, the template is the workspace's only.
func (d Desk) hubPart(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (domain.Document, error) {
	hub, err := hubOf(in)
	if err != nil {
		return nil, err
	}
	var part domain.Document
	switch {
	case in.Present("hub_document"):
		var refusals []shared.FieldError
		if part, refusals = documentOf(in["hub_document"]); len(refusals) > 0 {
			return nil, domain.ErrRefused(refusals)
		}
	case !hub.IsZero():
		now, err := d.export(ctx, actor, hub)
		if err != nil {
			return nil, err
		}
		part = now.Document
	default:
		return nil, nil
	}
	if part == nil {
		part = domain.Document{}
	}
	// The samples name a collection the empty hub has none of, and pages are words: their shape
	// is checked alone.
	lint := d.planOf(current{Document: lintBase(), Hub: lintHub}, withoutRemovals(withoutTemplatePages(withoutSamples(part))), domain.ModeMerge)
	lint.Refusals = append(lint.Refusals, sampleRefusals(part[sectionSamples])...)
	lint.Refusals = append(lint.Refusals, templatePageRefusals(part[sectionTemplatePages])...)
	if len(lint.Refusals) > 0 {
		for i := range lint.Refusals {
			lint.Refusals[i].Path = "/hub_document/" + strings.TrimPrefix(lint.Refusals[i].Path, "/")
		}
		return nil, domain.ErrRefused(lint.Refusals)
	}
	return part, nil
}

// lintBase is an empty workspace: every module left to the level above, no block of its own.
func lintBase() domain.Document {
	modules := domain.Section{}
	for _, key := range module.Keys() {
		modules[strings.ToLower(string(key))] = domain.Block{switchAttribute: "INHERIT"}
	}
	return domain.Document{sectionModules: modules}
}

func withoutRemovals(d domain.Document) domain.Document {
	out := domain.Document{}
	for name, section := range d {
		kept := domain.Section{}
		for key, block := range section {
			if block != nil {
				kept[key] = block
			}
		}
		out[name] = kept
	}
	return out
}

// PlanConfigTemplate plans taking a template, or upgrading to a newer version by a three-way
// comparison (D-17).
type PlanConfigTemplate struct{ Desk Desk }

func (h PlanConfigTemplate) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       PlanConfigTemplateName,
		Permission: service.PermissionStructure,
		Summary: "Plans taking a template version, or - for a template the workspace took - upgrading " +
			"to that version: a three-way comparison of what the template changed between the two " +
			"versions against what the workspace changed itself. Each change is TAKE (the template " +
			"changed it, the workspace did not) or CONFLICT (both did, differently); conflicts are " +
			"left unless named in take. Answers the changes, the document to apply and its plan; " +
			"ApplyConfig with template set applies it and records the provenance. With hub_id, the template's " +
			"hub part against that hub's own document, once the workspace took the template's own part; with " +
			"collection_id, its collection part under that collection's handle, planned as the collection's hub's document. " +
			"Without version, the newest version every server can take; a version that waits for every server " +
			"to run this release is refused levels.release_incomplete.",
		SideEffects: "None.",
		TokenScope:  scopePlan,
		ReadOnly:    true,
		Input: []usecase.Field{
			hubField(),
			collectionField(),
			{Name: "key", Kind: usecase.KindString, Required: true, Description: "The template."},
			{Name: "version", Kind: usecase.KindInt, Description: "The version to take or upgrade to; omitted is the newest."},
			{Name: "take", Kind: usecase.KindList, Description: "Key paths of the upgrade's changes to take; omitted takes every TAKE and leaves every CONFLICT."},
			{Name: "answers", Kind: usecase.KindObject, Description: "The template's questions answered, by key: an answer takes the place of its mark, an open question its default; a block naming an open question with no default is left out."},
			{Name: "samples", Kind: usecase.KindBool, Description: "True takes the template's sample entries into the hub, marked; only when the hub first takes the template, since an upgrade neither adds nor removes them."},
			{Name: "add_only", Kind: usecase.KindBool, Description: "True adds what the place lacks and overwrites nothing: a change to a value the place has, or a removal, is left out and answered KEPT; a product it switches on is added, and at a hub an option it switches on."},
		},
		Audit:    usecase.AuditDeclaration{Action: PlannedAction, TargetType: target, Severity: audit.SeverityInfo},
		Activity: usecase.ActivityDeclaration{Exempt: "a plan changes nothing."},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			_, hub, collection, err := h.Desk.scopeOf(ctx, actor, in)
			if err != nil {
				return nil, err
			}
			if err := h.Desk.authorizeAt(ctx, actor, hub, PlannedAction, scopePlan, true); err != nil {
				return nil, err
			}
			take, err := in.StringList("take")
			if err != nil {
				return nil, err
			}
			answers, err := answersOf(in)
			if err != nil {
				return nil, err
			}
			return h.Desk.planTemplate(ctx, actor, hub, collection, in.String("key"), in.Int("version"), take, answers, templatePlanOptions{
				samples: in.Bool("samples"), addOnly: in.Bool("add_only"),
			})
		}),
	}
}

// answersOf reads the answers, each a string by its question's key.
func answersOf(in usecase.Input) (map[string]string, error) {
	raw, _ := in["answers"].(map[string]any)
	answers := make(map[string]string, len(raw))
	for key, value := range raw {
		text, ok := value.(string)
		if !ok {
			return nil, refused("config.answer_not_text", "answers."+key, nil)
		}
		answers[key] = text
	}
	return answers, nil
}

// answered is a template's document with its questions answered, a GROUP answer held to a group
// of the workspace the reader may see - a group nobody can find is refused, not escalated to.
func (d Desk) answered(ctx context.Context, actor appshared.ActorContext, t domain.Template, document domain.Document, answers map[string]string) (domain.Document, error) {
	if len(t.Questions) == 0 && len(answers) == 0 {
		return document, nil
	}
	answered, err := domain.Answer(t.Questions, document, answers)
	if err != nil {
		return nil, err
	}
	for _, q := range t.Questions {
		value, given := answers[q.Key]
		if q.Kind != domain.QuestionGroup || !given {
			continue
		}
		if _, err := d.preview(ctx, identity.GetGroupName, actor, usecase.Input{"group_id": strings.TrimSpace(value)}); err != nil {
			if errors.Is(err, shared.ErrNotFound) || withheld(err) {
				return nil, refused("config.answer_group_unknown", "answers."+q.Key, nil)
			}
			return nil, err
		}
	}
	return answered, nil
}

// namingLocale is the language a template's words are stored in: they become the workspace's own
// names, so they follow the account, else the workspace - not the browser that planned them.
func (d Desk) namingLocale(ctx context.Context, actor appshared.ActorContext) (string, error) {
	if actor.AccountLocale != "" || d.Workspaces == nil {
		return actor.NamingLocale(""), nil
	}
	workspace, err := d.Workspaces.Find(ctx)
	if err != nil {
		return "", err
	}
	return actor.NamingLocale(workspace.DefaultLocale), nil
}

// templatePlanOptions are a template plan's switches: its samples, and whether it only adds.
type templatePlanOptions struct{ samples, addOnly bool }

func (d Desk) planTemplate(ctx context.Context, actor appshared.ActorContext, hub, collection shared.ID, key string, version int, take []string, answers map[string]string, options templatePlanOptions) (usecase.Output, error) {
	var out usecase.Output
	err := d.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		templates, err := d.Store.ListTemplates(ctx)
		if err != nil {
			return err
		}
		presets, err := d.presetTemplates(ctx, actor)
		if err != nil {
			return err
		}
		templates = append(presets, templates...)
		reaches := d.releaseGate()
		var chosen *domain.Template
		for i, t := range templates {
			if t.Key != key {
				continue
			}
			if t.Version == version {
				chosen = &templates[i]
				break
			}
			if version != 0 || chosen != nil && t.Version <= chosen.Version {
				continue
			}
			ready, err := reaches(ctx, t)
			if err != nil {
				return err
			}
			if ready {
				chosen = &templates[i]
			}
		}
		if chosen == nil {
			return domain.ErrTemplateUnknown(key)
		}
		if err := requireRelease(ctx, reaches, *chosen); err != nil {
			return err
		}
		locale, err := d.namingLocale(ctx, actor)
		if err != nil {
			return err
		}
		local := localizedTemplate(*chosen, d.Words, locale)
		local.Document = resolvedGoalSets(local.Document, d.Clock.Now().UTC())
		chosen = &local
		uses, err := d.Store.TemplateUses(ctx, "")
		if err != nil {
			return err
		}
		now, err := d.export(ctx, actor, hub)
		if err != nil {
			return err
		}
		document, handle := chosen.Document, ""
		switch {
		case !collection.IsZero():
			if document, uses, handle, err = d.collectionTemplate(ctx, *chosen, uses, now, collection); err != nil {
				return err
			}
		case !hub.IsZero():
			if document, uses, err = d.hubTemplate(ctx, *chosen, uses, hub); err != nil {
				return err
			}
		}
		if document, err = d.answered(ctx, actor, *chosen, document, answers); err != nil {
			return err
		}
		if hub.IsZero() && collection.IsZero() {
			document = placedByLadder(document, now, chosen.Document, chosen.Hub)
		}
		// The samples are offered once, to a hub taking the template: an upgrade that compared
		// them would trash the entries a person had started to try the flow on.
		// Its pages come with the first take alone, for the same reason: the guide is the hub's
		// to rewrite from then on.
		takenBefore := slices.ContainsFunc(uses, func(u domain.TemplateUse) bool { return u.TemplateKey == key })
		if !options.samples || takenBefore {
			document = withoutSamples(document)
		}
		if takenBefore {
			document = withoutGoalSets(withoutTemplatePages(document))
		}
		upgrades := []usecase.Output{}
		from := 0
		for _, use := range uses {
			if use.TemplateKey != key {
				continue
			}
			from = use.Version
			// The base is answered as the new version is, so an answer given again is no change
			// and the template's own edits around it are TAKEs.
			// The base is what was taken, recorded as shipped, in the words the new version is
			// planned in: a name the workspace kept in another language counts as its own edit.
			took := use.Document
			if chosen.Origin == domain.OriginHubtask && d.Words != nil {
				took = localizedDocument(use.Document, d.Words, locale)
			}
			if handle != "" {
				took = keyedUnder(took, handle)
			}
			base, err := domain.Answer(chosen.Questions, took, answers)
			if err != nil {
				base = took
			}
			base = withoutGoalSets(withoutTemplatePages(withoutSamples(base)))
			if !hub.IsZero() {
				if base, err = d.withGivenOptions(ctx, actor, base, now.Document, document); err != nil {
					return err
				}
			}
			changes := domain.ThreeWay(base, now.Document, document)
			for _, change := range changes {
				upgrades = append(upgrades, usecase.Output{
					"path": change.Path(), "state": string(change.State), "removed": change.Removed,
					"base": change.Base, "ours": change.Ours, "theirs": change.Theirs,
				})
			}
			document = domain.UpgradeDocument(changes, take)
		}
		if options.addOnly {
			var kept []usecase.Output
			document, kept = addedOnly(d.planOf(now, document, domain.ModeMerge).Changes, document, !hub.IsZero())
			upgrades = append(upgrades, kept...)
		}
		p := d.planOf(now, document, domain.ModeMerge)
		relevel, err := d.relevelOf(ctx, actor, &p)
		if err != nil {
			return err
		}
		out = PlanOutput(p)
		out["relevel"] = relevel
		adds := []usecase.Output{}
		for _, change := range p.Changes {
			if change.Op == domain.OpAdd {
				adds = append(adds, usecase.Output{"section": change.Section, "key": change.Key})
			}
		}
		out["adds"] = adds
		out["template"] = chosen.Provenance()
		out["hub_id"] = nil
		if !hub.IsZero() {
			out["hub_id"] = hub.String()
		}
		out["collection_id"] = idOrNil(collection)
		out["from_version"] = nil
		if from > 0 {
			out["from_version"] = from
		}
		out["upgrade"] = upgrades
		out["document"] = documentMap(document)
		out["mode"] = string(domain.ModeMerge)
		return nil
	})
	return out, err
}

// hubTemplate is what a hub takes of a template: its hub part, planned against what the hub took
// before. The template's workspace part comes first - the types and workflows a hub's scheme names
// are the workspace's - so a hub takes a template the workspace took.
func (d Desk) hubTemplate(ctx context.Context, chosen domain.Template, workspace []domain.TemplateUse, hub shared.ID) (domain.Document, []domain.TemplateUse, error) {
	if !chosen.ForHubs() {
		return nil, nil, refused("config.template_not_for_hubs", "/key", map[string]string{"template": chosen.Key})
	}
	if len(chosen.Document) > 0 && !slices.ContainsFunc(workspace, func(u domain.TemplateUse) bool { return u.TemplateKey == chosen.Key }) {
		return nil, nil, refused("config.template_workspace_first", "/key", map[string]string{"template": chosen.Key})
	}
	uses, err := d.Store.TemplateUses(ctx, hub)
	if err != nil {
		return nil, nil, err
	}
	return chosen.Hub, uses, nil
}

// TakenTemplates names the templates a hub or a collection took, by key, for another module that
// reads its place's provenance inside its own unit of work. It authorises nothing: the caller has
// asked its permission at the place.
type TakenTemplates struct{ Store configrepo.Store }

// TemplatesTaken answers the keys; a zero place names none rather than the workspace's.
func (t TakenTemplates) TemplatesTaken(ctx context.Context, place shared.ID) ([]string, error) {
	if place.IsZero() {
		return nil, nil
	}
	uses, err := t.Store.TemplateUses(ctx, place)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(uses))
	for _, use := range uses {
		keys = append(keys, use.TemplateKey)
	}
	return keys, nil
}

// Bundles names, per product, the template@version whose applied part switched it on at a hub or,
// with a zero place, at the workspace (contract §10, ModuleState.bundle): the latest such part,
// read from the recorded use, unless a later use switched it OFF or INHERIT. A use records the
// template's document, the base of its next upgrade, so whether its apply wrote such a switch or
// add_only kept the place's is read from the version that apply left. A switch made by hand is
// not in the uses, so it is not seen here. It authorises nothing, as TemplatesTaken.
func (t TakenTemplates) Bundles(ctx context.Context, place shared.ID) (map[module.Key]string, error) {
	uses, err := t.Store.TemplateUses(ctx, place)
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(uses, func(a, b domain.TemplateUse) int { return a.At.Compare(b.At) })
	bundles := map[module.Key]string{}
	for _, use := range uses {
		label := domain.Provenance(use.TemplateKey, use.Version)
		var left domain.Document
		for name, block := range use.Document[sectionModules] {
			key, err := module.Parse(strings.ToUpper(name))
			if err != nil {
				continue
			}
			switch state := text(block[switchAttribute]); state {
			case "ON":
				bundles[key] = label
			case "OFF", "INHERIT":
				if _, named := bundles[key]; !named {
					continue
				}
				if left == nil {
					if left, err = t.leftBy(ctx, place, label); err != nil {
						return nil, err
					}
				}
				if wrote, read := left[sectionModules][name]; !read || text(wrote[switchAttribute]) == state {
					delete(bundles, key)
				}
			}
		}
	}
	return bundles, nil
}

// leftBy is the place's document as the latest apply that took the template version left it;
// an empty document where no version records one, so the use's own switch is taken as written.
func (t TakenTemplates) leftBy(ctx context.Context, place shared.ID, label string) (domain.Document, error) {
	const page = 50
	before := 0
	for {
		versions, err := t.Store.List(ctx, place, before, page)
		if err != nil {
			return nil, err
		}
		for _, version := range versions {
			if version.Template == label {
				revision, err := t.Store.Find(ctx, version.Version)
				if err != nil {
					return nil, err
				}
				return revision.Document, nil
			}
			before = version.Version
		}
		if len(versions) < page {
			return domain.Document{}, nil
		}
	}
}

// addedOnly is a bundle's document that adds what the place lacks and overwrites nothing (concept
// §7.8): each value the place has goes back to the place's own and its change is answered KEPT,
// and nothing is removed. Switching a product on adds it, so that change stays.
func addedOnly(changes []domain.BlockChange, document domain.Document, atHub bool) (domain.Document, []usecase.Output) {
	out := domain.Document{}
	for name, section := range document {
		out[name] = maps.Clone(section)
	}
	var kept []usecase.Output
	for _, change := range changes {
		keep := func() {
			kept = append(kept, usecase.Output{
				"path": change.Path(), "state": string(domain.UpgradeKept), "removed": change.Op == domain.OpRemove,
				"base": nil, "ours": blockOrNil(change.Before), "theirs": blockOrNil(change.After),
			})
		}
		switch {
		case change.Op == domain.OpAdd:
		case change.Op == domain.OpRemove:
			delete(out[change.Section], change.Key)
			keep()
		case change.Section == sectionModules:
			block, overwrites := moduleAddedOnly(change, atHub)
			out[change.Section][change.Key] = block
			if overwrites {
				keep()
			}
		default:
			block := maps.Clone(out[change.Section][change.Key])
			overwrites := false
			for _, field := range change.Fields {
				if had, held := change.Before[field]; held && had != nil {
					block[field] = had
					overwrites = true
				}
			}
			if overwrites {
				out[change.Section][change.Key] = block
				keep()
			}
		}
	}
	return out, kept
}

// moduleAddedOnly is a module's block that adds what the place lacks: a switch ON
// stays, another switch goes back to the place's own, and the options are the place's with only
// those it lacks added - at a hub also those the template switches on, which hide nothing and
// which its parts need at the apply (a ladder of own levels, Own levels). It reports whether the
// template set anything the place has differently.
func moduleAddedOnly(change domain.BlockChange, atHub bool) (domain.Block, bool) {
	block := maps.Clone(change.After)
	overwrites := false
	if had, held := change.Before[switchAttribute]; held && had != nil && slices.Contains(change.Fields, switchAttribute) &&
		text(change.After[switchAttribute]) != "ON" {
		block[switchAttribute] = had
		overwrites = true
	}
	before, _ := change.Before[optionsAttribute].(map[string]any)
	after, _ := change.After[optionsAttribute].(map[string]any)
	options := maps.Clone(before)
	if options == nil {
		options = map[string]any{}
	}
	for key, value := range after {
		if had, held := before[key]; held && (!atHub || text(value) != module.ValueOn) {
			overwrites = overwrites || text(had) != text(value)
			continue
		}
		options[key] = value
	}
	delete(block, optionsAttribute)
	if len(options) > 0 {
		block[optionsAttribute] = options
	}
	return block, overwrites
}

// relevelOf answers what the plan's ladder writes do with the levels they leave out where entries
// stand (contract §10): each write's own structure preview, asked with the same input, so the
// plan shows what the apply does - removed_levels as the template names it, every other level
// hidden. A Move to the preview refuses (links.part_of_level, levels.move_refuses_children)
// refuses the plan. The levels the plan creates are previewed as made.
func (d Desk) relevelOf(ctx context.Context, actor appshared.ActorContext, p *plan) ([]usecase.Output, error) {
	out := []usecase.Output{}
	if len(p.Refusals) > 0 {
		return out, nil
	}
	planned := plannedLevels(p)
	previews := map[string]string{
		"SetContainerStructure": previewContainerStructure, "SetWorkspaceStructure": previewWorkspaceStructure,
	}
	index := map[string]int{}
	var entries []int
	for _, op := range p.Ops {
		settings, _ := op.Input["settings"].(map[string]any)
		if _, ladder := settings[structureLadder]; !ladder || previews[op.UseCase] == "" {
			continue
		}
		in := maps.Clone(op.Input)
		if len(planned) > 0 {
			in["planned_levels"] = planned
		}
		answer, err := d.preview(ctx, previews[op.UseCase], actor, in)
		if err != nil {
			if withheld(err) {
				continue
			}
			p.Refusals = append(p.Refusals, fieldsOf(err, op.Path)...)
			p.Hash = ""
			continue
		}
		normal, err := normalise(map[string]any(answer))
		if err != nil {
			return nil, err
		}
		preview, _ := normal.(map[string]any)
		lines, _ := preview["relevel"].([]any)
		for _, raw := range lines {
			line, _ := raw.(map[string]any)
			from, to := text(line["from"]), line["to"]
			key := from + "\x00" + text(to)
			i, held := index[key]
			if !held {
				i, index[key] = len(out), len(out)
				out, entries = append(out, usecase.Output{"from": from, "to": to}), append(entries, 0)
			}
			entries[i] += whole(line["entries"])
		}
	}
	for i := range out {
		out[i]["entries"] = entries[i]
	}
	return out, nil
}

// withGivenOptions counts a hub's option as the base's where the base names none and the hub holds
// it at the standard set's value, or the newer version switches it on. Switching a product on at a
// hub stores each option's value there (levels application.md §3.2): the set the hub was given, not
// a change of its own; and an option switched on hides nothing, as a bundle adds a product it
// switches on (configuration.md §8). Otherwise a newer version's options were a conflict, left out
// by default, and its ladder refused for want of Own levels.
func (d Desk) withGivenOptions(
	ctx context.Context, actor appshared.ActorContext, base, ours, theirs domain.Document,
) (domain.Document, error) {
	listed, err := d.Catalogue.Invoke(ctx, "ListModules", actor, usecase.Input{})
	if err != nil {
		return nil, err
	}
	plain, err := normalise(listed)
	if err != nil {
		return nil, err
	}
	answer, _ := plain.(map[string]any)
	standard := map[string]string{}
	rows, _ := answer["modules"].([]any)
	for _, raw := range rows {
		row, _ := raw.(map[string]any)
		options, _ := row[optionsAttribute].([]any)
		for _, each := range options {
			option, _ := each.(map[string]any)
			value := module.ValueOff
			if text(option["value"]) == module.ValueOn {
				value = module.ValueOn
			}
			standard[strings.ToLower(text(row["module"]))+"."+text(option["option"])] = value
		}
	}
	out, cloned := base, false
	for key, block := range ours[sectionModules] {
		held, _ := block[optionsAttribute].(map[string]any)
		before, _ := base[sectionModules][key][optionsAttribute].(map[string]any)
		wanted, _ := theirs[sectionModules][key][optionsAttribute].(map[string]any)
		given := maps.Clone(before)
		for option, value := range held {
			_, named := before[option]
			if !named && (standard[key+"."+option] == text(value) || text(wanted[option]) == module.ValueOn) {
				if given == nil {
					given = map[string]any{}
				}
				given[option] = value
			}
		}
		if len(given) == len(before) {
			continue
		}
		if !cloned {
			out, cloned = maps.Clone(base), true
			out[sectionModules] = maps.Clone(base[sectionModules])
			if out[sectionModules] == nil {
				out[sectionModules] = domain.Section{}
			}
		}
		with := maps.Clone(out[sectionModules][key])
		if with == nil {
			with = domain.Block{}
		}
		with[optionsAttribute] = given
		out[sectionModules][key] = with
	}
	return out, nil
}
