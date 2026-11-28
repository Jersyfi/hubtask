// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package knowledge

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	repository "github.com/Jersyfi/hubtask/core/application/repository/knowledge"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
)

// The use case names and trail codes of a knowledge base published to a portal (UC-DOC-13).
const (
	PublishPageToPortalName     = "PublishPageToPortal"
	UnpublishPageFromPortalName = "UnpublishPageFromPortal"
	SuggestArticlesName         = "SuggestArticles"
	ListPortalKnowledgeName     = "ListPortalKnowledge"
	ReadArticleName             = "ReadArticle"
	RateArticleName             = "RateArticle"

	PageArticlePublishedAction   audit.Action = "page.article_published"
	PageArticleUnpublishedAction audit.Action = "page.article_unpublished"
	ArticleReadAction            audit.Action = "page_article.read"
	ArticleRatedAction           audit.Action = "page_article.rated"

	articleTarget = "page_article"
	// maxSuggestionText bounds a portal's question: what a requester has typed so far.
	maxSuggestionText = 500
)

// service reads a collection the portal serves and asks a permission there; a hub or a missing
// container is not found.
func (s Space) service(ctx context.Context, actor appshared.ActorContext, id shared.ID, permission service.Permission, action audit.Action) (work.Container, error) {
	if id.IsZero() {
		return work.Container{}, fieldInvalid("/collection_id", "pages.article_collection_missing")
	}
	var collection work.Container
	err := s.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		collection, err = s.Containers.Find(ctx, id)
		return err
	})
	if errors.Is(err, shared.ErrNotFound) || (err == nil && collection.Type != work.ContainerCollection) {
		return work.Container{}, appshared.ContainerNotFound(id)
	}
	if err != nil {
		return work.Container{}, err
	}
	return collection, s.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: permission, Path: service.ContainerScopes(collection), Action: action,
		TokenScope: pagesRead, TargetType: articleTarget, TargetID: id,
	})
}

func fieldInvalid(path, code string) error {
	return shared.ErrValidation.WithDetail(code).WithFields(shared.FieldError{Path: path, Code: code})
}

// ArticleOutput is where a page is published (api/openapi.yaml, schema PageArticle).
func ArticleOutput(a domain.Article) usecase.Output {
	return usecase.Output{
		"page_id": a.PageID.String(), "collection_id": a.CollectionID.String(), "with_subpages": a.WithSubpages,
		"published_by": idOrNil(a.PublishedBy), "published_at": a.PublishedAt,
		"views": a.Views, "helpful": a.Helpful, "unhelpful": a.Unhelpful,
	}
}

// PublishPageToPortal publishes a page as an article of one service's portal: its requesters read
// it and find it while they type a request. Who manages the hub's members publishes, as they
// would share the page; never a page behind a restriction.
type PublishPageToPortal struct{ Space Space }

// Execute publishes.
func (h PublishPageToPortal) Execute(ctx context.Context, actor appshared.ActorContext, pageID, collectionID shared.ID, withSubpages bool) (domain.Article, error) {
	if err := actor.RequireScope(pagesWrite); err != nil {
		return domain.Article{}, err
	}
	if h.Space.Articles == nil {
		return domain.Article{}, shared.ErrUnavailable.WithDetail("pages.articles_unavailable")
	}
	place, err := h.Space.placeOf(ctx, actor, pageID)
	if err != nil {
		return domain.Article{}, err
	}
	if err := h.Space.Authorizer.Authorize(ctx, actor, h.Space.request(place.HubID, service.PermissionManageMembers,
		PageArticlePublishedAction, pagesWrite, articleTarget, place.ID)); err != nil {
		return domain.Article{}, err
	}
	if _, err := h.Space.service(ctx, actor, collectionID, service.PermissionRead, PageArticlePublishedAction); err != nil {
		return domain.Article{}, err
	}
	now := h.Space.Clock.Now()
	var article domain.Article
	err = h.Space.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		page, err := h.Space.find(ctx, pageID, true)
		if err != nil {
			return err
		}
		readers, err := h.Space.Pages.Readers(ctx, []shared.ID{page.ID})
		if err != nil {
			return err
		}
		if article, err = domain.NewArticle(page.ID, collectionID, actor.AccountID, readers[page.ID], now); err != nil {
			return err
		}
		article.WithSubpages = withSubpages
		added, err := h.Space.Articles.Publish(ctx, article)
		if err != nil || !added {
			return err
		}
		return h.Space.record(ctx, actor, PageArticlePublishedAction, pageTarget, page.ID, []audit.Change{
			{Field: "collection_id", Classification: audit.Open, To: collectionID.String()},
			{Field: "with_subpages", Classification: audit.Open, To: withSubpages},
		}, now)
	})
	return article, err
}

