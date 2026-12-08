// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/text"
)

// itemTypes is the closed set, in the order of the constants in CapabilityProfile.go.
var itemTypes = [...]ItemType{ItemTask, ItemWorkPackage, ItemActivity}

// ItemTypes returns every defined type. An adapter uses it to prove it handles all of them.
func ItemTypes() []ItemType { return itemTypes[:] }

// Valid reports whether the type is one of the defined ones.
//
// Deliberately a closed set even though the profiles are data: the profile decides what a type
// may *do*, the enum decides which types the schema knows. A profile row naming a type the column
// cannot store would fail at the insert, and this says so earlier.
func (t ItemType) Valid() bool {
	for _, known := range itemTypes {
		if known == t {
			return true
		}
	}
	return false
}

// MaxItemTitleLength counts code points rather than bytes, for the reason given at
// MaxContainerNameLength: a limit in bytes draws a line a user cannot see (I-W7).
const MaxItemTitleLength = 500

// MaxBulkOperations is how many single-entry operations one bulk may carry, the cap
// api-guidelines.md §5 states.
//
// Here rather than beside the use case that enforces it, for the reason MaxTemplateNodes is in
// Template.go: it is a shape of the product, and /meta/capabilities publishes it so that a client
// knows the number rather than discovering it from a refusal. A selection bar that let somebody
// pick six hundred entries and told them at the end is exactly what publishing it prevents, and
// core/application/service/meta may not import another service package to read it.
const MaxBulkOperations = 500

// PathSeparator separates the identifiers of a materialised path.
const PathSeparator = "/"

// Completion is the done/open state, together with who closed it and when (domain-model.md §3.4).
//
// One value rather than three fields, because the three are only ever meaningful together: a
// completed item without a timestamp, or a timestamp on an open one, are states nothing should be
// able to express. CompleteWorkItem is what moves it.
type Completion struct {
	IsCompleted bool
	CompletedAt *time.Time
	CompletedBy shared.ID
}

