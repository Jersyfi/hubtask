// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package importer_test

import (
	"context"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/archive"
	repository "github.com/Jersyfi/hubtask/core/application/repository/importer"
	"github.com/Jersyfi/hubtask/core/application/service/importer"
	domain "github.com/Jersyfi/hubtask/core/domain/model/importer"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
)

const topPage, pageUnder = "0192f000-0000-7000-8000-0000000000c1", "0192f000-0000-7000-8000-0000000000c2"

// pageTree is a file of two pages of the run's hub, the second under the first.
type pageTree struct{}

func (pageTree) Kind() domain.Kind { return domain.KindCSV }
func (pageTree) Convert(_ context.Context, source repository.Source) (repository.Result, error) {
	page := func(id string, parent any) archive.Record {
		return archive.Record{ID: id, Op: archive.OpUpsert, UpdatedAt: source.Now, Data: map[string]any{
			"id": id, "hub_id": source.Hub.String(), "parent_id": parent, "title": "page", "body": "",
			"order_key": "a", "created_by": source.Actor.String(), "version": 1,
		}}
	}
	return repository.Result{Records: map[string][]archive.Record{
		"pages": {page(topPage, nil), page(pageUnder, topPage)},
	}}, nil
}

func pagesRunner(options *placeOptions) (importer.Runner, *runs, *importRepo) {
	run := newRuns()
	run.rows[runID] = pendingRun()
	object := readyObject()
	r, landed, _, _ := runner(run, object, map[string][]byte{object.StorageKey: []byte("pages")}, converter{})
	r.Converters = map[domain.Kind]repository.Converter{domain.KindCSV: pageTree{}}
	r.Options = options
	return r, run, landed
}

// application.md §5: pages with a parent arrive flat where the Wiki is not in use at the hub the
// import lands in, and keep their tree where it is.
func TestPagesWithAParentArriveFlatWhereTheWikiIsNotInUse(t *testing.T) {
	for _, c := range []struct {
		name   string
		off    map[module.OptionRef]string
		parent any
	}{
		{"the Wiki off", map[module.OptionRef]string{{Module: module.Knowledge}: module.OffCode}, nil},
		{"the Wiki in use", nil, topPage},
	} {
		t.Run(c.name, func(t *testing.T) {
			options := &placeOptions{off: c.off}
			r, run, landed := pagesRunner(options)
			if err := r.Run(context.Background(), importer.RunInput{ImportID: runID, TenantID: tenantID}); err != nil {
				t.Fatal(err)
			}
			if finished := run.rows[runID]; finished.Status != domain.StatusSucceeded {
				t.Fatalf("run = %+v", finished)
			}
			if len(landed.rows["page"]) != 2 {
				t.Fatalf("landed pages %v, want both", landed.rows["page"])
			}
			if got := landed.rows["page"][pageUnder]["parent_id"]; got != c.parent {
				t.Errorf("the page under another landed with the parent %v, want %v", got, c.parent)
			}
			if len(options.asked) != 1 || options.asked[0].ref != (module.OptionRef{Module: module.Knowledge}) ||
				options.asked[0].hub != hubID {
				t.Errorf("asked %+v, want the Wiki at the run's hub", options.asked)
			}
		})
	}
}

// commentedPage is a file of one page of the run's hub with a comment on it.
type commentedPage struct{}

func (commentedPage) Kind() domain.Kind { return domain.KindCSV }
func (commentedPage) Convert(ctx context.Context, source repository.Source) (repository.Result, error) {
	result, err := pageTree{}.Convert(ctx, source)
	if err != nil {
		return result, err
	}
	const comment = "0192f000-0000-7000-8000-0000000000c3"
	result.Records["page_comments"] = []archive.Record{{ID: comment, Op: archive.OpUpsert, UpdatedAt: source.Now, Data: map[string]any{
		"id": comment, "page_id": topPage, "body": "words", "author_name": "Ada", "created_at": source.Now,
	}}}
	return result, nil
}

// application.md §5, UC-WRK-50 check 9: an import asks the Wiki's Comments at the hub before it
// writes a page's comments, leaves them out and names them where the hub does not use it, and
// still writes the pages.
func TestPageCommentsArriveOnlyWhereTheWikisCommentsAreInUse(t *testing.T) {
	for _, c := range []struct {
		name     string
		off      map[module.OptionRef]string
		comments int
	}{
		{"Comments out of use", map[module.OptionRef]string{module.PageComments: module.OptionOffCode}, 0},
		{"Comments in use", nil, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			options := &placeOptions{off: c.off}
			r, run, landed := pagesRunner(options)
			r.Converters = map[domain.Kind]repository.Converter{domain.KindCSV: commentedPage{}}
			if err := r.Run(context.Background(), importer.RunInput{ImportID: runID, TenantID: tenantID}); err != nil {
				t.Fatal(err)
			}
			finished := run.rows[runID]
			if finished.Status != domain.StatusSucceeded {
				t.Fatalf("run = %+v", finished)
			}
			if len(landed.rows["page"]) != 2 || len(landed.rows["page_comment"]) != c.comments {
				t.Errorf("landed pages %d, comments %d, want 2 and %d", len(landed.rows["page"]), len(landed.rows["page_comment"]), c.comments)
			}
			if got := finished.Report.Withheld["option_off_page_comments"]; got != 1-c.comments {
				t.Errorf("withheld = %v, want %d page comment named", finished.Report.Withheld, 1-c.comments)
			}
			for _, asked := range options.asked {
				if asked.ref == module.PageComments && asked.hub == hubID {
					return
				}
			}
			t.Errorf("asked %+v, want the Wiki's Comments at the run's hub", options.asked)
		})
	}
}
