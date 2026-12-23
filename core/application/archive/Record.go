// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package archive

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// Op is what one line of a data file says happened to a row.
//
// Two values, not the change log's three. ACCESS_REVOKED is a statement about one device's view
// and means nothing in an archive - an archive is the tenant's data, not a particular actor's
// sight of it (offline-sync.md §6).
type Op string

const (
	// OpUpsert is the row as it stood at the snapshot. Creation and change are one operation for
	// the same reason they are one in the change log: the reader does not know which of the two
	// it is looking at, and does not need to.
	OpUpsert Op = "UPSERT"
	// OpDelete is a tombstone: the row was there in the parent archive and is gone now.
	//
	// Carrying these is what makes an incremental chain honest. A chain that only carried upserts
	// would restore every object that ever existed, and the ones deleted three runs ago would come
	// back looking current - the defect BK-3 and BK-6 exist to catch.
	OpDelete Op = "DELETE"
)

func (o Op) Valid() bool { return o == OpUpsert || o == OpDelete }

// Blob is a reference from a record to a file that lives under media/ rather than inside the line.
//
// The digest is the address: a medium is stored at MediaName(digest), so two records referencing
// the same bytes reference the same object and an incremental run can tell, without asking the
// object store, that a file it already transferred has not changed.
type Blob struct {
	// Digest is the lower-case hexadecimal SHA-256 of the content, as the media object recorded
	// it - never recomputed by the archive writer, which would mean reading every attachment in
	// order to decide whether to read it.
	Digest string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}

// Record is one line of a data file.
//
// It is deliberately flat and deliberately dumb: an identity, what happened, when, and the row's
// fields as they were. No nesting of children inside parents, because a parent that carried its
// children could not be written until they were all in memory - and the restore order in Entities
// puts parents first anyway.
type Record struct {
	// ID is the row's identity within its entity. For a table with a composite primary key it is
	// the key's parts joined by "/" in the order the schema declares them, which is what lets a
	// DELETE line in a later archive name the same row an UPSERT named in an earlier one.
	ID string `json:"id"`
	Op Op     `json:"op"`
	// UpdatedAt is what an incremental run selects on. On a tombstone it is the deletion's time.
	UpdatedAt time.Time `json:"updated_at"`
	// Data is the row. Nil on a tombstone - a deletion carries no content, for the reason
	// sync.Change gives and one more: the fields of a row that is being deleted are exactly the
	// personal data an erasure was meant to remove.
	//
	// Written even when it is empty, which is deliberate: `omitempty` would make a row with no
	// fields beyond its identity - an item_label is exactly that - indistinguishable from a line
	// that lost its payload. An UPSERT always carries an object and a DELETE always carries null,
	// so a reader never has to guess which of the two an absent field meant.
	Data map[string]any `json:"data"`
	// Blobs are the media this row references, if any. Absent on a tombstone.
	Blobs []Blob `json:"blobs,omitempty"`
}

// Validate reports what makes a line unusable. It is called on write and on read: a writer that
// produced a bad line and a target that handed one back are the same problem to whoever is
// restoring, and finding it on the way out is finding it a month earlier.
func (r Record) Validate() error {
	invalid := func(reason string) error {
		return shared.ErrValidation.WithDetail(CodeRecordInvalid).
			WithParams(map[string]string{"reason": reason}).WithCause(errors.New(reason))
	}
	switch {
	case r.ID == "":
		return invalid("id")
	case !r.Op.Valid():
		return invalid("op")
	case r.UpdatedAt.IsZero():
		return invalid("updated_at")
	case r.Op == OpDelete && (len(r.Data) > 0 || len(r.Blobs) > 0):
		return invalid("tombstone_carries_content")
	case r.Op == OpUpsert && r.Data == nil:
		return invalid("data")
	}
	for _, blob := range r.Blobs {
		if !looksLikeDigest(blob.Digest) {
			return invalid("blobs.sha256")
		}
	}
	return nil
}

// looksLikeDigest checks the one thing a content address has to be, because it becomes a key at a
// target: 64 lower-case hexadecimal characters and nothing else. A digest taken on trust would be
// a path the caller chose (CodeKeyInvalid exists for the same reason on the storage port).
func looksLikeDigest(digest string) bool {
	if len(digest) != 64 {
		return false
	}
	for _, c := range digest {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// The refusals of a data file.
const (
	// CodeRecordInvalid is a line this build will not write or will not use.
	CodeRecordInvalid = "backup.archive_record_invalid"
	// CodeRecordUnreadable is a line that is not JSON, or one longer than any record has business
	// being.
	CodeRecordUnreadable = "backup.archive_record_unreadable"
)

// recordMaxBytes bounds one line.
//
// A comment is capped at 20000 characters and an item's description is the largest field there is;
// four mebibytes is far beyond any row and still small enough that a file arriving from somebody
// else's storage cannot exhaust the process one line at a time (T-17).
const recordMaxBytes = 4 << 20

// WriteRecords writes lines to w and answers how many it wrote.
//
// JSON Lines rather than a JSON array, and that is the property the whole format rests on: a
// writer appends one line at a time and never holds the file, and a reader takes one line at a
// time and never holds it either. An array would need its closing bracket, which means a writer
// that has to come back to the end - over a protocol where coming back means a second request.
func WriteRecords(w io.Writer, records func(yield func(Record) error) error) (int64, error) {
	buffered := bufio.NewWriter(w)
	encoder := json.NewEncoder(buffered)
	var count int64

	err := records(func(record Record) error {
		if err := record.Validate(); err != nil {
			return err
		}
		if err := encoder.Encode(record); err != nil {
			return shared.Internalf("archive: write record: %w", err)
		}
		count++
		return nil
	})
	if err != nil {
		return count, err
	}
	if err := buffered.Flush(); err != nil {
		return count, shared.Internalf("archive: flush records: %w", err)
	}
	return count, nil
}

// ReadRecords hands every line of a data file to yield, in the order it was written.
//
// The order matters and is part of the format: within one entity a later line supersedes an
// earlier one, which is what lets a restore apply a file in one pass without sorting it first.
func ReadRecords(r io.Reader, yield func(Record) error) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64<<10), recordMaxBytes)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(strings.TrimSpace(string(line))) == 0 {
			continue
		}
		decoder := json.NewDecoder(strings.NewReader(string(line)))
		decoder.DisallowUnknownFields()
		var record Record
		if err := decoder.Decode(&record); err != nil {
			return shared.ErrValidation.WithDetail(CodeRecordUnreadable).WithCause(err)
		}
		if err := record.Validate(); err != nil {
			return err
		}
		if err := yield(record); err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return shared.ErrValidation.WithDetail(CodeRecordUnreadable).WithCause(err)
	}
	return nil
}

// Entity is one aggregate's data file: what it is called in the archive, and which table it came
// from.
//
// The two names are kept apart because they answer to different masters. The table name follows
// the schema and changes with a migration; the archive name is a wire format and may not change at
// all. Today every pair matches except in number, and that is a coincidence worth being able to
// break without a format version.
type Entity struct {
	// Name is the file under data/, without the extension.
	Name string
	// Table is where the rows come from.
	Table string
	// Optional marks an entity a run may leave out. Only the audit trail is: `include_audit` is a
	// schedule setting, because including it gives better evidence and keeps personal metadata
	// longer (backup-restore.md §7).
	Optional bool
	// Later marks an entity format 1 gained after archives were already written (tenant-export.md
	// §11, additive). It is written into every archive like any other; an archive from before it
	// carries no such file, and reads as holding none of its rows rather than as an archive
	// somebody tampered with.
	Later bool
	// Whole marks an entity that cannot say when one of its rows changed, and is therefore
	// written complete in every archive - including an incremental one - with a restore replacing
	// its set rather than merging into it.
	//
	// It is a property of the schema rather than a choice. A join table has no timestamp at all,
	// and a configuration row that carries a creation stamp and no change stamp cannot tell an
	// edit from silence. Deriving "unchanged" from a column that does not move is how an
	// incremental chain quietly loses an edit, and there is no column to add here that would not
	// be a lie until every writer maintained it.
	//
	// All of them are small by nature - the join tables and the configuration - so writing them
	// whole costs little, and it is the reading that has to be right.
	Whole bool
	// Unmarked marks an entity whose rows can date a change but are deleted without a tombstone.
	// An incremental learns of such a deletion only from the complete set, so it is Whole although
	// its table carries a change stamp (backup-restore.md §3: deleted objects would come back).
	Unmarked bool
	// RestoredWhole marks an entity that comes back only where the workspace is restored whole - a
	// replace, or into a new one. A live document's log is the case: its rows are places in one
	// order, and the archive's among those written since are neither document (backup-restore.md §8.2).
	RestoredWhole bool
	// Keys are the columns that make up a record's identity, in the order Record.ID joins them
	// with "/" - the primary key without `tenant_id`, because the tenant comes from the scope a
	// restore runs in rather than from the archive.
	//
	// Declared rather than derived. A restore has to be able to say what a line identifies
	// without a database to ask, which is the whole premise of §8.1, and a build that read the
	// key from its own schema would read a schema the archive was not written under.
	Keys []string
	// References are the fields that point at another entity's rows. Only the ones inside the
	// archive: a reference to something a restore does not import is not a reference it can do
	// anything about.
	//
	// They exist for one purpose - DUPLICATE, which has to give the copy new identities and keep
	// the copies pointing at each other rather than at the originals - and they are kept honest
	// by a test that compares them against the foreign keys the database actually has.
	References []Reference
	// ByKey are the fields that name another entity's row by a key of its own rather than by its
	// identity - an entry's type, a link's own type, a policy's calendar. A restore keeps them as
	// they are and never remaps them: what they hold is a word, not an identifier, and a word put
	// through the identity remap would be a reference to nothing. A DUPLICATE keeps the copy
	// naming the same key, which either the copied target carries unchanged or a target the
	// workspace already holds answers to (its own Unique rule skips the copy). Apart from
	// References so that no loop over those can treat one of these as an identifier; kept honest
	// by the same test that compares References with the database's foreign keys.
	ByKey []KeyReference
	// Duplicable says whether a collision in this entity may be settled by making a copy.
	//
	// Not everything may. An account is who somebody is, a media object is the same bytes under a
	// content address, and a webhook subscription copied is a subscription that fires twice. For those a DUPLICATE restore falls back to SKIP and says so
	// in the report - the alternative is a merge that quietly doubles the tenant's identities and
	// its outbound integrations.
	Duplicable bool
	// Unique are the columns, other than the identity, that carry a uniqueness a copy would meet.
	//
	// A DUPLICATE gives the copy an identity of its own, and changing nothing else would make a
	// duplicated collection arrive under the living one's name and land nothing.
	// The identity is not the only thing the schema insists is unique, and what is left is not a
	// special case each: it is a property of the entity, declared here beside Keys and References
	// and kept honest by a test that compares it against the unique indexes the database has.
	//
	// Only DUPLICATE consults them. Every one of these indexes is per tenant, and a NEW_TENANT
	// copy lands in a tenant that did not exist a moment ago.
	Unique []UniqueField
}