// WorkItem is the aggregate root: a task, a work package, or an activity (domain-model.md §3.4).
//
// One type for all three levels is the decision of ADR-0006. What a given item may do is not in
// this struct but in its CapabilityProfile, which is why a field being present here does not mean
// every item may carry it - the profile decides, and Require refuses what it does not allow.
//
// What is deliberately absent follows the reasoning that kept `policies` off Container: a field
// nothing writes is a promise nothing keeps.
//
// The labels and the members are absent too, and for a different reason: they are sets rather than
// fields. They live in their own tables with their own merge tags, because two devices adding two
// different labels at once is the case last writer wins over an array gets wrong (offline-sync.md
// §4.2) - so an item does not carry them, and AddLabel and AddMember are what move them. The
// assignee is here rather than beside them because it is not a set: exactly one person carries an
// entry, and two devices naming two different people is a genuine conflict with one answer.
type WorkItem struct {
	ID       shared.ID
	TenantID shared.ID
	// CollectionID is the collection the item belongs to, denormalised onto every level of the
	// subtree rather than resolved through the parent chain: it is what a board query filters on
	// and what row level security compares, and a join per row would be paid on every read
	// (domain-model.md §3.4).
	CollectionID shared.ID
	// Type is the entry's shape: what it carries (concept "levels" §4.1).
	Type ItemType
	// Level is the key of a level of the workspace's own the entry stands on; empty is the system
	// level of its shape (UC-WRK-47). A change of Type empties it.
	Level string
	// ParentID is the item above in its collection's tree, and empty for an entry standing alone
	// (I-W1).
	ParentID shared.ID
	// PartOf is its parent in another place (UC-WRK-48); never set beside ParentID.
	PartOf shared.ID
	// Path is the materialised path, `/<taskId>/<wpId>/…/`, including the item itself and closed
	// by a separator. Subtree queries are then a prefix comparison against an index rather than a
	// recursive walk, and the trailing separator is what stops one identifier's prefix from
	// matching another's (I-W2).
	Path string
	// Depth is the level below the collection, counting from 1. Derived from Path and stored, so
	// that a depth limit can be checked without parsing a string per row.
	Depth int
	Title string
	// Amount is how much of it - "2", "1 kg", "a bag" - and empty for none. Capability AMOUNT,
	// which no collection carries unless its fields name it (Capability.OptIn). Free text the
	// person typed, beside the title rather than in it (UC-WRK-25 check 2): nothing sums it or
	// parses a unit out of it, and it is that person's content (rule 10).
	//
	// A scalar, so it merges as last writer wins per field (offline-sync.md §4.2).
	Amount string
	// Notes is Markdown, unrendered on the server. Capability NOTES, so an activity has none.
	Notes      string
	Completion Completion
	// CompletionCount is how often the entry went from open to done - what a list ranks its
	// *Recently* by (UC-WRK-25 check 4). Beside Completion rather than in it, because a reopen
	// clears the completion and keeps this. The server's alone: the completing statement counts,
	// and no device writes it (offline-sync.md §4.2).
	CompletionCount int
	// StartAt is when the work begins, for the timeline view, and nil for an entry with no start
	// (domain-model.md §3.4). A plain instant with no zone beside it: nothing counts from it the
	// way a reminder counts from a due date, so there is no local time for the business logic to
	// care about - which is the distinction i18n-l10n.md §4 draws.
	//
	// A scalar, so it merges as last writer wins per field (offline-sync.md §4.2).
	StartAt *time.Time
	// Due is when the entry is due, nil for none. Capability DUE_DATE. One value with three
	// columns behind it, because the instant, the all-day flag and the zone are only ever
	// meaningful together - see DueDate.
	//
	// The three merge as scalars, each with its own change log entry: two devices moving the date
	// and the zone independently converge to both (offline-sync.md §4.2).
	Due *DueDate
	// BucketID is the column of the collection's board this item sits in, and empty for one that
	// sits in none. Capability BUCKET, which only a task carries: a board is the collection's, so
	// only the items directly in it have a place on it (domain-model.md §2).
	//
	// A scalar rather than a set, so it merges as last writer wins per field - two devices dragging
	// the same card to two columns is a genuine conflict with one answer, unlike two devices adding
	// two labels.
	BucketID shared.ID
	// OrderKey ranks the item among its siblings: a fractional index, so that two offline devices
	// can insert into the same list without either one's order being discarded (offline-sync.md §4.2).
	OrderKey string
	// AssigneeID is the one person the entry is on, and empty for one nobody is on. Capability
	// ASSIGNMENT, which every type carries - an activity carries this and no member list, which is
	// the one row of the matrix where the two set fields and this scalar part company
	// (domain-model.md §2).
	//
	// A scalar rather than a set, so it merges as last writer wins per field: two devices naming two
	// different people is a genuine conflict with one answer, unlike two devices adding two members.
	AssigneeID shared.ID
	// Cover is how the card presents itself, nil for none. Capability COVER, which by default
	// only a task carries (domain-model.md §2, §3.4).
	//
	// One value with two shapes rather than two fields, and it merges as one scalar: last writer
	// wins per field via the HLC - two devices choosing a colour and an image is a genuine
	// conflict with one answer (offline-sync.md §4.2).
	Cover *Cover
	// CustomFields is what this workspace added to its entries, keyed by the definition's key
	// (domain-model.md §6). A map rather than columns, because the keys are data: a tenant defines
	// them and a migration cannot.
	//
	// It merges per key rather than as one value: two devices setting two different keys converge
	// to both, and merging the whole document as one scalar is precisely the loss the per-field
	// rule exists to prevent (offline-sync.md §4.2). Nil and empty are the same thing - an entry
	// carrying nothing.
	CustomFields map[string]any
	// ContentLanguage is the BCP 47 tag of the language the title and the notes are written in,
	// and empty for an entry whose language nobody stated. What it decides is the text search
	// configuration the entry is indexed under, which is why it is a field of the entry and not of
	// the account that wrote it: a German note in an English workspace is German (i18n-l10n.md §5,
	// ADR-0034).
	//
	// A scalar, so it merges as last writer wins per field: two devices declaring two languages is
	// a genuine conflict with one answer (offline-sync.md §4.2).
	ContentLanguage string

	// CalendarUID is the UID a calendar client knows this entry by, and empty for an entry no
	// calendar client made. A todo made in Reminders or Thunderbird arrives as a PUT to an address
	// the client chose, and the client keys the todo by that UID from then on - so the tree answers
	// the entry at that address and renders that UID back, and the identifier the server minted
	// stays the server's. Not an identifier: the rule about client-minted ones (offline-sync.md §9)
	// is untouched, and every other channel addresses the entry by ID.
	//
	// Set exactly once, at creation, and never edited: a UID that moved would be a todo the
	// client cannot find again. Server-side rather than merged, like the provenance below - it
	// reaches a device inside the item's UPSERT, and a patch naming it is refused.
	CalendarUID string

	// OriginJumbleID is the jumble entry this item came from, and zero for an item that was not
	// converted out of one. Provenance, set exactly once at the conversion and never cleared: where
	// an item came from does not stop being true.
	OriginJumbleID shared.ID

	// RecurrenceRuleID is the series this entry belongs to, and empty for an entry that repeats
	// never. The link is on the entry rather than the rule holding a list, because a series has
	// exactly one template - and it is what tells a reader, without a second query, that this entry
	// has something to do with a series at all.
	//
	// It does not say *which end*: the materialisation writes it onto every occurrence as well as
	// onto the template, which is what RecurrenceSourceID is for.
	//
	// The server decides it: it is set by the writer that stores a rule and cleared by the one
	// that removes it, and a client that sent one would be claiming a series exists.
	RecurrenceRuleID shared.ID

	// RecurrenceSourceID is the entry this one was copied from as an occurrence, and empty on the
	// template and on everything that is not an occurrence at all. With RecurrenceRuleID it is what
	// tells the two ends of a series apart, and it is the only thing on an occurrence that names
	// the entry it repeats from - `GET /items/{id}/recurrence` resolves a rule by its source entry,
	// so an occurrence asking for its own series answers 404.
	//
	// Provenance, like OriginJumbleID: written once by the materialisation, beside the rule
	// identifier, and never cleared. Where an entry came from does not stop being true when the
	// entry it came from is deleted.
	RecurrenceSourceID shared.ID

	// Retention is what a retention rule has announced about this entry, and nil while none has
	// (data-retention.md §6). It is on the entry rather than fetched beside it because §6's whole
	// point is that the object itself says what is coming: "retention nobody can see will
	// eventually surprise somebody".
	Retention *RetentionState

	ArchivedAt *time.Time
	DeletedAt  *time.Time
	// DeletedBy is who put it in the trash, meaningful only while DeletedAt is set. Zero for
	// everything deleted before migration 0070, permanently.
	DeletedBy    DeletedBy
	TrashBatchID shared.ID
	CreatedBy    shared.ID
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Version      int
	// Number is the entry's place in its collection's count - the 42 of "EINKAUF-42" (ADR-0094).
	// Drawn by the store on insert and anew on a move to another collection; zero before it is read
	// back.
	Number int64
	// EntryType is the key of the entry's type, empty for its level's system type (UC-FLW-01). A
	// scalar, so it merges as last writer wins per field (offline-sync.md §4.2).
	EntryType string
	// Status is the key of the entry's status in the workflow its collection runs for its type,
	// empty where none runs (UC-FLW-02). In a workflow collection completion follows its category
	// (UC-FLW-03 check 4).
	Status string
}

