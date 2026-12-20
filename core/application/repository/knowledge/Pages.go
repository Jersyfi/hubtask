// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package knowledge is the storage port of the Knowledge context's pages (M3). Every method runs
// inside the caller's transaction, under the tenant it names (rule 3); another workspace's page is
// not found.
package knowledge

import (
	"context"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/integration"
	"github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
)

// Ancestor is a page above another, as a breadcrumb names it.
type Ancestor struct {
	ID    shared.ID
	Title string
}

// Hit is a page a search found, with the passage that matched.
type Hit struct {
	ID        shared.ID
	HubID     shared.ID
	ParentID  shared.ID
	Title     string
	Icon      string
	Excerpt   string
	Rank      float64
	UpdatedAt time.Time
	// VerifiedUntil is when the page's verification lapses; nil for a page never verified.
	VerifiedUntil *time.Time
	CreatedAt     time.Time
	CreatedBy     shared.ID
}

// Summary is a page as a reference shows it.
type Summary struct {
	ID            shared.ID
	HubID         shared.ID
	Title         string
	Icon          string
	Archived      bool
	VerifiedUntil *time.Time
	// Readers is who of the hub's readers may read the page; every door showing a summary asks it.
	Readers knowledge.Readers
}

// Backlink is a text that points at an object: a page (HubID set) or an entry's notes or one of
// its comments (EntryID set, SourceKind ENTRY or COMMENT).
type Backlink struct {
	SourceKind string
	SourceID   shared.ID
	HubID      shared.ID
	EntryID    shared.ID
	Strength   string
}

// VersionRow is a version as a history lists it: without its body.
type VersionRow struct {
	Seq       int
	Title     string
	AuthorID  shared.ID
	Name      string
	Restored  int
	Size      int
	CreatedAt time.Time
}

// PageSearcher is the search port for pages (F-9), as TextSearcher is for entries: its own port so
// an external index can answer a search without becoming the store of pages. It answers candidates
// in the spaces it is handed - which spaces the reader may read stays with the use case (rule 2) -
// and for the one workspace the transaction is bound to.
type PageSearcher interface {
	// Search answers the pages of the spaces named that a query finds, best first.
	Search(ctx context.Context, query PageQuery) ([]Hit, error)
}

// PageQuery is what a page search asks: a text, narrowed to a label, the person who wrote a page
// first and a window of its last change. An empty text with a label or an author answers the
// pages they name, newest first, without a passage.
type PageQuery struct {
	Text   string
	HubIDs []shared.ID
	// Label is in its written form (knowledge.Label); empty does not narrow.
	Label    string
	AuthorID shared.ID
	// UpdatedFrom is inclusive, UpdatedTo exclusive; nil does not narrow.
	UpdatedFrom *time.Time
	UpdatedTo   *time.Time
	Limit       int
	// At is the moment a verification is judged at (E-8).
	At time.Time
	// Verified keeps the pages verified at At, or with false those that are not; nil does not
	// narrow.
	Verified *bool
	// Owner is the page.owner key, `@me` already the reader; nil does not narrow.
	Owner *view.KindCondition
}

// PageLabel is one label one page carries.
type PageLabel struct {
	PageID shared.ID
	Label  string
}

