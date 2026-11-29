// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package importer

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/importer"
	domain "github.com/Jersyfi/hubtask/core/domain/model/importer"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

var (
	hub    = shared.MustParseID("0192f000-0000-7000-8000-00000000000b")
	digest = "3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	actor  = shared.MustParseID("0192f000-0000-7000-8000-00000000000d")
)

func source(t *testing.T, csv string, mapping map[string]string) repository.Source {
	t.Helper()
	return repository.Source{
		Content: strings.NewReader(csv), Hub: hub, Digest: digest, Mapping: mapping,
		Now: time.Date(2026, 9, 16, 10, 0, 0, 0, time.UTC), Actor: actor, Zone: "Europe/Berlin", Language: "de",
	}
}

const sample = `title,notes,due,completed,labels,bucket,parent
Write the reference,"With a comma, and ""quotes""",2026-09-20,no,docs;api,Doing,
Draw the diagram,,2026-09-21 14:30,yes,docs,Done,Write the reference
Ship it,,,,,Done,2
`

// UC-IMP-01 checks 1 and 3: one collection named after the file, an entry per row; each bucket a
// board column, each label a label, a parent by title or by row number.
func TestACsvBecomesOneCollectionWithItsTree(t *testing.T) {
	result, err := CSV{}.Convert(context.Background(), source(t, sample, nil))
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Refused) != 0 {
		t.Fatalf("refused: %+v", result.Refused)
	}
	counts := map[string]int{}
	for entity, records := range result.Records {
		counts[entity] = len(records)
	}
	want := map[string]int{"containers": 1, "buckets": 2, "labels": 2, "work_items": 3, "item_labels": 3}
	for entity, n := range want {
		if counts[entity] != n {
			t.Errorf("%s: %d records, want %d (all: %v)", entity, counts[entity], n, counts)
		}
	}
	collection := result.Records["containers"][0].Data
	if collection["type"] != "COLLECTION" || collection["parent_id"] != hub.String() || collection["name"] != "Imported" {
		t.Errorf("collection = %v", collection)
	}
	// Named after the file where one is known: two files are two collections.
	named := source(t, sample, nil)
	named.Name = "errands"
	fromFile, err := CSV{}.Convert(context.Background(), named)
	if err != nil {
		t.Fatal(err)
	}
	if got := fromFile.Records["containers"][0].Data["name"]; got != "errands" {
		t.Errorf("the collection is named %v, want the file's name", got)
	}
	if fromFile.Records["containers"][0].ID == result.Records["containers"][0].ID {
		t.Error("a collection named differently is a different collection")
	}
	items := result.Records["work_items"]
	first, second, third := items[0].Data, items[1].Data, items[2].Data
	if first["title"] != "Write the reference" || first["notes"] != `With a comma, and "quotes"` {
		t.Errorf("first = %v", first)
	}
	// A date without a time is an all-day due date in the actor's zone.
	if first["due_date_only"] != true || first["due_time_zone"] != "Europe/Berlin" || first["due_at"] != "2026-09-19T22:00:00Z" {
		t.Errorf("first due = %v %v %v", first["due_at"], first["due_date_only"], first["due_time_zone"])
	}
	// A date with a time is the instant, read in the actor's zone.
	if second["due_date_only"] != false || second["due_at"] != "2026-09-21T12:30:00Z" || second["is_completed"] != true {
		t.Errorf("second = %v", second)
	}
	// The parent by title, and by row number; the path materialised from the parent's, and the
	// depth counted from 1 at the top, as every other door counts it.
	if first["depth"] != 1 {
		t.Errorf("first depth = %v, want 1", first["depth"])
	}
	if second["parent_id"] != first["id"] || second["depth"] != 2 || !strings.HasPrefix(second["path"].(string), first["path"].(string)) {
		t.Errorf("second parent = %v %v %v", second["parent_id"], second["depth"], second["path"])
	}
	if third["parent_id"] != first["id"] {
		t.Errorf("a parent by row number: %v", third["parent_id"])
	}
	// Done is the done bucket.
	var done bool
	for _, bucket := range result.Records["buckets"] {
		if bucket.Data["name"] == "Done" && bucket.Data["is_done_bucket"] == true {
			done = true
		}
	}
	if !done {
		t.Error("the Done bucket is the done bucket")
	}
	if first["content_language"] != "de" || first["created_by"] != actor.String() {
		t.Errorf("provenance = %v %v", first["content_language"], first["created_by"])
	}
}

