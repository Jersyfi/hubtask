// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build load

package load

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

// The media clean-up's budget (data-protection.md §5): the longest one batch holds its rows,
// which is the longest a placement waits on a pass - well under the API role's lock wait of 15 s -
// and one whole pass over a workspace of 100,000 files and 10,000 pages, a sixth of the job's
// deadline of 60 s.
const (
	mediaPlacementBudget = time.Second
	mediaPassBudget      = 10 * time.Second
)

// MediaPassFinding is one measured pass of the media clean-up over one workspace: the pass alone,
// then again beside placements claiming random files of the workspace, each placement's time as
// pgbench inside the container logs it.
type MediaPassFinding struct {
	Test     string    `json:"test"`
	RanAt    time.Time `json:"ran_at"`
	Hardware string    `json:"hardware"`
	VCPUs    int       `json:"vcpus"`
	Dataset  struct {
		Files       int `json:"files"`
		Pages       int `json:"pages"`
		ImageCovers int `json:"image_covers"`
		Attached    int `json:"attached"`
		// Sources counts the rows of every other kind of source that names a file.
		Sources map[string]int `json:"sources"`
		// PastGrace and Marked are the files the pass may mark and take.
		PastGrace int `json:"unused_past_grace"`
		Marked    int `json:"marked_unnamed"`
	} `json:"dataset"`
	Batch int `json:"batch"`
	// MarkedAlone and TakenAlone are the rows the first pass marked and took; the second pass, beside
	// the placements, finds the rest.
	MarkedAlone int     `json:"marked_alone"`
	TakenAlone  int     `json:"taken_alone"`
	TakenBeside int     `json:"taken_beside"`
	Batches     int     `json:"batches"`
	PassAlone   float64 `json:"pass_alone_s"`
	PassBeside  float64 `json:"pass_beside_placements_s"`
	// LongestBatch is the longest one batch's transaction held its rows, beside the placements.
	LongestBatch float64 `json:"longest_batch_ms"`
	Placements   int     `json:"placements"`
	// LongestPlacement is the longest any one placement took, its wait on a batch included.
	LongestPlacement float64            `json:"longest_placement_ms"`
	P95Placement     float64            `json:"p95_placement_ms"`
	Budgets          map[string]float64 `json:"budgets"`
}

