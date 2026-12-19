// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"bytes"
	"context"
	"errors"
	"os"
	"regexp"
	"slices"
	"testing"

	"gopkg.in/yaml.v3"

	importrepo "github.com/Jersyfi/hubtask/core/application/repository/importer"
	backupservice "github.com/Jersyfi/hubtask/core/application/service/backup"
	importservice "github.com/Jersyfi/hubtask/core/application/service/importer"
	backupdomain "github.com/Jersyfi/hubtask/core/domain/model/backup"
	domain "github.com/Jersyfi/hubtask/core/domain/model/importer"
	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/clock"
	storageport "github.com/Jersyfi/hubtask/core/port/storage"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/crypto"
	importadapter "github.com/Jersyfi/hubtask/infrastructure/importer"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/infrastructure/storage"
)

// The import from another system against the real boundary: the run's row round-trips, no method
// of it crosses a tenant (gate SG-3), and the whole runner - the file read back, the CSV
// converted, the archive applied through the restore's applier - lands a collection under the
// hub, and lands nothing the second time.

func importRunRepo() postgres.ImportRunRepository { return postgres.NewImportRunRepository() }

func importRunIn(tenant, id, hub, mediaID shared.ID) domain.Run {
	return domain.Run{
		ID: id, TenantID: tenant, RequestedBy: authorA, Kind: domain.KindCSV,
		MediaID: mediaID, HubID: hub, Mapping: map[string]string{"title": "Aufgabe"},
		Status: domain.StatusPending, CreatedAt: created,
	}
}

func TestAnImportRunIsWrittenAndReadBackWhole(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	id, hub, mediaID := freshID(t), freshID(t), freshID(t)

	var found domain.Run
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if err := importRunRepo().Insert(ctx, importRunIn(tenantA, id, hub, mediaID)); err != nil {
			return err
		}
		claimed, err := importRunRepo().Claim(ctx, id, created)
		if err != nil || !claimed {
			t.Fatalf("claim: %v %v", claimed, err)
		}
		if err := importRunRepo().RecordProgress(ctx, id, backupdomain.Report{New: 3, Entities: map[string]int{"work_items": 3}}, map[string]int{"work_items": 3}); err != nil {
			return err
		}
		if err := importRunRepo().Finish(ctx, domain.Outcome{
			ID: id, Status: domain.StatusSucceeded, Report: backupdomain.Report{New: 4, Entities: map[string]int{"work_items": 3, "containers": 1}},
			Refused: []domain.Refusal{{Row: 7, Code: domain.CodeRowDateInvalid}}, FinishedAt: created,
		}); err != nil {
			return err
		}
		found, err = importRunRepo().Find(ctx, id)
		return err
	}); err != nil {
		t.Fatalf("round trip: %v", err)
	}
	if found.Status != domain.StatusSucceeded || found.Report.New != 4 || found.Report.Entities["containers"] != 1 || found.Mapping["title"] != "Aufgabe" {
		t.Errorf("read back: %+v", found)
	}
	if len(found.Refused) != 1 || found.Refused[0].Row != 7 || found.Progress["work_items"] != 3 {
		t.Errorf("refused/progress: %+v %+v", found.Refused, found.Progress)
	}
	if found.FinishedAt == nil || found.StartedAt == nil {
		t.Errorf("the stamps did not travel: %+v", found)
	}
	if found.DryRun {
		t.Error("a run accepted without dry_run is a real one")
	}
	dry, planned := freshID(t), importRunIn(tenantA, freshID(t), hub, mediaID)
	planned.ID, planned.DryRun = dry, true
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if err := importRunRepo().Insert(ctx, planned); err != nil {
			return err
		}
		found, err := importRunRepo().Find(ctx, dry)
		if err == nil && !found.DryRun {
			t.Error("a dry run is read back as one")
		}
		return err
	}); err != nil {
		t.Fatalf("dry run: %v", err)
	}
	// A finished run refuses a second outcome.
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		return importRunRepo().Finish(ctx, domain.Outcome{ID: id, Status: domain.StatusFailed, FinishedAt: created})
	}); !errors.Is(err, shared.ErrConflict) {
		t.Errorf("a second outcome should conflict: %v", err)
	}
}