// UniqueField is one column a copy may not carry unchanged, and what the copy does with it.
type UniqueField struct {
	// Field is the column in this entity's data.
	Field string
	// Rule is what a copy does with the value when Within has not already settled it.
	Rule UniqueRule
	// Within are the reference columns the uniqueness is scoped by - the rest of the index.
	//
	// It is what stops the rule firing where it is not needed, and that is most of the time. A
	// duplicated collection lands under the duplicated hub, because `parent_id` is a reference and
	// a live parent is remapped at the copy; under a hub of its own the collection's name is free,
	// and suffixing it would disfigure a copy for a collision that cannot happen. What is left is
	// the top of the duplicated tree - a hub, whose `parent_id` is null and has nothing to follow.
	Within []string
}

// UniqueRule is how a copy settles a uniqueness Within did not already settle.
type UniqueRule string

const (
	// UniqueRename gives the copy a name derived from the run, so that it stands beside the
	// original under a name of its own. See backup.DuplicatedName for the shape and for why it is
	// derived rather than counted.
	UniqueRename UniqueRule = "RENAME"
	// UniqueClear leaves the column empty, for a value that addresses the row to somebody outside
	// the product and therefore belongs to the row that was addressed. A work item's calendar UID
	// is the one: a calendar client minted it, keys its todo by it, and a copy carrying it would
	// be a second row claiming one address.
	UniqueClear UniqueRule = "CLEAR"
	// UniqueSkip makes the row one a DUPLICATE leaves alone, and the report says so - the answer
	// Duplicable already gives for an account or a medium, decided per row because Within is.
	//
	// A custom field definition is the one, and only when it is tenant-wide (`collection_id` is
	// null, which is how the schema says "the whole workspace"). Its key cannot be renamed:
	// `work_item.custom_fields` is a jsonb document keyed by that key rather than by the
	// definition's identity, so a renamed copy would be a field none of the copied values are
	// stored under. It cannot be emptied either - the column is NOT NULL under a CHECK. A copy
	// that can be told apart from the original by nothing is not a copy.
	//
	// A definition inside a collection needs none of this: the collection is remapped, so the copy
	// is a field of the copied collection and its key is free there.
	UniqueSkip UniqueRule = "SKIP"
)

// Reference is one field pointing at another entity's rows.
type Reference struct {
	// Field is the column in this entity's data.
	Field string
	// Table is what it points at, in the schema's vocabulary - the same word the entity's own
	// Table is written in.
	Table string
	// Clearable marks a reference the row can lose and still be itself - a nullable column the
	// row merely uses, like an entry's cover. A restore that withholds the target clears such a
	// reference instead of withholding the row; a reference the row's identity rests on (a join
	// row, an attachment) keeps the row out with what it points at (backup-restore.md §7).
	Clearable bool
}

// KeyReference is one field naming another entity's row by a key that row keeps.
type KeyReference struct {
	// Field is the column in this entity's data.
	Field string
	// Table is the entity it names, in the schema's vocabulary.
	Table string
	// Key is the column of Table the value is compared with: one of its Keys or a column it
	// declares Unique, so that the value names one row and survives the target's restore.
	Key string
}

// realtimeHead is how the update log and the snapshots name their document's head: by the
// document's identity, which is its page's or board's and changes only with theirs, and its kind.
var realtimeHead = []KeyReference{
	{Field: "document_id", Table: "realtime_document", Key: "document_id"},
	{Field: "kind", Table: "realtime_document", Key: "kind"},
}