// Descriptor is the catalogue entry.
func (h PublishPageToPortal) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: PublishPageToPortalName, Permission: service.PermissionManageMembers,
		Summary: "Publishes a page as an article of one service's portal: the requesters of that " +
			"collection read it and are offered it while they type a request, as it stands at each " +
			"reading. With with_subpages the page is shared as a space: every live page under it " +
			"too, except one behind a restriction and what lies under that. Never a page behind a " +
			"restriction; publishing twice the same way changes nothing.",
		SideEffects: "Writes the publication and an audit entry.",
		TokenScope:  pagesWrite,
		Input: []usecase.Field{
			{Name: "page_id", Kind: usecase.KindID, Required: true, Description: "The page."},
			{Name: "collection_id", Kind: usecase.KindID, Required: true, Description: "The service whose portal shows it."},
			{Name: "with_subpages", Kind: usecase.KindBool, Description: "Share the page with everything under it, as a knowledge space."},
		},
		Audit: usecase.AuditDeclaration{Action: PageArticlePublishedAction, TargetType: pageTarget, Severity: audit.SeverityInfo, Required: true},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			ids, err := twoIDs(in, "page_id", "collection_id")
			if err != nil {
				return nil, err
			}
			article, err := h.Execute(ctx, actor, ids[0], ids[1], in.Bool("with_subpages"))
			if err != nil {
				return nil, err
			}
			return ArticleOutput(article), nil
		}),
	}, module.HelpArticles)
}

func twoIDs(in usecase.Input, first, second string) ([2]shared.ID, error) {
	var out [2]shared.ID
	for i, field := range []string{first, second} {
		id, err := in.ID(field)
		if err != nil {
			return out, err
		}
		out[i] = id
	}
	return out, nil
}

// UnpublishPageFromPortal takes an article back from one service's portal.
type UnpublishPageFromPortal struct{ Space Space }

// Execute takes it back.
func (h UnpublishPageFromPortal) Execute(ctx context.Context, actor appshared.ActorContext, pageID, collectionID shared.ID) error {
	if err := actor.RequireScope(pagesWrite); err != nil {
		return err
	}
	if h.Space.Articles == nil {
		return shared.ErrNotFound.WithDetail("pages.article_not_found")
	}
	place, err := h.Space.placeOf(ctx, actor, pageID)
	if err != nil {
		return err
	}
	if err := h.Space.Authorizer.Authorize(ctx, actor, h.Space.request(place.HubID, service.PermissionManageMembers,
		PageArticleUnpublishedAction, pagesWrite, articleTarget, place.ID)); err != nil {
		return err
	}
	now := h.Space.Clock.Now()
	return h.Space.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		removed, err := h.Space.Articles.Unpublish(ctx, place.ID, collectionID)
		if err != nil {
			return err
		}
		if !removed {
			return shared.ErrNotFound.WithDetail("pages.article_not_found")
		}
		return h.Space.record(ctx, actor, PageArticleUnpublishedAction, pageTarget, place.ID, []audit.Change{
			{Field: "collection_id", Classification: audit.Open, To: collectionID.String()},
		}, now)
	})
}

// Descriptor is the catalogue entry.
func (h UnpublishPageFromPortal) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: UnpublishPageFromPortalName, Permission: service.PermissionManageMembers,
		Summary:     "Takes an article back from one service's portal; its openings and ratings go with it.",
		SideEffects: "Removes the publication with its ratings and writes an audit entry.",
		TokenScope:  pagesWrite,
		Destructive: true,
		Input: []usecase.Field{
			{Name: "page_id", Kind: usecase.KindID, Required: true, Description: "The page."},
			{Name: "collection_id", Kind: usecase.KindID, Required: true, Description: "The service."},
		},
		Audit: usecase.AuditDeclaration{Action: PageArticleUnpublishedAction, TargetType: pageTarget, Severity: audit.SeverityInfo, Required: true},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			ids, err := twoIDs(in, "page_id", "collection_id")
			if err != nil {
				return nil, err
			}
			return nil, h.Execute(ctx, actor, ids[0], ids[1])
		}),
	}, module.HelpArticles)
}

// SuggestArticles answers the articles of a service a requester's words find, while they type a
// request (deflection); without words, the most read. Asked with REQUEST at the collection, so a
// requester who reads no hub reads its articles.
type SuggestArticles struct{ Space Space }