// The kinds are one set in three places: the contract's ImportKind enum, the domain's Kinds and
// import_run_kind_check. A kind the contract and the domain know but the check does not fails every
// import of that kind at the insert, where no unit test looks. The enum is read from
// api/openapi.yaml because the generated type holds no list of its values; then a run of each kind
// is written and read back.
func TestARunOfEveryContractKindIsWritten(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)

	raw, err := os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Components struct {
			Schemas map[string]struct {
				Enum []string `yaml:"enum"`
			} `yaml:"schemas"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("parsing the contract: %v", err)
	}
	kinds := spec.Components.Schemas["ImportKind"].Enum
	if len(kinds) == 0 {
		t.Fatal("the contract declares no ImportKind enum")
	}
	domainKinds := make([]string, 0, len(domain.Kinds()))
	for _, kind := range domain.Kinds() {
		domainKinds = append(domainKinds, string(kind))
	}
	var definition string
	if err := adminPool(ctx, t).QueryRow(ctx, `SELECT pg_get_constraintdef(oid) FROM pg_constraint
		WHERE conrelid = 'import_run'::regclass AND conname = 'import_run_kind_check'`).Scan(&definition); err != nil {
		t.Fatalf("reading the check: %v", err)
	}
	var checked []string
	for _, match := range regexp.MustCompile(`'([A-Z_]+)'`).FindAllStringSubmatch(definition, -1) {
		checked = append(checked, match[1])
	}
	want := slices.Sorted(slices.Values(kinds))
	if got := slices.Sorted(slices.Values(domainKinds)); !slices.Equal(got, want) {
		t.Errorf("the domain's kinds %v are not the contract's %v", got, want)
	}
	if got := slices.Sorted(slices.Values(checked)); !slices.Equal(got, want) {
		t.Errorf("import_run_kind_check admits %v, the contract names %v", got, want)
	}

	for _, value := range kinds {
		t.Run(value, func(t *testing.T) {
			kind, err := domain.ParseKind(value)
			if err != nil {
				t.Fatalf("the domain refuses the contract's kind: %v", err)
			}
			run := importRunIn(tenantA, freshID(t), freshID(t), freshID(t))
			run.Kind = kind
			var found domain.Run
			if err := write(ctx, t, tenantA, func(ctx context.Context) error {
				if err := importRunRepo().Insert(ctx, run); err != nil {
					return err
				}
				found, err = importRunRepo().Find(ctx, run.ID)
				return err
			}); err != nil {
				t.Fatalf("a run of %s is not written: %v", value, err)
			}
			if found.Kind != kind {
				t.Errorf("read back as %q", found.Kind)
			}
		})
	}
}

// The four file kinds through the runner into the database (UC-IMP-05 checks 6 and 7, UC-IMP-01
// check 10): each file is staged, converted and applied, and what it lands is read back - the
// Markdown and HTML pages with their link as a page reference and the Markdown picture as the
// page's file, the document's page, the workbook's collection and entries.
func TestTheFileKindsLandThroughTheDatabase(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	png := []byte("\x89PNG\r\n\x1a\nthe picture")
	workbook := zipOf(t, map[string][]byte{
		"xl/workbook.xml":            []byte(`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Tasks" sheetId="1" r:id="rId1"/></sheets></workbook>`),
		"xl/_rels/workbook.xml.rels": []byte(`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Target="worksheets/sheet1.xml"/></Relationships>`),
		"xl/worksheets/sheet1.xml": []byte(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>` +
			`<row r="1"><c r="A1" t="inlineStr"><is><t>title</t></is></c></row>` +
			`<row r="2"><c r="A2" t="inlineStr"><is><t>Eins</t></is></c></row>` +
			`<row r="3"><c r="A3" t="inlineStr"><is><t>Zwei</t></is></c></row></sheetData></worksheet>`),
	})
	for _, c := range []struct {
		kind  domain.Kind
		file  []byte
		check func(t *testing.T, hub shared.ID)
	}{
		{domain.KindMarkdown, zipOf(t, map[string][]byte{
			"Guide.md": []byte("# Guide\n\nSee [the steps](Steps.md).\n"),
			"Steps.md": []byte("# Steps\n\n![a picture](pic.png)\n"),
			"pic.png":  png,
		}), func(t *testing.T, hub shared.ID) {
			pagesWithReference(ctx, t, hub, "Guide", "Steps")
			if n := importedCount(ctx, t, `SELECT count(*) FROM page_media g JOIN page p ON p.id = g.page_id AND p.tenant_id = g.tenant_id
				JOIN media_object m ON m.id = g.media_id AND m.tenant_id = g.tenant_id
				WHERE p.hub_id = $1 AND p.title = 'Steps' AND m.storage_key <> ''
				  AND p.body LIKE '%hubtask:media/' || m.id::text || '%'`, hub.String()); n != 1 {
				t.Errorf("the page's picture: %d", n)
			}
		}},
		{domain.KindHTML, zipOf(t, map[string][]byte{
			"guide.html": []byte(`<html><head><title>Guide</title></head><body><p>See <a href="steps.html">the steps</a>.</p></body></html>`),
			"steps.html": []byte(`<html><head><title>Steps</title></head><body><p>One, two.</p></body></html>`),
		}), func(t *testing.T, hub shared.ID) {
			pagesWithReference(ctx, t, hub, "Guide", "Steps")
		}},
		{domain.KindDOCX, zipOf(t, map[string][]byte{
			"[Content_Types].xml": []byte("<Types/>"),
			"word/document.xml": []byte(`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` +
				`<w:p><w:r><w:t>Bring your badge.</w:t></w:r></w:p></w:body></w:document>`),
		}), func(t *testing.T, hub shared.ID) {
			if n := importedCount(ctx, t, `SELECT count(*) FROM page WHERE hub_id = $1 AND body LIKE '%Bring your badge.%'`, hub.String()); n != 1 {
				t.Errorf("the document's page: %d", n)
			}
		}},
		{domain.KindXLSX, workbook, func(t *testing.T, hub shared.ID) {
			if n := importedCount(ctx, t, `SELECT count(*) FROM work_item w JOIN container c ON c.id = w.collection_id AND c.tenant_id = w.tenant_id
				WHERE c.parent_id = $1 AND w.title IN ('Eins', 'Zwei')`, hub.String()); n != 2 {
				t.Errorf("the workbook's entries under the hub: %d", n)
			}
		}},
	} {
		t.Run(string(c.kind), func(t *testing.T) {
			hub := freshID(t)
			if err := write(ctx, t, tenantA, func(ctx context.Context) error {
				_, err := containerRepo().Insert(ctx, containerIn(tenantA, authorA, hub, "Imports "+string(c.kind), "a5"))
				return err
			}); err != nil {
				t.Fatalf("seeding the hub: %v", err)
			}
			run := runImport(ctx, t, storage.NewLocalStorage(t.TempDir()), hub, c.kind, c.file)
			if run.Status != domain.StatusSucceeded {
				t.Fatalf("the run did not succeed: %+v", run)
			}
			c.check(t, hub)
		})
	}
}

// pagesWithReference holds that the hub has exactly the two pages and that the first refers to the
// second by a page reference.
func pagesWithReference(ctx context.Context, t *testing.T, hub shared.ID, from, to string) {
	t.Helper()
	if n := importedCount(ctx, t, `SELECT count(*) FROM page WHERE hub_id = $1 AND title IN ($2, $3)`, hub.String(), from, to); n != 2 {
		t.Errorf("the pages %s and %s: %d", from, to, n)
	}
	if n := importedCount(ctx, t, `SELECT count(*) FROM page WHERE hub_id = $1`, hub.String()); n != 2 {
		t.Errorf("the hub's pages: %d, want the two", n)
	}
	if n := importedCount(ctx, t, `SELECT count(*) FROM page f JOIN page s ON s.hub_id = f.hub_id AND s.tenant_id = f.tenant_id
		WHERE f.hub_id = $1 AND f.title = $2 AND s.title = $3 AND f.body LIKE '%hubtask:page/' || s.id::text || '%'`, hub.String(), from, to); n != 1 {
		t.Errorf("%s refers to %s: %d", from, to, n)
	}
}

// Gate SG-3: every method of the port, from the other tenant.
func TestAnImportRunIsInvisibleFromAnotherTenant(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	id, hub, mediaID := freshID(t), freshID(t), freshID(t)
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		return importRunRepo().Insert(ctx, importRunIn(tenantB, id, hub, mediaID))
	}); err != nil {
		t.Fatalf("seeding B's run: %v", err)
	}

	var find, progress, finish error
	var claimed bool
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, find = importRunRepo().Find(ctx, id)
		var err error
		if claimed, err = importRunRepo().Claim(ctx, id, created); err != nil {
			return err
		}
		progress = importRunRepo().RecordProgress(ctx, id, backupdomain.Report{}, nil)
		finish = importRunRepo().Finish(ctx, domain.Outcome{ID: id, Status: domain.StatusFailed, FinishedAt: created})
		return nil
	}); err != nil {
		t.Fatalf("from A: %v", err)
	}
	if !errors.Is(find, shared.ErrNotFound) {
		t.Errorf("tenant A found tenant B's import: %v", find)
	}
	if claimed {
		t.Error("tenant A claimed tenant B's import")
	}
	if !errors.Is(progress, shared.ErrConflict) || !errors.Is(finish, shared.ErrConflict) {
		t.Errorf("tenant A wrote tenant B's import: %v %v", progress, finish)
	}
	var status string
	if err := adminPool(ctx, t).QueryRow(ctx, `SELECT status FROM import_run WHERE id = $1`, id.String()).Scan(&status); err != nil || status != "PENDING" {
		t.Errorf("B's row moved: %q %v", status, err)
	}
}

// The whole path: a CSV staged as an import, the runner, and the collection it leaves under the
// hub - once, however often the same file is run.
func TestARunnerLandsACsvUnderTheHubOnce(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	hub := freshID(t)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := containerRepo().Insert(ctx, containerIn(tenantA, authorA, hub, "Imports", "a2"))
		return err
	}); err != nil {
		t.Fatalf("seeding the hub: %v", err)
	}

	file := []byte("title,due,labels,bucket\nEins,2026-09-20,rot;blau,Doing\nZwei,2026-09-21 10:00,rot,Done\nDrei,nope,,\n")
	store := storage.NewLocalStorage(t.TempDir())
	object, err := media.NewPendingObject(media.NewObjectInput{
		ID: freshID(t), TenantID: tenantA, FileName: "tasks.csv", DeclaredSize: int64(len(file)), SizeLimit: 1 << 20,
		Usage: media.UsageImport, CreatedBy: authorA, Now: created,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Put(ctx, storageport.Upload{Key: object.StorageKey, Content: bytes.NewReader(file), Size: int64(len(file)), ContentType: "text/csv"}); err != nil {
		t.Fatal(err)
	}
	sealed, err := object.Sealed("text/csv", int64(len(file)))
	if err != nil {
		t.Fatal(err)
	}
	runID := freshID(t)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if err := mediaRepo().Insert(ctx, object); err != nil {
			return err
		}
		if err := mediaRepo().Seal(ctx, sealed); err != nil {
			return err
		}
		run := importRunIn(tenantA, runID, hub, object.ID)
		run.Mapping = nil
		return importRunRepo().Insert(ctx, run)
	}); err != nil {
		t.Fatalf("staging: %v", err)
	}

	unitOfWork := postgres.NewUnitOfWork(appPool(ctx, t))
	runner := importservice.Runner{
		Runs: importRunRepo(), Objects: mediaRepo(), Store: store,
		Converters: map[domain.Kind]importrepo.Converter{domain.KindCSV: importadapter.CSV{}},
		Applier: backupservice.Applier{
			Restores: restoreRepo(), Import: postgres.NewBackupImportRepository(),
			Journal: postgres.NewDeletionJournalRepository(postgres.DefaultJournalBatch),
			Cipher:  crypto.NewStream(clockadapter.CryptoRandom{}), Objects: store,
			Epochs: postgres.NewEpochRepository(), UnitOfWork: unitOfWork,
			Clock: clock.Fixed(created), Batch: backupservice.DefaultRestoreBatch,
		},
		UnitOfWork: unitOfWork, Clock: clock.Fixed(created), MaxBytes: 1 << 20,
		SchemaVersion: "test", ProductVersion: "test",
	}
	if err := runner.Run(ctx, importservice.RunInput{ImportID: runID, TenantID: tenantA}); err != nil {
		t.Fatalf("the runner failed: %v", err)
	}

	var run domain.Run
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		found, err := importRunRepo().Find(ctx, runID)
		run = found
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if run.Status != domain.StatusSucceeded {
		t.Fatalf("the run did not succeed: %+v", run)
	}
	// One collection, two buckets, two labels, two entries, three links: eleven new rows; one
	// row refused by its date.
	if run.Report.New != 10 || run.Report.Entities["work_items"] != 2 || run.Report.Entities["containers"] != 1 {
		t.Errorf("report = %+v", run.Report)
	}
	if len(run.Refused) != 1 || run.Refused[0].Row != 4 {
		t.Errorf("refused = %+v", run.Refused)
	}
	var count int
	if err := adminPool(ctx, t).QueryRow(ctx,
		`SELECT count(*) FROM work_item w JOIN container c ON c.id = w.collection_id AND c.tenant_id = w.tenant_id WHERE c.parent_id = $1 AND w.tenant_id = $2`,
		hub.String(), tenantA.String()).Scan(&count); err != nil || count != 2 {
		t.Errorf("entries under the hub: %d %v", count, err)
	}
	var deleted bool
	if err := adminPool(ctx, t).QueryRow(ctx, `SELECT deleted_at IS NOT NULL FROM media_object WHERE id = $1`, object.ID.String()).Scan(&deleted); err != nil || !deleted {
		t.Errorf("the file was not marked for deletion: %v %v", deleted, err)
	}

	// The same file, a second run: the same identities, skipped.
	secondID := freshID(t)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		again, err := media.NewPendingObject(media.NewObjectInput{
			ID: freshID(t), TenantID: tenantA, FileName: "tasks.csv", DeclaredSize: int64(len(file)), SizeLimit: 1 << 20,
			Usage: media.UsageImport, CreatedBy: authorA, Now: created,
		})
		if err != nil {
			return err
		}
		if err := store.Put(ctx, storageport.Upload{Key: again.StorageKey, Content: bytes.NewReader(file), Size: int64(len(file)), ContentType: "text/csv"}); err != nil {
			return err
		}
		sealedAgain, _ := again.Sealed("text/csv", int64(len(file)))
		if err := mediaRepo().Insert(ctx, again); err != nil {
			return err
		}
		if err := mediaRepo().Seal(ctx, sealedAgain); err != nil {
			return err
		}
		run := importRunIn(tenantA, secondID, hub, again.ID)
		run.Mapping = nil
		return importRunRepo().Insert(ctx, run)
	}); err != nil {
		t.Fatal(err)
	}
	if err := runner.Run(ctx, importservice.RunInput{ImportID: secondID, TenantID: tenantA}); err != nil {
		t.Fatalf("the second runner failed: %v", err)
	}
	if err := adminPool(ctx, t).QueryRow(ctx,
		`SELECT count(*) FROM work_item w JOIN container c ON c.id = w.collection_id AND c.tenant_id = w.tenant_id WHERE c.parent_id = $1 AND w.tenant_id = $2`,
		hub.String(), tenantA.String()).Scan(&count); err != nil || count != 2 {
		// The same file into the same hub derives the same identities, and MERGE with skip
		// leaves every one of them as it is: the second import created nothing.
		t.Errorf("entries after the second run: %d %v", count, err)
	}
	var second domain.Run
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		found, err := importRunRepo().Find(ctx, secondID)
		second = found
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if second.Status != domain.StatusSucceeded || second.Report.New != 0 || second.Report.Skipped != 10 {
		t.Errorf("the second run's report = %+v", second.Report)
	}
}

// UC-MED-03 for an import's file: the run's claim, and a pass that counted the waiting run, leave
// a count the end of the run releases, so the file is still marked for deletion when it ends.
func TestAnImportsFileIsMarkedWhenItsRunEndsAfterAPassCountedIt(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	hub := freshID(t)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := containerRepo().Insert(ctx, containerIn(tenantA, authorA, hub, "Counted imports", "a3"))
		return err
	}); err != nil {
		t.Fatalf("seeding the hub: %v", err)
	}
	file := []byte("title\nEins\n")
	store := storage.NewLocalStorage(t.TempDir())
	object, err := media.NewPendingObject(media.NewObjectInput{
		ID: freshID(t), TenantID: tenantA, FileName: "tasks.csv", DeclaredSize: int64(len(file)), SizeLimit: 1 << 20,
		Usage: media.UsageImport, CreatedBy: authorA, Now: created,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Put(ctx, storageport.Upload{Key: object.StorageKey, Content: bytes.NewReader(file), Size: int64(len(file)), ContentType: "text/csv"}); err != nil {
		t.Fatal(err)
	}
	sealed, err := object.Sealed("text/csv", int64(len(file)))
	if err != nil {
		t.Fatal(err)
	}
	runID := freshID(t)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if err := mediaRepo().Insert(ctx, object); err != nil {
			return err
		}
		if err := mediaRepo().Seal(ctx, sealed); err != nil {
			return err
		}
		run := importRunIn(tenantA, runID, hub, object.ID)
		run.Mapping = nil
		if err := importRunRepo().Insert(ctx, run); err != nil {
			return err
		}
		return mediaRepo().Claim(ctx, object.ID)
	}); err != nil {
		t.Fatalf("staging: %v", err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		return mediaRepo().Recount(ctx, created)
	}); err != nil {
		t.Fatalf("the pass's recount: %v", err)
	}

	unitOfWork := postgres.NewUnitOfWork(appPool(ctx, t))
	runner := importservice.Runner{
		Runs: importRunRepo(), Objects: mediaRepo(), Store: store,
		Converters: map[domain.Kind]importrepo.Converter{domain.KindCSV: importadapter.CSV{}},
		Applier: backupservice.Applier{
			Restores: restoreRepo(), Import: postgres.NewBackupImportRepository(),
			Journal: postgres.NewDeletionJournalRepository(postgres.DefaultJournalBatch),
			Cipher:  crypto.NewStream(clockadapter.CryptoRandom{}), Objects: store,
			Epochs: postgres.NewEpochRepository(), UnitOfWork: unitOfWork,
			Clock: clock.Fixed(created), Batch: backupservice.DefaultRestoreBatch,
		},
		UnitOfWork: unitOfWork, Clock: clock.Fixed(created), MaxBytes: 1 << 20,
		SchemaVersion: "test", ProductVersion: "test",
	}
	if err := runner.Run(ctx, importservice.RunInput{ImportID: runID, TenantID: tenantA}); err != nil {
		t.Fatalf("the runner failed: %v", err)
	}
	var deleted bool
	var count int
	if err := adminPool(ctx, t).QueryRow(ctx, `SELECT deleted_at IS NOT NULL, ref_count FROM media_object WHERE id = $1`,
		object.ID.String()).Scan(&deleted, &count); err != nil || !deleted || count != 0 {
		t.Errorf("the file at the run's end: marked %v, counts %d (%v); want marked and 0", deleted, count, err)
	}
}