func TestIdentitiesAreDerivedSoTheSameFileLandsTwiceAsOnce(t *testing.T) {
	once, _ := CSV{}.Convert(context.Background(), source(t, sample, nil))
	again, _ := CSV{}.Convert(context.Background(), source(t, sample, nil))
	if once.Records["work_items"][0].ID != again.Records["work_items"][0].ID {
		t.Error("the same row of the same file into the same hub is the same identity")
	}
	other := source(t, sample, nil)
	other.Digest = "another"
	different, _ := CSV{}.Convert(context.Background(), other)
	if once.Records["work_items"][0].ID == different.Records["work_items"][0].ID {
		t.Error("another file is another identity")
	}
	elsewhere := source(t, sample, nil)
	elsewhere.Hub = shared.MustParseID("0192f000-0000-7000-8000-0000000000ab")
	moved, _ := CSV{}.Convert(context.Background(), elsewhere)
	if once.Records["work_items"][0].ID == moved.Records["work_items"][0].ID {
		t.Error("the same file into another hub is another identity")
	}
}

// UC-IMP-01 check 4: no title, an invalid date and an unknown parent are each left out with their
// row and reason, and the other rows land.
func TestRowsAreRefusedByNumberAndTheRestLands(t *testing.T) {
	csv := "title;due;parent\nGood;2026-09-20;\n;2026-09-20;\nBad date;yesterday;\nOrphan;;Nobody\nFine;;Good\n"
	result, err := CSV{}.Convert(context.Background(), source(t, csv, nil))
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Records["work_items"]) != 2 {
		t.Errorf("two rows land, got %d", len(result.Records["work_items"]))
	}
	if len(result.Refused) != 3 || result.Refused[0].Row != 3 || result.Refused[0].Code != domain.CodeRowTitleMissing ||
		result.Refused[1].Row != 4 || result.Refused[1].Code != domain.CodeRowDateInvalid ||
		result.Refused[2].Row != 5 || result.Refused[2].Code != domain.CodeRowParentUnknown {
		t.Errorf("refused = %+v", result.Refused)
	}
}

func TestTheMappingAndTheHeaderAndTheRefusals(t *testing.T) {
	csv := "Aufgabe,Fällig\nEins,20.09.2026\n"
	result, err := CSV{}.Convert(context.Background(), source(t, csv, map[string]string{"title": "Aufgabe", "due": "Fällig"}))
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Records["work_items"]) != 1 || result.Records["work_items"][0].Data["due_date_only"] != true {
		t.Errorf("mapped = %+v", result.Records["work_items"])
	}
	_, err = (CSV{}).Convert(context.Background(), source(t, csv, map[string]string{"title": "Nope"}))
	if shared.AsError(err).DetailCode != domain.CodeMappingUnknown {
		t.Errorf("a mapping naming a column the file lacks came back as %v", err)
	}
	if _, err := (CSV{}).Convert(context.Background(), source(t, csv, map[string]string{"colour": "Aufgabe"})); err == nil {
		t.Error("a mapping naming a field that does not exist is refused")
	}
	if _, err := (CSV{}).Convert(context.Background(), source(t, csv, nil)); err == nil {
		t.Error("a header with no title column and no mapping is not a CSV of entries")
	}
	if _, err := (CSV{}).Convert(context.Background(), source(t, "\n\n", nil)); err == nil {
		t.Error("an empty file is refused")
	}
	if _, err := (CSV{}).Convert(context.Background(), source(t, "title\n\xff\xfe", nil)); err == nil {
		t.Error("a file that is not UTF-8 is refused")
	}
}

// Every entry carries its row in the source, so that a refusal after the conversion - an entry
// its form refuses (UC-IMP-04 check 8) - names the line a person looks up; the header is row 1.
func TestEveryEntryKnowsItsRow(t *testing.T) {
	result, err := CSV{}.Convert(context.Background(), source(t, sample, nil))
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string]int{}
	for _, record := range result.Records["work_items"] {
		rows[record.Data["title"].(string)] = result.Rows[record.ID]
	}
	if rows["Write the reference"] != 2 || rows["Draw the diagram"] != 3 || rows["Ship it"] != 4 {
		t.Errorf("rows = %v", rows)
	}
}

