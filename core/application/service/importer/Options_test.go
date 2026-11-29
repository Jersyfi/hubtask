// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package importer_test

import (
	"context"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/archive"
	repository "github.com/Jersyfi/hubtask/core/application/repository/importer"
	"github.com/Jersyfi/hubtask/core/application/service/importer"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/importer"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// application.md §5 and UC-WRK-50 check 9: an import asks the options for what the file brings -
// sprints, estimates, types - and leaves out and names a part its place does not use.

// plannedEntries is the fake converter's file with a sprint, an estimate and a type of its own.
type plannedEntries struct{ converter }

func (c plannedEntries) Convert(ctx context.Context, source repository.Source) (repository.Result, error) {
	result, err := c.converter.Convert(ctx, source)
	if err != nil {
		return result, err
	}
	entries := result.Records["work_items"]
	first, second := entries[0], entries[1]
	first.Data["entry_type"] = "story"
	second.Data["entry_type"] = work.SystemEntryTypeKey(work.ItemTask)
	collection := result.Records["containers"][0].ID
	const sprint, story = "0192f000-0000-7000-8000-0000000000a1", "0192f000-0000-7000-8000-0000000000a2"
	record := func(id string, data map[string]any) archive.Record {
		data["id"] = id
		return archive.Record{ID: id, Op: archive.OpUpsert, UpdatedAt: source.Now, Data: data}
	}
	result.Records["entry_types"] = []archive.Record{record(story, map[string]any{"key": "story", "level": "TASK"})}
	result.Records["sprints"] = []archive.Record{record(sprint, map[string]any{"collection_id": collection, "name": "one"})}
	// The fake write port keys every row by `id`; the real one keys a membership by both ends.
	result.Records["sprint_entries"] = []archive.Record{record(sprint+"/"+first.ID, map[string]any{"sprint_id": sprint, "entry_id": first.ID})}
	result.Records["entry_estimates"] = []archive.Record{record(first.ID+"/e", map[string]any{"entry_id": first.ID, "unit": "POINTS"})}
	return result, nil
}

// placeOptions answers an option out of use where it is named off, and records each question.
type placeOptions struct {
	off   map[module.OptionRef]string
	fail  error
	asked []askedOption
}

type askedOption struct {
	actor           appshared.ActorContext
	hub, collection shared.ID
	ref             module.OptionRef
}

func (o *placeOptions) RequireOption(
	_ context.Context, actor appshared.ActorContext, hub, collection shared.ID, ref module.OptionRef,
) error {
	o.asked = append(o.asked, askedOption{actor: actor, hub: hub, collection: collection, ref: ref})
	if o.fail != nil {
		return o.fail
	}
	if code, off := o.off[ref]; off {
		return module.OptionRefusal(ref, code)
	}
	return nil
}

func optionsRunner(options *placeOptions) (importer.Runner, *runs, *importRepo) {
	run := newRuns()
	run.rows[runID] = pendingRun()
	object := readyObject()
	r, landed, _, _ := runner(run, object, map[string][]byte{object.StorageKey: []byte("one\ntwo\n")}, converter{})
	r.Converters = map[domain.Kind]repository.Converter{domain.KindCSV: plannedEntries{}}
	r.Options = options
	return r, run, landed
}

func TestAnImportLeavesOutAndNamesWhatItsPlaceDoesNotUse(t *testing.T) {
	options := &placeOptions{off: map[module.OptionRef]string{
		module.Sprints: module.OptionOffCode, module.TypesForms: module.OffCode,
	}}
	r, run, landed := optionsRunner(options)
	if err := r.Run(context.Background(), importer.RunInput{ImportID: runID, TenantID: tenantID}); err != nil {
		t.Fatal(err)
	}
	finished := run.rows[runID]
	if finished.Status != domain.StatusSucceeded {
		t.Fatalf("run = %+v", finished)
	}
	if len(landed.rows["sprint"]) != 0 || len(landed.rows["sprint_entry"]) != 0 || len(landed.rows["entry_type"]) != 0 {
		t.Errorf("landed sprints %v, memberships %v, types %v, want none", landed.rows["sprint"], landed.rows["sprint_entry"], landed.rows["entry_type"])
	}
	if len(landed.rows["entry_estimate"]) != 1 {
		t.Errorf("landed estimates %v, want the one the place uses", landed.rows["entry_estimate"])
	}
	if len(landed.rows["work_item"]) != 2 {
		t.Fatalf("landed entries %v, want both", landed.rows["work_item"])
	}
	for id, entry := range landed.rows["work_item"] {
		if key := entry["entry_type"]; key != nil && key != work.SystemEntryTypeKey(work.ItemTask) {
			t.Errorf("entry %s keeps the type %v where Types and forms is out of use", id, key)
		}
	}
	withheld := finished.Report.Withheld
	if withheld["option_off_sprints"] != 1 || withheld["option_off_types"] != 1 {
		t.Errorf("withheld = %v, want the sprint and the type named", withheld)
	}
	if _, named := withheld["option_off_estimates"]; named {
		t.Errorf("withheld = %v, names estimates the place uses", withheld)
	}
	// Asked at the hub the import creates its collection under, as the importing person.
	if len(options.asked) != 3 {
		t.Fatalf("asked %+v, want sprints, estimates and types", options.asked)
	}
	for _, asked := range options.asked {
		if asked.hub != hubID || !asked.collection.IsZero() || asked.actor.AccountID != accountID || asked.actor.TenantID != tenantID {
			t.Errorf("asked %+v, want the run's hub as its requester", asked)
		}
	}
}

func TestAnImportIntoACollectionAsksItsOptionsThere(t *testing.T) {
	options := &placeOptions{off: map[module.OptionRef]string{module.Estimates: module.OptionOffCode}}
	r, run, _ := intoRunner(t, &storyForm{})
	r.Converters = map[domain.Kind]repository.Converter{domain.KindCSV: estimatedInto{}}
	r.Options = options
	if err := r.Run(context.Background(), importer.RunInput{ImportID: runID, TenantID: tenantID}); err != nil {
		t.Fatal(err)
	}
	if got := run.rows[runID].Report.Withheld["option_off_estimates"]; got != 1 {
		t.Errorf("withheld = %v, want the estimate named", run.rows[runID].Report.Withheld)
	}
	if len(options.asked) != 1 || options.asked[0].collection != collectionID || options.asked[0].ref != module.Estimates {
		t.Errorf("asked %+v, want estimates at the collection", options.asked)
	}
}

// estimatedInto is one entry into the target collection, with an estimate.
type estimatedInto struct{}

func (estimatedInto) Kind() domain.Kind { return domain.KindCSV }
func (estimatedInto) Convert(_ context.Context, source repository.Source) (repository.Result, error) {
	const entry = "0192f000-0000-7000-8000-0000000000b1"
	into := source.Into.Collection.String()
	return repository.Result{Records: map[string][]archive.Record{
		"work_items": {{ID: entry, Op: archive.OpUpsert, UpdatedAt: source.Now, Data: map[string]any{
			"id": entry, "collection_id": into, "type": "TASK", "title": "one", "path": "/" + entry + "/", "depth": 0,
			"order_key": "a", "created_by": source.Actor.String(), "version": 1,
		}}},
		"entry_estimates": {{ID: entry + "/e", Op: archive.OpUpsert, UpdatedAt: source.Now, Data: map[string]any{
			"id": entry + "/e", "entry_id": entry, "unit": "POINTS",
		}}},
	}}, nil
}

func TestAnOptionThatCannotBeAskedRetriesTheImport(t *testing.T) {
	options := &placeOptions{fail: shared.ErrUnavailable.WithDetail("db.unavailable")}
	r, run, landed := optionsRunner(options)
	if err := r.Run(context.Background(), importer.RunInput{ImportID: runID, TenantID: tenantID}); err == nil {
		t.Fatal("the database away is the job's retry")
	}
	if got := run.rows[runID]; got.Status != domain.StatusRunning || len(landed.rows["work_item"]) != 0 {
		t.Errorf("run = %+v, landed %v", got, landed.rows["work_item"])
	}
}
