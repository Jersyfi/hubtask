// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package archive

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

func upsert(id string) Record {
	return Record{ID: id, Op: OpUpsert, UpdatedAt: snapshot(), Data: map[string]any{"title_length": 4}}
}

func lines(records ...Record) func(func(Record) error) error {
	return func(yield func(Record) error) error {
		for _, record := range records {
			if err := yield(record); err != nil {
				return err
			}
		}
		return nil
	}
}

func TestRecordsSurviveTheRoundTripInOrder(t *testing.T) {
	written := []Record{
		upsert("a"),
		{ID: "b", Op: OpDelete, UpdatedAt: snapshot()},
		{ID: "c", Op: OpUpsert, UpdatedAt: snapshot(), Data: map[string]any{"x": "y"},
			Blobs: []Blob{{Digest: strings.Repeat("ab", 32), Bytes: 12}}},
	}

	var file bytes.Buffer
	count, err := WriteRecords(&file, lines(written...))
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	if count != 3 {
		t.Fatalf("count %d, want 3", count)
	}

	var read []Record
	if err := ReadRecords(&file, func(r Record) error { read = append(read, r); return nil }); err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(read) != 3 {
		t.Fatalf("read %d records", len(read))
	}
	for i := range written {
		if read[i].ID != written[i].ID || read[i].Op != written[i].Op {
			t.Fatalf("record %d: %+v, want %+v", i, read[i], written[i])
		}
	}
	if read[2].Blobs[0].Digest != written[2].Blobs[0].Digest {
		t.Fatalf("blob lost: %+v", read[2])
	}
}

// One line per record is the property the whole format rests on: a writer never holds the file.
func TestOneRecordIsOneLine(t *testing.T) {
	var file bytes.Buffer
	if _, err := WriteRecords(&file, lines(upsert("a"), upsert("b"))); err != nil {
		t.Fatalf("write: %v", err)
	}

	if got := strings.Count(strings.TrimRight(file.String(), "\n"), "\n"); got != 1 {
		t.Fatalf("%d newlines between two records:\n%s", got, file.String())
	}
	if strings.HasPrefix(file.String(), "[") {
		t.Fatal("the file is a JSON array, not JSON Lines")
	}
}

// A tombstone carries no content, and the reason is not tidiness: the fields of a row being
// deleted are exactly the personal data an erasure was meant to remove.
func TestATombstoneCarriesNoContent(t *testing.T) {
	withData := Record{ID: "a", Op: OpDelete, UpdatedAt: snapshot(), Data: map[string]any{"title": "buy milk"}}

	if err := withData.Validate(); err == nil {
		t.Fatal("a tombstone carrying a payload was accepted")
	}
	if got := detail(t, withData.Validate()); got != CodeRecordInvalid {
		t.Fatalf("detail code %q", got)
	}

	withBlob := Record{ID: "a", Op: OpDelete, UpdatedAt: snapshot(), Blobs: []Blob{{Digest: strings.Repeat("a", 64)}}}
	if err := withBlob.Validate(); err == nil {
		t.Fatal("a tombstone referencing a medium was accepted")
	}
}

func TestValidateRefusesWhatCannotBeApplied(t *testing.T) {
	cases := map[string]Record{
		"id":         {Op: OpUpsert, UpdatedAt: snapshot(), Data: map[string]any{}},
		"op":         {ID: "a", Op: "MAYBE", UpdatedAt: snapshot(), Data: map[string]any{}},
		"updated_at": {ID: "a", Op: OpUpsert, Data: map[string]any{}},
		"data":       {ID: "a", Op: OpUpsert, UpdatedAt: snapshot()},
		"blobs.sha256": {ID: "a", Op: OpUpsert, UpdatedAt: snapshot(), Data: map[string]any{},
			Blobs: []Blob{{Digest: "../../etc/passwd"}}},
	}

	for reason, record := range cases {
		t.Run(reason, func(t *testing.T) {
			if err := record.Validate(); err == nil {
				t.Fatalf("%s was accepted", reason)
			}
		})
	}
}

// A digest becomes a key at somebody else's storage. It is checked rather than trusted, for the
// reason the storage port refuses a key that tries to leave its namespace.
func TestADigestIsSixtyFourHexCharactersOrItIsNotAnAddress(t *testing.T) {
	for _, bad := range []string{"", "AB" + strings.Repeat("c", 62), strings.Repeat("a", 63),
		strings.Repeat("a", 65), "../" + strings.Repeat("a", 61)} {
		if looksLikeDigest(bad) {
			t.Fatalf("%q was accepted as a content address", bad)
		}
	}
	if !looksLikeDigest(strings.Repeat("0123456789abcdef", 4)) {
		t.Fatal("a real digest was refused")
	}
}