// TestMediaPassAtScale measures one whole pass of the media clean-up and the longest a placement
// waits beside it (UC-MED-03, data-protection.md §5). The pass runs the statements sqlc sends, in
// batches of RecountBatch rows, each its own transaction, as the application's role inside the
// workspace; a placement claims as ClaimMediaObject does. It skips unless HUBTASK_LOAD_CAPACITY is
// set, like the capacity run beside it; HUBTASK_LOAD_MEDIA_FILES and HUBTASK_LOAD_MEDIA_PAGES size it.
func TestMediaPassAtScale(t *testing.T) {
	if os.Getenv(envCapacity) == "" {
		t.Skip(envCapacity + " is not set; run `make capacity`")
	}
	files := envInt(t, "HUBTASK_LOAD_MEDIA_FILES", 100_000)
	pages := envInt(t, "HUBTASK_LOAD_MEDIA_PAGES", 10_000)
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Minute)
	defer cancel()

	finding := MediaPassFinding{Test: "media_pass", RanAt: time.Now().UTC(), Hardware: hardware(),
		VCPUs: runtime.NumCPU(), Batch: recountBatch(t), Budgets: map[string]float64{
			"longest_placement_ms": float64(mediaPlacementBudget.Milliseconds()),
			"pass_s":               mediaPassBudget.Seconds(),
		}}
	finding.Dataset.Files, finding.Dataset.Pages = files, pages

	container, _, err := startDatabase(ctx)
	if err != nil {
		t.Fatalf("starting the database: %v", err)
	}
	teardown = append(teardown, func() { _ = testcontainers.TerminateContainer(container) })
	if err := seed(ctx, container, 1, 20_000); err != nil {
		t.Fatalf("seeding: %v", err)
	}
	tenant, hub, account := derived(ctx, "tenant", 0), derived(ctx, "hub", 0), derived(ctx, "account", 0)
	if err := seedMedia(ctx, container, tenant, hub, account, files, pages); err != nil {
		t.Fatalf("seeding the files: %v", err)
	}
	finding.Dataset.Sources = map[string]int{}
	sources := map[string]*int{}
	counted := map[string]*int{
		"SELECT count(*) FROM page WHERE cover->>'source' = 'IMAGE'":                                    &finding.Dataset.ImageCovers,
		"SELECT count(*) FROM item_attachment":                                                          &finding.Dataset.Attached,
		"SELECT count(*) FROM media_object WHERE unreferenced_since IS NOT NULL AND deleted_at IS NULL": &finding.Dataset.PastGrace,
		"SELECT count(*) FROM media_object WHERE deleted_at IS NOT NULL":                                &finding.Dataset.Marked,
	}
	for name, query := range map[string]string{
		"intake_attachments": "SELECT coalesce(sum(cardinality(attachments)), 0) FROM jumble_entry",
		"board_files":        "SELECT count(*) FROM whiteboard_media",
		"template_files":     "SELECT count(*) FROM whiteboard_template_media",
		"inventory_files":    "SELECT count(*) FROM cmdb_ci_media",
		"versions":           "SELECT count(*) FROM media_version",
		"imports_waiting":    "SELECT count(*) FROM import_run WHERE status IN ('PENDING', 'RUNNING')",
		"logos":              "SELECT count(*) FROM container WHERE logo_media_id IS NOT NULL",
		"workspace_pictures": "SELECT count(*) FROM workspace_picture",
		"avatars":            "SELECT count(*) FROM account WHERE avatar_media_id IS NOT NULL",
	} {
		into := new(int)
		counted[query] = into
		sources[name] = into
	}
	for query, into := range counted {
		value, err := psqlValue(ctx, container, query)
		if err != nil {
			t.Fatal(err)
		}
		*into, _ = strconv.Atoi(value)
	}
	for name, into := range sources {
		finding.Dataset.Sources[name] = *into
	}

	pass, err := mediaPassScript(finding.Batch)
	if err != nil {
		t.Fatal(err)
	}
	alone, err := runMediaPass(ctx, container, tenant, pass)
	if err != nil {
		t.Fatalf("the pass alone: %v", err)
	}
	finding.PassAlone, finding.MarkedAlone, finding.TakenAlone = alone.seconds, alone.marked, alone.taken
	t.Logf("the pass alone: %d batches in %.1f s, the longest batch %.0f ms; marked %d, took %d",
		alone.batches, alone.seconds, alone.longest, alone.marked, alone.taken)

	// The placements start before the second pass and end after it.
	placed, failed := make(chan []float64, 1), make(chan error, 1)
	go func() {
		samples, err := placements(ctx, container, tenant, files, int(alone.seconds)+10)
		if err != nil {
			failed <- err
			return
		}
		placed <- samples
	}()
	time.Sleep(3 * time.Second)
	beside, err := runMediaPass(ctx, container, tenant, pass)
	if err != nil {
		t.Fatalf("the pass beside the placements: %v", err)
	}
	finding.PassBeside, finding.Batches, finding.LongestBatch = beside.seconds, beside.batches, beside.longest
	finding.TakenBeside = beside.taken
	var samples []float64
	select {
	case err := <-failed:
		t.Fatalf("the placements: %v", err)
	case samples = <-placed:
	}
	slices.Sort(samples)
	finding.Placements = len(samples)
	finding.LongestPlacement = samples[len(samples)-1]
	finding.P95Placement = samples[min(len(samples)-1, int(0.95*float64(len(samples))))]
	t.Logf("beside %d placements: the pass %.1f s in %d batches, the longest batch %.0f ms; "+
		"the longest placement %.0f ms, P95 %.1f ms", finding.Placements, finding.PassBeside, finding.Batches,
		finding.LongestBatch, finding.LongestPlacement, finding.P95Placement)
	writeEvidence(t, fmt.Sprintf("media-pass-%d.json", files), finding)

	for what, took := range map[string]float64{"a placement": finding.LongestPlacement, "a batch": finding.LongestBatch} {
		if took > float64(mediaPlacementBudget.Milliseconds()) {
			t.Errorf("%s took %.0f ms, over the placement's budget of %v", what, took, mediaPlacementBudget)
		}
	}
	if took := max(finding.PassAlone, finding.PassBeside); took > mediaPassBudget.Seconds() {
		t.Errorf("the pass took %.1f s, over its budget of %v", took, mediaPassBudget)
	}
}