// entities is the archive's content, in restore order: a row's parents come before it, so that a
// restore can apply the files in sequence without deferring foreign keys.
//
// The order is the format. A restore in a later version reads this list from the archive's own
// files rather than from here, but a writer that emitted them in another order would produce an
// archive that only restores if the reader sorts it - and sorting requires knowing the graph,
// which is exactly the knowledge the order exists to avoid needing.
var entities = []Entity{
	// The tenant itself, so that a NEW_TENANT restore has something to create rather than
	// something to fill in (backup-restore.md §8.2).
	{Name: "tenants", Table: "tenant", Keys: []string{"id"}},
	{Name: "accounts", Table: "account", Keys: []string{"id"},
		References: []Reference{{Field: "avatar_media_id", Table: "media_object", Clearable: true}}},
	// An account's passkeys (identity.md §23.5): a data backup keeps them, so a restore leaves
	// people their way in; the exports lose the credential columns (tenant-export.md §9). Not
	// duplicable: a passkey belongs to its account and its workspace's host.
	{
		Name: "webauthn_credentials", Table: "webauthn_credential", Whole: true, Later: true, Keys: []string{"id"},
		References: []Reference{{Field: "account_id", Table: "account"}},
	},
	{Name: "account_groups", Table: "account_group", Keys: []string{"id"}, Whole: true},
	{
		Name: "account_group_members", Table: "account_group_member", Whole: true,
		Keys: []string{"group_id", "account_id"},
		References: []Reference{
			{Field: "group_id", Table: "account_group"},
			{Field: "account_id", Table: "account"},
		},
	},
	{
		Name: "memberships", Table: "membership", Whole: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "account_id", Table: "account"},
			{Field: "group_id", Table: "account_group"},
		},
	},
	// The workspace's own roles and where they are held (migration 0226, UC-ID-26). Whole: a role and a
	// grant are removed without a marker. The roles precede their grants.
	{
		Name: "custom_roles", Table: "custom_role", Whole: true, Later: true, Unmarked: true, Keys: []string{"id"},
	},
	{
		Name: "custom_role_grants", Table: "custom_role_grant", Whole: true, Later: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "account_id", Table: "account"},
			{Field: "group_id", Table: "account_group"},
			{Field: "role_id", Table: "custom_role"},
		},
	},
	{
		Name: "containers", Table: "container", Keys: []string{"id"}, Duplicable: true,
		// A copy's handle and key prefix are cleared, and the store gives it its own (ADR-0094,
		// migration 0363): the original's are what mail and quoted keys name, and they stay with it.
		Unique: []UniqueField{
			{Field: "name", Rule: UniqueRename, Within: []string{"parent_id"}},
			{Field: "handle", Rule: UniqueClear},
			{Field: "key_prefix", Rule: UniqueClear},
		},
		References: []Reference{
			{Field: "parent_id", Table: "container"},
			// A desk's logo (0320): the hub is itself without it.
			{Field: "logo_media_id", Table: "media_object", Clearable: true},
		},
	},
	{
		Name: "buckets", Table: "bucket", Whole: true, Keys: []string{"id"}, Duplicable: true,
		Unique:     []UniqueField{{Field: "name", Rule: UniqueRename, Within: []string{"collection_id"}}},
		References: []Reference{{Field: "collection_id", Table: "container"}},
	},
	{
		Name: "labels", Table: "label", Whole: true, Keys: []string{"id"}, Duplicable: true,
		Unique:     []UniqueField{{Field: "name", Rule: UniqueRename, Within: []string{"collection_id"}}},
		References: []Reference{{Field: "collection_id", Table: "container"}},
	},
	{
		Name: "custom_field_definitions", Table: "custom_field_definition",
		Keys: []string{"id"}, Duplicable: true,
		Unique:     []UniqueField{{Field: "key", Rule: UniqueSkip, Within: []string{"collection_id"}}},
		References: []Reference{{Field: "collection_id", Table: "container"}},
	},
	// The workspace's levels (migration 0451), before the entry types and entries that name them by
	// key. Whole, as entry types: a level in use is archived, never deleted. A duplicate skips a key
	// the workspace already holds - the system rows among them - and its entries then name that one.
	{
		Name: "levels", Table: "level", Whole: true, Later: true, Unmarked: true, Keys: []string{"id"}, Duplicable: true,
		// `shape` is the system level's own uniqueness (one per shape), as an entry type's level.
		Unique:     []UniqueField{{Field: "key", Rule: UniqueSkip}, {Field: "shape", Rule: UniqueSkip}},
		References: []Reference{{Field: "hub_id", Table: "container"}},
	},
	// The workspace's own entry types (migration 0216), before the entries that name them by key.
	// Whole: a type is deleted only while no entry carries it, and leaves no marker. A duplicate
	// skips a key the workspace already holds, and its entries then name that type.
	{
		Name: "entry_types", Table: "entry_type", Whole: true, Later: true, Unmarked: true, Keys: []string{"id"}, Duplicable: true,
		// `level` is the system type's own uniqueness (one per level); the key's skip already
		// keeps every copy out, a system row included.
		Unique: []UniqueField{{Field: "key", Rule: UniqueSkip}, {Field: "level", Rule: UniqueSkip}},
		// A hub's own type (migration 0324) follows its hub; `copied_from` is a key kept as a
		// word, not a reference (it outlives its source).
		References: []Reference{{Field: "hub_id", Table: "container"}},
		ByKey:      []KeyReference{{Field: "level_key", Table: "level", Key: "key"}},
	},
	{
		Name: "work_items", Table: "work_item", Keys: []string{"id"}, Duplicable: true,
		Unique: []UniqueField{{Field: "calendar_uid", Rule: UniqueClear}},
		ByKey: []KeyReference{
			{Field: "entry_type", Table: "entry_type", Key: "key"},
			{Field: "level", Table: "level", Key: "key"},
		},
		References: []Reference{
			{Field: "collection_id", Table: "container"},
			{Field: "parent_id", Table: "work_item"},
			// The parent in another place (UC-WRK-48): a duplicate whose parent did not come along
			// clears it.
			{Field: "part_of_id", Table: "work_item", Clearable: true},
			{Field: "bucket_id", Table: "bucket"},
			{Field: "assignee_id", Table: "account"},
			{Field: "cover_media_id", Table: "media_object", Clearable: true},
			// No foreign key in the schema, and a reference all the same: the column holds a
			// recurrence rule's identity, and a duplicate that kept the original's would make two
			// items claim one series.
			{Field: "recurrence_rule_id", Table: "recurrence_rule"},
			// A work item's identity, with no foreign key either, and the same reason to remap it:
			// a duplicate whose occurrences kept the original's source would name entries in the
			// workspace they were copied out of.
			{Field: "recurrence_source_id", Table: "work_item"},
			{Field: "origin_jumble_id", Table: "jumble_entry"},
		},
	},
	{
		Name: "item_labels", Table: "item_label", Whole: true, Duplicable: true,
		Keys: []string{"item_id", "label_id"},
		References: []Reference{
			{Field: "item_id", Table: "work_item"},
			{Field: "label_id", Table: "label"},
		},
	},
	{
		Name: "item_members", Table: "item_member", Whole: true, Duplicable: true,
		Keys: []string{"item_id", "account_id"},
		References: []Reference{
			{Field: "item_id", Table: "work_item"},
			{Field: "account_id", Table: "account"},
		},
	},
	{
		Name: "comments", Table: "comment", Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "item_id", Table: "work_item"},
			{Field: "parent_comment_id", Table: "comment"},
		},
	},
	{
		Name: "activity_entries", Table: "activity_entry", Keys: []string{"id"}, Duplicable: true,
		References: []Reference{{Field: "item_id", Table: "work_item"}},
	},
	// Not duplicable: a medium is its bytes, addressed by their checksum, and a second row for
	// the same bytes is a second reference count to keep honest for no gain.
	{Name: "media_objects", Table: "media_object", Whole: true, Keys: []string{"id"}},
	// A workspace's own pictures (UC-INS-22): a row is the picture, named by which of the three it
	// is, and goes with its medium. Whole: three rows at most and no change stamp. Not duplicable:
	// the workspace has one of each.
	{
		Name: "workspace_pictures", Table: "workspace_picture", Whole: true, Later: true,
		Keys:       []string{"picture"},
		References: []Reference{{Field: "media_id", Table: "media_object"}},
	},
	{
		Name: "item_attachments", Table: "item_attachment", Whole: true, Duplicable: true,
		Keys: []string{"item_id", "media_id"},
		References: []Reference{
			{Field: "item_id", Table: "work_item"},
			{Field: "media_id", Table: "media_object"},
		},
	},
	{
		Name: "recurrence_rules", Table: "recurrence_rule", Keys: []string{"id"}, Duplicable: true,
		References: []Reference{{Field: "source_item_id", Table: "work_item"}},
	},
	{
		Name: "reminders", Table: "reminder", Keys: []string{"id"}, Duplicable: true,
		References: []Reference{{Field: "item_id", Table: "work_item"}},
	},
	{Name: "saved_views", Table: "saved_view", Whole: true, Keys: []string{"id"}},
	{Name: "templates", Table: "template", Keys: []string{"id"}},
	{Name: "jumble_entries", Table: "jumble_entry", Keys: []string{"id"}},
	{Name: "auto_assign_policies", Table: "auto_assign_policy", Whole: true, Keys: []string{"id"}},
	{
		Name: "automation_rules", Table: "automation_rule", Keys: []string{"id"},
		References: []Reference{{Field: "run_as", Table: "account"}},
	},
	// Not duplicable, and this is the one where a copy would be actively harmful: two
	// subscriptions on one event send everything twice, to somebody who never asked for it.
	{Name: "webhook_subscriptions", Table: "webhook_subscription", Whole: true, Keys: []string{"id"}},
	{
		Name: "calendar_feeds", Table: "calendar_feed", Whole: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "account_id", Table: "account"},
			{Field: "view_id", Table: "saved_view"},
		},
	},
	{
		Name: "notification_preferences", Table: "notification_preference",
		Keys:       []string{"account_id", "category", "channel"},
		References: []Reference{{Field: "account_id", Table: "account"}},
	},
	{Name: "retention_policies", Table: "retention_policy", Keys: []string{"data_kind"}},
	{
		Name: "consent_records", Table: "consent_record", Whole: true, Keys: []string{"id"},
		References: []Reference{{Field: "account_id", Table: "account"}},
	},
	{Name: "legal_holds", Table: "legal_hold", Whole: true, Keys: []string{"id"}},
	// The members' record of who opened their private hub and why (ADR-0073 §4). Not duplicable:
	// an access describes the hub it was made to, and a copy of the hub was never opened.
	{
		Name: "private_hub_accesses", Table: "private_hub_access", Whole: true, Later: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "hub_id", Table: "container"},
			{Field: "opened_by", Table: "account"},
		},
	},
	// A member's confirmation that they read the notice of an access (UC-ID-16 check 10): the proof
	// that they were told, so a restore that brought the access back without it would ask again.
	// Whole: a row carries no change stamp and goes with its access or its account by cascade. Not
	// duplicable, as its access is not.
	{
		Name: "private_hub_access_acknowledgements", Table: "private_hub_access_acknowledgement",
		Whole: true, Later: true, Keys: []string{"access_id", "account_id"},
		References: []Reference{
			{Field: "access_id", Table: "private_hub_access"},
			{Field: "account_id", Table: "account"},
		},
	},
	// When a collection or hub was last left with nothing open (UC-WRK-29 check 4). Archived
	// although a later finish would record it again: until then a restore would take from the
	// collection a date its members saw on it. It names nobody. Whole, because a milestone goes
	// with its container by cascade and leaves no deletion marker an incremental chain could carry;
	// duplicable, because a copy of a finished collection is finished too.
	{
		Name: "container_milestones", Table: "container_milestone", Whole: true, Later: true, Duplicable: true,
		Keys:       []string{"container_id"},
		References: []Reference{{Field: "container_id", Table: "container"}},
	},
	{
		Name: "set_elements", Table: "set_element", Whole: true, Duplicable: true,
		Keys:       []string{"item_id", "set_name", "element_id"},
		References: []Reference{{Field: "item_id", Table: "work_item"}},
	},
	// The workspace's presets and each person's own (UC-WRK-30). Whole: a withdrawn preset leaves
	// no deletion marker. Not duplicable: a second preset of the same name is a second entry in a
	// catalogue to choose from, which nobody asked for.
	{
		Name: "structure_presets", Table: "structure_preset", Whole: true, Later: true, Keys: []string{"id"},
		References: []Reference{{Field: "owner_id", Table: "account"}},
	},
	// The settings catalogue's entries of the workspace, its hubs, collections and people
	// (migration 0215): the module switches among them, so that a restore keeps what was on.
	{Name: "setting_values", Table: "setting_value", Later: true, Keys: []string{"id"}},
	// The workspace's workflows and which hub or collection runs which (migration 0223, F-4).
	// Whole: a workflow and a scheme row go without a marker. The workflows precede the scheme
	// rows that name them by key; a duplicate skips a key the workspace holds.
	{
		Name: "workflows", Table: "workflow", Whole: true, Later: true, Unmarked: true, Keys: []string{"id"}, Duplicable: true,
		Unique: []UniqueField{{Field: "key", Rule: UniqueSkip}},
		// A hub's own workflow (migration 0330) follows its hub; `copied_from` is a key kept as a
		// word, not a reference (it outlives its source).
		References: []Reference{
			{Field: "published_by", Table: "account", Clearable: true}, {Field: "hub_id", Table: "container"},
		},
	},
	// Which statuses a column shows (migration 0395): after the buckets and the workflows.
	{
		Name: "bucket_statuses", Table: "bucket_status", Whole: true, Later: true, Duplicable: true,
		Keys: []string{"collection_id", "status"},
		References: []Reference{
			{Field: "collection_id", Table: "container"}, {Field: "bucket_id", Table: "bucket"},
		},
	},
	{
		Name: "workflow_schemes", Table: "workflow_scheme", Whole: true, Later: true, Duplicable: true,
		Keys:       []string{"container_id", "entry_type"},
		References: []Reference{{Field: "container_id", Table: "container"}},
		ByKey:      []KeyReference{{Field: "workflow_key", Table: "workflow", Key: "key"}},
	},
	// The workspace's own link types and the links between entries (migration 0220, F-3). Whole:
	// a link is removed without a marker. The types precede the links that name them by key; a
	// duplicate skips a key the workspace holds, and its links then name that type.
	{
		Name: "link_types", Table: "link_type", Whole: true, Later: true, Unmarked: true, Keys: []string{"id"}, Duplicable: true,
		Unique: []UniqueField{{Field: "key", Rule: UniqueSkip}},
	},
	{
		Name: "entry_links", Table: "entry_link", Whole: true, Later: true, Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "source_id", Table: "work_item"},
			{Field: "target_id", Table: "work_item"},
			{Field: "created_by", Table: "account", Clearable: true},
		},
		// The generated `own_type` is what the foreign key holds; a shipped type leaves it null.
		ByKey: []KeyReference{{Field: "own_type", Table: "link_type", Key: "key"}},
		// A copy whose ends both stayed the originals' would be the same link twice.
		Unique: []UniqueField{{Field: "link_type", Rule: UniqueSkip, Within: []string{"source_id", "target_id"}}},
	},
	// The configuration document's versions, agents' proposals, templates and the templates the
	// workspace took (migration 0228, F-6). Whole: none says when it changed. A version and a
	// template version are written once, so one the workspace holds is kept.
	{Name: "config_revisions", Table: "config_revision", Whole: true, Later: true, Keys: []string{"version"}},
	{Name: "config_proposals", Table: "config_proposal", Whole: true, Later: true, Keys: []string{"id"}},
	{Name: "config_templates", Table: "config_template", Whole: true, Later: true, Keys: []string{"id"}},
	{Name: "config_template_uses", Table: "config_template_use", Whole: true, Later: true, Keys: []string{"template_key"}},
	// The hub template parts hubs took (migration 0278); a duplicate takes it to the hub's copy.
	{
		Name: "config_hub_template_uses", Table: "config_hub_template_use", Whole: true, Later: true, Duplicable: true,
		Keys:       []string{"hub_id", "template_key"},
		References: []Reference{{Field: "hub_id", Table: "container"}},
	},
	// Live documents (migration 0237, F-8): the head, the update log and the snapshots. Whole: no
	// row says when it changed, and retention removes compacted history without a marker. The head
	// precedes what names it; an author erased since is cleared.
	{
		Name: "realtime_documents", Table: "realtime_document", Whole: true, Unmarked: true, Later: true, RestoredWhole: true,
		Keys: []string{"document_id", "kind"},
	},
	{
		Name: "realtime_updates", Table: "realtime_update", Whole: true, Later: true, RestoredWhole: true,
		Keys:       []string{"document_id", "kind", "seq"},
		References: []Reference{{Field: "author_id", Table: "account", Clearable: true}},
		ByKey:      realtimeHead,
	},
	{
		Name: "realtime_snapshots", Table: "realtime_snapshot", Whole: true, Later: true, RestoredWhole: true,
		Keys:  []string{"document_id", "kind", "up_to_seq"},
		ByKey: realtimeHead,
	},
	// The Knowledge context's pages, their versions and comments (migration 0238, M3). Whole: a
	// version carries no change stamp, and a page and a comment leave without a marker when their
	// hub is purged. A page's parent is checked at the commit, so the pages go in identifier order.
	{
		Name: "pages", Table: "page", Whole: true, Unmarked: true, Later: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "hub_id", Table: "container"},
			{Field: "parent_id", Table: "page"},
			{Field: "owner_id", Table: "account", Clearable: true},
			// A language variant's source (0321): the variant stays a page without it.
			{Field: "language_source_id", Table: "page", Clearable: true},
		},
	},
	{
		Name: "page_versions", Table: "page_version", Whole: true, Later: true, Keys: []string{"page_id", "seq"},
		References: []Reference{
			{Field: "page_id", Table: "page"},
			{Field: "author_id", Table: "account", Clearable: true},
		},
	},
	{
		Name: "page_comments", Table: "page_comment", Whole: true, Unmarked: true, Later: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "page_id", Table: "page"},
			{Field: "parent_id", Table: "page_comment"},
			{Field: "author_id", Table: "account", Clearable: true},
		},
	},
	// Who reads a page beyond its hub, and the hub that is a person's own notes (migration 0268).
	{
		Name: "page_restrictions", Table: "page_restriction", Whole: true, Later: true, Keys: []string{"page_id", "account_id"},
		References: []Reference{
			{Field: "page_id", Table: "page"},
			{Field: "account_id", Table: "account"},
			{Field: "granted_by", Table: "account", Clearable: true},
		},
	},
	{
		Name: "page_shares", Table: "page_share", Whole: true, Later: true, Keys: []string{"page_id", "account_id"},
		References: []Reference{
			{Field: "page_id", Table: "page"},
			{Field: "account_id", Table: "account"},
			{Field: "granted_by", Table: "account", Clearable: true},
		},
	},
	{
		Name: "personal_spaces", Table: "personal_space", Whole: true, Later: true, Keys: []string{"account_id"},
		References: []Reference{
			{Field: "account_id", Table: "account"},
			{Field: "hub_id", Table: "container"},
		},
	},
	// A page's public link (migration 0269): its token's hash leaves in a backup only (§9).
	{
		Name: "page_public_links", Table: "page_public_link", Whole: true, Later: true, Keys: []string{"page_id"},
		References: []Reference{
			{Field: "page_id", Table: "page"},
			{Field: "created_by", Table: "account"},
		},
	},
	// A page published to a service's portal, and its requesters' ratings (migration 0271).
	{
		Name: "page_articles", Table: "page_article", Whole: true, Later: true, Keys: []string{"page_id", "collection_id"},
		References: []Reference{
			{Field: "page_id", Table: "page"},
			{Field: "collection_id", Table: "container"},
			{Field: "published_by", Table: "account", Clearable: true},
		},
	},
	{
		Name: "page_article_ratings", Table: "page_article_rating", Whole: true, Later: true,
		Keys: []string{"page_id", "collection_id", "account_id"},
		References: []Reference{
			{Field: "page_id", Table: "page"},
			{Field: "collection_id", Table: "container"},
			{Field: "account_id", Table: "account"},
		},
	},
	// A page's pictures and files (migration 0272), after the pages and the objects they name.
	{
		Name: "page_media", Table: "page_media", Whole: true, Later: true, Keys: []string{"page_id", "media_id"},
		References: []Reference{
			{Field: "page_id", Table: "page"},
			{Field: "media_id", Table: "media_object"},
		},
	},
	// What waits on a page to be published in a space with drafts (migration 0313).
	{
		Name: "page_drafts", Table: "page_draft", Whole: true, Unmarked: true, Later: true, Keys: []string{"page_id"},
		References: []Reference{
			{Field: "page_id", Table: "page"},
			{Field: "updated_by", Table: "account"},
		},
	},
	// A hub's posts (migrations 0401, 0404; UC-DOC-17, UC-DOC-18): the post on its page, who saw and
	// confirmed it, its discussion and who follows the hub's posts - after the pages and the
	// accounts they name. A post's identity is its page's.
	{
		Name: "posts", Table: "post", Whole: true, Later: true, Keys: []string{"page_id"},
		References: []Reference{{Field: "page_id", Table: "page"}, {Field: "hub_id", Table: "container"}},
	},
	{
		Name: "post_reads", Table: "post_read", Whole: true, Later: true, Keys: []string{"page_id", "account_id"},
		References: []Reference{{Field: "page_id", Table: "post"}, {Field: "account_id", Table: "account"}},
	},
	{
		Name: "post_confirmations", Table: "post_confirmation", Whole: true, Later: true,
		Keys:       []string{"page_id", "account_id"},
		References: []Reference{{Field: "page_id", Table: "post"}, {Field: "account_id", Table: "account"}},
	},
	{
		Name: "post_replies", Table: "post_reply", Whole: true, Unmarked: true, Later: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "page_id", Table: "post"},
			{Field: "parent_id", Table: "post_reply"},
			{Field: "author_id", Table: "account", Clearable: true},
		},
	},
	{
		Name: "post_reactions", Table: "post_reaction", Whole: true, Later: true,
		Keys:       []string{"reply_id", "account_id", "reaction"},
		References: []Reference{{Field: "reply_id", Table: "post_reply"}, {Field: "account_id", Table: "account"}},
	},
	{
		Name: "post_follows", Table: "post_follow", Whole: true, Later: true, Keys: []string{"hub_id", "account_id"},
		References: []Reference{{Field: "hub_id", Table: "container"}, {Field: "account_id", Table: "account"}},
	},
	// Drafts of the configuration's shared blocks (migration 0315, ui.md A4).
	{
		Name: "config_drafts", Table: "config_draft", Whole: true, Later: true, Keys: []string{"section", "key"},
		References: []Reference{{Field: "saved_by", Table: "account"}},
	},
	// A template's sample entries (migration 0314): the mark only, after the entries it names.
	{
		Name: "sample_entries", Table: "sample_entry", Whole: true, Later: true, Keys: []string{"item_id"},
		References: []Reference{
			{Field: "item_id", Table: "work_item"},
			{Field: "hub_id", Table: "container"},
		},
	},
	// A template's pages (migration 0316): the mark only, after the pages it names.
	{
		Name: "template_pages", Table: "template_page", Whole: true, Later: true, Keys: []string{"page_id"},
		References: []Reference{
			{Field: "page_id", Table: "page"},
			{Field: "hub_id", Table: "container"},
		},
	},
	// The labels a page carries (migration 0304), after the pages.
	{
		Name: "page_labels", Table: "page_label", Whole: true, Later: true, Keys: []string{"page_id", "label"},
		References: []Reference{{Field: "page_id", Table: "page"}},
	},
	// The whiteboard module's boards (migration 0240, M4). Whole and unmarked, as a page is: a
	// board leaves without a marker when its hub is purged. Its scene is JSON in the contract's
	// shape; where it points is rebuilt by the trigger.
	{
		Name: "whiteboards", Table: "whiteboard", Whole: true, Unmarked: true, Later: true, Keys: []string{"id"},
		References: []Reference{{Field: "hub_id", Table: "container"}, {Field: "parent_page_id", Table: "page"}},
	},
	{
		Name: "whiteboard_media", Table: "whiteboard_media", Whole: true, Later: true, Keys: []string{"whiteboard_id", "media_id"},
		References: []Reference{
			{Field: "whiteboard_id", Table: "whiteboard"},
			{Field: "media_id", Table: "media_object"},
		},
	},
	// A workspace's own whiteboard templates (migration 0468, UC-CNV-12), shaped as its boards,
	// then the files placed on them, after the objects they name.
	{Name: "whiteboard_templates", Table: "whiteboard_template", Whole: true, Unmarked: true, Later: true, Keys: []string{"id"}},
	{
		Name: "whiteboard_template_media", Table: "whiteboard_template_media", Whole: true, Later: true,
		Keys: []string{"template_id", "media_id"},
		References: []Reference{
			{Field: "template_id", Table: "whiteboard_template"},
			{Field: "media_id", Table: "media_object"},
		},
	},
	// A file's versions saved from a document server (migration 0410), after the objects they
	// name: the earlier bytes are media objects of their own.
	{
		Name: "media_versions", Table: "media_version", Whole: true, Later: true, Keys: []string{"media_id", "earlier_media_id"},
		References: []Reference{
			{Field: "media_id", Table: "media_object"},
			{Field: "earlier_media_id", Table: "media_object"},
		},
	},
	// A board's comments pinned to its objects and places (migration 0273), after the boards; a
	// reply's thread comes first in the file.
	{
		Name: "whiteboard_comments", Table: "whiteboard_comment", Whole: true, Unmarked: true, Later: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "whiteboard_id", Table: "whiteboard"},
			{Field: "parent_id", Table: "whiteboard_comment"},
			{Field: "author_id", Table: "account", Clearable: true},
		},
	},
	{
		Name: "whiteboard_versions", Table: "whiteboard_version", Whole: true, Later: true, Keys: []string{"whiteboard_id", "seq"},
		References: []Reference{
			{Field: "whiteboard_id", Table: "whiteboard"},
			{Field: "author_id", Table: "account", Clearable: true},
		},
	},
	// The assets and configuration module (migration 0243, M6): the workspace's classes, relation
	// types and sources, and a hub's CIs with their identifier index, relations and the
	// reconciliation's runs, holds and duplicates. Whole and unmarked: nothing removes a CI but its
	// hub's deletion, which leaves no marker.
	{
		Name: "cmdb_classes", Table: "cmdb_class", Whole: true, Unmarked: true, Later: true, Keys: []string{"id"},
	},
	{
		Name: "cmdb_relation_types", Table: "cmdb_relation_type", Whole: true, Unmarked: true, Later: true, Keys: []string{"id"},
	},
	{
		Name: "cmdb_sources", Table: "cmdb_source", Whole: true, Unmarked: true, Later: true, Keys: []string{"id"},
	},
	{
		Name: "cmdb_cis", Table: "cmdb_ci", Whole: true, Unmarked: true, Later: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "hub_id", Table: "container"},
			{Field: "owner_account_id", Table: "account", Clearable: true},
			{Field: "owner_group_id", Table: "account_group", Clearable: true},
		},
	},
	{
		Name: "cmdb_ci_identifiers", Table: "cmdb_ci_identifier", Whole: true, Later: true, Keys: []string{"ci_id", "name"},
		References: []Reference{
			{Field: "ci_id", Table: "cmdb_ci"},
		},
	},
	{
		Name: "cmdb_relations", Table: "cmdb_relation", Whole: true, Later: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "source_ci_id", Table: "cmdb_ci"},
			{Field: "target_ci_id", Table: "cmdb_ci"},
		},
	},
	{
		Name: "cmdb_runs", Table: "cmdb_run", Whole: true, Later: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "hub_id", Table: "container"},
		},
	},
	{
		Name: "cmdb_holds", Table: "cmdb_hold", Whole: true, Later: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "run_id", Table: "cmdb_run"},
		},
	},
	{
		Name: "cmdb_duplicates", Table: "cmdb_duplicate", Whole: true, Later: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "hub_id", Table: "container"},
		},
	},
	// A hub's connectors and the alerts they took in (migration 0245). An export leaves the sealed
	// credential out (tenant-export.md §9); a backup keeps it, so that a restore keeps pulling.
	{
		Name: "cmdb_connectors", Table: "cmdb_connector", Whole: true, Unmarked: true, Later: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "hub_id", Table: "container"},
			{Field: "collection_id", Table: "container", Clearable: true},
			{Field: "run_as", Table: "account"},
		},
	},
	{
		Name: "cmdb_alerts", Table: "cmdb_alert", Whole: true, Later: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "connector_id", Table: "cmdb_connector"},
		},
	},
	// The CMDB's assurance (migration 0274): the CIs an entry names as affected, certification
	// campaigns with their attestations, a hub's CI groups, the CIs' asset records and the software
	// aliases. Whole; a group, an asset and an alias are removed without a marker, as a CI is.
	{
		Name: "cmdb_affected", Table: "cmdb_affected", Whole: true, Later: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "item_id", Table: "work_item"},
			{Field: "ci_id", Table: "cmdb_ci"},
		},
	},
	{
		Name: "cmdb_campaigns", Table: "cmdb_campaign", Whole: true, Later: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "hub_id", Table: "container"},
		},
	},
	{
		Name: "cmdb_attestations", Table: "cmdb_attestation", Whole: true, Later: true, Keys: []string{"campaign_id", "ci_id"},
		References: []Reference{
			{Field: "campaign_id", Table: "cmdb_campaign"},
			{Field: "ci_id", Table: "cmdb_ci"},
		},
	},
	{
		Name: "cmdb_ci_groups", Table: "cmdb_ci_group", Whole: true, Unmarked: true, Later: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "hub_id", Table: "container"},
			{Field: "service_id", Table: "cmdb_ci", Clearable: true},
		},
	},
	{
		Name: "cmdb_assets", Table: "cmdb_asset", Whole: true, Unmarked: true, Later: true, Keys: []string{"ci_id"},
		References: []Reference{
			{Field: "ci_id", Table: "cmdb_ci"},
			{Field: "hub_id", Table: "container"},
			{Field: "contract_id", Table: "cmdb_ci", Clearable: true},
			{Field: "stockroom_id", Table: "cmdb_ci", Clearable: true},
			{Field: "assigned_to", Table: "account", Clearable: true},
			{Field: "request_id", Table: "work_item", Clearable: true},
		},
	},
	{
		// Each step of an asset's life (migration 0430). Whole: a step is never changed, so no
		// column says when it was.
		Name: "cmdb_asset_moves", Table: "cmdb_asset_move", Whole: true, Later: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "ci_id", Table: "cmdb_asset"},
			{Field: "hub_id", Table: "container"},
			{Field: "assigned_to", Table: "account", Clearable: true},
			{Field: "stockroom_id", Table: "cmdb_ci", Clearable: true},
		},
	},
	{
		// An inventory object's files (migration 0434), after the objects and the uploads they name.
		Name: "cmdb_ci_media", Table: "cmdb_ci_media", Whole: true, Later: true, Keys: []string{"ci_id", "media_id"},
		References: []Reference{
			{Field: "ci_id", Table: "cmdb_ci"},
			{Field: "media_id", Table: "media_object"},
		},
	},
	{
		// An object's own history (migration 0435): a delta on the moment of each step, as an
		// entry's history is.
		Name: "cmdb_ci_history", Table: "cmdb_ci_history", Later: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "ci_id", Table: "cmdb_ci"},
		},
	},
	{
		Name: "cmdb_software_aliases", Table: "cmdb_software_alias", Whole: true, Unmarked: true, Later: true, Keys: []string{"id"},
	},
	// The business calendars of the working hours, a base setting, then the service desk's SLA
	// policies and what became of each goal on an entry (migration 0247). Whole: each is deleted
	// without a marker. A calendar precedes the policies that name it by key; a duplicate skips a
	// key the workspace holds, and its policies then name that calendar. The clocks are timers,
	// which a restore does not carry (§8.4).
	{
		Name: "business_calendars", Table: "business_calendar", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"id"}, Duplicable: true, Unique: []UniqueField{{Field: "key", Rule: UniqueSkip}},
	},
	// A collection's public form (migration 0309): its token's hash leaves in a backup only (§9).
	{
		Name: "public_forms", Table: "public_form", Whole: true, Later: true, Keys: []string{"collection_id"},
		References: []Reference{
			{Field: "collection_id", Table: "container"},
			{Field: "created_by", Table: "account"},
		},
	},
	// A hub's own version of a workspace calendar (migration 0277), after the calendar whose key it
	// names; a duplicate takes it to the hub's copy.
	{
		Name: "hub_business_calendars", Table: "hub_business_calendar", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{{Field: "hub_id", Table: "container"}},
		ByKey:      []KeyReference{{Field: "key", Table: "business_calendar", Key: "key"}},
		// One version per calendar and hub: a copy lands only under the hub's copy.
		Unique: []UniqueField{{Field: "key", Rule: UniqueSkip, Within: []string{"hub_id"}}},
	},
	{
		Name: "sla_policies", Table: "sla_policy", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"id"}, Duplicable: true, Unique: []UniqueField{{Field: "key", Rule: UniqueSkip}},
		ByKey: []KeyReference{{Field: "calendar_key", Table: "business_calendar", Key: "key"}},
		// A hub's own policy (migration 0331) follows its hub; `copied_from` is a key kept as a
		// word, not a reference (it outlives its source).
		References: []Reference{{Field: "hub_id", Table: "container"}},
	},
	// The planning module (migration 0251, M2): an entry's scheduling mode, and a plan's baselines
	// with the dates they hold. Whole: a mode is removed with its entry without a marker, and a
	// baseline cannot say when it changed. A baseline's entry names its entry, remapped with it; one whose entry a restore
	// withholds stays out with it.
	{
		Name: "entry_schedules", Table: "entry_schedule", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"entry_id"}, Duplicable: true,
		References: []Reference{{Field: "entry_id", Table: "work_item"}},
	},
	{
		Name: "plan_baselines", Table: "plan_baseline", Whole: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "plan_id", Table: "container"},
			{Field: "taken_by", Table: "account", Clearable: true},
		},
	},
	{
		Name: "plan_baseline_entries", Table: "plan_baseline_entry", Whole: true, Later: true,
		Keys: []string{"baseline_id", "entry_id"}, Duplicable: true,
		References: []Reference{
			{Field: "baseline_id", Table: "plan_baseline"},
			{Field: "entry_id", Table: "work_item"},
		},
	},
	// Sprints, their entries and an entry's estimate (migration 0252, M2). Whole: none says when
	// it was removed. A membership names its sprint and its entry, remapped with them.
	{
		Name: "sprints", Table: "sprint", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "collection_id", Table: "container"},
			{Field: "created_by", Table: "account", Clearable: true},
		},
	},
	{
		Name: "sprint_entries", Table: "sprint_entry", Whole: true, Later: true,
		Keys: []string{"sprint_id", "entry_id"}, Duplicable: true,
		References: []Reference{
			{Field: "sprint_id", Table: "sprint"},
			{Field: "entry_id", Table: "work_item"},
		},
	},
	// A hub's releases and their entries (migration 0279, M2). Whole: none says when it was
	// removed. The notes page is a reference the release can lose.
	{
		Name: "releases", Table: "release", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "hub_id", Table: "container"},
			{Field: "notes_page_id", Table: "page", Clearable: true},
			{Field: "created_by", Table: "account", Clearable: true},
		},
	},
	{
		Name: "release_entries", Table: "release_entry", Whole: true, Later: true,
		Keys: []string{"release_id", "entry_id"}, Duplicable: true,
		References: []Reference{
			{Field: "release_id", Table: "release"},
			{Field: "entry_id", Table: "work_item"},
		},
	},
	{
		Name: "entry_estimates", Table: "entry_estimate", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"entry_id"}, Duplicable: true,
		References: []Reference{
			{Field: "entry_id", Table: "work_item"},
			{Field: "updated_by", Table: "account", Clearable: true},
		},
	},
	// The time module (migration 0253, M7): kinds of work, records, running timers, a person's
	// weeks and the workspace's time policy. Whole: none says when a row was removed. A record
	// names its entry without a foreign key - approved time outlives a purged entry - so a restore
	// that withholds the entry clears the reference and keeps the time.
	{
		Name: "time_work_types", Table: "time_work_type", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"id"}, Duplicable: true, Unique: []UniqueField{{Field: "key", Rule: UniqueSkip}},
	},
	{
		Name: "time_records", Table: "time_record", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "account_id", Table: "account"},
			{Field: "entry_id", Table: "work_item", Clearable: true},
		},
	},
	{
		Name: "time_timers", Table: "time_timer", Whole: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "account_id", Table: "account"},
			{Field: "entry_id", Table: "work_item", Clearable: true},
		},
	},
	{
		Name: "timesheets", Table: "timesheet", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "account_id", Table: "account"},
			{Field: "decided_by", Table: "account", Clearable: true},
		},
		Unique: []UniqueField{{Field: "week_start", Rule: UniqueSkip, Within: []string{"account_id"}}},
	},
	{
		Name: "time_policies", Table: "time_policy", Whole: true, Unmarked: true, Later: true,
		Keys:       []string{"id"},
		References: []Reference{{Field: "updated_by", Table: "account", Clearable: true}},
	},
	// Time's resources and costs (migration 0254, M7): capacity, absences, cost rates and budgets.
	// Whole and unmarked: each is removed without a tombstone.
	{
		Name: "time_capacities", Table: "time_capacity", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "account_id", Table: "account"},
			{Field: "updated_by", Table: "account", Clearable: true},
		},
		Unique: []UniqueField{{Field: "from_day", Rule: UniqueSkip, Within: []string{"account_id"}}},
	},
	{
		Name: "time_absences", Table: "time_absence", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "account_id", Table: "account"},
			{Field: "created_by", Table: "account", Clearable: true},
		},
	},
	{
		Name: "time_cost_rates", Table: "time_cost_rate", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "account_id", Table: "account", Clearable: true},
			// a billing rate's hub or collection (migration 0297): it goes with its plan
			{Field: "plan_id", Table: "container"},
			{Field: "updated_by", Table: "account", Clearable: true},
		},
	},
	{
		Name: "time_budgets", Table: "time_budget", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"id"},
		References: []Reference{
			{Field: "plan_id", Table: "container"},
			{Field: "updated_by", Table: "account", Clearable: true},
		},
	},
	// Goals and insight (migration 0255, M8): periods, goals, their entries and check-ins,
	// portfolios with their projects and updates, and dashboards. Whole and unmarked.
	{
		Name: "goal_periods", Table: "goal_period", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "closed_by", Table: "account", Clearable: true},
			{Field: "created_by", Table: "account", Clearable: true},
		},
	},
	{
		Name: "goals", Table: "goal", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "period_id", Table: "goal_period"},
			{Field: "hub_id", Table: "container"},
			{Field: "owner_id", Table: "account", Clearable: true},
			{Field: "created_by", Table: "account", Clearable: true},
			{Field: "updated_by", Table: "account", Clearable: true},
		},
	},
	// A template's goal sets (migration 0440): the mark only, after the periods it names.
	{
		Name: "config_goal_sets", Table: "config_goal_set", Whole: true, Later: true, Keys: []string{"key"},
		References: []Reference{{Field: "period_id", Table: "goal_period"}},
	},
	{
		Name: "goal_entries", Table: "goal_entry", Whole: true, Later: true,
		Keys: []string{"goal_id", "entry_id"}, Duplicable: true,
		References: []Reference{
			{Field: "goal_id", Table: "goal"},
			{Field: "entry_id", Table: "work_item"},
			{Field: "created_by", Table: "account", Clearable: true},
		},
	},
	{
		Name: "goal_check_ins", Table: "goal_check_in", Whole: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "goal_id", Table: "goal"},
			{Field: "author_id", Table: "account", Clearable: true},
		},
	},
	{
		Name: "portfolios", Table: "portfolio", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "owner_id", Table: "account", Clearable: true},
			{Field: "created_by", Table: "account", Clearable: true},
			{Field: "updated_by", Table: "account", Clearable: true},
		},
	},
	{
		Name: "portfolio_items", Table: "portfolio_item", Whole: true, Later: true,
		Keys: []string{"portfolio_id", "container_id"}, Duplicable: true,
		References: []Reference{
			{Field: "portfolio_id", Table: "portfolio"},
			{Field: "container_id", Table: "container"},
		},
	},
	{
		Name: "portfolio_updates", Table: "portfolio_update", Whole: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "portfolio_id", Table: "portfolio"},
			{Field: "author_id", Table: "account", Clearable: true},
		},
	},
	// A portfolio roadmap's public link (migration 0329): its token's hash leaves in a backup only
	// (§9).
	{
		Name: "portfolio_public_links", Table: "portfolio_public_link", Whole: true, Later: true, Keys: []string{"portfolio_id"},
		References: []Reference{
			{Field: "portfolio_id", Table: "portfolio"},
			{Field: "created_by", Table: "account"},
		},
	},
	{
		Name: "dashboards", Table: "dashboard", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "hub_id", Table: "container"},
			{Field: "owner_id", Table: "account", Clearable: true},
			{Field: "updated_by", Table: "account", Clearable: true},
		},
	},
	// A person's digest of a dashboard by mail (migration 0256): its schedule, never a number.
	{
		Name: "dashboard_digests", Table: "dashboard_digest", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		Unique: []UniqueField{{Field: "account_id", Rule: UniqueSkip, Within: []string{"dashboard_id"}}},
		References: []Reference{
			{Field: "dashboard_id", Table: "dashboard"},
			{Field: "account_id", Table: "account"},
		},
	},
	// The governed agents (migration 0258): the models registered for them, the agents with their
	// policy and budget, the workspace's kill switch, the acts held for a person, the ledger of
	// acts, the evaluation sets and runs - and the provenance of accepted AI values (AI-2). A model
	// and an agent are not duplicable, so they declare no Unique: a registration copied is a second
	// consent nobody gave, an agent copied a second budget on one account. A DUPLICATE skips both.
	{
		Name: "agent_models", Table: "agent_model", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"id"}, Duplicable: false,
		References: []Reference{{Field: "consent_by", Table: "account", Clearable: true}},
	},
	{
		Name: "agents", Table: "agent", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"id"}, Duplicable: false,
		References: []Reference{
			{Field: "account_id", Table: "account"},
			{Field: "owner_id", Table: "account"},
			{Field: "model_id", Table: "agent_model"},
			{Field: "approved_by", Table: "account", Clearable: true},
			{Field: "suspended_by", Table: "account", Clearable: true},
			{Field: "created_by", Table: "account", Clearable: true},
		},
	},
	{
		Name: "agent_halts", Table: "agent_halt", Whole: true, Later: true,
		Keys:       []string{"id"},
		References: []Reference{{Field: "set_by", Table: "account", Clearable: true}},
	},
	{
		Name: "agent_requests", Table: "agent_request", Whole: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "agent_id", Table: "agent"},
			{Field: "decided_by", Table: "account", Clearable: true},
		},
	},
	{
		Name: "agent_actions", Table: "agent_action", Whole: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{{Field: "agent_id", Table: "agent"}},
	},
	{
		Name: "agent_jobs", Table: "agent_job", Whole: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "agent_id", Table: "agent"},
			{Field: "started_by", Table: "account", Clearable: true},
		},
	},
	{
		Name: "agent_eval_cases", Table: "agent_eval_case", Whole: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "agent_id", Table: "agent"},
			{Field: "created_by", Table: "account", Clearable: true},
		},
	},
	{
		Name: "agent_eval_runs", Table: "agent_eval_run", Whole: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "agent_id", Table: "agent"},
			{Field: "run_by", Table: "account", Clearable: true},
		},
	},
	{
		Name: "ai_provenance", Table: "ai_provenance", Whole: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{{Field: "accepted_by", Table: "account", Clearable: true}},
	},
	// Approvals (migration 0275): a step waiting for people's yes, its decisions as the trail and a
	// person's delegation while away.
	{
		Name: "approvals", Table: "approval", Whole: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		References: []Reference{
			{Field: "item_id", Table: "work_item"},
			{Field: "requested_by", Table: "account", Clearable: true},
		},
	},
	{
		Name: "approval_decisions", Table: "approval_decision", Whole: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		// One answer per level and approver: a copy lands only under the approval's copy.
		Unique: []UniqueField{{Field: "level", Rule: UniqueSkip, Within: []string{"approval_id"}}},
		References: []Reference{
			{Field: "approval_id", Table: "approval"},
			{Field: "approver_id", Table: "account", Clearable: true},
			{Field: "on_behalf_of", Table: "account", Clearable: true},
		},
	},
	{
		Name: "approval_delegations", Table: "approval_delegation", Whole: true, Later: true, Keys: []string{"account_id"},
		References: []Reference{
			{Field: "account_id", Table: "account"},
			{Field: "delegate_id", Table: "account"},
		},
	},
	{
		Name: "satisfaction_ratings", Table: "satisfaction_rating", Whole: true, Later: true,
		Keys: []string{"id"}, Duplicable: true,
		Unique:     []UniqueField{{Field: "item_id", Rule: UniqueSkip}},
		References: []Reference{{Field: "item_id", Table: "work_item"}},
	},
	{
		Name: "reply_templates", Table: "reply_template", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"id"}, Duplicable: true, Unique: []UniqueField{{Field: "key", Rule: UniqueSkip}},
	},
	{
		Name: "entry_slas", Table: "entry_sla", Whole: true, Unmarked: true, Later: true, Keys: []string{"id"},
		Duplicable: true,
		Unique:     []UniqueField{{Field: "goal", Rule: UniqueSkip, Within: []string{"item_id"}}},
		References: []Reference{{Field: "item_id", Table: "work_item"}},
	},
	// An entry's OLA goals (migration 0310); the group is named, not referenced: a policy whose
	// group is gone measures nobody, and its records stay.
	{
		Name: "entry_olas", Table: "entry_ola", Whole: true, Unmarked: true, Later: true, Keys: []string{"id"},
		Duplicable: true,
		Unique:     []UniqueField{{Field: "goal", Rule: UniqueSkip, Within: []string{"item_id"}}},
		References: []Reference{{Field: "item_id", Table: "work_item"}},
	},
	// A hub's forge hooks and an entry's code links (migration 0282). The hook's secret is not a
	// column: it is derived from the installation key and the salt, so a restore on another
	// installation answers its forge only once the secret is drawn again.
	{
		Name: "code_hooks", Table: "code_hook", Whole: true, Unmarked: true, Later: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "hub_id", Table: "container"},
			{Field: "run_as", Table: "account"},
		},
	},
	{
		Name: "code_links", Table: "code_link", Whole: true, Unmarked: true, Later: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "item_id", Table: "work_item"},
			{Field: "hub_id", Table: "container"},
			{Field: "hook_id", Table: "code_hook"},
		},
	},
	// Requesters without an account (migration 0290, accepted.md B) and the entries they wrote on.
	{
		Name: "requesters", Table: "requester", Whole: true, Later: true, Keys: []string{"id"},
	},
	{
		Name: "requester_contacts", Table: "requester_contact", Whole: true, Later: true,
		Keys: []string{"requester_id", "item_id"},
		References: []Reference{
			{Field: "requester_id", Table: "requester"},
			{Field: "item_id", Table: "work_item"},
		},
	},
	// An entry's files in a store (migration 0283): the address, never the file.
	{
		Name: "file_links", Table: "file_link", Whole: true, Later: true, Keys: []string{"id"},
		References: []Reference{
			{Field: "item_id", Table: "work_item"},
			{Field: "added_by", Table: "account"},
		},
	},
	// A portal's organisations (migration 0294): names and mail domains, nobody's content.
	{
		Name: "requester_organisations", Table: "requester_organisation", Whole: true, Unmarked: true, Later: true,
		Keys: []string{"id"}, Duplicable: true, Unique: []UniqueField{{Field: "key", Rule: UniqueSkip}},
	},
	// An entry's status history (migration 0381, UC-GOL-04 check 11). Whole: a row carries no
	// change stamp the export could trust. A restore draws each row's `seq` anew and lets the first
	// archived row of an entry replace the stand-in its write of the entry left; an archive without
	// the file keeps the stand-in.
	{
		Name: "entry_status_changes", Table: "entry_status_change", Whole: true, Later: true,
		Keys: []string{"item_id", "seq"}, Duplicable: true,
		References: []Reference{{Field: "item_id", Table: "work_item"}},
	},
	// The workspace's sample content (migration 0384, user-experience.md §3.6): the mark only,
	// after every object it can name. Its object_id names a row of the table its kind says, so it
	// has no reference to remap, as a live document's head has none; a copy would name the
	// originals, so a DUPLICATE skips it.
	{
		Name: "sample_objects", Table: "sample_object", Whole: true, Later: true, Keys: []string{"key"},
	},
	// A person's stars (migration 0389, UC-WRK-37): one list per account, dated by its write and
	// removed only with its account, as a notification preference is. Its members name rows of
	// the tables their kinds say, so they have no reference to remap; a copy would name the
	// originals, so a DUPLICATE skips it.
	{
		Name: "account_stars", Table: "account_star", Later: true, Keys: []string{"account_id"},
		References: []Reference{{Field: "account_id", Table: "account"}},
	},
	// Last, and optional. It is the only file whose absence is a configuration rather than a
	// defect - and the only one a restore reads and deliberately does not write back, because the
	// live trail is a hash chain and an insert into the middle of one is not a restore but a
	// rewrite (audit.md §4).
	{Name: "audit", Table: "audit_log", Optional: true, Keys: []string{"seq"}},
}

