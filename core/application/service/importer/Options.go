// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package importer

import (
	"context"
	"errors"
	"slices"

	"github.com/Jersyfi/hubtask/core/application/archive"
	repository "github.com/Jersyfi/hubtask/core/application/repository/importer"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/importer"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// OptionAsker refuses an option out of use at a hub, or at a collection of it (setting.Modules).
type OptionAsker interface {
	RequireOption(ctx context.Context, actor appshared.ActorContext, hubID, collectionID shared.ID, ref module.OptionRef) error
}

// optionPart is what a file brings that an option governs: the entities it lands as, the first
// one counted in the report.
type optionPart struct {
	name     string
	option   module.OptionRef
	entities []string
}

var optionParts = []optionPart{
	{name: "sprints", option: module.Sprints, entities: []string{"sprints", "sprint_entries"}},
	{name: "estimates", option: module.Estimates, entities: []string{"entry_estimates"}},
	{name: "types", option: module.TypesForms, entities: []string{"entry_types"}},
}

// leaveOut asks the options for each part the file brings, at the collection the import lands in
// or at the hub it creates its collections under, and takes out each part its place does not use
// (application.md §5, UC-WRK-50 check 9): the restore's applier passes no gate. An entry keeps
// landing; one of a type of its own takes its level's system type. It answers the parts left out,
// counted, for the report.
func (r Runner) leaveOut(ctx context.Context, run domain.Run, collection work.Container, result *repository.Result) (map[string]int, error) {
	if r.Options == nil {
		return nil, nil
	}
	actor := appshared.ActorContext{
		Kind: appshared.ActorUser, TenantID: run.TenantID, AccountID: run.RequestedBy, Channel: string(work.ChannelImport),
	}
	var left map[string]int
	for _, part := range optionParts {
		count := len(result.Records[part.entities[0]])
		typed := part.option == module.TypesForms && ownTypes(result)
		if count == 0 && !typed {
			continue
		}
		err := r.Options.RequireOption(ctx, actor, run.HubID, collection.ID, part.option)
		if err == nil {
			continue
		}
		if !optionOff(err) {
			return nil, err
		}
		for _, entity := range part.entities {
			delete(result.Records, entity)
		}
		if part.option == module.TypesForms {
			for _, record := range result.Records["work_items"] {
				if !systemType(record.Data["entry_type"]) {
					record.Data["entry_type"] = nil
				}
			}
		}
		if count > 0 {
			if left == nil {
				left = map[string]int{}
			}
			left["option_off_"+part.name] = count
		}
	}
	return left, nil
}

// optionOff tells the place not using an option from the question failing.
func optionOff(err error) bool {
	var refusal *shared.Error
	return errors.As(err, &refusal) && (refusal.DetailCode == module.OptionOffCode || refusal.DetailCode == module.OffCode)
}

// ownTypes says whether an entry the file brings names a type other than its level's own.
func ownTypes(result *repository.Result) bool {
	return slices.ContainsFunc(result.Records["work_items"], func(record archive.Record) bool {
		return !systemType(record.Data["entry_type"])
	})
}

func systemType(value any) bool {
	key, _ := value.(string)
	return key == "" || slices.ContainsFunc(work.SystemEntryTypes(), func(t work.EntryType) bool { return t.Key == key })
}