// RetentionState is what an entry in a running retention period carries (data-retention.md §6).
//
// A value on the entry rather than a reference to the rule: a client showing "this goes on the
// fourteenth" should not have to fetch a rule to say so, and the rule may be changed or removed
// while the announcement it made still stands.
type RetentionState struct {
	// Action is what will happen.
	Action string
	// EffectiveAt is when. It is the entry's own date rather than the rule's, because the period
	// runs from the entry's anchor.
	EffectiveAt time.Time
	// PolicyID is the rule that announced it.
	PolicyID shared.ID
	// BlockedBy is why the act is not happening, and empty when nothing is stopping it
	// (data-retention.md §4, §6). An entry that is blocked has no EffectiveAt: it has no due
	// moment, which is what keeps the second phase off it.
	BlockedBy string
}

// RetentionBlocked reports an announcement something is holding back.
func (r RetentionState) RetentionBlocked() bool { return r.BlockedBy != "" }

// InRetention reports an entry a rule has announced something about.
func (i WorkItem) InRetention() bool { return i.Retention != nil }

// NewWorkItemInput is what an item is made of. Placement - the path and the depth - is computed by
// the hierarchy service rather than passed by a client, and arrives here already decided.
type NewWorkItemInput struct {
	ID           shared.ID
	TenantID     shared.ID
	CollectionID shared.ID
	Type         ItemType
	ParentID     shared.ID

	Title string
	Notes string
	// Amount is how much of it, empty for none. Checked against the profile like the notes; whether
	// the collection offers it is the use case's question, which knows the collection's structure.
	Amount string
	// BucketID is the column the item starts in. Checked against the profile like every other
	// optional field, so that a client cannot put a work package on a board.
	BucketID shared.ID

	// ContentLanguage is the language the title and the notes are written in. The use case
	// defaults it to the creator's locale, which is what i18n-l10n.md §5 says an unstated language
	// falls back to - so an empty value here is a deliberate "not stated" rather than a default
	// waiting to be applied.
	ContentLanguage string

	// StartAt is when the work begins, nil for no start. The due date is deliberately not beside
	// it: it arrives through the writer that owns the trio, in the same transaction, the way an
	// assignee does.
	StartAt *time.Time

	// CalendarUID is the UID a calendar client chose for the entry it is making, and empty for
	// every other creation. Bounded and checked here, because it becomes a path segment of the
	// tree: what a client may write into a UID is anything, and what an address can carry is not.
	CalendarUID string

	// Text brings the title and the notes to normal form C before they are bounded and stored
	// (i18n-l10n.md §5). Handed in like the profile is, because the domain may not import the
	// library that knows the form (rule 1, ADR-0056); without it, a title that is not ASCII is
	// refused rather than stored in whatever form it arrived (shared.NFC).
	Text text.Normalizer

	// Profile is the capability profile in force for this type, which is data rather than code
	// (ADR-0006) and therefore has to be handed in. It decides which of the optional fields above
	// this item may carry at all.
	Profile CapabilityProfile

	Path      string
	Depth     int
	OrderKey  string
	CreatedBy shared.ID
	Now       time.Time
}

// NewWorkItem builds an item and checks its invariants.
//
// The capability gate runs here rather than in the use case, so that every path into an item -
// this one today, an import or a template instantiation later - passes the same check. A use case
// that wrote its own version of it would be the second answer to a question that must have one.
func NewWorkItem(in NewWorkItemInput) (WorkItem, error) {
	if !in.Type.Valid() {
		return WorkItem{}, shared.ErrValidation.
			WithDetail("items.type_unknown").
			WithParams(map[string]string{"value": string(in.Type)}).
			WithFields(shared.FieldError{Path: "/type", Code: "items.type_unknown"})
	}
	if in.Profile.Type != in.Type {
		// The caller resolved the profile of a different type. Nothing a client sent could have
		// caused it, so it is a defect rather than input (security.md §9).
		return WorkItem{}, shared.ErrInternal.WithDetail("items.profile_mismatched")
	}

	title, err := itemTitle(in.Title, in.Text)
	if err != nil {
		return WorkItem{}, err
	}

	notes, err := shared.NFC(strings.TrimSpace(in.Notes), in.Text)
	if err != nil {
		return WorkItem{}, err
	}
	if notes != "" {
		if err := in.Profile.Require(CapabilityNotes, "/notes"); err != nil {
			return WorkItem{}, err
		}
	}

	if !in.BucketID.IsZero() {
		if err := in.Profile.Require(CapabilityBucket, "/bucket_id"); err != nil {
			return WorkItem{}, err
		}
	}

	amount, err := itemAmount(in.Amount, in.Text)
	if err != nil {
		return WorkItem{}, err
	}
	if amount != "" {
		if err := in.Profile.Require(CapabilityAmount, "/amount"); err != nil {
			return WorkItem{}, err
		}
	}

	language, err := contentLanguage(in.ContentLanguage)
	if err != nil {
		return WorkItem{}, err
	}

	if err := checkCalendarUID(in.CalendarUID); err != nil {
		return WorkItem{}, err
	}

	if err := checkPlacement(in.ID, in.ParentID, in.Path, in.Depth); err != nil {
		return WorkItem{}, err
	}

	if in.ID.IsZero() || in.TenantID.IsZero() || in.CollectionID.IsZero() ||
		in.CreatedBy.IsZero() || in.OrderKey == "" {
		return WorkItem{}, shared.ErrInternal.WithDetail("items.identity_incomplete")
	}

	var startAt *time.Time
	if in.StartAt != nil && !in.StartAt.IsZero() {
		instant := in.StartAt.UTC()
		startAt = &instant
	}

	return WorkItem{
		ID:           in.ID,
		TenantID:     in.TenantID,
		CollectionID: in.CollectionID,
		Type:         in.Type,
		ParentID:     in.ParentID,
		Path:         in.Path,
		Depth:        in.Depth,
		Title:        title,
		Amount:       amount,
		Notes:        notes,
		StartAt:      startAt,
		// An item starts open. There is no way to create a completed one, and that is deliberate:
		// completion is an event with a time and an actor, and inventing one at creation would put
		// a lie in the history (domain-model.md §3.4, I-W5).
		Completion:      Completion{},
		BucketID:        in.BucketID,
		OrderKey:        in.OrderKey,
		ContentLanguage: language,
		CalendarUID:     in.CalendarUID,
		CreatedBy:       in.CreatedBy,
		CreatedAt:       in.Now,
		UpdatedAt:       in.Now,
		Version:         1,
	}, nil
}

