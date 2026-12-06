// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package servicedesk

import (
	"context"
	"errors"
	"slices"

	identityrepo "github.com/Jersyfi/hubtask/core/application/repository/identity"
	repository "github.com/Jersyfi/hubtask/core/application/repository/servicedesk"
	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	"github.com/Jersyfi/hubtask/core/application/service/work"
	"github.com/Jersyfi/hubtask/core/application/service/workflow"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	domain "github.com/Jersyfi/hubtask/core/domain/model/servicedesk"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	workdomain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
)

// The portal's use cases (UC-SVC-05): what a requester - REQUEST without READ, or anybody holding
// REQUEST - does at a collection that serves as a service. Each asks REQUEST at the collection and
// answers only the requester's own requests, never the team's notes.
const (
	ListRequestCatalogueName = "ListRequestCatalogue"
	RaiseRequestName         = "RaiseRequest"
	ListMyRequestsName       = "ListMyRequests"
	ReadMyRequestName        = "ReadMyRequest"
	CommentOnMyRequestName   = "CommentOnMyRequest"

	requestTarget = "request"
	// The registry's names of the entry use cases the portal raises and answers through.
	createEntryUseCase = "CreateWorkItem"
	addCommentUseCase  = "AddComment"
	// MaxPortalComments bounds the discussion one read answers; a longer one reads its newest.
	MaxPortalComments  = 200
	defaultRequestPage = 50
	maxRequestPage     = 100
)

const (
	CatalogueReadAction audit.Action = "request.catalogue_read"
	RequestsReadAction  audit.Action = "request.read"
	RequestRaisedAction audit.Action = "request.raised"
	// RequestCommentedAction names the door; AddComment's own entry holds the comment.
	RequestCommentedAction audit.Action = "request.commented"
)

// EntryInvoker is the registry: the portal raises and answers through the entry use cases
// themselves, so a request is created and commented exactly as an entry is.
type EntryInvoker interface {
	Invoke(ctx context.Context, name string, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error)
}

// Portal is what the portal's use cases share.
type Portal struct {
	Entries    EntryInvoker
	Items      workrepo.Items
	Containers workrepo.Containers
	Comments   workrepo.Comments
	EntryTypes workrepo.EntryTypes
	// Fields answers the custom fields in force at the collection, so the catalogue says what
	// each question is; nil asks none.
	Fields workrepo.CustomFields
	Gate   work.EntryGate
	Desk   Desk
	// Accounts answers the caller's address, whose mail domain names their organisation
	// (UC-SVC-11); nil leaves everybody in none.
	Accounts identityrepo.Accounts
	// Logos answers the desk's own logo (UC-SVC-05 check 9); nil draws every desk by its icon.
	Logos repository.DeskLogos
	// Links finds the request a requester's own was merged into (UC-SVC-05 check 10); nil
	// follows no merge.
	Links MergeLinks
	// Permits asks, without recording a refusal, whether the reader may raise requests where the
	// surviving request lies, and whether the desk's team reads its own catalogue; nil reads a
	// merged request only in its own collection and the catalogue only with REQUEST.
	Permits Permitter
	// Forms answers whether a collection has a public form, for the catalogue of whoever manages
	// its members; nil says nothing about it.
	Forms repository.PublicForms
	// Workflow names a request's status as the desk's workflow does (P-12); unwired, a request
	// carries its status key alone.
	Workflow work.WorkflowGate
	// Paces answers when the team last replied and the requester's next deadline (UC-SVC-05
	// check 3); nil tells neither.
	Paces repository.RequestPaces
	// Options asks whether Requester organisations is in use at a request's hub; nil reads
	// nothing through an organisation, as every option lookup that cannot resolve refuses.
	Options OptionsInUse
}

// OptionsInUse answers whether an option is in use at a hub or a collection of it.
type OptionsInUse interface {
	RequireOption(ctx context.Context, actor appshared.ActorContext, hubID, collectionID shared.ID, ref module.OptionRef) error
}

// organisationsAt refuses where Requester organisations is out of use at the collection's hub
// (UC-SVC-11): an organisation is then neither named nor read through.
func (p Portal) organisationsAt(ctx context.Context, actor appshared.ActorContext, collection workdomain.Container) error {
	if p.Options == nil {
		return module.OptionRefusal(module.RequesterOrganisations, module.OptionOffCode)
	}
	return p.Options.RequireOption(ctx, actor, collection.ParentID, collection.ID, module.RequesterOrganisations)
}

// RequestStatuses are the requests' statuses as their workflows name them, by entry; an entry
// where no workflow runs is absent.
type RequestStatuses map[shared.ID]workdomain.WorkflowStatus

// statuses names the requests' statuses, inside the caller's transaction: the workflow is asked
// once per collection and type, not once per request.
func (p Portal) statuses(ctx context.Context, items ...workdomain.WorkItem) (RequestStatuses, error) {
	named := RequestStatuses{}
	if !p.Workflow.Wired() {
		return named, nil
	}
	type kind struct {
		collection shared.ID
		entryType  string
	}
	shapes := map[kind]*workdomain.WorkflowShape{}
	for _, item := range items {
		at := kind{item.CollectionID, workdomain.EntryTypeKeyOf(item)}
		shape, asked := shapes[at]
		if !asked {
			collection, err := p.Containers.Find(ctx, item.CollectionID)
			if err != nil {
				return nil, err
			}
			workflow, found, err := p.Workflow.InForce(ctx, collection, at.entryType)
			if err != nil {
				return nil, err
			}
			if found {
				shape = &workflow.Published
			}
			shapes[at] = shape
		}
		if shape == nil {
			continue
		}
		if status, found := shape.Status(work.StatusOf(*shape, item)); found {
			named[item.ID] = status
		}
	}
	return named, nil
}