// Entities is what an archive holds, in restore order.
func Entities() []Entity { return slices.Clone(entities) }

// notRestored is every entity an archive carries and a restore deliberately does not write back,
// and why.
//
// A map rather than a comment, for the reason `excluded` is one: the reasons are read by the test
// beside it and by anybody wondering where their data went. The difference between this list and
// that one is what happened at the other end - `excluded` is not in the archive at all, and this
// is in the archive and stays there.
var notRestored = map[string]string{
	// audit.md §3 makes the trail a hash chain: each entry carries the digest of the one before
	// it, and `:verify` walks that chain. Inserting last month's entries into the middle of
	// a live chain is not a restore, it is a rewrite - and "the trail cannot be rewritten" is the
	// property the whole audit surface rests on. The archive still carries it, which is what
	// `include_audit` was for: the evidence is readable where it was written down.
	"audit_log": "audit.md §3 - the live trail is a hash chain, and an insert into one is a rewrite",
}

// NotRestored answers what a restore reads and does not write back, and why.
func NotRestored() map[string]string { return maps.Clone(notRestored) }

// RestoredEntities are the entities a restore writes, in the order it writes them: a row's parents
// before the row, so that the files are applied in sequence without deferring a foreign key.
//
// The format's order with two changes. `work_items` names `media_objects` in `cover_media_id` and
// `accounts` in `avatar_media_id`, references the format writes forward (tenant-export.md §6) and
// the schema enforces immediately, so the media are applied first, after the tenant - they
// reference nothing else, which is what makes that free. The same
// order, reversed, is what a replace empties the tenant in, and there it takes the covered entries
// out before the media their `ON DELETE RESTRICT` would hold.
//
// The live documents come last, after every page and board (LiveDocument.go).
func RestoredEntities() []Entity {
	media, _ := FindEntityByTable("media_object")
	out := make([]Entity, 0, len(entities))
	var live []Entity
	for _, entity := range entities {
		if _, kept := notRestored[entity.Table]; kept || entity.Table == media.Table {
			continue
		}
		if entity.IsLiveDocument() {
			live = append(live, entity)
			continue
		}
		out = append(out, entity)
		if entity.Table == "tenant" {
			out = append(out, media)
		}
	}
	return append(out, live...)
}