// MaxCalendarUIDLength bounds a calendar UID. RFC 5545 bounds a UID by nothing; an address has to
// fit in a URL a client stores, and the value is opaque, so the bound is a generous one.
const MaxCalendarUIDLength = 255

// checkCalendarUID holds a calendar UID to what a path segment can carry, or accepts the empty
// one - no calendar client made this entry.
//
// The alphabet is RFC 3986's pchar without percent-encoding: the unreserved characters, the
// sub-delimiters, `:` and `@`. A UID from any client this tree was walked with fits - a UUID in
// either case, `<random>@<host>` - and one that does not would be an address the tree escapes on
// the way out and reads back differently on the way in. Refused by name rather than escaped, so
// that the client hears why (calendar.uid_unaddressable in the tree's error condition).
func checkCalendarUID(uid string) error {
	if uid == "" || ValidCalendarUID(uid) {
		return nil
	}
	return shared.ErrValidation.
		WithDetail("items.calendar_uid_invalid").
		WithParams(map[string]string{"maximum": strconv.Itoa(MaxCalendarUIDLength)}).
		WithFields(shared.FieldError{Path: "/calendar_uid", Code: "items.calendar_uid_invalid"})
}

// ValidCalendarUID reports whether a string is one the tree could answer an entry at: one to
// MaxCalendarUIDLength bytes of the alphabet checkCalendarUID describes. Exported for the tree,
// which asks it of an address before spending a read on it.
func ValidCalendarUID(uid string) bool {
	if uid == "" || len(uid) > MaxCalendarUIDLength {
		return false
	}
	for i := 0; i < len(uid); i++ {
		if !calendarUIDByte(uid[i]) {
			return false
		}
	}
	return true
}

// calendarUIDByte is one byte of RFC 3986's pchar, percent-encoding excluded.
func calendarUIDByte(b byte) bool {
	switch {
	case b >= 'a' && b <= 'z', b >= 'A' && b <= 'Z', b >= '0' && b <= '9':
		return true
	}
	return strings.IndexByte("-._~!$&'()*+,;=:@", b) >= 0
}

// checkPlacement holds the parent, the path and the depth to one another (I-W2).
//
// All three are derived by the hierarchy service, which is also what refused the placements a
// client is not allowed to ask for - so an inconsistency reaching this point is a defect in the
// derivation rather than something a caller sent, and it is reported as one.
//
// It is checked all the same, because a path that does not end in the item's own identifier makes
// every subtree query below it wrong, and nothing downstream would notice: the row inserts, the
// response looks right, and the children simply fail to appear.
func checkPlacement(id, parentID shared.ID, path string, depth int) error {
	malformed := shared.ErrInternal.
		WithDetail("items.path_malformed").
		WithParams(map[string]string{"path": path})

	if !strings.HasPrefix(path, PathSeparator) || !strings.HasSuffix(path, PathSeparator) ||
		path == PathSeparator {
		return malformed
	}
	segments := strings.Split(strings.Trim(path, PathSeparator), PathSeparator)

	switch {
	case segments[len(segments)-1] != id.String():
		return malformed
	case depth != len(segments):
		return shared.ErrInternal.
			WithDetail("items.depth_inconsistent").
			WithParams(map[string]string{"path": path})

	// A root item sits directly under the collection, so its path is one segment long and it
	// names no parent item. Which types may be roots is the hierarchy service's decision; that
	// the two answers agree is this one's.
	case parentID.IsZero() && depth != 1:
		return shared.ErrInternal.WithDetail("items.parent_item_required")
	case !parentID.IsZero() && (depth < 2 || segments[len(segments)-2] != parentID.String()):
		return malformed
	}
	return nil
}

// ItemTitle is the rule every title of an entry is held to, for a path that writes one without
// building the entry anew - a copy's or a split's title.
func ItemTitle(raw string, form text.Normalizer) (string, error) { return itemTitle(raw, form) }

// ItemNotes is the form every entry's notes are kept in: normal form C, trimmed.
func ItemNotes(raw string, form text.Normalizer) (string, error) {
	return shared.NFC(strings.TrimSpace(raw), form)
}

// itemTitle normalises, trims and checks the title. One line, like a container's name and for
// the same reason: it survives every layer and then breaks the one that renders it - an export,
// a log line, a calendar summary. Anything with newlines in it belongs in the notes.
//
// Normal form C first (i18n-l10n.md §5): the length is counted, the search document is built
// and the client renders the one spelling a person sees, not the one a keyboard happened to
// produce.
func itemTitle(raw string, form text.Normalizer) (string, error) {
	title, err := shared.NFC(strings.TrimSpace(raw), form)
	if err != nil {
		return "", err
	}

	switch {
	case title == "":
		return "", shared.ErrValidation.
			WithDetail("items.title_empty").
			WithFields(shared.FieldError{Path: "/title", Code: "items.title_empty"})

	case utf8.RuneCountInString(title) > MaxItemTitleLength:
		return "", shared.ErrValidation.
			WithDetail("items.title_too_long").
			WithParams(map[string]string{"maximum": "500"}).
			WithFields(shared.FieldError{Path: "/title", Code: "items.title_too_long"})

	case hasControlCharacter(title):
		return "", shared.ErrValidation.
			WithDetail("items.title_malformed").
			WithFields(shared.FieldError{Path: "/title", Code: "items.title_malformed"})
	}
	return title, nil
}