// recountBatch reads the pass's batch size from its one constant, so the measurement walks as the
// pass does.
func recountBatch(t *testing.T) int {
	t.Helper()
	source, err := os.ReadFile(repositoryRoot() + "/core/application/service/media/ReconcileMedia.go")
	if err != nil {
		t.Fatal(err)
	}
	found := regexp.MustCompile(`const RecountBatch = (\d+)`).FindSubmatch(source)
	if found == nil {
		t.Fatal("no RecountBatch in ReconcileMedia.go")
	}
	size, _ := strconv.Atoi(string(found[1]))
	return size
}

// seedMedia writes files confirmed uploads into the workspace and names them from every kind of
// source, in proportion: every third attached to an entry, as far as the entries reach; pages
// pages, one in ten with an image cover its page holds; one in twenty on an intake entry (two an
// entry), on a board (ten a board), on an inventory object (five each), one in a hundred on a board
// template, one in fifty saved as an earlier version of another; an import waiting and one running;
// a logo on the first twenty collections, the workspace's three pictures and every account's avatar.
// One in twenty more lie unused past the grace, for the pass to mark, and two thirds of every
// fiftieth are marked and named by nothing, for the take.
func seedMedia(ctx context.Context, container *tcpostgres.PostgresContainer, tenant, hub, account string, files, pages int) error {
	n := strconv.Itoa(files)
	file := func(expr string) string { return "md5('media' || (" + expr + "))::uuid" }
	for _, statement := range []string{
		`INSERT INTO media_object (id, tenant_id, storage_key, mime_type, byte_size, usage, status, created_by, created_at)
		 SELECT ` + file("g") + `, '` + tenant + `', 'media/` + tenant + `/' || g, 'image/png', 9, 'ATTACHMENT',
		        'READY', '` + account + `', now() - interval '2 days'
		 FROM generate_series(1, ` + n + `) g`,
		`INSERT INTO item_attachment (tenant_id, item_id, media_id)
		 SELECT '` + tenant + `', w.id, ` + file("w.n * 3") + `
		 FROM (SELECT id, row_number() OVER (ORDER BY id) AS n FROM work_item WHERE tenant_id = '` + tenant + `') w
		 WHERE w.n * 3 <= ` + n,
		`INSERT INTO page (id, tenant_id, hub_id, title, order_key, created_by, created_at, updated_by, updated_at, cover)
		 SELECT md5('page' || g)::uuid, '` + tenant + `', '` + hub + `', 'Page ' || g, lpad(g::text, 8, '0'),
		        '` + account + `', now(), '` + account + `', now(),
		        CASE WHEN g % 10 = 0 THEN jsonb_build_object('source', 'IMAGE', 'key',
		          ` + file("g * 7") + `::text, 'position', 50) END
		 FROM generate_series(1, ` + strconv.Itoa(pages) + `) g`,
		`INSERT INTO page_media (tenant_id, page_id, media_id)
		 SELECT tenant_id, id, (cover->>'key')::uuid FROM page WHERE cover->>'source' = 'IMAGE'`,
		// Intake entries, two files each.
		`INSERT INTO jumble_entry (id, tenant_id, channel, attachments)
		 SELECT md5('intake' || g)::uuid, '` + tenant + `', 'EMAIL', ARRAY[` + file("g * 40 + 1") + `, ` + file("g * 40 + 21") + `]
		 FROM generate_series(0, ` + n + ` / 40 - 1) g`,
		// Boards, ten files each, and board templates.
		`INSERT INTO whiteboard (id, tenant_id, hub_id, title, created_by, created_at, updated_by, updated_at)
		 SELECT md5('board' || b)::uuid, '` + tenant + `', '` + hub + `', 'Board ' || b, '` + account + `', now(),
		        '` + account + `', now()
		 FROM generate_series(0, ` + n + ` / 200) b`,
		`INSERT INTO whiteboard_media (tenant_id, whiteboard_id, media_id)
		 SELECT '` + tenant + `', md5('board' || (g / 200))::uuid, ` + file("g") + `
		 FROM generate_series(1, ` + n + `) g WHERE g % 20 = 2`,
		`INSERT INTO whiteboard_template (id, tenant_id, name, scene, created_by, created_at, updated_by, updated_at)
		 SELECT md5('template' || b)::uuid, '` + tenant + `', 'Template ' || b, '[{"type": "note"}]', '` + account + `', now(),
		        '` + account + `', now()
		 FROM generate_series(0, ` + n + ` / 2000) b`,
		`INSERT INTO whiteboard_template_media (tenant_id, template_id, media_id)
		 SELECT '` + tenant + `', md5('template' || (g / 2000))::uuid, ` + file("g") + `
		 FROM generate_series(1, ` + n + `) g WHERE g % 100 = 4`,
		// Inventory objects, five files each.
		`INSERT INTO cmdb_ci (id, tenant_id, hub_id, class_key, name, stage, status, created_by, created_at,
		                      updated_by, updated_at)
		 SELECT md5('ci' || c)::uuid, '` + tenant + `', '` + hub + `', 'hardware', 'Object ' || c, 'IN_USE', 'OK',
		        '` + account + `', now(), '` + account + `', now()
		 FROM generate_series(0, ` + n + ` / 100) c`,
		`INSERT INTO cmdb_ci_media (tenant_id, ci_id, media_id)
		 SELECT '` + tenant + `', md5('ci' || (g / 100))::uuid, ` + file("g") + `
		 FROM generate_series(1, ` + n + `) g WHERE g % 20 = 6`,
		// Earlier versions of files.
		`INSERT INTO media_version (tenant_id, media_id, number, earlier_media_id, saved_by, saved_at)
		 SELECT '` + tenant + `', ` + file("g") + `, 1, ` + file("g + 1") + `, '` + account + `', now()
		 FROM generate_series(1, ` + n + ` - 1) g WHERE g % 50 = 8`,
		// An import waiting and one running.
		`INSERT INTO import_run (id, tenant_id, requested_by, kind, media_id, hub_id, status)
		 SELECT md5('import' || g)::uuid, '` + tenant + `', '` + account + `', 'CSV', ` + file("g * 50 + 10") + `,
		        '` + hub + `', CASE g WHEN 0 THEN 'PENDING' ELSE 'RUNNING' END
		 FROM generate_series(0, 1) g`,
		// Logos, the workspace's pictures and every account's avatar.
		`UPDATE container SET logo_media_id = ` + file("1000 + n.r * 100 + 12") + `
		 FROM (SELECT id, row_number() OVER (ORDER BY id) AS r FROM container
		       WHERE tenant_id = '` + tenant + `' AND type = 'COLLECTION' LIMIT 20) n
		 WHERE container.id = n.id`,
		`INSERT INTO workspace_picture (tenant_id, picture, media_id)
		 SELECT '` + tenant + `', p, ` + file("200 + i") + `
		 FROM unnest(ARRAY['LOGO_LIGHT', 'LOGO_DARK', 'SYMBOL']) WITH ORDINALITY AS x(p, i)`,
		`UPDATE account SET avatar_media_id = ` + file("300 + n.r * 100 + 14") + `
		 FROM (SELECT id, row_number() OVER (ORDER BY id) AS r FROM account WHERE tenant_id = '` + tenant + `') n
		 WHERE account.id = n.id AND 300 + n.r * 100 + 14 <= ` + n,
		// Unused past the grace, for the mark; marked and named by nothing, for the take.
		`UPDATE media_object SET unreferenced_since = now() - interval '2 days'
		 WHERE id IN (SELECT ` + file("g") + ` FROM generate_series(1, ` + n + `) g WHERE g % 20 = 13)`,
		`UPDATE media_object SET deleted_at = now() - interval '2 days'
		 WHERE id IN (SELECT ` + file("g") + ` FROM generate_series(1, ` + n + `) g WHERE g % 50 = 17 AND g % 3 <> 0)`,
		`ANALYZE`,
	} {
		if err := psql(ctx, container, oneLine(statement)); err != nil {
			return err
		}
	}
	return nil
}