func TestAnUnknownFieldInALineIsRefused(t *testing.T) {
	file := strings.NewReader(`{"id":"a","op":"UPSERT","updated_at":"2026-08-26T03:00:00Z","smuggled":1}` + "\n")

	err := ReadRecords(file, func(Record) error { return nil })
	if err == nil {
		t.Fatal("an unknown field was accepted")
	}
	if got := detail(t, err); got != CodeRecordUnreadable {
		t.Fatalf("detail code %q", got)
	}
}

func TestAWriteThatFailsValidationStopsAtTheBadLine(t *testing.T) {
	var file bytes.Buffer

	count, err := WriteRecords(&file, lines(upsert("a"), Record{ID: "", Op: OpUpsert, UpdatedAt: time.Now()}))
	if err == nil {
		t.Fatal("an invalid record was written")
	}
	if count != 1 {
		t.Fatalf("count %d, want the one good line", count)
	}
}

// The list of entities and the list of exclusions have to be total over the schema. A table added
// by a later migration turns this red until somebody decides which of the two it is - "nobody
// thought about it" is how a restore quietly loses a feature's data.
func TestEveryTenantScopedTableIsEitherArchivedOrDeliberatelyNot(t *testing.T) {
	schema, err := os.ReadFile("../../../db/schema.sql")
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}

	archived := map[string]bool{}
	for _, entity := range Entities() {
		if archived[entity.Table] {
			t.Errorf("%s is archived twice", entity.Table)
		}
		archived[entity.Table] = true
	}

	for _, table := range tenantScopedTables(t, string(schema)) {
		_, isExcluded := excluded[table]
		switch {
		case archived[table] && isExcluded:
			t.Errorf("%s is both archived and excluded - decide", table)
		case !archived[table] && !isExcluded:
			t.Errorf("%s is under row level security and in neither list: archive it, or say in "+
				"excluded why an archive leaves it out", table)
		}
	}

	// And nothing in either list that the schema does not have, which is how a table renamed by a
	// migration is caught rather than silently skipped.
	all := tenantScopedTables(t, string(schema))
	for table := range excluded {
		if !slices.Contains(all, table) {
			t.Errorf("excluded names %s, which is not a tenant-scoped table", table)
		}
	}
	for _, entity := range Entities() {
		if !slices.Contains(all, entity.Table) {
			t.Errorf("%s names %s, which is not a tenant-scoped table", entity, entity.Table)
		}
	}
}

// tenantScopedTables reads what the schema itself puts under row level security: the array
// 0001_init loops over, plus the handful that declare their own policy because a loop cannot -
// the partitioned ones, and the ones whose policy is not a plain comparison against the tenant.
//
// Reading the schema rather than keeping a second list is the point: the second list is the one
// that goes stale, and a stale list here means a table that is silently in neither.
func tenantScopedTables(t *testing.T, schema string) []string {
	t.Helper()

	block := regexp.MustCompile(`(?s)FOREACH t IN ARRAY ARRAY\[(.*?)\]`).FindStringSubmatch(schema)
	if block == nil {
		t.Fatal("the row level security loop is no longer recognisable in db/schema.sql")
	}
	var tables []string
	for _, quoted := range regexp.MustCompile(`'([a-z_]+)'`).FindAllStringSubmatch(block[1], -1) {
		tables = append(tables, quoted[1])
	}
	for _, named := range regexp.MustCompile(`ALTER TABLE ([a-z_]+) ENABLE ROW LEVEL SECURITY`).
		FindAllStringSubmatch(schema, -1) {
		if !slices.Contains(tables, named[1]) {
			tables = append(tables, named[1])
		}
	}
	if len(tables) < 20 {
		t.Fatalf("only %d tenant-scoped tables found - the pattern no longer matches", len(tables))
	}
	return tables
}

// Restore order is part of the format: a row's parents come first, so that a restore applies the
// files in sequence without deferring foreign keys.
func TestParentsComeBeforeChildren(t *testing.T) {
	position := map[string]int{}
	for i, entity := range Entities() {
		position[entity.Name] = i
	}

	for child, parent := range map[string]string{
		"work_items":       "containers",
		"buckets":          "containers",
		"comments":         "work_items",
		"item_labels":      "labels",
		"item_members":     "accounts",
		"item_attachments": "media_objects",
		"reminders":        "work_items",
		"memberships":      "accounts",
		"containers":       "tenants",
	} {
		if position[parent] >= position[child] {
			t.Errorf("%s (%d) is written before its parent %s (%d)",
				child, position[child], parent, position[parent])
		}
	}
}