// MaxItemAmountLength bounds an amount, in code points: "1 kg", "2 bags", "half a loaf" - a few
// words before the title, never a second title.
const MaxItemAmountLength = 40

// itemAmount trims an amount and brings it to normal form C. Empty after trimming is no amount: a
// person who clears the field means "none", and an amount of spaces is not one. Like a title it is
// a line: a control character is refused rather than stored where a list draws it.
func itemAmount(raw string, form text.Normalizer) (string, error) {
	amount, err := shared.NFC(strings.TrimSpace(raw), form)
	if err != nil {
		return "", err
	}
	if utf8.RuneCountInString(amount) > MaxItemAmountLength || hasControlCharacter(amount) {
		return "", shared.ErrValidation.
			WithDetail("items.amount_invalid").
			WithParams(map[string]string{"maximum": "40"}).
			WithFields(shared.FieldError{Path: "/amount", Code: "items.amount_invalid"})
	}
	return amount, nil
}

// contentLanguage checks the shape of the tag and answers it trimmed.
//
// Structural only, against shared.LanguageTag. Which languages this installation can *index* is
// what its PostgreSQL has (ADR-0034), and a tag it has no configuration for is indexed word by
// word rather than refused - so refusing one here would deny a workspace the right to say what
// language it writes in, in exchange for nothing.
func contentLanguage(raw string) (string, error) {
	tag, ok := shared.LanguageTag(raw)
	if !ok {
		return "", shared.ErrValidation.
			WithDetail("items.content_language_invalid").
			WithParams(map[string]string{"value": strings.TrimSpace(raw)}).
			WithFields(shared.FieldError{
				Path: "/content_language", Code: "items.content_language_invalid",
			})
	}
	return tag, nil
}

// IsArchived reports whether the item is archived: kept, and read-only (I-W4).
// PresenceKind is the live document kind an entry registers (realtime.Kind): awareness alone -
// who has it open, who is writing a reply - so two people do not answer the same request twice.
const PresenceKind = "entry"

func (i WorkItem) IsArchived() bool { return i.ArchivedAt != nil }

// IsTrashed reports whether the item is in the trash - a deletion waiting out its retention
// period, which is a different thing from being archived.
func (i WorkItem) IsTrashed() bool { return i.DeletedAt != nil }

// Field names, as the API spells them. They travel into the event's change set and into the change
// log, where a client matches them against the members it sent - so they are written once here
// rather than as a literal at each of the three places that has to agree.
const (
	FieldTitle      = "title"
	FieldAmount     = "amount"
	FieldNotes      = "notes"
	FieldBucketID   = "bucket_id"
	FieldAssigneeID = "assignee_id"
	FieldCover      = "cover"
	FieldStartAt    = "start_at"
	// The due trio. Three names rather than one, because each is its own change log entry: one
	// entry naming all three would give them a single clock, and the merge would then decide them
	// together (offline-sync.md §4.2).
	FieldDueAt       = "due_at"
	FieldDueDateOnly = "due_date_only"
	FieldDueTimeZone = "due_time_zone"
	// FieldCustomFields is the column. One *key* of it reaches a change log entry as
	// `custom_fields.<key>`, which is what makes the merge per key (CustomFieldPath).
	FieldCustomFields = "custom_fields"
	// FieldCompletion is the done/open state as one field - `completion` in the contract, the
	// object with is_completed, completed_at and completed_by - which merges as one
	// (offline-sync.md §4.2).
	FieldCompletion = "completion"
	// FieldCompletionCount is how often the entry was completed: answered with it, never written by
	// anything but the completing statement.
	FieldCompletionCount = "completion_count"
	FieldContentLanguage = "content_language"
	// FieldCalendarUID is the address a calendar client knows the entry by. Not something an
	// update may set - it is written once by the create - but a field the projections spell.
	FieldCalendarUID = "calendar_uid"
	// FieldLevel is the level the entry stands on: set by a create, changed online by a change of
	// level (contract.md §16), never merged from a device's value.
	FieldLevel = "level"
	// FieldPartOfID is the entry's parent in another place: written online only, never by a push.
	FieldPartOfID = "part_of_id"
	// FieldCollectionID is not something an update may set - an item changes collection by being
	// moved - but it is a field that moves, and the records of a move name it.
	FieldCollectionID = "collection_id"
	// FieldStatus is the entry's status in its workflow. Written by a step, a completion in a
	// workflow collection, or a publish - never merged from a device's value: a device asks for a
	// step, and the server decides it (UC-FLW-03 check 5).
	FieldStatus = "status"
)

// ItemAttributes is what an update may change.
//
// A nil pointer means "leave it alone", which is what an absent member of a JSON Merge Patch says.
// The distinction is the whole of the type's job: `notes: null` clears the notes and an omitted
// `notes` keeps them, and a struct of plain strings could not tell a caller that meant one from a
// caller that meant the other - it would clear the notes of every client that only wanted to
// rename something.
//
// Icon and colour are deliberately absent: a WorkItem has neither - domain-model.md §3.4 gives the
// item no such field and §3.3 puts both on Container. Adding them here would be a model change
// rather than an implementation of one.
type ItemAttributes struct {
	Title *string
	Notes *string
	// Amount sets how much of it, and a pointer to the empty string clears it.
	Amount *string
	// BucketID is the column the item moves to, and a pointer to the zero identifier takes it off
	// the board altogether - which is the same "empty is not set" the text fields keep.
	BucketID *shared.ID
	// ContentLanguage re-indexes the entry under another language, and a pointer to the empty
	// string clears the statement altogether.
	ContentLanguage *string
	// StartAt moves the start, and a pointer to the zero time clears it - the same "empty is not
	// set" the board keeps, because the zero time is not an instant anything can begin at.
	StartAt *time.Time
}

