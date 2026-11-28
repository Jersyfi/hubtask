// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

const (
	// SearchItemsName is the catalogue name (core/application/catalogue).
	SearchItemsName = "SearchItems"
	// searchTarget is what an audit entry about a search names. Its own target type rather than
	// the entry's, for the reason the trash has one: a search is one view over everything, and a
	// refused search is a refusal of the view rather than of any entry in it - there is no single
	// entry to name, which is what the batch question is (ReadTrash).
	searchTarget = "search"
)

// SearchItems answers "where is this".
//
// The one read of this product that is not anchored to a place in the workspace. A query is
// anchored because an unanchored one is a question authorisation cannot answer in one step
// (view.Scope); a search is the question "anywhere I can see", so it is answered the way the trash
// and the hub level are - read, then narrowed to what the actor may see rather than refused
// (ListTrash, ReadContainers.Execute).
//
// Which makes the narrowing the security-critical half of this use case rather than a detail of
// it. A search that returned a title from a collection the actor cannot open is T-04 with a
// different verb, and no scope check upstream can prevent it: the rows come from everywhere at
// once. It is asked here, in the application layer, like every other permission (rule 2, ADR-0005).
type SearchItems struct {
	// Searcher is the search port: the PostgreSQL index today, an external one as an option.
	Searcher   repository.TextSearcher
	Containers repository.Containers
	// Fields answers what a custom field the search ranges over or sorts by holds (F-2).
	Fields     repository.CustomFields
	Authorizer Authorizer
	Anchored   Anchored
	Reader     Reader
	UnitOfWork persistence.UnitOfWork
	// Meaning is the semantic half (ADR-0050). Optional at every level - no store, no
	// provider, no consent, or a provider that does not answer - and every one of those is a
	// lexical search rather than a failure.
	Meaning QueryMeaning
	// Clock is what `@today` is resolved against, as it is for the query (rule 4, arc42 §8.13).
	// A filter arrives here since ADR-0064, and a filter may carry a placeholder.
	Clock clock.Clock
	// Gate marks what each entry's collection hides of it.
	Gate EntryGate
	// Groups, Time and Critical answer `my-groups`/`members("…")`, `time.logged` and
	// `plan.critical` as QueryItems does; a search of the whole workspace has no plan, and no
	// collections to ask the time module about, so it refuses the last two.
	Groups   GroupPeople
	Time     TimeReach
	Critical CriticalPath
	// Levels answers `level`; unwired, it is refused.
	Levels repository.Levels
	// Weeks answers the calendar `due_bucket`'s week ends by; unwired, Monday to Friday.
	Weeks WeekCalendars
}

// QueryMeaning turns what somebody typed into a vector, or says it cannot.
//
// A seam of its own rather than the provider, because the interesting part is not the call but the
// *policy around it*: whether this installation has a store at all, whether the workspace has
// consented, and what to do when the provider is slow. All of that is decided in one place, and
// what this use case receives is a vector or nothing.
type QueryMeaning interface {
	// Of embeds the query and names the model that did. An empty vector and a nil error is
	// "search lexically", which is the answer for every reason a provider might not be reachable
	// - a search must not fail because somebody else's machine is slow. The model travels because
	// the vector is compared only with rows of the same model.
	Of(ctx context.Context, actor appshared.ActorContext, words string) (vector []float32, model string, err error)
}

// SearchItemsQuery is the input, typed.
type SearchItemsQuery struct {
	Words string
	// ContainerID narrows the search to one hub or collection. Empty searches everywhere.
	ContainerID shared.ID
	// Language is the tag the words are read under. Empty takes the actor's locale.
	Language        string
	IncludeArchived bool
	IncludeTrashed  bool
	Cursor          string
	Size            int
	// Mode is AUTO or LEXICAL, and empty is AUTO.
	Mode string
	// Filter and Sort are the raw request, parsed here with the query's own parsers - one grammar,
	// two readers (ADR-0064). Nil is no narrowing and no ordering asked for.
	Filter any
	Sort   any
}