// The format writes media_objects after accounts and work_items, and account.avatar_media_id and
// work_item.cover_media_id are immediate foreign keys into it. A restore applies the media first, and
// the live documents last, once it is settled which pages and boards own them; everything else keeps
// the format's order.
func TestARestoreAppliesTheMediaBeforeThoseThatShowThem(t *testing.T) {
	var written, restored, live []string
	for _, entity := range Entities() {
		if _, kept := NotRestored()[entity.Table]; !kept {
			written = append(written, entity.Name)
		}
		if entity.IsLiveDocument() {
			live = append(live, entity.Name)
		}
	}
	for _, entity := range RestoredEntities() {
		restored = append(restored, entity.Name)
	}

	if len(live) != 3 || !slices.Equal(restored[len(restored)-3:], live) {
		t.Errorf("a restore ends with %v, want the live documents %v", restored[len(restored)-3:], live)
	}
	for _, showing := range []string{"accounts", "work_items"} {
		if slices.Index(restored, "media_objects") > slices.Index(restored, showing) {
			t.Fatalf("a restore writes media_objects after %s: %v", showing, restored)
		}
	}
	placed := func(name string) bool { return name == "media_objects" || slices.Contains(live, name) }
	moved := slices.DeleteFunc(slices.Clone(restored), placed)
	kept := slices.DeleteFunc(slices.Clone(written), placed)
	if !slices.Equal(moved, kept) || len(restored) != len(written) {
		t.Errorf("the restore order is %v, want the format's %v with only the media and the live documents moved",
			restored, written)
	}
}

func TestOnlyTheAuditTrailIsOptional(t *testing.T) {
	for _, entity := range Entities() {
		if entity.Optional && entity.Name != "audit" {
			t.Errorf("%s is optional; only the audit trail is (backup-restore.md §7)", entity)
		}
	}
	audit, found := FindEntity("audit")
	if !found || !audit.Optional {
		t.Fatal("the audit trail is not the optional entity")
	}
	if last := Entities()[len(Entities())-1]; last.Name != "audit" {
		t.Fatalf("the optional file is not written last: %s", last)
	}
}

func TestEveryExclusionSaysWhy(t *testing.T) {
	for table, reason := range ExcludedTables() {
		if len(reason) < 20 {
			t.Errorf("%s is excluded with %q, which is not a reason", table, reason)
		}
	}
}

// An entity is a delta only if its table can say when a row changed. The split is a property of
// the schema rather than a preference, so it is checked against the schema: a migration that gives
// a join table an `updated_at` should let it become a delta, and one that takes a change stamp away
// must not leave an entity claiming to be one.
func TestOnlyEntitiesThatCanDateAChangeAreDeltas(t *testing.T) {
	schema, err := os.ReadFile("../../../db/schema.sql")
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}

	// The columns that move when a row changes. `created_at` is deliberately not among them: a
	// creation stamp cannot tell an edit from silence, and `deleted_at` on its own says only that
	// a row went.
	stamps := []string{"updated_at", "edited_at", "occurred_at", "processed_at"}

	for _, entity := range Entities() {
		body := tableBody(t, string(schema), entity.Table)
		canDate := false
		for _, stamp := range stamps {
			if regexp.MustCompile(`(?m)^\s{2}` + stamp + `\s`).MatchString(body) {
				canDate = true
			}
		}
		switch {
		case entity.Unmarked && !entity.Whole:
			t.Errorf("%s loses its deletions without a marker and is written as a delta - an "+
				"incremental would bring a deleted row back", entity)
		case entity.Unmarked && !canDate:
			t.Errorf("%s is marked Unmarked, and %s cannot date a change - plain Whole says it",
				entity, entity.Table)
		case entity.Whole && canDate && !entity.Unmarked:
			t.Errorf("%s is written whole, and %s can date a change - it could be a delta",
				entity, entity.Table)
		case !entity.Whole && !canDate:
			t.Errorf("%s is written as a delta, and %s has no column that moves when a row "+
				"changes - an incremental would quietly lose an edit", entity, entity.Table)
		}
	}
}

func tableBody(t *testing.T, schema, table string) string {
	t.Helper()

	match := regexp.MustCompile(`(?s)CREATE TABLE ` + table + ` \((.*?)\n\);`).FindStringSubmatch(schema)
	if match == nil {
		t.Fatalf("no CREATE TABLE %s in db/schema.sql", table)
	}
	return match[1]
}

// The entities written whole are the small ones. A join table or a handful of configuration rows
// costs nothing to repeat in every archive; a table of work items would.
func TestTheWholeEntitiesAreTheSmallOnes(t *testing.T) {
	for _, name := range []string{"work_items", "containers", "comments", "activity_entries"} {
		entity, found := FindEntity(name)
		if !found {
			t.Fatalf("no entity %s", name)
		}
		if entity.Whole {
			t.Errorf("%s is written whole in every archive - that is the table that grows", entity)
		}
	}
	if len(WholeEntities()) == 0 {
		t.Fatal("no entity is written whole, and the join tables cannot date a change")
	}
}