// IsEmpty reports whether the update asks for nothing at all.
func (a ItemAttributes) IsEmpty() bool {
	return a.Title == nil && a.Notes == nil && a.Amount == nil && a.BucketID == nil &&
		a.ContentLanguage == nil && a.StartAt == nil
}

// FieldChange is one field that moved, with the value on each side.
//
// Reported out of the domain rather than recomputed by each recipient. Three of them describe the
// same change - the event's change set, one change log entry per field for the offline merge, and
// the audit entry - and three derivations would be three chances to disagree about what changed.
type FieldChange struct {
	Field    string
	From, To string
}

// Updated applies an update and reports which fields moved.
//
// Nothing that did not move is in the result, and a request that changes nothing returns the item
// untouched with no changes at all. That is what makes a repeat harmless rather than merely
// accepted: the caller writes nothing, spends no version and announces nothing, which is the same
// contract Completed keeps for the same reason.
//
// The capability is asked before the lifecycle, exactly as EnsureCompletable does and for the same
// reason: "an activity has no notes" is true of the type whatever state one particular activity is
// in, and answering with the state first would send a client off to unarchive an item whose notes
// would still be refused afterwards.
//
// The normaliser is handed in for the reason NewWorkItem takes one: the title and the notes are
// stored in normal form C, and the domain cannot produce that form itself (i18n-l10n.md §5).
func (i WorkItem) Updated(
	attributes ItemAttributes, profile CapabilityProfile, form text.Normalizer, at time.Time,
) (WorkItem, []FieldChange, error) {
	// Only a non-empty value needs the capability, which is the rule NewWorkItem already applies at
	// creation. An activity has no notes to begin with, so clearing them asks for the state it is
	// already in; refusing that would be a second answer to a question that has one.
	if attributes.Notes != nil && strings.TrimSpace(*attributes.Notes) != "" {
		if err := profile.Require(CapabilityNotes, "/notes"); err != nil {
			return WorkItem{}, nil, err
		}
	}
	// The same rule for the board: only a non-empty value needs the capability, because taking an
	// item off a board it was never on asks for the state it is already in.
	if attributes.BucketID != nil && !attributes.BucketID.IsZero() {
		if err := profile.Require(CapabilityBucket, "/bucket_id"); err != nil {
			return WorkItem{}, nil, err
		}
	}
	// The amount's rule before the lifecycle, like the other capabilities: only a value needs it,
	// and clearing an amount the entry never had asks for the state it is already in.
	var amount string
	if attributes.Amount != nil {
		var err error
		if amount, err = itemAmount(*attributes.Amount, form); err != nil {
			return WorkItem{}, nil, err
		}
		if amount != "" {
			if err := profile.Require(CapabilityAmount, "/amount"); err != nil {
				return WorkItem{}, nil, err
			}
		}
	}
	if err := i.EnsureEditable(); err != nil {
		return WorkItem{}, nil, err
	}

	var changes []FieldChange

	if attributes.Title != nil {
		title, err := itemTitle(*attributes.Title, form)
		if err != nil {
			return WorkItem{}, nil, err
		}
		if title != i.Title {
			changes = append(changes, FieldChange{Field: FieldTitle, From: i.Title, To: title})
			i.Title = title
		}
	}

	if attributes.Amount != nil && amount != i.Amount {
		changes = append(changes, FieldChange{Field: FieldAmount, From: i.Amount, To: amount})
		i.Amount = amount
	}

	if attributes.Notes != nil {
		notes, err := shared.NFC(strings.TrimSpace(*attributes.Notes), form)
		if err != nil {
			return WorkItem{}, nil, err
		}
		if notes != i.Notes {
			changes = append(changes, FieldChange{Field: FieldNotes, From: i.Notes, To: notes})
			i.Notes = notes
		}
	}

	if attributes.ContentLanguage != nil {
		language, err := contentLanguage(*attributes.ContentLanguage)
		if err != nil {
			return WorkItem{}, nil, err
		}
		if language != i.ContentLanguage {
			changes = append(changes, FieldChange{
				Field: FieldContentLanguage, From: i.ContentLanguage, To: language,
			})
			i.ContentLanguage = language
		}
	}

	if attributes.BucketID != nil && *attributes.BucketID != i.BucketID {
		changes = append(changes, FieldChange{
			Field: FieldBucketID, From: i.BucketID.String(), To: attributes.BucketID.String(),
		})
		i.BucketID = *attributes.BucketID
	}

	if attributes.StartAt != nil {
		var target *time.Time
		if !attributes.StartAt.IsZero() {
			instant := attributes.StartAt.UTC()
			target = &instant
		}
		if !equalInstant(i.StartAt, target) {
			changes = append(changes, FieldChange{
				Field: FieldStartAt, From: instantValue(i.StartAt), To: instantValue(target),
			})
			i.StartAt = target
		}
	}

	if len(changes) == 0 {
		return i, nil, nil
	}
	i.UpdatedAt = at
	return i, changes, nil
}

