// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"
	"slices"
	"testing"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/planning"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

type estimateStore struct {
	held  map[shared.ID]planning.Estimate
	asked []shared.ID
}

func (s *estimateStore) Estimates(_ context.Context, ids []shared.ID) (map[shared.ID]planning.Estimate, error) {
	s.asked = append(s.asked, ids...)
	out := map[shared.ID]planning.Estimate{}
	for _, id := range ids {
		if estimate, held := s.held[id]; held {
			out[id] = estimate
		}
	}
	return out, nil
}

// estimateOptions answers the option as in use, except at the collections in off.
type estimateOptions struct {
	off   []shared.ID
	err   error
	asked []module.OptionRef
}

func (o *estimateOptions) RequireOption(_ context.Context, _ appshared.ActorContext, _, collection shared.ID, ref module.OptionRef) error {
	o.asked = append(o.asked, ref)
	if o.err != nil {
		return o.err
	}
	if slices.Contains(o.off, collection) {
		return module.OptionRefusal(ref, module.OptionOffCode)
	}
	return nil
}

var (
	estimatedPlace = shared.MustParseID("0192f000-0000-7000-8000-0000000005e1")
	quietPlace     = shared.MustParseID("0192f000-0000-7000-8000-0000000005e2")
	pointed        = shared.MustParseID("0192f000-0000-7000-8000-0000000005f1")
	sized          = shared.MustParseID("0192f000-0000-7000-8000-0000000005f2")
	unestimated    = shared.MustParseID("0192f000-0000-7000-8000-0000000005f3")
	elsewhere      = shared.MustParseID("0192f000-0000-7000-8000-0000000005f4")
)

func estimatePage(t *testing.T, asked Expansion, options *estimateOptions) (usecase.Output, *estimateStore, error) {
	t.Helper()
	store := &estimateStore{held: map[shared.ID]planning.Estimate{
		pointed:   {EntryID: pointed, Unit: planning.EstimateUnit("POINTS"), Value: 8},
		sized:     {EntryID: sized, Unit: planning.EstimateUnit("SIZE"), Value: 3, Size: "M"},
		elsewhere: {EntryID: elsewhere, Unit: planning.EstimateUnit("POINTS"), Value: 5},
	}}
	reading := PartsReading{Estimates: EstimateReading{
		Estimates: store, Options: options, UnitOfWork: &unitOfWork{},
		Containers: &containers{stored: map[shared.ID]domain.Container{
			estimatedPlace: {ID: estimatedPlace, ParentID: hubID}, quietPlace: {ID: quietPlace, ParentID: hubID},
		}},
	}}
	items := []domain.WorkItem{
		{ID: pointed, CollectionID: estimatedPlace}, {ID: sized, CollectionID: estimatedPlace},
		{ID: unestimated, CollectionID: estimatedPlace}, {ID: elsewhere, CollectionID: quietPlace},
	}
	out := usecase.Output{
		"data":   []usecase.Output{{"id": pointed.String()}, {"id": unestimated.String()}},
		"groups": []usecase.Output{{"data": []usecase.Output{{"id": sized.String()}, {"id": elsewhere.String()}}}},
	}
	answered, err := reading.Page(context.Background(), actor(), asked, items, out)
	return answered, store, err
}

func rowOf(out usecase.Output, id shared.ID) usecase.Output {
	rows, _ := out["data"].([]usecase.Output)
	for _, group := range out["groups"].([]usecase.Output) {
		more, _ := group["data"].([]usecase.Output)
		rows = append(rows, more...)
	}
	for _, row := range rows {
		if row["id"] == id.String() {
			return row
		}
	}
	return nil
}