// RequestPaces are how the requests move for their requesters, by entry; nil tells nothing.
type RequestPaces map[shared.ID]domain.RequestPace

// paces reads the requests' pace inside the caller's transaction.
func (p Portal) paces(ctx context.Context, items ...workdomain.WorkItem) (RequestPaces, error) {
	if p.Paces == nil || len(items) == 0 {
		return nil, nil
	}
	ids := make([]shared.ID, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	return p.Paces.PaceOf(ctx, ids)
}

// portal marks the act as the portal's door, which the entry use cases read as REQUEST.
func portal(actor appshared.ActorContext) appshared.ActorContext {
	actor.Channel = string(workdomain.ChannelPortal)
	return actor
}

// collectionOf reads a collection and asks REQUEST there.
func (p Portal) collectionOf(
	ctx context.Context, actor appshared.ActorContext, collectionID shared.ID, action audit.Action,
) (workdomain.Container, error) {
	if collectionID.IsZero() {
		return workdomain.Container{}, malformed("/collection_id", "requests.collection_required")
	}
	var collection workdomain.Container
	err := p.Desk.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		found, err := p.Containers.Find(ctx, collectionID)
		collection = found
		return err
	})
	if errors.Is(err, shared.ErrNotFound) || (err == nil && collection.Type != workdomain.ContainerCollection) {
		return workdomain.Container{}, appshared.ContainerNotFound(collectionID)
	}
	if err != nil {
		return workdomain.Container{}, err
	}
	err = p.Desk.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionRequest, Path: service.ContainerScopes(collection),
		Action: action, TokenScope: deskRead, TargetType: requestTarget, TargetID: collectionID,
	})
	return collection, err
}

// ownRequest reads an entry the actor raised and asks REQUEST at its collection; anybody else's
// entry is not found, so the portal tells nobody what others asked.
func (p Portal) ownRequest(
	ctx context.Context, actor appshared.ActorContext, itemID shared.ID,
) (workdomain.WorkItem, error) {
	return p.request(ctx, actor, itemID, false)
}

// visibleRequest is ownRequest that also reads a colleague's request where the caller's
// organisation shares its requests (UC-SVC-11 check 4): read only, answered and rated by its own
// requester alone.
func (p Portal) visibleRequest(
	ctx context.Context, actor appshared.ActorContext, itemID shared.ID,
) (workdomain.WorkItem, error) {
	return p.request(ctx, actor, itemID, true)
}

func (p Portal) request(
	ctx context.Context, actor appshared.ActorContext, itemID shared.ID, colleagues bool,
) (workdomain.WorkItem, error) {
	var (
		item       workdomain.WorkItem
		collection workdomain.Container
		visible    bool
	)
	err := p.Desk.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		found, err := p.Items.Find(ctx, itemID)
		if err != nil {
			return err
		}
		item = found
		if collection, err = p.Containers.Find(ctx, found.CollectionID); err != nil {
			return err
		}
		visible = found.CreatedBy == actor.AccountID
		if visible || !colleagues || found.CreatedBy.IsZero() {
			return nil
		}
		// A colleague's request is read through the organisation only where its hub uses them.
		if err := p.organisationsAt(ctx, actor, collection); err != nil {
			if errors.Is(err, shared.ErrForbidden) {
				return nil
			}
			return err
		}
		visible, err = p.colleague(ctx, actor, found.CreatedBy)
		return err
	})
	if errors.Is(err, shared.ErrNotFound) || (err == nil && (!visible || item.DeletedAt != nil)) {
		return workdomain.WorkItem{}, appshared.ItemNotFound(itemID)
	}
	if err != nil {
		return workdomain.WorkItem{}, err
	}
	if err := p.Desk.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionRequest, Path: service.ContainerScopes(collection),
		Action: RequestsReadAction, TokenScope: deskRead, TargetType: requestTarget, TargetID: itemID,
	}); err != nil {
		return workdomain.WorkItem{}, err
	}
	return item, nil
}

// organisationOf answers the caller's organisation - the one the mail domain of their address
// belongs to -, false for none. Read inside the caller's transaction.
func (p Portal) organisationOf(ctx context.Context, account shared.ID) (domain.Organisation, bool, error) {
	return organisationOf(ctx, p.Accounts, p.Desk.Organisations, account)
}

// organisationOf answers an account's organisation by its address's mail domain, false for none;
// either store nil holds none.
func organisationOf(
	ctx context.Context, accounts identityrepo.Accounts, organisations repository.Organisations, account shared.ID,
) (domain.Organisation, bool, error) {
	if accounts == nil || organisations == nil || account.IsZero() {
		return domain.Organisation{}, false, nil
	}
	found, err := accounts.Find(ctx, account)
	switch {
	case errors.Is(err, shared.ErrNotFound):
		return domain.Organisation{}, false, nil
	case err != nil:
		return domain.Organisation{}, false, err
	}
	mailDomain := domain.DomainOfAddress(found.Email)
	if mailDomain == "" {
		return domain.Organisation{}, false, nil
	}
	organisation, err := organisations.OfDomain(ctx, mailDomain)
	switch {
	case errors.Is(err, shared.ErrNotFound):
		return domain.Organisation{}, false, nil
	case err != nil:
		return domain.Organisation{}, false, err
	}
	return organisation, true, nil
}