// EnsureEditable refuses an item whose state makes it read-only (I-W4).
//
// A conflict rather than a validation failure: the request is well formed and the state is what
// makes it impossible, which is the distinction that tells a client whether restoring the item
// first would help (api-guidelines.md §6).
func (i WorkItem) EnsureEditable() error {
	if i.IsTrashed() {
		return shared.ErrConflict.
			WithDetail("items.trashed").
			WithParams(map[string]string{"item_id": i.ID.String()})
	}
	if i.IsArchived() {
		return shared.ErrConflict.
			WithDetail("items.archived").
			WithParams(map[string]string{"item_id": i.ID.String()})
	}
	return nil
}

// EnsureCompletable refuses what cannot have its completion changed at all.
//
// Two reasons, and they are different kinds of answer. A type whose profile does not carry COMPLETION
// cannot be completed by anybody - that is the capability matrix, and it comes back as
// ErrCapabilityNotSupported naming the type and the capability (ADR-0006). A trashed or archived item
// cannot be *edited*, which is invariant I-W4 and a conflict: the request is well formed and the state
// is what makes it impossible, which is the distinction that tells a client whether restoring the item
// first would help (api-guidelines.md §6).
//
// The capability is checked before the lifecycle deliberately. "An activity has no completion" is true
// of the type whatever state one particular activity is in, and reporting the state first would send a
// client off to restore an item that still could not be completed afterwards.
func (i WorkItem) EnsureCompletable(profile CapabilityProfile) error {
	if err := profile.Require(CapabilityCompletion, "/completion"); err != nil {
		return err
	}
	return i.EnsureEditable()
}

// Completed returns the item marked done, by whom and when.
//
// Idempotent: an item that is already done comes back untouched, keeping the original timestamp and the
// original person. That is not politeness towards a client retrying - it is what invariant I-W5 asks of
// the roll-up, which may reach the same parent twice from two children, and it is what keeps
// `completed_by` the truth about who finished the work rather than about who last pressed the button.
//
// The caller decides what to do with an unchanged item: nothing is written, no version is spent and no
// event is announced, which is what makes a repeat harmless rather than merely accepted.
func (i WorkItem) Completed(by shared.ID, at time.Time) WorkItem {
	if i.Completion.IsCompleted {
		return i
	}

	completedAt := at.UTC()
	i.Completion = Completion{IsCompleted: true, CompletedAt: &completedAt, CompletedBy: by}
	i.CompletionCount++
	i.UpdatedAt = at
	return i
}

// Reopened returns the item marked open again, and clears who completed it and when.
//
// Cleared rather than kept: the two fields answer "when was this finished, and by whom", and an
// open item has no answer. Keeping the old values would make `completed_at` a record of the last
// time it happened to be closed, which is what the activity history is for.
//
// Idempotent for the reason Completed is: reopening propagates upwards, and an item already open comes
// back untouched so that nothing is written.
func (i WorkItem) Reopened(at time.Time) WorkItem {
	if !i.Completion.IsCompleted {
		return i
	}

	i.Completion = Completion{}
	i.UpdatedAt = at
	return i
}

// EnsureAssignable refuses what cannot have its assignee changed at all.
//
// The same two answers EnsureCompletable gives, in the same order and for the same reason. A type
// whose profile does not carry ASSIGNMENT has no assignee for anybody to set, which is the
// capability matrix and comes back naming the type and the capability; a trashed or archived entry
// cannot be edited, which is I-W4 and a conflict. Asking the capability first is what stops a
// client being sent off to unarchive an entry whose assignee would still be refused afterwards.
func (i WorkItem) EnsureAssignable(profile CapabilityProfile) error {
	if err := profile.Require(CapabilityAssignment, "/account_id"); err != nil {
		return err
	}
	return i.EnsureEditable()
}

// Assigned returns the item with the account on it.
//
// Idempotent, for the reason Completed is: an entry already on that person comes back untouched, so
// that nothing is written, no version is spent and nothing is announced. Which is what makes a
// repeat harmless rather than merely accepted - and it is the whole of what makes assigning the
// same person twice from two devices converge.
//
// Whether that account may be assigned at all is not decided here. It is a question about a
// membership somewhere above the entry, and the domain holds no memberships; the use case asks it
// before it gets this far (ADR-0005).
func (i WorkItem) Assigned(accountID shared.ID, at time.Time) WorkItem {
	if i.AssigneeID == accountID {
		return i
	}

	i.AssigneeID = accountID
	i.UpdatedAt = at
	return i
}

// Unassigned returns the item with nobody on it. Idempotent for the reason Assigned is.
func (i WorkItem) Unassigned(at time.Time) WorkItem {
	if i.AssigneeID.IsZero() {
		return i
	}

	i.AssigneeID = ""
	i.UpdatedAt = at
	return i
}

// EnsureCoverable refuses what cannot carry a cover at all: a type whose profile does not carry
// COVER, and a trashed or archived entry - the capability first, for the reason EnsureAssignable
// asks it first.
func (i WorkItem) EnsureCoverable(profile CapabilityProfile) error {
	if err := profile.Require(CapabilityCover, "/cover"); err != nil {
		return err
	}
	return i.EnsureEditable()
}

// EnsureAttachable refuses what cannot carry attachments: a type whose profile does not carry
// ATTACHMENTS - an activity - and a trashed or archived entry.
func (i WorkItem) EnsureAttachable(profile CapabilityProfile) error {
	if err := profile.Require(CapabilityAttachments, "/media_id"); err != nil {
		return err
	}
	return i.EnsureEditable()
}

// EnsureCustomisable refuses what cannot hold a custom field at all: a type whose profile does not
// carry CUSTOM_FIELDS - an activity - and a trashed or archived entry. The capability first, for
// the reason EnsureAssignable asks it first.
func (i WorkItem) EnsureCustomisable(profile CapabilityProfile) error {
	if err := profile.Require(CapabilityCustomFields, "/value"); err != nil {
		return err
	}
	return i.EnsureEditable()
}