// #s6, UC-PLN-07: the list's column reads each entry's estimate where the option is in use.
func TestAnEstimateIsAnsweredWhereAskedAndTheOptionIsInUse(t *testing.T) {
	options := &estimateOptions{off: []shared.ID{quietPlace}}
	out, store, err := estimatePage(t, Expansion{Estimate: true}, options)
	if err != nil {
		t.Fatal(err)
	}
	if got := rowOf(out, pointed)["estimate"]; !equalOutput(got, usecase.Output{"unit": "POINTS", "value": 8.0, "size": nil}) {
		t.Fatalf("points: %v", got)
	}
	if got := rowOf(out, sized)["estimate"]; !equalOutput(got, usecase.Output{"unit": "SIZE", "value": 3.0, "size": "M"}) {
		t.Fatalf("a size in a group: %v", got)
	}
	if _, held := rowOf(out, unestimated)["estimate"]; held {
		t.Fatal("an entry without an estimate carries one")
	}
	if _, held := rowOf(out, elsewhere)["estimate"]; held {
		t.Fatal("an estimate shows where the option is off")
	}
	if slices.Contains(store.asked, elsewhere) {
		t.Fatal("the estimate of an entry where the option is off was read")
	}
	if len(options.asked) != 2 || options.asked[0] != module.Estimates {
		t.Fatalf("the option asked once per place: %v", options.asked)
	}
}

func TestAnEstimateIsNotReadUnasked(t *testing.T) {
	options := &estimateOptions{}
	out, store, err := estimatePage(t, Expansion{}, options)
	if err != nil {
		t.Fatal(err)
	}
	if _, held := rowOf(out, pointed)["estimate"]; held || len(store.asked) > 0 || len(options.asked) > 0 {
		t.Fatalf("unasked, the estimate was read: %v %v", store.asked, options.asked)
	}
}

func TestAFailingOptionReadFailsTheReadAndUnwiredAnswersNone(t *testing.T) {
	broken := errors.New("store down")
	if _, _, err := estimatePage(t, Expansion{Estimate: true}, &estimateOptions{err: broken}); !errors.Is(err, broken) {
		t.Fatalf("a failing option read is not a place without the option: %v", err)
	}
	out, err := PartsReading{}.Page(context.Background(), actor(), Expansion{Estimate: true},
		[]domain.WorkItem{{ID: pointed, CollectionID: estimatedPlace}}, usecase.Output{"data": []usecase.Output{{"id": pointed.String()}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, held := rowOf(usecase.Output{"data": out["data"], "groups": []usecase.Output{}}, pointed)["estimate"]; held {
		t.Fatal("unwired, an entry carries an estimate")
	}
}

func equalOutput(got any, want usecase.Output) bool {
	out, ok := got.(usecase.Output)
	if !ok || len(out) != len(want) {
		return false
	}
	for key, value := range want {
		if out[key] != value {
			return false
		}
	}
	return true
}

// #s7: the entry's own read answers its estimate where asked and the option is in use there.
func TestTheEntrysReadAnswersItsEstimateWhereAsked(t *testing.T) {
	read := func(t *testing.T, input usecase.Input, options *estimateOptions) usecase.Output {
		t.Helper()
		store, containerStore := readFixture()
		out, err := GetWorkItem{
			Items: store, Containers: containerStore, Authorizer: &authorizer{}, UnitOfWork: &unitOfWork{},
			Parts: PartsReading{Estimates: EstimateReading{
				Estimates: &estimateStore{held: map[shared.ID]planning.Estimate{
					readItemID: {EntryID: readItemID, Unit: planning.EstimateUnit("POINTS"), Value: 5},
				}},
				Options: options, Containers: containerStore, UnitOfWork: &unitOfWork{},
			}},
		}.Descriptor().Handler.Invoke(t.Context(), actorFixture(), input)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	asked := usecase.Input{"item_id": readItemID.String(), "expand_estimate": true}
	if got := read(t, asked, &estimateOptions{})["estimate"]; !equalOutput(got, usecase.Output{"unit": "POINTS", "value": 5.0, "size": nil}) {
		t.Fatalf("asked: %v", got)
	}
	if _, held := read(t, usecase.Input{"item_id": readItemID.String()}, &estimateOptions{})["estimate"]; held {
		t.Fatal("unasked, the entry carries its estimate")
	}
	if _, held := read(t, asked, &estimateOptions{off: []shared.ID{readCollectionID}})["estimate"]; held {
		t.Fatal("an estimate shows where the option is off")
	}
}