// colleague reports whether another person is of the caller's organisation and it shares its
// requests: both addresses at its domains, read now, so a person who moved on reads nothing more.
func (p Portal) colleague(ctx context.Context, actor appshared.ActorContext, other shared.ID) (bool, error) {
	organisation, found, err := p.organisationOf(ctx, actor.AccountID)
	if err != nil || !found || !organisation.SharesRequests {
		return false, err
	}
	theirs, found, err := p.organisationOf(ctx, other)
	if err != nil || !found {
		return false, err
	}
	return theirs.ID == organisation.ID, nil
}

// catalogueOf answers what the collection offers through the portal.
func (p Portal) catalogueOf(ctx context.Context, actor appshared.ActorContext, collection workdomain.Container) ([]domain.CatalogueEntry, error) {
	var catalogue []domain.CatalogueEntry
	err := p.Desk.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		rows, err := p.EntryTypes.List(ctx)
		if err != nil {
			return err
		}
		offered, err := p.Gate.OfferedTaskTypes(ctx, collection)
		if err != nil {
			return err
		}
		var definitions []workdomain.CustomFieldDefinition
		if p.Fields != nil {
			if definitions, err = p.Fields.ListInScope(ctx, collection.ID); err != nil {
				return err
			}
		}
		catalogue = domain.RequestCatalogue(workdomain.NewEntryTypes(rows), offered, definitions, actor.Locale)
		return nil
	})
	return catalogue, err
}

// RequestOutput is a request as its requester reads it (api/openapi.yaml, schema PortalRequest):
// what they asked and where it stands, never the team's fields.
func RequestOutput(item workdomain.WorkItem, statuses RequestStatuses) usecase.Output {
	return requestOutputFor(item, item.CreatedBy, statuses, nil)
}

// requestOutputFor is RequestOutput saying whether the reader raised it.
func requestOutputFor(item workdomain.WorkItem, reader shared.ID, statuses RequestStatuses, paces RequestPaces) usecase.Output {
	out := usecase.Output{
		"is_own": item.CreatedBy == reader,
		"id":     item.ID.String(), "number": item.Number, "collection_id": item.CollectionID.String(),
		"entry_type": item.EntryType, "title": item.Title, "notes": nil, "status": nil,
		"status_name": nil, "status_category": nil,
		"is_completed": item.Completion.IsCompleted, "completed_at": nil,
		"created_at": item.CreatedAt.UTC(), "updated_at": item.UpdatedAt.UTC(),
		"last_reply_at": nil, "next_due_at": nil,
	}
	namedStatus(out, item.ID, statuses)
	pace := paces[item.ID]
	if pace.LastReplyAt != nil {
		out["last_reply_at"] = pace.LastReplyAt.UTC()
	}
	if pace.NextDueAt != nil && !item.Completion.IsCompleted {
		out["next_due_at"] = pace.NextDueAt.UTC()
	}
	if item.EntryType == "" {
		out["entry_type"] = workdomain.SystemEntryTypeKey(item.Type)
	}
	if item.Notes != "" {
		out["notes"] = item.Notes
	}
	if item.Status != "" {
		out["status"] = item.Status
	}
	if item.Completion.CompletedAt != nil {
		out["completed_at"] = item.Completion.CompletedAt.UTC()
	}
	return out
}

// namedStatus sets a request's status name and category as its workflow names them.
func namedStatus(out usecase.Output, itemID shared.ID, statuses RequestStatuses) {
	if status, named := statuses[itemID]; named {
		out["status_category"] = string(status.Category)
		if status.Name != "" {
			out["status_name"] = status.Name
		}
	}
}

// ListRequestCatalogue answers the kinds of request a collection offers (UC-SVC-05 check 1).
type ListRequestCatalogue struct{ Portal Portal }

// RequestCatalogueView is the catalogue with the service it belongs to: the collection, whose
// name, description, icon and colour the portal presents as the desk (UC-SVC-05 check 8).
type RequestCatalogueView struct {
	Desk workdomain.Container
	// Logo is the desk's own logo, zero for none (check 9).
	Logo    shared.ID
	Entries []domain.CatalogueEntry
	// MayRaise is whether the reader holds REQUEST there; false for the desk's team.
	MayRaise bool
	// HasPublicForm is nil unless the reader manages the collection's members.
	HasPublicForm *bool
}

// Execute answers the catalogue, named and described in the reader's language (check 7).
func (h ListRequestCatalogue) Execute(ctx context.Context, actor appshared.ActorContext, collectionID shared.ID) (RequestCatalogueView, error) {
	collection, mayRaise, err := h.Portal.catalogueReader(ctx, actor, collectionID)
	if err != nil {
		return RequestCatalogueView{}, err
	}
	entries, err := h.Portal.catalogueOf(ctx, actor, collection)
	if err != nil {
		return RequestCatalogueView{}, err
	}
	view := RequestCatalogueView{Desk: collection, Entries: entries, MayRaise: mayRaise}
	if h.Portal.Logos != nil {
		err = h.Portal.Desk.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
			view.Logo, err = h.Portal.Logos.Find(ctx, collectionID)
			return err
		})
		if err != nil {
			return RequestCatalogueView{}, err
		}
	}
	view.HasPublicForm, err = h.Portal.publicFormOf(ctx, actor, collection)
	return view, err
}

