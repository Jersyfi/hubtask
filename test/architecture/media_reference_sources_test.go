// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package architecture

import (
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
)

// notASource are the columns that name a file without holding it, each with its reason.
var notASource = map[string]string{
	"media_lock.media_id":                  "a lock on the file, gone with it by cascade",
	"data_subject_request.result_media_id": "unused: an export lands at a backup target",
	"media_version.media_id":               "the file whose version it is: held by the file, not holding it",
}

// jsonSources are the values that name a file inside an array or a document, each with where.
var jsonSources = map[string]string{
	"jumble_entry.attachments": "an intake entry's attachments, a uuid array",
	"page.cover":               "a page's image cover, its key where its source is IMAGE",
}

// The statements that decide whether something still names a file. Each asks every source: one
// that misses a source counts, takes, revives or erases a file something shows (UC-MED-03,
// data-protection.md §5).
var mediaReferenceStatements = map[string]string{
	"RecountMediaReferences":       "../../db/queries/Media.sql",
	"TakeMediaOrphans":             "../../db/queries/Media.sql",
	"ReviveReferencedMediaObjects": "../../db/queries/Media.sql",
	"DeleteMediaObjectRow":         "../../db/queries/Media.sql",
	"MediaUploadedBy":              "../../db/queries/Privacy.sql",
	"MarkMediaForErasure":          "../../db/queries/Privacy.sql",
	"ErasedMediumUnnamed":          "../../db/queries/Privacy.sql",
}

// Every column of the schema that names a file - a key to media_object, a uuid column whose name
// ends in media_id - and every field of a value that names one, which no pattern of the schema
// finds and jsonSources lists, is asked by each statement above, unless the list of columns that
// are no source gives its reason. A new column fails this test until a statement or that list
// names it; a new JSON or text field that names a file is added to jsonSources by hand.
func TestEveryStatementThatDecidesAFileAsksEverySource(t *testing.T) {
	sources := mediaSourcesOfSchema(t)
	if !slices.Contains(sources, "item_attachment.media_id") || !slices.Contains(sources, "jumble_entry.attachments") {
		t.Fatalf("the schema's patterns have stopped matching: %v", sources)
	}
	tables := schemaTables(t)
	for name, path := range mediaReferenceStatements {
		asked := sourcesAskedBy(t, statementText(t, path, name), tables)
		if !slices.Equal(asked, sources) {
			t.Errorf("%s asks %v,\nthe schema names %v", name, asked, sources)
		}
	}
}

func mediaSourcesOfSchema(t *testing.T) []string {
	t.Helper()
	schema := string(readFile(t, "../../db/schema.sql"))
	table := regexp.MustCompile(`^(?:CREATE TABLE|ALTER TABLE(?: ONLY)?)\s+(\w+)`)
	column := regexp.MustCompile(`^\s+(\w+)\s+uuid(\[\])?\b`)
	added := regexp.MustCompile(`ADD COLUMN(?: IF NOT EXISTS)?\s+(\w+)\s+uuid`)
	key := regexp.MustCompile(`FOREIGN KEY \((?:tenant_id,\s*)?(\w+)\)\s*REFERENCES media_object\b`)
	inline := regexp.MustCompile(`^\s+(\w+)\s+uuid[^,]*REFERENCES media_object\b`)
	found := map[string]bool{}
	for source := range jsonSources {
		found[source] = true
	}
	current := ""
	lines := strings.Split(schema, "\n")
	for i, line := range lines {
		if m := table.FindStringSubmatch(line); m != nil {
			current = m[1]
		}
		if current == "" || current == "media_object" {
			continue
		}
		if m := column.FindStringSubmatch(line); m != nil && strings.HasSuffix(m[1], "media_id") {
			found[current+"."+m[1]] = true
		}
		if m := added.FindStringSubmatch(line); m != nil && strings.HasSuffix(m[1], "media_id") {
			found[current+"."+m[1]] = true
		}
		if m := inline.FindStringSubmatch(line); m != nil {
			found[current+"."+m[1]] = true
		}
		// A table constraint may break its key over two lines.
		joined := line
		if i+1 < len(lines) {
			joined += " " + strings.TrimSpace(lines[i+1])
		}
		if m := key.FindStringSubmatch(joined); m != nil {
			found[current+"."+m[1]] = true
		}
	}
	var sources []string
	for column := range found {
		if _, excepted := notASource[column]; !excepted {
			sources = append(sources, column)
		}
	}
	sort.Strings(sources)
	return sources
}

func schemaTables(t *testing.T) map[string]bool {
	t.Helper()
	tables := map[string]bool{}
	for _, m := range regexp.MustCompile(`CREATE TABLE (\w+)`).FindAllStringSubmatch(string(readFile(t, "../../db/schema.sql")), -1) {
		tables[m[1]] = true
	}
	return tables
}

func statementText(t *testing.T, path, name string) string {
	t.Helper()
	content := string(readFile(t, path))
	start := strings.Index(content, "-- name: "+name+" ")
	if start < 0 {
		t.Fatalf("%s is not in %s", name, path)
	}
	rest := content[start+len("-- name: "):]
	if end := strings.Index(rest, "-- name: "); end >= 0 {
		rest = rest[:end]
	}
	var code []string
	for _, line := range strings.Split(rest, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "--") {
			code = append(code, line)
		}
	}
	return strings.Join(code, "\n")
}

// sourcesAskedBy reads each subquery "FROM table alias WHERE ...)" of a table other than
// media_object, and answers the columns it compares against the file.
func sourcesAskedBy(t *testing.T, statement string, tables map[string]bool) []string {
	t.Helper()
	subquery := regexp.MustCompile(`FROM (\w+) (\w+)\s+WHERE `)
	asked := map[string]bool{}
	for _, at := range subquery.FindAllStringSubmatchIndex(statement, -1) {
		table, alias := statement[at[2]:at[3]], statement[at[4]:at[5]]
		condition := conditionFrom(statement[at[1]:])
		if table == "media_object" || !tables[table] {
			continue
		}
		for _, c := range regexp.MustCompile(`\b`+alias+`\.(\w+)`).FindAllStringSubmatch(condition, -1) {
			switch c[1] {
			case "id", "tenant_id", "status":
				continue
			}
			asked[table+"."+c[1]] = true
		}
	}
	var columns []string
	for column := range asked {
		columns = append(columns, column)
	}
	sort.Strings(columns)
	return columns
}

// conditionFrom answers a WHERE clause up to the parenthesis that closes its subquery or the next
// subquery it opens, whichever comes first.
func conditionFrom(rest string) string {
	depth := 0
	for i := 0; i < len(rest); i++ {
		switch {
		case rest[i] == '(':
			depth++
		case rest[i] == ')':
			if depth == 0 {
				return rest[:i]
			}
			depth--
		case depth == 0 && strings.HasPrefix(rest[i:], "FROM "):
			return rest[:i]
		}
	}
	return rest
}