// Execute answers the suggestions.
func (h SuggestArticles) Execute(ctx context.Context, actor appshared.ActorContext, collectionID shared.ID, text string) ([]usecase.Output, error) {
	if err := actor.RequireScope(pagesRead); err != nil {
		return nil, err
	}
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) > maxSuggestionText {
		return nil, fieldInvalid("/text", "pages.article_text_too_long")
	}
	if _, err := h.Space.service(ctx, actor, collectionID, service.PermissionRequest, ArticleReadAction); err != nil {
		return nil, err
	}
	out := []usecase.Output{}
	if h.Space.Articles == nil {
		return out, nil
	}
	err := h.Space.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		text := h.Space.Text.NFC(text)
		hits, err := h.Space.Articles.Search(ctx, collectionID, text, h.Space.languagesOf(actor), domain.MaxArticleSuggestions)
		if err != nil {
			return err
		}
		if hits, err = h.Space.untranslated(ctx, actor.TenantID, collectionID, text, hits); err != nil {
			return err
		}
		for _, hit := range hits {
			out = append(out, usecase.Output{
				"page_id": hit.PageID.String(), "title": hit.Title, "icon": hit.Icon,
				"excerpt": domain.PlainExcerpt(hit.Excerpt), "content_language": nilIfEmpty(hit.ContentLanguage), "updated_at": hit.UpdatedAt,
			})
		}
		return nil
	})
	return out, err
}

// untranslated answers each suggestion a variant answered in its source's place where the
// source's hub leaves Translations out (premise 87): as the plain search finds the source, or
// not at all, since the variant's words found it.
func (s Space) untranslated(ctx context.Context, tenant, collectionID shared.ID, text string, hits []repository.ArticleHit) ([]repository.ArticleHit, error) {
	asked := map[shared.ID]bool{}
	answered := map[shared.ID]bool{}
	for _, hit := range hits {
		source, err := s.find(ctx, hit.PageID, false)
		if err != nil {
			return nil, err
		}
		if hit.ContentLanguage == source.ContentLanguage {
			continue
		}
		translates, seen := asked[source.HubID]
		if !seen {
			if translates, err = s.inUse(ctx, tenant, source.HubID, module.Translations); err != nil {
				return nil, err
			}
			asked[source.HubID] = translates
		}
		if !translates {
			answered[hit.PageID] = true
		}
	}
	if len(answered) == 0 {
		return hits, nil
	}
	plain, err := s.Articles.Search(ctx, collectionID, text, nil, domain.MaxArticleSuggestions)
	if err != nil {
		return nil, err
	}
	own := make(map[shared.ID]repository.ArticleHit, len(plain))
	for _, hit := range plain {
		own[hit.PageID] = hit
	}
	kept := make([]repository.ArticleHit, 0, len(hits))
	for _, hit := range hits {
		if !answered[hit.PageID] {
			kept = append(kept, hit)
		} else if source, found := own[hit.PageID]; found {
			kept = append(kept, source)
		}
	}
	return kept, nil
}

// Descriptor is the catalogue entry.
func (h SuggestArticles) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: SuggestArticlesName, Permission: service.PermissionRequest,
		Summary: "Answers at most ten articles of a service's portal that the words a requester " +
			"has typed find, best first - or, without words, the most read - each in the " +
			"requester's language where a variant of its page is written in it and its hub uses " +
			"Translations. Only live pages " +
			"published to that service, never one behind a restriction.",
		SideEffects: "None. Reads only.",
		TokenScope:  pagesRead, ReadOnly: true,
		Input: []usecase.Field{
			{Name: "collection_id", Kind: usecase.KindID, Required: true, Description: "The service."},
			{Name: "text", Kind: usecase.KindString, Description: "What the requester has typed so far."},
		},
		Audit: usecase.AuditDeclaration{Action: ArticleReadAction, TargetType: articleTarget, Severity: audit.SeverityInfo},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("collection_id")
			if err != nil {
				return nil, err
			}
			hits, err := h.Execute(ctx, actor, id, in.String("text"))
			if err != nil {
				return nil, err
			}
			return usecase.Output{"data": hits}, nil
		}),
	}, module.HelpArticles)
}