// catalogueReader admits the reader of a catalogue: a requester by REQUEST, or the desk's team by
// READ, which may raise nothing there. Asked without recording first, so the team's read leaves
// no refusal; whoever holds neither is refused and recorded as asking for REQUEST.
func (p Portal) catalogueReader(
	ctx context.Context, actor appshared.ActorContext, collectionID shared.ID,
) (workdomain.Container, bool, error) {
	if p.Permits == nil || collectionID.IsZero() {
		collection, err := p.collectionOf(ctx, actor, collectionID, CatalogueReadAction)
		return collection, err == nil, err
	}
	var collection workdomain.Container
	err := p.Desk.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		found, err := p.Containers.Find(ctx, collectionID)
		collection = found
		return err
	})
	if errors.Is(err, shared.ErrNotFound) || (err == nil && collection.Type != workdomain.ContainerCollection) {
		return workdomain.Container{}, false, appshared.ContainerNotFound(collectionID)
	}
	if err != nil {
		return workdomain.Container{}, false, err
	}
	for _, permission := range []service.Permission{service.PermissionRequest, service.PermissionRead} {
		held, err := p.Permits.Permits(ctx, actor, p.catalogueRequest(collection, permission))
		if err != nil {
			return workdomain.Container{}, false, err
		}
		if held {
			return collection, permission == service.PermissionRequest, nil
		}
	}
	return workdomain.Container{}, false, p.Desk.Authorizer.Authorize(ctx, actor, p.catalogueRequest(collection, service.PermissionRequest))
}

func (p Portal) catalogueRequest(collection workdomain.Container, permission service.Permission) access.Request {
	return access.Request{
		Permission: permission, Path: service.ContainerScopes(collection),
		Action: CatalogueReadAction, TokenScope: deskRead, TargetType: requestTarget, TargetID: collection.ID,
	}
}

// publicFormOf says whether the collection has a public form, to whoever manages its members only.
func (p Portal) publicFormOf(ctx context.Context, actor appshared.ActorContext, collection workdomain.Container) (*bool, error) {
	if p.Forms == nil || p.Permits == nil {
		return nil, nil
	}
	manages, err := p.Permits.Permits(ctx, actor, p.catalogueRequest(collection, service.PermissionManageMembers))
	if err != nil || !manages {
		return nil, err
	}
	var found bool
	err = p.Desk.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		_, found, err = p.Forms.Find(ctx, collection.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &found, nil
}

// CatalogueEntryOutput is one kind of request as the contract names it (schema RequestCatalogue),
// shared by the portal and a public form.
func CatalogueEntryOutput(entry domain.CatalogueEntry) usecase.Output {
	questions := make([]usecase.Output, 0, len(entry.Questions))
	for _, question := range entry.Questions {
		options := question.Options
		if options == nil {
			options = []string{}
		}
		questions = append(questions, usecase.Output{
			"key": question.Key, "kind": string(question.Kind), "options": options,
		})
	}
	return usecase.Output{
		"key": entry.Key, "name": entry.Name, "description": entry.Description, "icon": entry.Icon,
		"form": workflow.FormOutput(entry.Form), "questions": questions,
	}
}

// Descriptor is the catalogue entry.
func (h ListRequestCatalogue) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: ListRequestCatalogueName, Permission: service.PermissionRequest,
		Summary: "The kinds of request a collection offers through the portal: each type whose form " +
			"names the PORTAL channel and leaves it open, with its form as the portal shows it, named in " +
			"the reader's language where the type names it there, and the service it belongs to.",
		SideEffects: "None. Reads only.", TokenScope: deskRead, ReadOnly: true,
		Input: []usecase.Field{{Name: "collection_id", Kind: usecase.KindID, Required: true, Description: "The collection serving as the service."}},
		Audit: usecase.AuditDeclaration{Action: CatalogueReadAction},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			collectionID, err := in.ID("collection_id")
			if err != nil {
				return nil, err
			}
			catalogue, err := h.Execute(ctx, actor, collectionID)
			if err != nil {
				return nil, err
			}
			data := make([]usecase.Output, 0, len(catalogue.Entries))
			for _, entry := range catalogue.Entries {
				data = append(data, CatalogueEntryOutput(entry))
			}
			desk := usecase.Output{
				"name": catalogue.Desk.Name, "description": catalogue.Desk.Description,
				"icon": catalogue.Desk.Icon, "color_token": catalogue.Desk.ColorToken,
				"logo_media_id": idText(catalogue.Logo),
			}
			out := usecase.Output{"desk": desk, "data": data, "may_raise": catalogue.MayRaise}
			if catalogue.HasPublicForm != nil {
				out["has_public_form"] = *catalogue.HasPublicForm
			}
			return out, nil
		}),
	}, requestTarget)
}

// RaiseRequest raises a request of a type the catalogue offers (UC-SVC-05 check 2): created as an
// entry through the PORTAL door, held to the type's form there, raised in the requester's name.
type RaiseRequest struct{ Portal Portal }

// RaiseRequestCommand is what the requester sends.
type RaiseRequestCommand struct {
	CollectionID shared.ID
	EntryType    string
	Title        string
	Notes        string
	CustomFields map[string]any
}