// Execute answers one page of hits, in the order the database ranked them.
func (h SearchItems) Execute(
	ctx context.Context, actor appshared.ActorContext, query SearchItemsQuery,
) (repository.ItemHitPage, error) {
	words, err := view.ParseSearch(query.Words, "/q")
	if err != nil {
		return repository.ItemHitPage{}, err
	}
	mode, err := view.ParseSearchMode(query.Mode, "/mode")
	if err != nil {
		return repository.ItemHitPage{}, err
	}
	// The query's own parsers, deliberately: the grammar, the closed field vocabulary, the bounds
	// and the cost cap are one thing read twice rather than two things kept in step (ADR-0064).
	filter, err := view.ParseFilter(query.Filter, "/filter")
	if err != nil {
		return repository.ItemHitPage{}, err
	}
	sort, err := view.ParseSortOrNone(query.Sort, "/sort")
	if err != nil {
		return repository.ItemHitPage{}, err
	}
	// One grammar read twice is one *resolution* twice: `@me` and the date anchors are values only
	// the server knows, and a placeholder that reaches the compiler is a defect rather than a bad
	// request.
	groups, err := askGroups(ctx, actor, h.Groups, filter)
	if err != nil {
		return repository.ItemHitPage{}, err
	}
	if filter, err = resolveFilter(h.Clock, actor, filter, "/filter", groups); err != nil {
		return repository.ItemHitPage{}, err
	}

	request := view.Search{
		Words:           words,
		Mode:            mode,
		Filter:          filter,
		Sort:            sort,
		ContainerID:     query.ContainerID,
		Language:        languageOr(query.Language, actor.Locale),
		IncludeArchived: query.IncludeArchived,
		IncludeTrashed:  query.IncludeTrashed,
		Cursor:          query.Cursor,
		Size:            PageSize(query.Size),
	}
	if err := request.Validate(""); err != nil {
		return repository.ItemHitPage{}, err
	}
	// Nothing to rank by, so something has to order it, and the caller may not have said. A work
	// list is ordered by when it is due (ADR-0064).
	if !request.IsRanked() && len(request.Sort) == 0 {
		request.Sort = view.DefaultSearchSort()
	}

	reach, err := h.reach(ctx, actor, request.ContainerID)
	if err != nil {
		return repository.ItemHitPage{}, err
	}
	if needs := view.NeedsOf(request.Filter); needs.Time || needs.Critical {
		if reach.anchor.Kind != repository.AnchorHub && reach.anchor.Kind != repository.AnchorCollection {
			return repository.ItemHitPage{}, shared.ErrValidation.WithDetail("query.key_needs_place")
		}
		asker := QueryItems{UnitOfWork: h.UnitOfWork, Containers: h.Containers, Time: h.Time, Critical: h.Critical}
		if request.Filter, err = asker.askedKeys(ctx, actor, request.Filter, reach.anchor, reach.container); err != nil {
			return repository.ItemHitPage{}, err
		}
	}
	if view.NeedsOf(request.Filter).Levels {
		answered, err := answerLevels(ctx, actor, h.UnitOfWork, h.Levels, view.Spec{Filter: request.Filter}, "")
		if err != nil {
			return repository.ItemHitPage{}, err
		}
		request.Filter = answered.Filter
	}
	if view.NeedsOf(request.Filter).Due {
		answered, err := answerDue(ctx, actor, h.UnitOfWork, h.Clock, h.Weeks, view.Spec{Filter: request.Filter}, "")
		if err != nil {
			return repository.ItemHitPage{}, err
		}
		request.Filter = answered.Filter
	}

	// The query is embedded before the transaction opens, for the reason every provider call in
	// this product happens outside one: it reaches somebody else's machine (§8). An empty vector
	// is not a failure - it is the answer for a workspace with no provider, no consent, or a
	// provider that did not answer in time - and the search then runs exactly the statement it ran
	// before semantic search existed.
	var (
		meaning []float32
		model   string
	)
	if h.Meaning != nil && request.Mode.Semantic() {
		if meaning, model, err = h.Meaning.Of(ctx, actor, request.Words); err != nil {
			return repository.ItemHitPage{}, err
		}
	}

	lens, err := h.lens(ctx, actor, request)
	if err != nil {
		return repository.ItemHitPage{}, err
	}

	var page repository.ItemHitPage
	err = h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		shaped, err := shapeCustomFields(ctx, h.Fields,
			view.Spec{Filter: request.Filter, Sort: request.Sort}, request.ContainerID)
		if err != nil {
			return err
		}
		request.Filter, request.Sort = shaped.Filter, shaped.Sort
		page, err = h.Searcher.Search(ctx, repository.TextSearch{
			Anchor: reach.anchor, Request: request, RestrictTo: reach.restrictTo,
			Meaning: meaning, MeaningModel: model,
		})
		return err
	})
	if err != nil {
		return repository.ItemHitPage{}, err
	}

	if reach.narrow {
		if page.Hits, err = h.visible(ctx, actor, page.Hits); err != nil {
			return repository.ItemHitPage{}, err
		}
	}
	return h.narrowed(ctx, lens, page)
}