// mediaPassScript is the pass as the server runs it: each batch's statements, as sqlc sends them,
// in a transaction of its own, then the take and the removal of the rows it took (the bytes are the
// store's, outside the database). It reports the batches, the longest one, the whole pass, and the
// rows it marked and removed.
func mediaPassScript(batch int) (string, error) {
	generated, err := os.ReadFile(repositoryRoot() + "/infrastructure/postgres/sqlc/Media.sql.go")
	if err != nil {
		return "", err
	}
	texts := map[string]string{}
	for _, name := range []string{"lockMediaBatch", "reviveReferencedMediaObjects", "recountMediaReferences",
		"markMediaOrphans", "takeMediaOrphans", "removeMediaObjectRows"} {
		found := regexp.MustCompile("(?s)const " + name + " = `(.*?)`").FindSubmatch(generated)
		if found == nil {
			return "", fmt.Errorf("no statement %s", name)
		}
		texts[name] = "'" + strings.ReplaceAll(string(found[1]), "'", "''") + "'"
	}
	return `DO $pass$
DECLARE
  after uuid := '00000000-0000-0000-0000-000000000000';
  ids uuid[];
  began timestamptz := clock_timestamp();
  started timestamptz;
  longest interval := interval '0';
  batches int := 0;
  rows int;
  marked int := 0;
  taken uuid[];
  removed int := 0;
BEGIN
  LOOP
    started := clock_timestamp();
    EXECUTE 'SELECT array_agg(id ORDER BY id) FROM (' || ` + texts["lockMediaBatch"] + ` || ') b'
      INTO ids USING after, ` + strconv.Itoa(batch) + `;
    IF ids IS NULL THEN
      COMMIT;
      EXIT;
    END IF;
    EXECUTE ` + texts["reviveReferencedMediaObjects"] + ` USING ids, now() - interval '1 day';
    EXECUTE ` + texts["recountMediaReferences"] + ` USING now(), ids;
    EXECUTE ` + texts["markMediaOrphans"] + ` USING now(), ids, now() - interval '1 hour', now() - interval '1 day';
    GET DIAGNOSTICS rows = ROW_COUNT;
    marked := marked + rows;
    COMMIT;
    longest := greatest(longest, clock_timestamp() - started);
    batches := batches + 1;
    after := ids[array_upper(ids, 1)];
  END LOOP;
  EXECUTE 'SELECT array_agg(id) FROM (' || ` + texts["takeMediaOrphans"] + ` || ') t'
    INTO taken USING now() - interval '1 hour', 100;
  IF taken IS NOT NULL THEN
    EXECUTE ` + texts["removeMediaObjectRows"] + ` USING taken;
    GET DIAGNOSTICS removed = ROW_COUNT;
  END IF;
  COMMIT;
  RAISE NOTICE 'pass batches=% longest_ms=% seconds=% marked=% taken=%', batches,
    round(extract(epoch FROM longest) * 1000), round(extract(epoch FROM clock_timestamp() - began)::numeric, 2),
    marked, removed;
END
$pass$;
`, nil
}