// Execute raises the request and answers it as its requester reads it.
func (h RaiseRequest) Execute(ctx context.Context, actor appshared.ActorContext, cmd RaiseRequestCommand) (usecase.Output, error) {
	collection, err := h.Portal.collectionOf(ctx, actor, cmd.CollectionID, RequestRaisedAction)
	if err != nil {
		return nil, err
	}
	catalogue, err := h.Portal.catalogueOf(ctx, actor, collection)
	if err != nil {
		return nil, err
	}
	if !domain.InCatalogue(catalogue, cmd.EntryType) {
		return nil, malformed("/entry_type", "requests.type_not_offered")
	}
	in := usecase.Input{
		"type": string(workdomain.ItemTask), "collection_id": cmd.CollectionID.String(),
		"entry_type": cmd.EntryType, "title": cmd.Title,
	}
	if cmd.Notes != "" {
		in["notes"] = cmd.Notes
	}
	if len(cmd.CustomFields) > 0 {
		in["custom_fields"] = cmd.CustomFields
	}
	out, err := h.Portal.Entries.Invoke(ctx, createEntryUseCase, portal(actor), in)
	if err != nil {
		return nil, err
	}
	id, err := shared.ParseID(out.String("id"))
	if err != nil {
		return nil, err
	}
	var (
		item     workdomain.WorkItem
		statuses RequestStatuses
	)
	err = h.Portal.Desk.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if item, err = h.Portal.Items.Find(ctx, id); err != nil {
			return err
		}
		if statuses, err = h.Portal.statuses(ctx, item); err != nil {
			return err
		}
		return h.Portal.Desk.record(ctx, actor, RequestRaisedAction, requestTarget, id, h.Portal.Desk.Clock.Now(),
			audit.Change{Field: "entry_type", Classification: audit.Open, To: cmd.EntryType})
	})
	if err != nil {
		return nil, err
	}
	return RequestOutput(item, statuses), nil
}

// Descriptor is the catalogue entry. The entry use case audits and announces the creation.
func (h RaiseRequest) Descriptor() usecase.Descriptor {
	d := descriptor(usecase.Descriptor{
		Name: RaiseRequestName, Permission: service.PermissionRequest,
		Summary: "Raises a request of a kind the collection's portal catalogue offers, in the " +
			"requester's name, held to the type's form as the portal narrows it.",
		SideEffects: "Creates the entry through CreateWorkItem on the PORTAL door: its event, " +
			"history and audit entry; the SLA clocks start when a policy measures its type.",
		TokenScope: "items:write",
		Input: []usecase.Field{
			{Name: "collection_id", Kind: usecase.KindID, Required: true, Description: "The collection serving as the service."},
			{Name: "entry_type", Kind: usecase.KindString, Required: true, Description: "The kind of request, a key the catalogue offers."},
			{Name: "title", Kind: usecase.KindString, Required: true, Description: "What the request is about."},
			{Name: "notes", Kind: usecase.KindString, Description: "The request's description."},
			{Name: "custom_fields", Kind: usecase.KindObject, Description: "The form's answers by field key."},
		},
		Audit:    usecase.AuditDeclaration{Action: RequestRaisedAction},
		Activity: usecase.ActivityDeclaration{Exempt: "the entry use case records the creation in the entry's history."},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			collectionID, err := in.ID("collection_id")
			if err != nil {
				return nil, err
			}
			fields, _ := in["custom_fields"].(map[string]any)
			return h.Execute(ctx, actor, RaiseRequestCommand{
				CollectionID: collectionID, EntryType: in.String("entry_type"),
				Title: in.String("title"), Notes: in.String("notes"), CustomFields: fields,
			})
		}),
	}, requestTarget)
	return d
}

// The scopes of a portal list (UC-SVC-11 check 3).
const (
	RequestsMine         = "MINE"
	RequestsOrganisation = "ORGANISATION"
)

// MyRequests is one page of a portal list and the caller's organisation, nil for none.
type MyRequests struct {
	workrepo.ItemQueryResult
	Organisation *domain.Organisation
	Statuses     RequestStatuses
	Paces        RequestPaces
}

// ListMyRequests answers the requests the actor raised in a collection, newest first
// (UC-SVC-05 check 3), or those of their organisation where it shares them (UC-SVC-11 check 3).
type ListMyRequests struct{ Portal Portal }