// lens starts the narrowing of the hits, and refuses a search that filters or sorts by a field
// hidden from the reader (UC-ID-27 check 3): over the container named, or the workspace.
func (h SearchItems) lens(ctx context.Context, actor appshared.ActorContext, request view.Search) (*FieldLens, error) {
	if !h.Gate.Sight.Wired() {
		return nil, nil
	}
	lens, err := h.Gate.Sight.Lens(ctx, h.UnitOfWork, actor)
	if err != nil {
		return nil, err
	}
	keys := view.Spec{Filter: request.Filter, Sort: request.Sort}.CustomKeys()
	if lens.Empty() || len(keys) == 0 {
		return lens, nil
	}
	path := []identity.Scope{identity.TenantScope()}
	if !request.ContainerID.IsZero() {
		var container domain.Container
		err := h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
			container, err = h.Containers.Find(ctx, request.ContainerID)
			return err
		})
		if err != nil {
			return nil, err
		}
		path = containerPath(container)
	}
	hidden, err := lens.HiddenFrom(ctx, path, keys)
	if err != nil {
		return nil, err
	}
	return lens, refuseHidden(hidden)
}

// narrowed takes the hidden fields out of every hit.
func (h SearchItems) narrowed(
	ctx context.Context, lens *FieldLens, page repository.ItemHitPage,
) (repository.ItemHitPage, error) {
	if lens.Empty() || len(page.Hits) == 0 {
		return page, nil
	}
	items := make([]domain.WorkItem, len(page.Hits))
	for i, hit := range page.Hits {
		items[i] = hit.Item
	}
	items, err := lens.Items(ctx, h.UnitOfWork, items)
	if err != nil {
		return repository.ItemHitPage{}, err
	}
	hits := make([]repository.ItemHit, len(page.Hits))
	for i, hit := range page.Hits {
		hit.Item = items[i]
		hits[i] = hit
	}
	page.Hits = hits
	return page, nil
}

// scopeReach is what the permission question answered: where to look, which entries to keep, and
// whether the answer still has to be narrowed row by row.
type scopeReach struct {
	anchor     repository.Anchor
	restrictTo []shared.ID
	narrow     bool
	// container is the collection the search is anchored to, for the time module's question.
	container domain.Container
}

// reach asks the permission question in the shape the scope makes it.
//
// Three shapes, and each one is the shape an existing read already has - deliberately, because a
// fourth answer to "may this actor see these entries" is a fourth place for it to be wrong.
//
//   - No scope: nothing to ask about. The rows span hubs, so the page is read and then narrowed,
//     exactly as the trash is (ListTrash.Execute).
//   - A collection: how far the actor reaches into it, exactly as the plain level list asks
//     (ListWorkItems.Execute). A role on the collection answers for every entry in it; somebody who
//     holds none may still hold memberships on entries inside it, and their search is those
//     entries.
//   - A hub: the client named it, so a refusal is a refusal rather than an empty page, exactly as
//     the query language answers (QueryItems.Execute). A role at the hub or above covers
//     everything in it, so nothing is left to narrow.
func (h SearchItems) reach(
	ctx context.Context, actor appshared.ActorContext, containerID shared.ID,
) (scopeReach, error) {
	if containerID.IsZero() {
		return scopeReach{anchor: repository.Anchor{Kind: repository.AnchorTenant}, narrow: true}, nil
	}

	var container domain.Container
	err := h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		found, err := h.Containers.Find(ctx, containerID)
		if err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return scopeNotFound("/scope/container_id", containerID)
			}
			return err
		}
		container = found
		return nil
	})
	if err != nil {
		return scopeReach{}, err
	}

	request := access.Request{
		Permission: service.PermissionRead,
		Path:       containerPath(container),
		Action:     ItemReadAction,
		TokenScope: itemsRead,
		TargetType: containerTarget,
		TargetID:   container.ID,
	}

	if container.Type == domain.ContainerHub {
		if err := h.Authorizer.Authorize(ctx, actor, request); err != nil {
			return scopeReach{}, err
		}
		return scopeReach{anchor: repository.Anchor{
			Kind: repository.AnchorHub, HubID: container.ID, IncludeDescendants: true,
		}}, nil
	}

	reached, err := h.Anchored.ReachInto(ctx, actor, request, container.ID)
	if err != nil {
		return scopeReach{}, err
	}
	return scopeReach{
		anchor: repository.Anchor{
			Kind: repository.AnchorCollection, CollectionID: container.ID, IncludeDescendants: true,
		},
		restrictTo: reached.Shared,
		container:  container,
	}, nil
}