type mediaPass struct {
	batches int
	longest float64
	seconds float64
	marked  int
	taken   int
}

// runMediaPass runs the pass's script as the application's role inside the workspace.
func runMediaPass(ctx context.Context, container *tcpostgres.PostgresContainer, tenant, script string) (mediaPass, error) {
	local, err := os.CreateTemp("", "hubtask-media-pass-*.sql")
	if err != nil {
		return mediaPass{}, err
	}
	defer func() { _ = os.Remove(local.Name()) }()
	if _, err := local.WriteString(script); err != nil {
		return mediaPass{}, err
	}
	_ = local.Close()
	if err := container.CopyFileToContainer(ctx, local.Name(), "/tmp/media-pass.sql", 0o644); err != nil {
		return mediaPass{}, err
	}
	out, err := containerOutput(ctx, container, "psql", "-U", "postgres", "-d", "hubtask_load", "-v", "ON_ERROR_STOP=1",
		"-c", "SET ROLE hubtask_app", "-c", "SET app.tenant_id = '"+tenant+"'", "-f", "/tmp/media-pass.sql")
	if err != nil {
		return mediaPass{}, err
	}
	found := regexp.MustCompile(`pass batches=(\d+) longest_ms=(\d+) seconds=([\d.]+) marked=(\d+) taken=(\d+)`).
		FindStringSubmatch(out)
	if found == nil {
		return mediaPass{}, fmt.Errorf("the pass reported nothing: %s", out)
	}
	var pass mediaPass
	pass.batches, _ = strconv.Atoi(found[1])
	pass.longest, _ = strconv.ParseFloat(found[2], 64)
	pass.seconds, _ = strconv.ParseFloat(found[3], 64)
	pass.marked, _ = strconv.Atoi(found[4])
	pass.taken, _ = strconv.Atoi(found[5])
	return pass, nil
}