// Pages stores pages, their versions and their comments.
type Pages interface {
	Insert(ctx context.Context, page knowledge.Page) error
	// Find answers a page, trashed ones included.
	Find(ctx context.Context, id shared.ID) (knowledge.Page, error)
	// FindForUpdate answers a page and locks its row for the transaction.
	FindForUpdate(ctx context.Context, id shared.ID) (knowledge.Page, error)
	// Update writes the page if it still stands at the version expected; ErrVersionConflict if not.
	Update(ctx context.Context, page knowledge.Page, expected int) error
	// List answers a space's tree without bodies, at most limit; flat leaves out its templates and
	// language variants, the Wiki's (specification "levels", application §3.3).
	List(ctx context.Context, hubID shared.ID, includeArchived, templatesOnly, flat bool, limit int) ([]knowledge.Page, error)
	// Trashed answers a space's trashed pages, newest first.
	Trashed(ctx context.Context, hubID shared.ID, limit int) ([]knowledge.Page, error)
	// Count answers how many pages a space holds, trashed ones included.
	Count(ctx context.Context, hubID shared.ID) (int, error)
	// Ancestors answers the pages above one, nearest first.
	Ancestors(ctx context.Context, id shared.ID) ([]Ancestor, error)
	// Subtree answers a page and the pages under it, the page first, bodies included.
	Subtree(ctx context.Context, id shared.ID, includeTrashed bool, limit int) ([]knowledge.Page, error)
	// LastOrderKey answers the last order key under a parent (empty for the top), or "" for none.
	LastOrderKey(ctx context.Context, hubID, parentID shared.ID) (string, error)
	// Trash marks a page and the pages under it trashed at a moment; Restore brings back those
	// trashed at that moment. Each answers how many pages it touched.
	Trash(ctx context.Context, id, by shared.ID, kind shared.ActorKind, at time.Time) (int, error)
	Restore(ctx context.Context, id, by shared.ID, trashedAt, at time.Time) (int, error)
	// MoveToHub writes another hub on a page and every page under it, trashed ones included, and
	// on the template marks among them, and makes a daily note among them an ordinary note; it
	// answers how many pages it touched.
	MoveToHub(ctx context.Context, id, hubID, by shared.ID, at time.Time) (int, error)
	PageSearcher
	// Labels answers the labels of each page among the identifiers, alphabetical.
	Labels(ctx context.Context, ids []shared.ID) (map[shared.ID][]string, error)
	// SetLabels replaces a page's labels with the ones given, in their written form.
	SetLabels(ctx context.Context, pageID shared.ID, labels []string) error
	// SpaceLabels answers the labels of a space's live pages, by page, at most limit.
	SpaceLabels(ctx context.Context, hubID shared.ID, limit int) ([]PageLabel, error)
	// Summaries answers the pages among the identifiers that are not trashed.
	Summaries(ctx context.Context, ids []shared.ID) ([]Summary, error)
	// Backlinks answers the texts pointing at an object, at most limit.
	Backlinks(ctx context.Context, targetKind string, targetID shared.ID, limit int) ([]Backlink, error)

	// LastVersion answers a page's newest version; found false when it has none.
	LastVersion(ctx context.Context, pageID shared.ID) (knowledge.Version, bool, error)
	InsertVersion(ctx context.Context, version knowledge.Version) error
	// FoldVersion rewrites a version's state in place: a write of the same editing session.
	FoldVersion(ctx context.Context, version knowledge.Version) error
	NameVersion(ctx context.Context, pageID shared.ID, seq int, name string) error
	Versions(ctx context.Context, pageID shared.ID, before, limit int) ([]VersionRow, error)
	Version(ctx context.Context, pageID shared.ID, seq int) (knowledge.Version, error)

	InsertComment(ctx context.Context, comment knowledge.Comment) error
	FindComment(ctx context.Context, id shared.ID) (knowledge.Comment, error)
	Comments(ctx context.Context, pageID shared.ID, limit int) ([]knowledge.Comment, error)
	UpdateComment(ctx context.Context, comment knowledge.Comment, expected int) error

	// Readers answers, for each page among the identifiers, who of its hub's readers may read it:
	// the restrictions on its way up, combined. A page that is not there answers unrestricted.
	Readers(ctx context.Context, ids []shared.ID) (map[shared.ID]knowledge.Readers, error)
	// RestrictedTo answers the people a page's own restriction names.
	RestrictedTo(ctx context.Context, pageID shared.ID) ([]shared.ID, error)
	// Restrict writes a page's own restriction - the people, or nil to lift it - if the page still
	// stands at the version expected; ErrVersionConflict if not.
	Restrict(ctx context.Context, page knowledge.Page, accounts []shared.ID, expected int) error

	// InsertShare writes a share, false when the person already had it; DeleteShare takes one
	// away, false when there was none.
	InsertShare(ctx context.Context, share knowledge.Share) (bool, error)
	DeleteShare(ctx context.Context, pageID, accountID shared.ID) (bool, error)
	// Shares answers the people a page is shared with, at most limit.
	Shares(ctx context.Context, pageID shared.ID, limit int) ([]knowledge.Share, error)
	// SharedWith answers whether a page is shared with a person.
	SharedWith(ctx context.Context, pageID, accountID shared.ID) (bool, error)
	// PagesSharedWith answers the living pages shared with a person, newest share first.
	PagesSharedWith(ctx context.Context, accountID shared.ID, limit int) ([]Summary, error)

	// PersonalSpace answers the hub that is a person's own notes, found false when there is none
	// or it has gone to the trash.
	PersonalSpace(ctx context.Context, accountID shared.ID) (shared.ID, bool, error)
	// ClaimPersonalSpace names a hub a person's own notes and answers the one that is: the first
	// claim wins while its hub stands.
	ClaimPersonalSpace(ctx context.Context, accountID, hubID shared.ID, at time.Time) (shared.ID, error)
	// DailyNote answers the living daily note of a space for a day, found false when there is none.
	DailyNote(ctx context.Context, hubID shared.ID, day time.Time) (shared.ID, bool, error)

	// AttachMedia makes a media object one of a page's pictures and files (UC-DOC-14); holding it
	// twice is once. CountMedia answers how many a page holds, leaving out the file its image cover
	// names, which never counts against the page's limit.
	AttachMedia(ctx context.Context, pageID, mediaID shared.ID) error
	CountMedia(ctx context.Context, pageID shared.ID) (int, error)
}