// HasOwnIdentity reports an entity whose identity is a single `id` column of its own rather than a
// key made of references to other entities.
//
// It is the question DUPLICATE asks: an entity with an identity of its own needs a new one minted
// for the copy, and a join table's identity follows from the rows it joins - remap those and the
// key has changed by itself.
func (e Entity) HasOwnIdentity() bool {
	return len(e.Keys) == 1 && e.Keys[0] == "id"
}

// FindEntityByTable answers the entity whose rows come from that table.
//
// It exists because the deletion markers are written in the schema's vocabulary - the lifecycle
// records a tombstone against `work_item`, not against `work_items` - and an exporter turning
// those into archive lines has to cross from one naming to the other exactly once.
func FindEntityByTable(table string) (Entity, bool) {
	index := slices.IndexFunc(entities, func(e Entity) bool { return e.Table == table })
	if index < 0 {
		return Entity{}, false
	}
	return entities[index], true
}

// WholeEntities are the entities written complete in every archive, by name.
func WholeEntities() []string {
	var names []string
	for _, entity := range entities {
		if entity.Whole {
			names = append(names, entity.Name)
		}
	}
	return names
}

// FindEntity answers the entity of that name.
func FindEntity(name string) (Entity, bool) {
	index := slices.IndexFunc(entities, func(e Entity) bool { return e.Name == name })
	if index < 0 {
		return Entity{}, false
	}
	return entities[index], true
}

