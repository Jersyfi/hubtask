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
// and one whole pass over a workspace of 100,000 files and 10,000 pages, half the job's deadline of
// 60 s.
const (
	mediaPlacementBudget = time.Second
	mediaPassBudget      = 30 * time.Second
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
	} `json:"dataset"`
	Batch      int     `json:"batch"`
	Batches    int     `json:"batches"`
	PassAlone  float64 `json:"pass_alone_s"`
	PassBeside float64 `json:"pass_beside_placements_s"`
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
	for query, into := range map[string]*int{
		"SELECT count(*) FROM page WHERE cover->>'source' = 'IMAGE'": &finding.Dataset.ImageCovers,
		"SELECT count(*) FROM item_attachment":                       &finding.Dataset.Attached,
	} {
		value, err := psqlValue(ctx, container, query)
		if err != nil {
			t.Fatal(err)
		}
		*into, _ = strconv.Atoi(value)
	}

	pass, err := mediaPassScript(finding.Batch)
	if err != nil {
		t.Fatal(err)
	}
	alone, err := runMediaPass(ctx, container, tenant, pass)
	if err != nil {
		t.Fatalf("the pass alone: %v", err)
	}
	finding.PassAlone = alone.seconds
	t.Logf("the pass alone: %d batches in %.1f s, the longest batch %.0f ms", alone.batches, alone.seconds, alone.longest)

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

// seedMedia writes files confirmed uploads into the workspace, one for each of its entries
// attached to it, and pages pages, one in ten with an image cover naming a file its page holds.
func seedMedia(ctx context.Context, container *tcpostgres.PostgresContainer, tenant, hub, account string, files, pages int) error {
	for _, statement := range []string{
		`INSERT INTO media_object (id, tenant_id, storage_key, mime_type, byte_size, usage, status, created_by, created_at)
		 SELECT md5('media' || g)::uuid, '` + tenant + `', 'media/` + tenant + `/' || g, 'image/png', 9, 'ATTACHMENT',
		        'READY', '` + account + `', now() - interval '2 days'
		 FROM generate_series(1, ` + strconv.Itoa(files) + `) g`,
		`INSERT INTO item_attachment (tenant_id, item_id, media_id)
		 SELECT '` + tenant + `', w.id, md5('media' || (w.n * 3))::uuid
		 FROM (SELECT id, row_number() OVER (ORDER BY id) AS n FROM work_item WHERE tenant_id = '` + tenant + `') w
		 WHERE w.n * 3 <= ` + strconv.Itoa(files),
		`INSERT INTO page (id, tenant_id, hub_id, title, order_key, created_by, created_at, updated_by, updated_at, cover)
		 SELECT md5('page' || g)::uuid, '` + tenant + `', '` + hub + `', 'Page ' || g, lpad(g::text, 8, '0'),
		        '` + account + `', now(), '` + account + `', now(),
		        CASE WHEN g % 10 = 0 THEN jsonb_build_object('source', 'IMAGE', 'key',
		          md5('media' || (g * 7))::uuid::text, 'position', 50) END
		 FROM generate_series(1, ` + strconv.Itoa(pages) + `) g`,
		`INSERT INTO page_media (tenant_id, page_id, media_id)
		 SELECT tenant_id, id, (cover->>'key')::uuid FROM page WHERE cover->>'source' = 'IMAGE'`,
		`ANALYZE`,
	} {
		if err := psql(ctx, container, oneLine(statement)); err != nil {
			return err
		}
	}
	return nil
}

// mediaPassScript is the pass as the server runs it: each batch's statements, as sqlc sends them,
// in a transaction of its own, then the take. It reports the batches, the longest one and the
// whole pass.
func mediaPassScript(batch int) (string, error) {
	generated, err := os.ReadFile(repositoryRoot() + "/infrastructure/postgres/sqlc/Media.sql.go")
	if err != nil {
		return "", err
	}
	texts := map[string]string{}
	for _, name := range []string{"lockMediaBatch", "reviveReferencedMediaObjects", "recountMediaReferences",
		"markMediaOrphans", "takeMediaOrphans"} {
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
    COMMIT;
    longest := greatest(longest, clock_timestamp() - started);
    batches := batches + 1;
    after := ids[array_upper(ids, 1)];
  END LOOP;
  EXECUTE ` + texts["takeMediaOrphans"] + ` USING now() - interval '1 hour', 100;
  COMMIT;
  RAISE NOTICE 'pass batches=% longest_ms=% seconds=%', batches,
    round(extract(epoch FROM longest) * 1000), round(extract(epoch FROM clock_timestamp() - began)::numeric, 2);
END
$pass$;
`, nil
}

type mediaPass struct {
	batches int
	longest float64
	seconds float64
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
	found := regexp.MustCompile(`pass batches=(\d+) longest_ms=(\d+) seconds=([\d.]+)`).FindStringSubmatch(out)
	if found == nil {
		return mediaPass{}, fmt.Errorf("the pass reported nothing: %s", out)
	}
	var pass mediaPass
	pass.batches, _ = strconv.Atoi(found[1])
	pass.longest, _ = strconv.ParseFloat(found[2], 64)
	pass.seconds, _ = strconv.ParseFloat(found[3], 64)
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