// visible drops the hits the actor may not read.
//
// One question for the whole page, asked of each row's own path. The path ends on the entry rather
// than on its collection, which is what makes an entry shared with the actor individually visible
// here: a membership held anywhere along the path counts, and "shared items only" is a membership
// at ITEM scope (domain-model.md §3.2).
//
// The page's own cursor is left alone, for the reason the trash leaves it alone: it is a boundary
// in the *scanned* set, not in the filtered one. A client sees shorter pages and walks on until
// has_more is false; narrowing the cursor to the last visible row would skip everything between it
// and the last row actually read.
func (h SearchItems) visible(
	ctx context.Context, actor appshared.ActorContext, hits []repository.ItemHit,
) ([]repository.ItemHit, error) {
	if len(hits) == 0 {
		return hits, nil
	}

	paths := make([][]identity.Scope, 0, len(hits))
	for _, hit := range hits {
		paths = append(paths, hitPath(hit))
	}

	allowed, err := h.Reader.Permitted(ctx, actor, access.Request{
		Permission: service.PermissionRead,
		Action:     ItemReadAction,
		TokenScope: itemsRead,
		TargetType: searchTarget,
	}, paths)
	if err != nil {
		return nil, err
	}

	visible := make([]repository.ItemHit, 0, len(hits))
	for i, hit := range hits {
		if i < len(allowed) && allowed[i] {
			visible = append(visible, hit)
		}
	}
	return visible, nil
}

// hitPath is the scope chain one hit is judged against: the tenant, the hub the entry's collection
// sits in, the collection, and the entry itself.
//
// Built from the projection rather than from a re-read, which is what the hub on the hit is for: a
// membership held at a hub applies downwards, so a path that named only the collection could not
// show an entry to somebody whose right sits above it.
func hitPath(hit repository.ItemHit) []identity.Scope {
	path := []identity.Scope{identity.TenantScope()}
	if !hit.HubID.IsZero() {
		path = append(path, identity.HubScope(hit.HubID))
	}
	return append(path,
		identity.CollectionScope(hit.Item.CollectionID), identity.ItemScope(hit.Item.ID))
}