// Execute answers one page.
func (h ListMyRequests) Execute(
	ctx context.Context, actor appshared.ActorContext, collectionID shared.ID, scope, cursor string, size int,
) (MyRequests, error) {
	if scope == "" {
		scope = RequestsMine
	}
	if scope != RequestsMine && scope != RequestsOrganisation {
		return MyRequests{}, malformed("/scope", "requests.scope_unknown")
	}
	collection, err := h.Portal.collectionOf(ctx, actor, collectionID, RequestsReadAction)
	if err != nil {
		return MyRequests{}, err
	}
	// Where its hub leaves Requester organisations out, the list names no organisation and its
	// scope is refused.
	organisations := h.Portal.organisationsAt(ctx, actor, collection)
	if organisations != nil && !errors.Is(organisations, shared.ErrForbidden) {
		return MyRequests{}, organisations
	}
	var refusal *shared.Error
	if organisations != nil && scope == RequestsOrganisation && errors.As(organisations, &refusal) {
		return MyRequests{}, refusal.WithFields(shared.FieldError{Path: "/scope", Code: refusal.DetailCode})
	}
	sort, err := view.ParseSort([]any{map[string]any{"field": view.FieldCreatedAt, "dir": "DESC"}}, "/sort")
	if err != nil {
		return MyRequests{}, err
	}
	if size < 1 {
		size = defaultRequestPage
	}
	size = min(size, maxRequestPage)
	var answer MyRequests
	err = h.Portal.Desk.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var organisation domain.Organisation
		found := false
		if organisations == nil {
			if organisation, found, err = h.Portal.organisationOf(ctx, actor.AccountID); err != nil {
				return err
			}
		}
		if found {
			answer.Organisation = &organisation
		}
		search := workrepo.ItemSearch{
			Anchor: workrepo.Anchor{Kind: workrepo.AnchorCollection, CollectionID: collectionID},
			Spec:   view.Spec{Sort: sort, Size: size, Cursor: cursor},
		}
		if scope == RequestsOrganisation {
			if !found || !organisation.SharesRequests {
				return shared.ErrForbidden.WithDetail("requests.organisation_not_shared")
			}
			search.RaisedFrom = &workrepo.Raisers{Account: actor.AccountID, Domains: organisation.Domains}
		} else if search.Spec.Filter, err = view.ParseFilter(raisedBy(actor.AccountID), "/filter"); err != nil {
			return err
		}
		if answer.ItemQueryResult, err = h.Portal.Items.Query(ctx, search); err != nil {
			return err
		}
		if answer.Statuses, err = h.Portal.statuses(ctx, answer.Items...); err != nil {
			return err
		}
		answer.Paces, err = h.Portal.paces(ctx, answer.Items...)
		return err
	})
	return answer, err
}

// raisedBy is the filter of the entries one person raised.
func raisedBy(account shared.ID) map[string]any {
	return map[string]any{"field": view.FieldCreatedBy, "op": "IN", "value": []any{account.String()}}
}

// Descriptor is the catalogue entry.
func (h ListMyRequests) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: ListMyRequestsName, Permission: service.PermissionRequest,
		Summary: "The requests the caller raised in a collection, newest first, as the requester reads them; " +
			"with scope ORGANISATION those of everybody of the caller's organisation, where it shares them.",
		SideEffects: "None. Reads only.", TokenScope: deskRead, ReadOnly: true,
		Input: []usecase.Field{
			{Name: "collection_id", Kind: usecase.KindID, Required: true, Description: "The collection serving as the service."},
			{Name: "scope", Kind: usecase.KindString, Enum: []string{RequestsMine, RequestsOrganisation}, Description: "MINE, the default, or ORGANISATION."},
			{Name: "cursor", Kind: usecase.KindString, Description: "Continues a previous page."},
			{Name: "size", Kind: usecase.KindInt, Description: "At most 100; 50 when left out."},
		},
		Audit: usecase.AuditDeclaration{Action: RequestsReadAction},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			collectionID, err := in.ID("collection_id")
			if err != nil {
				return nil, err
			}
			result, err := h.Execute(ctx, actor, collectionID, in.String("scope"), in.String("cursor"), in.Int("size"))
			if err != nil {
				return nil, err
			}
			data := make([]usecase.Output, 0, len(result.Items))
			for _, item := range result.Items {
				data = append(data, requestOutputFor(item, actor.AccountID, result.Statuses, result.Paces))
			}
			out := usecase.Output{"data": data, "page_info": usecase.Output{
				"has_more": result.Info.HasMore, "next_cursor": result.Info.NextCursor,
			}, "organisation": nil}
			if result.Organisation != nil {
				out["organisation"] = usecase.Output{
					"name": result.Organisation.Name, "shares_requests": result.Organisation.SharesRequests,
				}
			}
			return out, nil
		}),
	}, requestTarget)
}

// MyRequest is one request with its public discussion and its SLA goals.
type MyRequest struct {
	Item     workdomain.WorkItem
	Comments []workdomain.Comment
	Goals    []domain.EntrySLA
	// Rating is the requester's own score, nil while they have given none (UC-SVC-07).
	Rating *domain.Rating
	// MergedInto is the request this one was merged into, nil when it was not.
	MergedInto *MergedRequest
	Statuses   RequestStatuses
	Paces      RequestPaces
}

// MergedRequest is the surviving request of a merge as the merged request's requester reads it:
// its public discussion and goals when Readable, its number alone otherwise.
type MergedRequest struct {
	Item     workdomain.WorkItem
	Readable bool
	// Statuses names the survivor's status when Readable.
	Statuses RequestStatuses
	Comments []workdomain.Comment
	Goals    []domain.EntrySLA
}

// ReadMyRequest answers one of the actor's requests: where it stands, the public replies and
// never an internal note, and its SLA goals (UC-SVC-05 check 4, UC-SVC-04 check 2); a merged
// request names the one it was merged into with the same view (check 10).
type ReadMyRequest struct{ Portal Portal }