// Covered returns the item wearing the cover. Idempotent for the reason Assigned is: the same
// cover again comes back untouched, so nothing is written, no version is spent and nothing is
// announced.
func (i WorkItem) Covered(cover Cover, at time.Time) WorkItem {
	if i.Cover != nil && i.Cover.Equal(cover) {
		return i
	}

	i.Cover = &cover
	i.UpdatedAt = at
	return i
}

// Uncovered returns the item with no cover. Idempotent for the same reason.
func (i WorkItem) Uncovered(at time.Time) WorkItem {
	if i.Cover == nil {
		return i
	}

	i.Cover = nil
	i.UpdatedAt = at
	return i
}

// CustomFieldPath is how one key is named outside the entry: in a change log entry, in an audit
// entry and in a query filter. One spelling, so that a device merging a change and a client
// writing a filter are talking about the same thing (api-guidelines.md §3, offline-sync.md §4.2).
func CustomFieldPath(key string) string { return FieldCustomFields + "." + key }

// WithCustomField returns the item with one custom field written, and reports whether anything
// moved. A nil value clears the key.
//
// One key at a time, which is the merge rule made unavoidable: a caller that could write the whole
// document would be writing keys it never read, and the later of two devices would erase the
// other's. Idempotent for the reason Covered is - the same value again comes back untouched, so
// nothing is written, no version is spent and nothing is announced.
//
// The map is copied rather than mutated. A caller holding the item it passed in must not see it
// change under them, and an aggregate that hands out a mutable interior is one whose invariants
// are advisory.
func (i WorkItem) WithCustomField(key string, value any, at time.Time) (WorkItem, bool) {
	existing, held := i.CustomFields[key]
	if value == nil && !held {
		return i, false
	}
	if held && sameCustomValue(existing, value) {
		return i, false
	}

	written := make(map[string]any, len(i.CustomFields)+1)
	for k, v := range i.CustomFields {
		written[k] = v
	}
	if value == nil {
		delete(written, key)
	} else {
		written[key] = value
	}

	i.CustomFields = written
	i.UpdatedAt = at
	return i, true
}

// sameCustomValue compares two stored values. Arrays by element, everything else by equality: the
// values that reach here are what a JSON document decodes to, and the only composite among them is
// the list a MULTI_SELECT holds.
func sameCustomValue(a, b any) bool {
	first, firstIsList := a.([]any)
	second, secondIsList := b.([]any)
	if firstIsList != secondIsList {
		return false
	}
	if !firstIsList {
		return a == b
	}
	if len(first) != len(second) {
		return false
	}
	for i := range first {
		if first[i] != second[i] {
			return false
		}
	}
	return true
}

// ChildPath is where an item directly underneath this one would sit. Kept next to Path so that
// the two cannot drift: whoever builds a path and whoever reads it share this line.
func (i WorkItem) ChildPath(child shared.ID) string { return i.Path + child.String() + PathSeparator }

// Contains reports whether other sits inside this item's subtree, this item itself included.
//
// A prefix test on the materialised path, which is what the trailing separator on every path exists for: a
// path is `/a/b/` rather than `/a/b`, so `/ab/` cannot be read as being inside `/a/`. Without the separator
// this test would be quietly wrong for exactly the identifiers that share a prefix (I-W2).
//
// It is the whole of the cycle check. An item may not move under something inside its own subtree, and
// "inside its own subtree" is a string comparison rather than a walk - which is what makes the check cheap
// enough to run on every move rather than a thing that gets skipped for performance.
func (i WorkItem) Contains(other WorkItem) bool {
	return strings.HasPrefix(other.Path, i.Path)
}

// SubtreePathUnder is where this item's path lands when it moves under a parent whose path is parentPath.
// The empty parentPath is the top level of a collection.
//
// Kept beside Path and ChildPath so that the three cannot drift: whoever moves a subtree and whoever built
// its paths in the first place read the same lines.
func (i WorkItem) SubtreePathUnder(parentPath string) string {
	if parentPath == "" {
		parentPath = PathSeparator
	}
	return parentPath + i.ID.String() + PathSeparator
}

// RootPath is the path of an item directly under the collection: the top of a subtree.
func RootPath(id shared.ID) string { return PathSeparator + id.String() + PathSeparator }

// PathIDs reads a materialised path back into the chain it encodes: the entries from the top of the
// collection down to and including this one.
//
// The inverse of how a path is built, and it exists for the one question a stored path cannot answer
// otherwise: which entries sit above this one. A legal hold placed on a task has to reach the
// activities under it (data-retention.md §4.1), and walking the parent chain to find out would be a
// query per level for something the row already carries.
//
// A malformed path yields nothing rather than an error. Every path in the database was written by
// checkPlacement, so an unreadable one is a defect elsewhere - and the caller of this is a deletion,
// which must not be stopped by a chain it can only fail to widen.
func PathIDs(path string) []shared.ID {
	trimmed := strings.Trim(path, PathSeparator)
	if trimmed == "" {
		return nil
	}

	segments := strings.Split(trimmed, PathSeparator)
	ids := make([]shared.ID, 0, len(segments))
	for _, segment := range segments {
		id, err := shared.ParseID(segment)
		if err != nil {
			return nil
		}
		ids = append(ids, id)
	}
	return ids
}

// EffectiveLevel answers the key of the level the entry stands on: its own level's, or the system
// level of its shape where it has none.
func (i WorkItem) EffectiveLevel() string {
	if i.Level != "" {
		return i.Level
	}
	return SystemLevelKey(i.Type)
}

// StoredLevel answers how a level key is stored on an entry: a system level as empty, one
// spelling per level.
func StoredLevel(key string) string {
	if IsSystemLevelKey(key) {
		return ""
	}
	return key
}