// UC-IMP-01 checks 5 and 10: a workbook's cell styled as a date with a time arrives with its
// seconds and without a zone, as most programs also write a moment into a CSV; it is read in the
// importing person's zone rather than refused as an invalid date.
func TestADateWithSecondsAndNoZoneIsReadInThePersonsZone(t *testing.T) {
	result, err := CSV{}.Convert(context.Background(), source(t, "title,due\nDock,2026-10-30T12:00:00\nCall,2026-10-30 09:15:30.250\n", nil))
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Refused) != 0 {
		t.Fatalf("refused = %+v", result.Refused)
	}
	items := result.Records["work_items"]
	if items[0].Data["due_at"] != "2026-10-30T11:00:00Z" || items[0].Data["due_date_only"] != false {
		t.Errorf("first due = %v %v", items[0].Data["due_at"], items[0].Data["due_date_only"])
	}
	if items[1].Data["due_at"] != "2026-10-30T08:15:30.25Z" {
		t.Errorf("second due = %v", items[1].Data["due_at"])
	}
}

// A spreadsheet cell may hold a line break, a tab or a stray zero byte. A title and a name are one
// line, as the entry's own rules hold them, and no text keeps a zero byte, which the database
// refuses - a refusal the job would meet again on every attempt.
func TestATitleIsOneLineAndNoTextKeepsAZeroByte(t *testing.T) {
	csv := "title,notes,bucket,labels\n\"Buy\r\nmilk\",\"two\x00 lines\nkept\",\"Do\x00ing\",\"ur\tgent\"\nCall\x07 Anna,,,\n"
	result, err := CSV{}.Convert(context.Background(), source(t, csv, nil))
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Refused) != 0 {
		t.Fatalf("refused = %+v", result.Refused)
	}
	items := result.Records["work_items"]
	if items[0].Data["title"] != "Buy milk" || items[1].Data["title"] != "Call Anna" {
		t.Errorf("titles = %q, %q", items[0].Data["title"], items[1].Data["title"])
	}
	if items[0].Data["notes"] != "two lines\nkept" {
		t.Errorf("notes = %q", items[0].Data["notes"])
	}
	if name := result.Records["buckets"][0].Data["name"]; name != "Doing" {
		t.Errorf("bucket = %q", name)
	}
	if name := result.Records["labels"][0].Data["name"]; name != "ur gent" {
		t.Errorf("label = %q", name)
	}
	for entity, records := range result.Records {
		for _, record := range records {
			if strings.Contains(fmt.Sprint(record.Data), "\x00") {
				t.Errorf("%s keeps a zero byte: %v", entity, record.Data)
			}
		}
	}
}

// UC-IMP-01 check 1: a `collection` column makes one collection per value, each entry in its own.
func TestACollectionColumnMakesOneCollectionPerValue(t *testing.T) {
	csv := "title,collection\nBuy bread,Home\nFile taxes,Office\nWater plants,Home\n"
	result, err := CSV{}.Convert(context.Background(), source(t, csv, nil))
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]string{}
	for _, record := range result.Records["containers"] {
		byName[record.Data["name"].(string)] = record.ID
	}
	if len(byName) != 2 || byName["Home"] == "" || byName["Office"] == "" {
		t.Fatalf("the collections are %v", byName)
	}
	want := map[string]string{"Buy bread": byName["Home"], "File taxes": byName["Office"], "Water plants": byName["Home"]}
	for _, item := range result.Records["work_items"] {
		if got := item.Data["collection_id"]; got != want[item.Data["title"].(string)] {
			t.Errorf("%v landed in %v", item.Data["title"], got)
		}
	}
}

// UC-IMP-01 check 2: a column is recognised by its usual name as well as by the field's own.
func TestAColumnIsRecognisedByItsUsualName(t *testing.T) {
	csv := "Title,Description,Deadline,Tags,List\nWrite it,The long version,2026-09-20,docs,Doing\n"
	result, err := CSV{}.Convert(context.Background(), source(t, csv, nil))
	if err != nil {
		t.Fatal(err)
	}
	item := result.Records["work_items"][0].Data
	if item["notes"] != "The long version" || item["due_date_only"] != true {
		t.Errorf("the entry is %v", item)
	}
	if len(result.Records["labels"]) != 1 || result.Records["labels"][0].Data["name"] != "docs" {
		t.Errorf("the labels are %v", result.Records["labels"])
	}
	if len(result.Records["buckets"]) != 1 || result.Records["buckets"][0].Data["name"] != "Doing" {
		t.Errorf("the buckets are %v", result.Records["buckets"])
	}
}