// Execute answers the request.
func (h ReadMyRequest) Execute(ctx context.Context, actor appshared.ActorContext, itemID shared.ID) (MyRequest, error) {
	item, err := h.Portal.visibleRequest(ctx, actor, itemID)
	if err != nil {
		return MyRequest{}, err
	}
	answer := MyRequest{Item: item}
	var survivor shared.ID
	err = h.Portal.Desk.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if answer.Comments, answer.Goals, err = h.Portal.publicView(ctx, itemID); err != nil {
			return err
		}
		if answer.Statuses, err = h.Portal.statuses(ctx, item); err != nil {
			return err
		}
		if answer.Paces, err = h.Portal.paces(ctx, item); err != nil {
			return err
		}
		if survivor, err = h.Portal.mergedInto(ctx, itemID); err != nil {
			return err
		}
		// The score is its requester's own; a colleague reads the request without it.
		if h.Portal.Desk.Ratings == nil || item.CreatedBy != actor.AccountID {
			return nil
		}
		rating, err := h.Portal.Desk.Ratings.OfItem(ctx, itemID)
		switch {
		case errors.Is(err, shared.ErrNotFound):
			return nil
		case err != nil:
			return err
		}
		answer.Rating = &rating
		return nil
	})
	if err != nil || survivor.IsZero() {
		return answer, err
	}
	answer.MergedInto, err = h.Portal.survivor(ctx, actor, item, survivor)
	return answer, err
}

// publicView reads what a requester reads of a request: its public replies, the newest
// MaxPortalComments, and its SLA goals. Inside the caller's transaction.
func (p Portal) publicView(ctx context.Context, itemID shared.ID) ([]workdomain.Comment, []domain.EntrySLA, error) {
	comments := []workdomain.Comment{}
	cursor := ""
	for {
		page, err := p.Comments.List(ctx, itemID, workrepo.Page{Cursor: cursor, Size: maxRequestPage})
		if err != nil {
			return nil, nil, err
		}
		// The store reads oldest first, so the newest are only known at the end: the walk goes on
		// to the last page and keeps a window of the newest.
		comments = append(comments, PublicComments(page.Comments)...)
		if len(comments) > MaxPortalComments {
			comments = slices.Clone(comments[len(comments)-MaxPortalComments:])
		}
		if !page.Info.HasMore {
			break
		}
		cursor = page.Info.NextCursor
	}
	goals, err := p.Desk.Records.OfItem(ctx, itemID)
	return comments, goals, err
}

// mergedInto answers the target of the request's own outgoing duplicates link - the request it
// was merged into (MergeWorkItems) -, zero for none. Inside the caller's transaction.
func (p Portal) mergedInto(ctx context.Context, itemID shared.ID) (shared.ID, error) {
	if p.Links == nil {
		return "", nil
	}
	links, err := p.Links.Of(ctx, itemID, maxLinksForMerges)
	if err != nil {
		return "", err
	}
	for _, link := range links {
		if link.Type == workdomain.LinkTypeDuplicates && link.SourceID == itemID && link.TargetID != itemID {
			return link.TargetID, nil
		}
	}
	return "", nil
}

// survivor reads the request a merged one went into for the merged one's reader. Its standing and
// public replies are read only where the reader may raise requests - its own collection, or one
// where Permits answers REQUEST -, so a merge across desks reveals nothing but a number; of its
// replies the team's alone, never what its own requester wrote. A trashed survivor is not named.
func (p Portal) survivor(
	ctx context.Context, actor appshared.ActorContext, merged workdomain.WorkItem, survivorID shared.ID,
) (*MergedRequest, error) {
	var (
		answer     MergedRequest
		collection workdomain.Container
	)
	err := p.Desk.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		found, err := p.Items.Find(ctx, survivorID)
		if err != nil {
			return err
		}
		answer.Item = found
		if found.DeletedAt != nil || found.CollectionID == merged.CollectionID {
			return nil
		}
		collection, err = p.Containers.Find(ctx, found.CollectionID)
		return err
	})
	switch {
	case errors.Is(err, shared.ErrNotFound):
		return nil, nil
	case err != nil:
		return nil, err
	case answer.Item.DeletedAt != nil:
		return nil, nil
	}
	answer.Readable = answer.Item.CollectionID == merged.CollectionID
	if !answer.Readable && p.Permits != nil {
		if answer.Readable, err = p.Permits.Permits(ctx, actor, access.Request{
			Permission: service.PermissionRequest, Path: service.ContainerScopes(collection),
			Action: RequestsReadAction, TokenScope: deskRead, TargetType: requestTarget, TargetID: survivorID,
		}); err != nil {
			return nil, err
		}
	}
	if !answer.Readable {
		return &answer, nil
	}
	err = p.Desk.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if answer.Comments, answer.Goals, err = p.publicView(ctx, survivorID); err != nil {
			return err
		}
		answer.Statuses, err = p.statuses(ctx, answer.Item)
		return err
	})
	// The team's replies: what the survivor's own requester wrote is theirs, not the reader's.
	answer.Comments = slices.DeleteFunc(answer.Comments, func(c workdomain.Comment) bool {
		return c.AuthorID == answer.Item.CreatedBy && c.AuthorID != actor.AccountID
	})
	return &answer, err
}

// PublicComments keeps what a requester reads: what somebody wrote and did not mark internal.
func PublicComments(comments []workdomain.Comment) []workdomain.Comment {
	public := make([]workdomain.Comment, 0, len(comments))
	for _, comment := range comments {
		if comment.Internal || comment.Kind == workdomain.CommentBySystem {
			continue
		}
		public = append(public, comment)
	}
	return public
}