// The deletion markers are written in the schema's vocabulary, and crossing to the archive's is
// something that has to work for every entity that can be deleted.
func TestATombstonesTableNameFindsItsEntity(t *testing.T) {
	for _, table := range []string{"work_item", "container", "comment", "label"} {
		entity, found := FindEntityByTable(table)
		if !found {
			t.Fatalf("a tombstone against %s finds no entity", table)
		}
		if entity.Table != table {
			t.Fatalf("%s found %s", table, entity)
		}
	}
	if _, found := FindEntityByTable("access_token"); found {
		t.Fatal("an excluded table found an entity")
	}
}

// The declarations a restore reads: every entity says what identifies its rows, and every
// reference points at an entity the archive actually carries. A reference to something outside the
// archive would be a remap a DUPLICATE restore could not perform.
func TestEveryEntityDeclaresItsIdentity(t *testing.T) {
	for _, entity := range Entities() {
		if len(entity.Keys) == 0 {
			t.Errorf("%s does not say what identifies its rows", entity)
		}
		for _, key := range entity.Keys {
			if key == "tenant_id" {
				t.Errorf("%s has tenant_id in its key; the tenant comes from the scope", entity)
			}
		}
		for _, reference := range entity.References {
			if _, known := FindEntityByTable(reference.Table); !known {
				t.Errorf("%s references %s, which no archive carries", entity, reference.Table)
			}
		}
	}
}

// A duplicable entity has to have something to remap or something to mint, or duplicating it means
// writing the same row twice under the same key - which is not a duplicate but a no-op.
func TestADuplicableEntityCanActuallyBeDuplicated(t *testing.T) {
	for _, entity := range Entities() {
		if !entity.Duplicable {
			continue
		}
		if entity.HasOwnIdentity() {
			continue
		}
		keysAreReferences := 0
		for _, key := range entity.Keys {
			for _, reference := range entity.References {
				if reference.Field == key {
					keysAreReferences++
				}
			}
		}
		if keysAreReferences == 0 {
			t.Errorf("%s is duplicable and its key is neither its own nor a reference", entity)
		}
	}
}

// The identities a restore mints have to be identities the format can carry.
func TestAnEntityWithItsOwnIdentitySaysSo(t *testing.T) {
	for _, entity := range Entities() {
		own := len(entity.Keys) == 1 && entity.Keys[0] == "id"
		if entity.HasOwnIdentity() != own {
			t.Errorf("%s disagrees with itself about having its own identity", entity)
		}
	}
}

// A field that names its target by key is a word a restore carries unchanged, so it has to name a
// column that picks one row of an entity written before it - and it may not also be declared a
// Reference, where the DUPLICATE remap would put a key through the identity derivation.
func TestAReferenceByKeyNamesOneRowOfAnEarlierEntity(t *testing.T) {
	position := map[string]int{}
	for i, entity := range RestoredEntities() {
		position[entity.Table] = i
	}

	for _, entity := range Entities() {
		for _, named := range entity.ByKey {
			target, known := FindEntityByTable(named.Table)
			if !known {
				t.Errorf("%s.%s names %s, which the archive does not hold", entity.Table, named.Field, named.Table)
				continue
			}
			if position[named.Table] >= position[entity.Table] {
				t.Errorf("%s.%s names %s, which a restore writes after it", entity.Table, named.Field, named.Table)
			}
			picksOne := slices.Contains(target.Keys, named.Key) ||
				slices.ContainsFunc(target.Unique, func(u UniqueField) bool { return u.Field == named.Key })
			if !picksOne {
				t.Errorf("%s.%s compares with %s.%s, which is neither a key nor a declared uniqueness",
					entity.Table, named.Field, named.Table, named.Key)
			}
			if slices.ContainsFunc(entity.References, func(r Reference) bool { return r.Field == named.Field }) {
				t.Errorf("%s.%s is declared both by key and as a reference the remap rewrites",
					entity.Table, named.Field)
			}
		}
	}
}

// An entity the oldest archive in the repository does not carry must be Later: otherwise the
// Reader refuses that archive - and every archive written before the entity was added - as one
// somebody added a file to, and no backup from an earlier release restores. The full import is
// test/backup's TestTheGoldenArchivesImport; this holds the rule without a container.
func TestAnEntityTheOldestArchiveLacksIsMarkedLater(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "test", "backup", "golden", "v1", ManifestName))
	if err != nil {
		t.Fatalf("reading the golden manifest: %v", err)
	}
	manifest, err := ReadManifest(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decoding the golden manifest: %v", err)
	}
	carried := map[string]bool{}
	for _, file := range manifest.Files {
		carried[file.Path] = true
	}
	for _, entity := range Entities() {
		if !entity.Later && !entity.Optional && !carried[DataName(entity.Name)] {
			t.Errorf("%s is not in the oldest archive and not Later: that archive no longer reads", entity.Name)
		}
	}
}