// article reads a page a service's portal shares - published itself or under a space - inside a
// transaction, with the publication its openings and ratings count on: trashed, unpublished or
// restricted since, it is not found.
func (s Space) article(ctx context.Context, pageID, collectionID shared.ID) (domain.Page, shared.ID, error) {
	source, err := s.Articles.Source(ctx, pageID, collectionID)
	if err != nil {
		return domain.Page{}, "", err
	}
	if source.IsZero() {
		return domain.Page{}, "", shared.ErrNotFound.WithDetail("pages.article_not_found")
	}
	page, err := s.find(ctx, pageID, false)
	if errors.Is(err, shared.ErrNotFound) {
		return domain.Page{}, "", shared.ErrNotFound.WithDetail("pages.article_not_found")
	}
	if err != nil {
		return domain.Page{}, "", err
	}
	readers, err := s.Pages.Readers(ctx, []shared.ID{page.ID})
	if err != nil {
		return domain.Page{}, "", err
	}
	if readers[page.ID].Restricted || page.IsArchived() || (page.ID != source && page.Template) {
		return domain.Page{}, "", shared.ErrNotFound.WithDetail("pages.article_not_found")
	}
	return page, source, nil
}

// ReadArticle opens an article in a service's portal and counts the opening.
type ReadArticle struct{ Space Space }

// ArticleRead is an article as a requester reads it: the published page, or the variant of it
// written in their language.
type ArticleRead struct {
	// Source is the published page: the article's openings and ratings are its own.
	Source shared.ID
	// Page is the page read, Source's own or a variant's.
	Page domain.Page
	// Language is the variant's tag, else the page's own content language.
	Language string
}

// Execute reads the article.
func (h ReadArticle) Execute(ctx context.Context, actor appshared.ActorContext, collectionID, pageID shared.ID) (ArticleRead, error) {
	if err := actor.RequireScope(pagesRead); err != nil {
		return ArticleRead{}, err
	}
	if _, err := h.Space.service(ctx, actor, collectionID, service.PermissionRequest, ArticleReadAction); err != nil {
		return ArticleRead{}, err
	}
	if h.Space.Articles == nil {
		return ArticleRead{}, shared.ErrNotFound.WithDetail("pages.article_not_found")
	}
	var read ArticleRead
	err := h.Space.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		page, source, err := h.Space.article(ctx, pageID, collectionID)
		if err != nil {
			return err
		}
		if read, err = h.Space.inLanguageOf(ctx, actor, page); err != nil {
			return err
		}
		if err := h.Space.Articles.CountView(ctx, source, collectionID); err != nil {
			return err
		}
		return h.Space.record(ctx, actor, ArticleReadAction, articleTarget, page.ID, nil, h.Space.Clock.Now())
	})
	return read, err
}

// Descriptor is the catalogue entry.
func (h ReadArticle) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: ReadArticleName, Permission: service.PermissionRequest,
		Summary: "Opens an article of a service's portal - the page alone, with its Markdown body, " +
			"as it stands now, in the requester's language where a variant of it is written in it " +
			"and its hub uses Translations " +
			"- and counts the opening. Unpublished, trashed, archived or restricted since, it is not found.",
		SideEffects: "Counts one opening, with an audit entry.",
		TokenScope:  pagesRead,
		Input: []usecase.Field{
			{Name: "collection_id", Kind: usecase.KindID, Required: true, Description: "The service."},
			{Name: "page_id", Kind: usecase.KindID, Required: true, Description: "The article's page."},
		},
		Audit:    usecase.AuditDeclaration{Action: ArticleReadAction, TargetType: articleTarget, Severity: audit.SeverityInfo, Required: true},
		Activity: usecase.ActivityDeclaration{Exempt: "an opening is counted, not recorded; a page is not an entry."},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			ids, err := twoIDs(in, "collection_id", "page_id")
			if err != nil {
				return nil, err
			}
			read, err := h.Execute(ctx, actor, ids[0], ids[1])
			if err != nil {
				return nil, err
			}
			var variant any
			if read.Page.ID != read.Source {
				variant = read.Page.ID.String()
			}
			return usecase.Output{
				"page_id": read.Source.String(), "collection_id": ids[0].String(), "variant_page_id": variant,
				"title": read.Page.Title, "icon": read.Page.Icon, "body": read.Page.Body,
				"content_language": nilIfEmpty(read.Language), "updated_at": read.Page.UpdatedAt,
			}, nil
		}),
	}, module.HelpArticles)
}

// RateArticle keeps a requester's "was this helpful?" of an article, replacing what they said
// before.
type RateArticle struct{ Space Space }