// excluded is every tenant-scoped table an archive deliberately leaves out, and why.
//
// It is a map rather than a comment because of the test beside it: every table the schema puts
// under row level security is in exactly one of the two lists, so a table added by a later
// migration turns the gate red until somebody decides which it is. "Nobody thought about it" is
// how a restore quietly loses a feature's data.
var excluded = map[string]string{ //nolint:gosec // G101: table names and prose, one of which is called access_token
	// §8.4, in as many words: no tokens or sessions are restored. Making credentials from an
	// archive valid again is a security risk, and the archive is the easier of the two places to
	// steal them from.
	"access_token":          "§8.4 - a restore does not make old credentials valid again",
	"session":               "§8.4 - a restore does not make old credentials valid again; a restored session is a stolen archive's way in",
	"session_refresh_token": "the session's refresh chain, §8.4's reasoning verbatim",
	"auth_attempt":          "the lockout ledger is about requests rather than about data, and its subjects are hashes of a live pepper",
	"account_mfa":           "§8.4 - a restored second factor would arm an authenticator nobody holds against an account somebody does",
	"account_recovery_code": "the factor's escape hatch, §8.4's reasoning verbatim: a restore does not make old credentials valid again",
	// The passwords before the current one (ADR-0068 §1). §8.4's reasoning in its strongest form:
	// the rows are password hashes and nothing else, they buy a restore nothing - the rule they
	// serve is "not one of your last n", which is a courtesy and not an entitlement - and an
	// archive that carried them would be a file worth stealing for what it says about passwords
	// somebody may still be using elsewhere.
	"account_password_history": "§8.4 - hashes of passwords that are no longer current; an archive that carried them would be worth stealing, and a restore needs none of them",
	"auth_pending":             "a half-finished sign-in lives minutes; restoring one would revive a credential that was already over",
	// A scratch copy (configuration.md §3): what it led to is in the configuration's versions,
	// which are archived; restoring one would set a stale copy beside a configuration it no longer
	// matches.
	"config_sandbox": "a scratch copy of the configuration; the versions its promotion wrote are archived, a stale copy is not worth restoring",
	"oauth_client":   "half a credential: its secret hash is keyed on a live pepper, and a restore must not silently re-open a third-party door (§8.4)",
	"oauth_grant":    "what somebody allowed an app is consent to a live door, not workspace content; the door is not restored, so neither is the consent",
	"oauth_code":     "a single-use credential with minutes of life, §8.4's reasoning verbatim",
	// The relying party, and oauth_client's reasoning in the other direction. The row
	// holds a client secret sealed under the source installation's key, which a restore
	// elsewhere cannot open - and restoring it silently would point a recovered workspace at a
	// live provider, so people could sign in to a copy nobody meant to be signed in to. An
	// administrator reconfigures it, which they must do anyway to type a secret nobody can read
	// back. The configuration events are in the trail, which is archived.
	"identity_provider": "§8.4 - a sealed client secret and a live door; a restore must not silently re-open somebody's single sign-on",
	// identity_provider's reasoning, one table further out: the link says which provider
	// vouched for a person, and a restore that re-created it while the provider itself was left out
	// would leave accounts bound to a door that is not there.
	"account_identity": "the link to a provider that a restore deliberately does not bring back",
	"oidc_flow":        "one browser round trip with minutes of life, oauth_code's reasoning verbatim",
	// Which hosts a workspace answers at is the installation's arrangement rather than the
	// workspace's data: restoring a workspace elsewhere must not claim a host the
	// installation it lands on does not answer at, and the canonical one is derived from the slug
	// there anyway.
	"tenant_host": "hosts belong to the installation that answers at them, not to the archive",
	// identity_provider's reasoning, pointing outwards instead of inwards. The row holds a
	// sealed API key a restore elsewhere cannot open, and - the worse half - a restored workspace
	// would start sending its content to a provider under a consent nobody gave again. Whether an
	// installation may transfer at all is the operator's confirmation, and a restore is exactly
	// the moment that question is being asked afresh. An administrator reconfigures it, which they
	// must do anyway to type a key nobody can read back; the configuration events are in the
	// trail, which is archived.
	"ai_provider": "§8.4 - a sealed key and a live outbound door; a restore must not resume sending a workspace's content to a provider under a consent nobody gave again",
	// The workspace's choice of AI source carries consent: choosing an offered model is the
	// consent to send to it. ai_provider's reasoning applies whole - and a choice restored onto an
	// installation that offers other models would point at nothing anyway. The workspace's
	// narrowing of the sources it may use is not here but in the archived workspace settings,
	// because a restore must never widen what an administrator restricted.
	"ai_source": "§8.4 - the choice is the consent to an offered model; a restore must not resume sending under a consent nobody gave again",
	// A read receipt: that a person saw the notice that their objection to AI stopped taking
	// effect. The objection itself and the workspace's position are archived; a restore without
	// the receipt tells the person again, which harms nobody, while one with it could hide a notice
	// about a position taken after the archive was made.
	"ai_objection_notice": "a read receipt of a notice; without it a restored workspace tells a person once more, which harms nobody",
	// A notice of a change of the workspace's address for a member without an email address. Hosts
	// belong to the installation, not the archive; a restore elsewhere answers at another address.
	"blocked_domain":        "a block is the installation's, kept from every workspace; a restore elsewhere carries no domain to block",
	"address_change_notice": "hosts belong to the installation; a restored workspace answers wherever it is restored, and an old notice would name an address that is not its",
	// A working note rather than a record. What an accepted suggestion did is in the
	// entry's own history - or is the template or rule it created - which the archive carries; what
	// a proposal was about is a state of an entry, or a sentence somebody typed into an editor, that
	// a restore months later has anyway left behind. Restoring one would offer somebody a proposal
	// about something that no longer says what it said - and it ages out in thirty days in the live
	// system for that same reason.
	"ai_suggestion": "a proposal about a state of an entry or a draft somebody asked for, which a restore has already left behind; what was accepted is in the workspace itself",
	// The material of one job, held for minutes: the job that reads it deletes it, and a
	// restore that brought one back would revive a question nobody is waiting on the answer to.
	"ai_request": "a job's material with minutes of life, deleted by the job that reads it; a restored one would be a question nobody asked twice",
	// Derived, and derived from something the archive does carry. An embedding is a
	// function of an entry's title and notes under one model; restoring vectors would restore
	// them under whatever model produced them, into an installation that may run another - and
	// vectors from two models are not comparable, which is the one failure the store exists to
	// avoid. The entries come back and the embedding job re-derives them.
	// Derived from the notes and comments the archive carries: the restore's write of each rebuilds
	// it through the triggers of migration 0220.
	"entry_reference":      "the references texts hold, rebuilt from the notes and comments the archive carries",
	"page_reference":       "the references a page's body holds, rebuilt by the trigger as each page is restored",
	"whiteboard_reference": "the references a board's scene holds, rebuilt by the trigger as each board is restored",
	"cmdb_intake_seen":     "the signatures of the last minutes' alert deliveries, kept only to refuse a replay",
	"code_delivery_seen":   "the digests of the last days' forge deliveries, kept only to refuse a repeat",
	// Written by the trigger of migration 0218 from the entry's custom fields, which the archive
	// carries: the restore's write of each entry rebuilds it.
	"entry_field_value": "a typed projection of the custom fields the entries carry, rebuilt by the trigger as each entry is restored",
	// The slim entry's side tables (F-10, migration 0234): the entry's record carries them under
	// the keys of its former columns, and the restore's write of each entry writes them back.
	"work_item_announcement": "the entry's announcement moments, carried in the entry's own record and restored with it",
	"work_item_flow":         "the entry's flow moments, carried in the entry's own record and restored with it",
	"work_item_retention":    "what a retention run marked on the entry, carried in the entry's own record and restored with it",
	// Migration 0299: counts kept between reads and the bookkeeping that says when they stop
	// answering. A restore writes its entries, every write records itself, and the first read
	// counts again.
	"collection_figure":           "a collection's count kept between reads, counted again by the first read after a restore",
	"collection_figure_touch":     "the record that a collection changed, written by the trigger as each entry is restored",
	"collection_figure_stamp":     "the folded records of a collection's changes, which only order kept counts within one installation",
	"item_embedding":              "a derived vector, re-computed from the entries the archive does carry, and not comparable across models",
	"sync_device":                 "a device registration carries a push token, and §8.4's reasoning covers it",
	"jumble_intake":               "the intake token's hash is a credential store, and §8.4's reasoning covers it: a restored address would open the inbox to whoever held the old token",
	"mail_setting":                "the intake's name is unique on one installation and its mailbox credentials are sealed under its key; restored elsewhere the name may be another workspace's - the intake is set up again on the page",
	"mail_undeliverable":          "a mark the installation's own mail server left on an address it refused for good; another server may take it, and a mark left out is only a send tried again and marked again",
	"mail_receipt":                "a 30-day log of what the intake received; the messages it describes are archived as the entries and jumble entries they became, and an address's own copy carries its log as a section",
	"mailbox":                     "a mailbox's secret is sealed under one installation's key and opens nowhere else; restored elsewhere it would sign in to nothing - the mailbox is connected again on the page",
	"mailbox_authorization":       "a connection waiting ten minutes for a provider's answer; the browser that would bring it is gone by the time anything is restored",
	"ldap_directory":              "the bind password is sealed under one installation's key and opens nowhere else; restored elsewhere it would bind to nothing - the directory is set up again on the page, and the people it holds keep their identifiers",
	"calendar_push":               "a calendar push's grant is sealed under one installation's key and opens nowhere else; restored elsewhere it would write nothing - its owner connects the feed again",
	"calendar_push_event":         "what a push wrote at the provider, which only that push's grant reaches; a push connected again writes its feed anew",
	"calendar_push_authorization": "a connection waiting ten minutes for a provider's answer; the browser that would bring it is gone by the time anything is restored",
	"file_store_connection":       "a file store connection's grant is sealed under one installation's key and opens nowhere else; restored elsewhere it would sign in to nothing - its owner connects the store again",
	"media_lock":                  "a document server's hold on a file for thirty minutes; the editing session that took it is gone by the time anything is restored",
	"document_server":             "the document server is an origin outside the installation that the workspace's files are sent to; restored elsewhere it may not reach that server or be trusted by it - it is chosen again on the workspace's settings page",
	"file_store_authorization":    "a connection waiting ten minutes for a store's answer; the browser that would bring it is gone by the time anything is restored",
	"satisfaction_link":           "a resolution mail's one-time rating link, a credential for 30 days; restored it would let an old mail rate again - the next resolution mails a new one; an address's own copy carries its links, without the token, as a section",
	"chat_bot":                    "a chat bot's token is sealed under one installation's key and opens nowhere else; restored elsewhere it would read no room - it is seated again on the hub",
	"chat_link":                   "a person's link to a chat account goes with its bot, which is not archived; a bot seated again is linked again by `!link`",
	"voice_setting":               "the voice settings name a skill registered with Amazon for one installation's endpoint; restored elsewhere they would answer a skill that does not call there - they are set again on the page",
	"voice_alias":                 "the spoken names go with the voice settings and name places by identifier; they are set again with them",
	// §8.4, the automation half. A restored run log would describe runs of a period that is being
	// replayed without firing anything, which is a record of things that did not happen.
	"rule_run": "§8.4 - no automation fires during a restore, so its run log would be fiction",
	// The moments the relative-date rules owe. Derived from the entries and the rules, both
	// of which the archive carries, and every one of them is a moment in the *source* system's
	// future - a restore months later would owe a night that has long passed. The rules themselves
	// are restored; what they owe is worked out again from the anchors, as it always is.
	"rule_occurrence": "§8.4 - a debt owed at a moment in the source system's future; the rules are restored, what they owe is recomputed",
	// A running clock, like an occurrence: its subject is named per purpose, which no remap can
	// follow, and its moment is the source system's. The restore arms each live clock again from
	// its purpose's records, which the archive carries (backup.ClockRearmer).
	"durable_timer":     "§8.4 - a clock is re-armed from its purpose's records after the restore, not copied",
	"webhook_delivery":  "§8.4 - nothing is re-delivered",
	"outbox_event":      "§8.4 - the archive's outbox is not imported",
	"event_consumption": "the outbox's companion; without the outbox it says nothing",
	"notification":      "a notification announces a change; restoring one announces last month's",
	// Guards and counters that are about requests rather than about data.
	"idempotency_key":       "a replay guard for requests that were over before the archive was written",
	"public_form_challenge": "a public form's spent challenges, which expire within minutes",
	"sync_op_log":           "the same, for the sync push - a 30-day window, not data",
	"usage_record":          "the operator's billing ledger rather than the tenant's data",
	"quota_reached":         "the mark that a crossing was told to the installation's platform, about the live system rather than the tenant's data",
	// The cursor and the markers of the live system. Restoring them would hand devices numbers
	// that no longer mean anything.
	"change_log": "the offline cursor; its sequence numbers belong to the database that issued them",
	// The clock each field was last written under. A restore rewrites every row without
	// change log entries and forces every device to resynchronise from scratch (B-5), and a
	// field with no clock loses to the first device that writes it - which is the rule for a
	// field nobody stamped, and the right one for a workspace whose history was just replaced.
	"field_clock": "the merge's bookkeeping; a restored workspace starts unstamped, as an installation does",
	"tombstone":   "carried as DELETE lines inside each entity's file, which is what makes a chain complete",
	// The compliance machinery. Each of these is a live case with a deadline or an attestation,
	// and a restored copy would revive a clock that has already run out.
	"audit_anchor":         "it attests to the chain in the live audit log, not to a copy of one",
	"audit_pseudonym":      "the result of an erasure over a trail that is never written back; carrying it would let a restore reinstate a name, or remove one it did not",
	"data_subject_request": "a case with a legal deadline; a restored one revives a deadline that has passed",
	"erasure_kept":         "part of the case it belongs to, which an archive leaves out",
	"privacy_incident":     "the same reasoning: an incident is handled once",
	// The backup system's own bookkeeping. An archive describing the runs that produced it would
	// be a mirror facing a mirror.
	"backup_target":    "an egress channel and a sealed credential; a restore must not silently recreate one",
	"backup_schedule":  "the backup system's own bookkeeping",
	"backup_run":       "the backup system's own bookkeeping",
	"restore_run":      "the backup system's own bookkeeping",
	"import_run":       "the import's own bookkeeping: what was asked and reported, never what landed - that is in the rows",
	"retention_run":    "the retention engine's own bookkeeping",
	"retention_cursor": "the retention engine's place in its reads; a restore starts again from the beginning",
	// A rule that says EXPORT_THEN_DELETE names a backup target, and a backup target is
	// deliberately not restored - "an egress channel and a sealed credential; a restore must not
	// silently recreate one". A rule carried back without it would either refuse the insert or,
	// worse, become a plain deletion whose export half is gone. `retention_policy` is archived
	// because it is only a period: it removes nothing on its own.
	"retention_rule":   "a rule that can delete, pointing at an egress channel a restore does not recreate",
	"deletion_journal": "§7 - the journal is applied to a restore rather than restored by one",
	// UC-WRK-29 check 6: an archive is read by whoever holds the target, an administrator among
	// them, and who acknowledged whom is the business of the two people alone. The copy a person
	// gets of their own data is theirs, and carries the kudos they gave and received as a section
	// of its own (Request.Sections, data-protection.md §4) - never as an entity of this format.
	"kudos": "who acknowledged whose completion is the two people's alone, and an archive is an administrator's to read (UC-WRK-29 check 6); the person's own copy carries theirs as a section",
	// And the one row-level-secured table that is nobody's data: the system-defined capability
	// profiles every tenant may read and none may write. They come with the installation, and a
	// restore that carried its own copy would be a restore that could contradict it.
	"item_capability_profile": "installation-wide and system-defined; it arrives with the build, not with the data",
}

// ExcludedTables answers what an archive leaves out and why. The reasons are read by the test that
// keeps the two lists total, and by anybody wondering where their table went.
func ExcludedTables() map[string]string { return maps.Clone(excluded) }

// String makes an entity printable in a test failure without spelling out both names by hand.
func (e Entity) String() string { return fmt.Sprintf("%s (%s)", e.Name, e.Table) }