// placements claims a random file of the workspace twenty times a second over four callers for
// hold seconds, as ClaimMediaObject does, and answers each placement's time in ms.
func placements(ctx context.Context, container *tcpostgres.PostgresContainer, tenant string, files, hold int) ([]float64, error) {
	script := "\\set n random(1, " + strconv.Itoa(files) + ")\nBEGIN;\nSET LOCAL ROLE hubtask_app;\n" +
		"SELECT set_config('app.tenant_id', '" + tenant + "', true);\n" +
		"UPDATE media_object SET ref_count = ref_count + 1, unreferenced_since = NULL " +
		"WHERE id = md5('media' || :n)::uuid AND deleted_at IS NULL;\nCOMMIT;\n"
	local, err := os.CreateTemp("", "hubtask-placements-*.sql")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.Remove(local.Name()) }()
	if _, err := local.WriteString(script); err != nil {
		return nil, err
	}
	_ = local.Close()
	if err := container.CopyFileToContainer(ctx, local.Name(), "/tmp/placements.sql", 0o644); err != nil {
		return nil, err
	}
	prefix := "/tmp/bench-placements"
	if _, err := containerOutput(ctx, container, "pgbench", "-U", "postgres", "-d", "hubtask_load", "-n",
		"-c", "4", "-j", "4", "-R", "20", "-T", strconv.Itoa(hold), "-f", "/tmp/placements.sql",
		"-l", "--log-prefix="+prefix); err != nil {
		return nil, err
	}
	logged, err := containerOutput(ctx, container, "sh", "-c", "cat "+prefix+".* && rm -f "+prefix+".*")
	if err != nil {
		return nil, err
	}
	var samples []float64
	for _, line := range strings.Split(logged, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		if micros, err := strconv.ParseFloat(fields[2], 64); err == nil {
			samples = append(samples, micros/1000)
		}
	}
	if len(samples) == 0 {
		return nil, fmt.Errorf("pgbench logged no placement")
	}
	return samples, nil
}