// Descriptor is the catalogue entry.
func (h ReadMyRequest) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: ReadMyRequestName, Permission: service.PermissionRequest,
		Summary: "One request the caller raised, or a colleague's where their organisation shares its requests: " +
			"where it stands, the public replies - never an internal note -, how its SLA goals stand and the " +
			"caller's own satisfaction score.",
		SideEffects: "None. Reads only.", TokenScope: deskRead, ReadOnly: true,
		Input: []usecase.Field{{Name: "item_id", Kind: usecase.KindID, Required: true, Description: "The request."}},
		Audit: usecase.AuditDeclaration{Action: RequestsReadAction},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			itemID, err := in.ID("item_id")
			if err != nil {
				return nil, err
			}
			answer, err := h.Execute(ctx, actor, itemID)
			if err != nil {
				return nil, err
			}
			out := requestOutputFor(answer.Item, actor.AccountID, answer.Statuses, answer.Paces)
			out["comments"] = repliesOutput(answer.Comments, actor.AccountID, answer.Item.CreatedBy)
			out["sla"] = goalsOutput(answer.Goals)
			out["merged_into"] = mergedOutput(answer.MergedInto, actor.AccountID)
			out["satisfaction"] = RatingOutput(answer.Rating)
			return out, nil
		}),
	}, requestTarget)
}

// repliesOutput is the public replies as the contract names them (schema PortalReply).
func repliesOutput(replies []workdomain.Comment, reader, requester shared.ID) []usecase.Output {
	out := make([]usecase.Output, 0, len(replies))
	for _, comment := range replies {
		body := any(nil)
		if comment.DeletedAt == nil {
			body = comment.Body
		}
		reply := usecase.Output{
			"id": comment.ID.String(), "author_id": comment.AuthorID.String(), "body": body,
			"created_at": comment.CreatedAt.UTC(), "parent_comment_id": nil,
			"mine": comment.AuthorID == reader, "by_requester": comment.AuthorID == requester,
		}
		if !comment.ParentCommentID.IsZero() {
			reply["parent_comment_id"] = comment.ParentCommentID.String()
		}
		out = append(out, reply)
	}
	return out
}

func goalsOutput(goals []domain.EntrySLA) []usecase.Output {
	out := make([]usecase.Output, 0, len(goals))
	for _, goal := range goals {
		out = append(out, RecordOutput(goal))
	}
	return out
}

// mergedOutput is the surviving request (schema PortalMergedRequest), nil when not merged. Its
// replies say "by requester" of the merged request's reader: to them the survivor's requester is
// somebody else, whose words read as anybody's.
func mergedOutput(merged *MergedRequest, reader shared.ID) any {
	if merged == nil {
		return nil
	}
	out := usecase.Output{
		"id": merged.Item.ID.String(), "number": merged.Item.Number, "readable": merged.Readable,
		"title": nil, "status": nil, "status_name": nil, "status_category": nil,
		"is_completed": false, "completed_at": nil,
		"comments": []usecase.Output{}, "sla": []usecase.Output{},
	}
	if !merged.Readable {
		return out
	}
	namedStatus(out, merged.Item.ID, merged.Statuses)
	out["title"], out["is_completed"] = merged.Item.Title, merged.Item.Completion.IsCompleted
	if merged.Item.Status != "" {
		out["status"] = merged.Item.Status
	}
	if merged.Item.Completion.CompletedAt != nil {
		out["completed_at"] = merged.Item.Completion.CompletedAt.UTC()
	}
	out["comments"] = repliesOutput(merged.Comments, reader, reader)
	out["sla"] = goalsOutput(merged.Goals)
	return out
}

// CommentOnMyRequest answers on one of the actor's requests (UC-SVC-05 check 5): a public
// comment, written through AddComment on the PORTAL door.
type CommentOnMyRequest struct{ Portal Portal }

// Execute writes the comment.
func (h CommentOnMyRequest) Execute(
	ctx context.Context, actor appshared.ActorContext, itemID, parentID shared.ID, body string,
) (usecase.Output, error) {
	if _, err := h.Portal.ownRequest(ctx, actor, itemID); err != nil {
		return nil, err
	}
	in := usecase.Input{"item_id": itemID.String(), "body": body}
	if !parentID.IsZero() {
		in["parent_comment_id"] = parentID.String()
	}
	out, err := h.Portal.Entries.Invoke(ctx, addCommentUseCase, portal(actor), in)
	if err != nil {
		return nil, err
	}
	err = h.Portal.Desk.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		return h.Portal.Desk.record(ctx, actor, RequestCommentedAction, requestTarget, itemID, h.Portal.Desk.Clock.Now())
	})
	return out, err
}

// Descriptor is the catalogue entry. AddComment audits and announces the comment.
func (h CommentOnMyRequest) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: CommentOnMyRequestName, Permission: service.PermissionRequest,
		Summary:     "Answers on a request the caller raised, as a public comment the team reads.",
		SideEffects: "Writes the comment through AddComment on the PORTAL door: its event, history and audit entry.",
		TokenScope:  "comments:write",
		Input: []usecase.Field{
			{Name: "item_id", Kind: usecase.KindID, Required: true, Description: "The request."},
			{Name: "body", Kind: usecase.KindString, Required: true, Description: "The text, up to 20000 characters."},
			{Name: "parent_comment_id", Kind: usecase.KindID, Description: "The public comment this one replies to."},
		},
		Audit:    usecase.AuditDeclaration{Action: RequestCommentedAction},
		Activity: usecase.ActivityDeclaration{Exempt: "AddComment records the comment in the entry's history."},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			itemID, err := in.ID("item_id")
			if err != nil {
				return nil, err
			}
			parentID, err := in.ID("parent_comment_id")
			if err != nil {
				return nil, err
			}
			return h.Execute(ctx, actor, itemID, parentID, in.String("body"))
		}),
	}, requestTarget)
}