// Descriptor is the catalogue entry.
func (h SearchItems) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       SearchItemsName,
		Permission: service.PermissionRead,
		Summary: "Searches the text of tasks, work packages and activities - their titles and " +
			"their notes, their comments, their text fields and the names of the files attached " +
			"to them - and answers them in the order they match, best first. The words are " +
			"read in a language: an entry is indexed under the language it was written in, and " +
			"the query under the caller's, so a German search finds an inflected German word and " +
			"an English one finds a stemmed English word. A language whose script has no word " +
			"boundaries, such as Japanese or Thai, additionally matches on substrings. " +
			"Unanchored by default - it searches everything the caller may see - and narrowed to " +
			"that rather than refused, so a page can be shorter than the size asked for; walk on " +
			"until has_more is false.",
		SideEffects: "None. Reads only.",
		TokenScope:  itemsRead,
		ReadOnly:    true,
		Input: []usecase.Field{
			{
				Name: "q", Kind: usecase.KindString,
				Description: "What to look for. Quoted phrases, `or` between words and a leading " +
					"minus for exclusion work as they do in a web search box. At most 200 characters. " +
					"Optional beside a filter, and one of the two is required: a search with neither " +
					"is refused, because \"everything\" is not a question this API answers.",
			},
			{
				Name: "query", Kind: usecase.KindString,
				Description: "The search as one Hubtask query instead of q, filter and sort: free " +
					"words and phrases are ranked, every field: value narrows - passkey who: me " +
					"is: open. Either spelling; GET /query/keys lists the keys. At most 4000 " +
					"characters; refused beside q, filter or sort.",
			},
			{
				Name: "container_id", Kind: usecase.KindID,
				Description: "The hub or collection to search in. Omitted searches everywhere the " +
					"caller may see.",
			},
			{
				Name: "language", Kind: usecase.KindString,
				Description: "The language the words are in, as a BCP 47 tag. Omitted takes the " +
					"caller's locale. It decides how the words are read, not which entries are " +
					"searched - an entry is always found by a query in the language it was " +
					"written in.",
			},
			{
				Name: "mode", Kind: usecase.KindString,
				Enum: []string{string(view.SearchAuto), string(view.SearchLexical)},
				Description: "How much of the search to use. AUTO, the default, searches by words " +
					"and - where this installation has semantic search, which /meta/capabilities " +
					"reports - also by meaning, in one ranked page. LEXICAL searches by words " +
					"only: it asks no AI provider, spends no budget and waits on nothing. There " +
					"is deliberately no SEMANTIC: an installation may not have it, so it is not " +
					"something a caller can be promised.",
			},
			{
				Name: "filter", Kind: usecase.KindObject,
				Description: "Narrows the search, in the same grammar the item query takes: a leaf of " +
					"field, op and value, or a combination of op AND, OR or NOT with nodes. At most " +
					"five levels and fifty nodes, and the same cost ceiling. A value beginning with @ " +
					"is resolved on the server: @me, @today, @end_of_month, each optionally with an " +
					"ISO 8601 offset such as @today+P3D.",
			},
			{
				Name: "sort", Kind: usecase.KindList,
				Description: "The ordering of a search that has no words, most significant first: " +
					"objects of field, dir (ASC or DESC) and nulls (FIRST or LAST). Refused beside " +
					"words, because a search for words is ordered by how well each entry matches " +
					"them. Without words it defaults to due_at ascending with the undated last, and " +
					"always ends on the identifier so that a cursor is unambiguous.",
			},
			{
				Name: "include_archived", Kind: usecase.KindBool,
				Description: "Keeps archived entries in the result.",
			},
			{
				Name: "include_trashed", Kind: usecase.KindBool,
				Description: "Keeps entries that are in the trash in the result.",
			},
			{
				Name: "cursor", Kind: usecase.KindString,
				Description: "The next_cursor of the previous page. Opaque: it is produced by this " +
					"server and is not to be constructed or parsed.",
			},
			{
				Name: "size", Kind: usecase.KindInt,
				Description: "Hits per page, 1 to 200. Defaults to 50.",
			},
		},
		// Declared and not required, as every other read declares it: an ordinary search writes no
		// audit entry, and a refused one does - recorded by the authorisation service against the
		// action that was refused (audit.md §4).
		Audit: usecase.AuditDeclaration{
			Action: ItemReadAction, TargetType: searchTarget,
			Severity: audit.SeverityInfo, Required: false,
		},
		Handler: usecase.HandlerFunc(h.invoke),
	}
}

func (h SearchItems) invoke(
	ctx context.Context, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	containerID, err := in.ID("container_id")
	if err != nil {
		return nil, err
	}

	search := SearchItemsQuery{
		Words:           in.String("q"),
		Filter:          in["filter"],
		Sort:            in["sort"],
		ContainerID:     containerID,
		Language:        in.String("language"),
		Mode:            in.String("mode"),
		IncludeArchived: in.Bool("include_archived"),
		IncludeTrashed:  in.Bool("include_trashed"),
		Cursor:          in.String("cursor"),
		Size:            in.Int("size"),
	}
	// The query as text: its free words are ranked, the rest narrows (ADR-0102).
	if in.Present("query") {
		if in.Present("q") {
			return nil, shared.ErrValidation.WithDetail("query.line_with_filter").
				WithFields(shared.FieldError{Path: "/query", Code: "query.line_with_filter"})
		}
		line, err := queryLineOf(in, "query", false)
		if err != nil {
			return nil, err
		}
		search.Words, search.Filter, search.Sort = line.words, line.filter, nil
		if line.sort != nil {
			search.Sort = line.sort
		}
		search.IncludeArchived = search.IncludeArchived || line.archived
		search.IncludeTrashed = search.IncludeTrashed || line.trashed
	}
	page, err := h.Execute(ctx, actor, search)
	if err != nil {
		return nil, err
	}

	items := make([]domain.WorkItem, 0, len(page.Hits))
	for _, hit := range page.Hits {
		items = append(items, hit.Item)
	}
	marks, err := h.Gate.marksOf(ctx, h.UnitOfWork, actor, items)
	if err != nil {
		return nil, err
	}
	rows := make([]usecase.Output, 0, len(page.Hits))
	byMeaning := make([]string, 0)
	for _, hit := range page.Hits {
		rows = append(rows, withHidden(ItemOutput(hit.Item), marks, hit.Item.ID))
		if hit.ByMeaning {
			byMeaning = append(byMeaning, hit.Item.ID.String())
		}
	}
	out := pageOutput(rows, page.Info)
	out["found_by_meaning"] = byMeaning
	return out, nil
}