// Drafts keeps what waits to be published in a space with drafts (UC-DOC-15): one per page.
type Drafts interface {
	Find(ctx context.Context, pageID shared.ID) (knowledge.Draft, bool, error)
	// Put writes the page's draft, replacing the one it had.
	Put(ctx context.Context, draft knowledge.Draft) error
	Delete(ctx context.Context, pageID shared.ID) (bool, error)
	// Pending counts the drafts of published pages in a hub's space, a trashed page's not.
	Pending(ctx context.Context, hubID shared.ID) (int, error)
}

// PublicLinks stores a page's public link (UC-DOC-08). It is the only place that knows how a
// token becomes its hash, for the calendar feed's reason: the pepper is a secret of the adapter
// (security.md §8), so the port takes the presented token whole.
type PublicLinks interface {
	// Put writes the page's link under a new token, replacing the one it had.
	Put(ctx context.Context, link knowledge.PublicLink, token integration.PageLinkToken) error
	// Find answers the page's link; found false when it has none.
	Find(ctx context.Context, pageID shared.ID) (knowledge.PublicLink, bool, error)
	// FindByToken answers the link a token names inside the caller's transaction, or not found.
	FindByToken(ctx context.Context, token integration.PageLinkToken) (knowledge.PublicLink, error)
	// Delete takes the page's link away and says whether it had one.
	Delete(ctx context.Context, pageID shared.ID) (bool, error)
}

// SharedKnowledge is one publication of a portal: a single article, or a space with its pages.
type SharedKnowledge struct {
	PageID       shared.ID
	Title        string
	Icon         string
	WithSubpages bool
	Pages        []SharedPage
}

// SharedPage is one page under a shared space.
type SharedPage struct {
	PageID   shared.ID
	ParentID shared.ID
	Title    string
	Icon     string
}

// ArticleHit is one article a portal's question finds.
type ArticleHit struct {
	PageID  shared.ID
	Title   string
	Icon    string
	Excerpt string
	// ContentLanguage is the language the article is offered in: a variant's tag, else the page's
	// own content language.
	ContentLanguage string
	UpdatedAt       time.Time
}

// Articles stores the pages published to a service's portal and what requesters said of them
// (UC-DOC-13).
type Articles interface {
	// Publish publishes the page to the collection; false when it already was.
	Publish(ctx context.Context, article knowledge.Article) (bool, error)
	// Unpublish takes it back; false when it was not published there.
	Unpublish(ctx context.Context, pageID, collectionID shared.ID) (bool, error)
	// Of answers where a page is published, with its openings and ratings.
	Of(ctx context.Context, pageID shared.ID) ([]knowledge.Article, error)
	// Source answers the publication the page is read through in the collection: the page itself
	// where it is published, else the nearest page above it shared as a space; zero for none.
	Source(ctx context.Context, pageID, collectionID shared.ID) (shared.ID, error)
	// Shared answers what the collection's portal shares: each publication and, under a space, the
	// live pages a requester reads, parents first, none behind a restriction or under one.
	Shared(ctx context.Context, collectionID shared.ID) ([]SharedKnowledge, error)
	// Search answers the collection's live, unrestricted articles a text finds; empty text the most
	// read. Each is offered, and found, as the first of languages (lower case, preferred first) a
	// live, unrestricted variant of its page is written in, else as the page itself.
	Search(ctx context.Context, collectionID shared.ID, text string, languages []string, limit int) ([]ArticleHit, error)
	// CountView counts one opening in the portal.
	CountView(ctx context.Context, pageID, collectionID shared.ID) error
	// Rate keeps one person's "was this helpful?", replacing what they said before.
	Rate(ctx context.Context, pageID, collectionID, accountID shared.ID, helpful bool, at time.Time) error
}

// TemplateMarks reads the keys under which a template's pages are marked in their hub
// (configuration.md §6).
type TemplateMarks interface {
	// KeysTakenAt answers the keys of the marked pages among the identifiers that the hub marks
	// already, in key order: what a move of those pages to the hub would mark twice.
	KeysTakenAt(ctx context.Context, ids []shared.ID, hubID shared.ID) ([]string, error)
}

// LanguageVariants keeps which page is written in another language for which (UC-DOC-13 check 4).
type LanguageVariants interface {
	// SourceOf answers the page a page is a variant of and its tag; a zero ID for none.
	SourceOf(ctx context.Context, pageID shared.ID) (shared.ID, string, error)
	// VariantsOf answers a page's variants that are not trashed, by tag.
	VariantsOf(ctx context.Context, sourceID shared.ID) ([]knowledge.LanguageVariant, error)
	// LinksAcross counts the language links, trashed pages included, between a page among the
	// identifiers and one outside them: what a move of those pages alone would split.
	LinksAcross(ctx context.Context, ids []shared.ID) (int, error)
	// Link links the page to its source under the tag, replacing a link it had; a tag another
	// variant took meanwhile is refused as pages.variant_language_taken.
	Link(ctx context.Context, link knowledge.LanguageLink) error
	// Unlink makes the page one of its own again; false when it was no variant.
	Unlink(ctx context.Context, pageID shared.ID) (bool, error)
}