// Execute rates.
func (h RateArticle) Execute(ctx context.Context, actor appshared.ActorContext, collectionID, pageID shared.ID, helpful bool) error {
	if err := actor.RequireScope(pagesRead); err != nil {
		return err
	}
	if _, err := h.Space.service(ctx, actor, collectionID, service.PermissionRequest, ArticleRatedAction); err != nil {
		return err
	}
	if h.Space.Articles == nil {
		return shared.ErrNotFound.WithDetail("pages.article_not_found")
	}
	now := h.Space.Clock.Now()
	return h.Space.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		page, source, err := h.Space.article(ctx, pageID, collectionID)
		if err != nil {
			return err
		}
		if err := h.Space.Articles.Rate(ctx, source, collectionID, actor.AccountID, helpful, now); err != nil {
			return err
		}
		// The trail names the rating, never the answer: nobody learns who said what (UC-DOC-13/3).
		return h.Space.record(ctx, actor, ArticleRatedAction, articleTarget, page.ID, nil, now)
	})
}

// Descriptor is the catalogue entry.
func (h RateArticle) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: RateArticleName, Permission: service.PermissionRequest,
		Summary: "Keeps whether an article of a service's portal helped the requester, one answer " +
			"per person - a second replaces the first. Its publisher sees the counts, never who said what.",
		SideEffects: "Writes or replaces the rating, with an audit entry that does not say what was answered.",
		TokenScope:  pagesRead,
		Input: []usecase.Field{
			{Name: "collection_id", Kind: usecase.KindID, Required: true, Description: "The service."},
			{Name: "page_id", Kind: usecase.KindID, Required: true, Description: "The article's page."},
			{Name: "helpful", Kind: usecase.KindBool, Required: true, Description: "Whether it helped."},
		},
		Audit:    usecase.AuditDeclaration{Action: ArticleRatedAction, TargetType: articleTarget, Severity: audit.SeverityInfo, Required: true},
		Activity: usecase.ActivityDeclaration{Exempt: "a rating is counted on the article; a page is not an entry."},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			ids, err := twoIDs(in, "collection_id", "page_id")
			if err != nil {
				return nil, err
			}
			helpful := in.Bool("helpful")
			if err := h.Execute(ctx, actor, ids[0], ids[1], helpful); err != nil {
				return nil, err
			}
			return usecase.Output{"page_id": ids[1].String(), "collection_id": ids[0].String(), "helpful": helpful}, nil
		}),
	}, module.HelpArticles)
}

// ListPortalKnowledge answers what a service's portal shares of the knowledge base: each article
// and each space with the pages under it a requester reads (PO-4).
type ListPortalKnowledge struct{ Space Space }

// Execute answers the shared knowledge.
func (h ListPortalKnowledge) Execute(ctx context.Context, actor appshared.ActorContext, collectionID shared.ID) ([]repository.SharedKnowledge, error) {
	if err := actor.RequireScope(pagesRead); err != nil {
		return nil, err
	}
	if _, err := h.Space.service(ctx, actor, collectionID, service.PermissionRequest, ArticleReadAction); err != nil {
		return nil, err
	}
	out := []repository.SharedKnowledge{}
	if h.Space.Articles == nil {
		return out, nil
	}
	err := h.Space.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		out, err = h.Space.Articles.Shared(ctx, collectionID)
		return err
	})
	return out, err
}

// Descriptor is the catalogue entry.
func (h ListPortalKnowledge) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: ListPortalKnowledgeName, Permission: service.PermissionRequest,
		Summary: "Answers what a service's portal shares of the knowledge base: every article and " +
			"every space, each space with the live pages under it a requester reads - none behind " +
			"a restriction or under one, no language variant, at most 500 per space.",
		SideEffects: "None. Reads only.",
		TokenScope:  pagesRead, ReadOnly: true,
		Input: []usecase.Field{
			{Name: "collection_id", Kind: usecase.KindID, Required: true, Description: "The service."},
		},
		Audit: usecase.AuditDeclaration{Action: ArticleReadAction, TargetType: articleTarget, Severity: audit.SeverityInfo},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("collection_id")
			if err != nil {
				return nil, err
			}
			spaces, err := h.Execute(ctx, actor, id)
			if err != nil {
				return nil, err
			}
			data := make([]usecase.Output, 0, len(spaces))
			for _, each := range spaces {
				pages := make([]usecase.Output, 0, len(each.Pages))
				for _, page := range each.Pages {
					pages = append(pages, usecase.Output{
						"page_id": page.PageID.String(), "parent_id": page.ParentID.String(), "title": page.Title, "icon": page.Icon,
					})
				}
				data = append(data, usecase.Output{
					"page_id": each.PageID.String(), "title": each.Title, "icon": each.Icon,
					"with_subpages": each.WithSubpages, "pages": pages,
				})
			}
			return usecase.Output{"data": data}, nil
		}),
	}, module.HelpArticles)
}
