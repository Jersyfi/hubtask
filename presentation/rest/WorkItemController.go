// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package rest

import (
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/presentation/openapi"
)

// workItemResponse maps the catalogue's output onto the generated schema. The mapping lives here
// because the generated types are the contract's shape rather than the domain's
// (project-structure.md §3).
func workItemResponse(out usecase.Output) openapi.WorkItem {
	path := out.String("path")
	depth := out.Int("depth")
	orderKey := out.String("order_key")
	createdBy := uuidValue(out.String("created_by"))
	createdAt := timeValue(out["created_at"])
	updatedAt := timeValue(out["updated_at"])

	item := openapi.WorkItem{
		Id:           uuidValue(out.String("id")),
		Type:         openapi.ItemType(out.String("type")),
		CollectionId: uuidValue(out.String("collection_id")),
		Title:        out.String("title"),
		Completion:   completionResponse(out["completion"]),
		Path:         &path,
		Depth:        &depth,
		OrderKey:     &orderKey,
		CreatedBy:    &createdBy,
		CreatedAt:    &createdAt,
		UpdatedAt:    &updatedAt,
		Version:      out.Int("version"),
	}
	if language := out.String("content_language"); language != "" {
		item.ContentLanguage = &language
	}
	if uid := out.String("calendar_uid"); uid != "" {
		item.CalendarUid = &uid
	}
	if number, ok := out["number"].(int64); ok {
		item.Number = &number
	}
	if entryType := out.String("entry_type"); entryType != "" {
		item.EntryType = &entryType
	}
	if level := out.String("level"); level != "" {
		item.Level = &level
	}
	if status := out.String("status"); status != "" {
		item.Status = &status
	}
	if parent := out.String("parent_id"); parent != "" {
		parentID := uuidValue(parent)
		item.ParentId = &parentID
	}
	if notes := out.String("notes"); notes != "" {
		item.Notes = &notes
	}
	if amount := out.String("amount"); amount != "" {
		item.Amount = &amount
	}
	if _, counted := out["completion_count"]; counted {
		count := out.Int("completion_count")
		item.CompletionCount = &count
	}
	if bucket := out.String("bucket_id"); bucket != "" {
		bucketID := uuidValue(bucket)
		item.BucketId = &bucketID
	}
	if assignee := out.String("assignee_id"); assignee != "" {
		assigneeID := uuidValue(assignee)
		item.AssigneeId = &assigneeID
	}
	if origin := out.String("origin_jumble_id"); origin != "" {
		originID := uuidValue(origin)
		item.OriginJumbleId = &originID
	}
	if rule := out.String("recurrence_rule_id"); rule != "" {
		ruleID := uuidValue(rule)
		item.RecurrenceRuleId = &ruleID
	}
	if source := out.String("recurrence_source_id"); source != "" {
		sourceID := uuidValue(source)
		item.RecurrenceSourceId = &sourceID
	}
	// What the entry's collection hides of it, where the read answered it - every read of an
	// entry does on a wired server (domain-model.md §2).
	if mark, marked := out["hidden"].(map[string]any); marked {
		level, _ := mark["level"].(bool)
		capabilities, _ := mark["capabilities"].([]string)
		if capabilities == nil {
			capabilities = []string{}
		}
		below, _ := mark["below"].(int)
		item.Hidden = &openapi.EntryHidden{Level: level, Capabilities: capabilities, Below: below}
	}
	// The parent in another place and the progress, where the read answered them for this reader.
	if ref, held := out["part_of"].(usecase.Output); held {
		item.PartOf = entryParentRefResponse(ref)
	}
	if matched, held := out["matched"].(bool); held {
		item.Matched = &matched
	}
	if figures, held := out["rollup"].(map[string]any); held {
		item.Rollup = rollupResponse(figures)
		truncated, _ := out["rollup_truncated"].(bool)
		item.RollupTruncated = &truncated
	}
	if progress, held := out["progress"].(map[string]any); held {
		done, _ := progress["done"].(int)
		total, _ := progress["total"].(int)
		item.Progress = &openapi.EntryProgress{Done: done, Total: total}
	}
	if in, held := out["parts_in"].(usecase.Output); held {
		item.PartsIn = entryPartsInResponse(in)
	}
	if estimate, held := out["estimate"].(usecase.Output); held {
		item.Estimate = estimateResponse(estimate)
	}
	// Present exactly when automatic assignment ran: the outcome of an :auto-assign call,
	// or of a create a policy applied to. Absent means it did not run, which is a different
	// answer from "it ran and assigned nobody".
	if outcome, ran := out["auto_assign"].(map[string]any); ran {
		assigned, _ := outcome["assigned"].(bool)
		strategy, _ := outcome["strategy"].(string)
		result := &openapi.AutoAssignOutcome{
			Assigned: assigned, Strategy: openapi.AutoAssignStrategy(strategy),
		}
		if code, told := outcome["code"].(string); told {
			result.Code = &code
		}
		item.AutoAssign = result
	}
	// Present only when the caller asked for it with `expand=labels`, and then an empty array when
	// the entry carries none: absent means "not asked for", which is a different answer from "none".
	if ids, asked := out["label_ids"].([]string); asked {
		labels := make([]openapi_types.UUID, 0, len(ids))
		for _, id := range ids {
			labels = append(labels, uuidValue(id))
		}
		item.LabelIds = &labels
	}
	// Present only with `expand=counts` on a query, as the labels are.
	if counts, asked := out["counts"].(usecase.Output); asked {
		item.Counts = &struct {
			Attachments int `json:"attachments"`
			Comments    int `json:"comments"`
			Parts       int `json:"parts"`
			PartsDone   int `json:"parts_done"`
		}{
			Attachments: counts.Int("attachments"),
			Comments:    counts.Int("comments"),
			Parts:       counts.Int("parts"),
			PartsDone:   counts.Int("parts_done"),
		}
	}
	item.Cover = coverResponse(out["cover"])
	if values, carried := out["custom_fields"].(map[string]any); carried {
		item.CustomFields = &values
	}
	// The schedule. The flag rides along only when a due date is there: the schema defaults
	// it to false, and a flag on an entry with no date is a state nothing can store.
	item.StartAt, item.DueAt = optionalTimeField(out["start_at"]), optionalTimeField(out["due_at"])
	if item.DueAt != nil {
		flag, _ := out["due_date_only"].(bool)
		item.DueDateOnly = &flag
		if zone := out.String("due_time_zone"); zone != "" {
			item.DueTimeZone = &zone
		}
	}
	item.ArchivedAt, item.DeletedAt = optionalTimeField(out["archived_at"]), optionalTimeField(out["deleted_at"])
	// What a retention rule has announced about this entry, present only while one has
	// (data-retention.md §6). Absent means nothing is coming, which is a different answer from an
	// object full of nulls.
	item.Retention = retentionStateResponse(out["retention"])
	return item
}

// coverResponse maps the cover, or nothing when the entry carries none. Absent rather than an
// object with three nulls: the schema makes the whole field optional, and a client reading `cover`
// as present would draw a card with a picture nobody chose.
func coverResponse(value any) *openapi.Cover {
	fields, carried := value.(map[string]any)
	if !carried {
		return nil
	}

	kind := openapi.CoverKind(stringOf(fields["kind"]))
	cover := openapi.Cover{Kind: &kind}
	if token := stringOf(fields["color_token"]); token != "" {
		cover.ColorToken = &token
	}
	if mediaID := stringOf(fields["media_id"]); mediaID != "" {
		id := uuidValue(mediaID)
		cover.MediaId = &id
	}
	return &cover
}

// stringOf reads an optional text out of a projection, where an absent value is an untyped nil
// rather than an empty string.
func stringOf(value any) string {
	text, _ := value.(string)
	return text
}

// optionalTimeField maps a projection's optional instant. The generated fields carry omitempty, so an
// unset one is absent rather than null - which the schema allows either way, and which is the shape a
// create already produced before the read side existed.
func optionalTimeField(value any) *time.Time {
	at, ok := value.(time.Time)
	if !ok {
		return nil
	}
	return &at
}

// completionResponse maps the done/open state. It is sent even on a create, where it is always
// open: the schema makes it required, and a client that has to special-case one response is a
// client that will forget to.
func completionResponse(value any) openapi.Completion {
	state, _ := value.(map[string]any)
	isCompleted, _ := state["is_completed"].(bool)

	completion := openapi.Completion{IsCompleted: &isCompleted}
	if at, ok := state["completed_at"].(time.Time); ok {
		completion.CompletedAt = &at
	}
	if by, ok := state["completed_by"].(string); ok && by != "" {
		completedBy := uuidValue(by)
		completion.CompletedBy = &completedBy
	}
	return completion
}

// retentionStateResponse maps what a retention rule has announced about an entry.
//
// `can_retain` is what a client puts a button behind, and it is the server's answer rather than the
// client's inference: taking an entry out is a permission question, and a client that decided it
// from the presence of a date would show a button that then refuses.
func retentionStateResponse(value any) *openapi.RetentionState {
	announced, present := value.(map[string]any)
	if !present {
		return nil
	}

	state := &openapi.RetentionState{}
	if action, named := announced["action"].(string); named {
		state.Action = &action
	}
	if at := timeValue(announced["effective_at"]); !at.IsZero() {
		moment := at
		state.EffectiveAt = &moment
	}
	if policy, named := announced["policy_id"].(string); named && policy != "" {
		id := uuidValue(policy)
		state.PolicyId = &id
	}
	if canRetain, told := announced["can_retain"].(bool); told {
		state.CanRetain = &canRetain
	}
	if blocked, held := announced["blocked_by"].(string); held && blocked != "" {
		reason := openapi.RetentionStateBlockedBy(blocked)
		state.BlockedBy = &reason
	}
	return state
}

// partsInHub is one hub of EntryPartsIn, which the generator declares inline.
type partsInHub = struct {
	ColorToken *string            `json:"color_token,omitempty"`
	Icon       *string            `json:"icon,omitempty"`
	Id         openapi_types.UUID `json:"id"` //nolint:revive // var-naming: the generated type's field
	Name       string             `json:"name"`
}

// estimateResponse is an entry's estimate as `expand=estimate` answered it (Estimate).
func estimateResponse(in usecase.Output) *openapi.Estimate {
	unit, _ := in["unit"].(string)
	value, _ := in["value"].(float64)
	out := &openapi.Estimate{Unit: openapi.EstimateUnit(unit), Value: value}
	if size, held := in["size"].(string); held {
		named := openapi.EstimateSize(size)
		out.Size = &named
	}
	return out
}

// entryPartsInResponse is the hubs of an entry's parts as the read answered them (EntryPartsIn).
func entryPartsInResponse(in usecase.Output) *openapi.EntryPartsIn {
	out := &openapi.EntryPartsIn{Hubs: []partsInHub{}}
	out.Others, _ = in["others"].(int)
	hubs, _ := in["hubs"].([]map[string]any)
	for _, hub := range hubs {
		id, _ := hub["id"].(string)
		row := partsInHub{Id: uuidValue(id)}
		row.Name, _ = hub["name"].(string)
		if icon, set := hub["icon"].(string); set {
			row.Icon = &icon
		}
		if colour, set := hub["color_token"].(string); set {
			row.ColorToken = &colour
		}
		out.Hubs = append(out.Hubs, row)
	}
	return out
}

// entryParentRefResponse draws a parent in another place or a group's head: an unavailable one
// carries nothing but that it is unavailable.
func entryParentRefResponse(ref usecase.Output) *openapi.EntryParentRef {
	available, _ := ref["available"].(bool)
	out := &openapi.EntryParentRef{Available: available}
	if !available {
		return out
	}
	id, collection := uuidValue(ref.String("id")), uuidValue(ref.String("collection_id"))
	title, level := ref.String("title"), ref.String("level")
	itemType := openapi.ItemType(ref.String("type"))
	completed, _ := ref["is_completed"].(bool)
	trashed, _ := ref["trashed"].(bool)
	hidden, _ := ref["hidden"].(bool)
	out.Id, out.CollectionId, out.Title, out.Level, out.Type = &id, &collection, &title, &level, &itemType
	out.IsCompleted, out.Trashed, out.Hidden = &completed, &trashed, &hidden
	if hub := ref.String("hub_id"); hub != "" {
		hubID := uuidValue(hub)
		out.HubId = &hubID
	}
	if status := ref.String("status"); status != "" {
		out.Status = &status
	}
	if progress, held := ref["progress"].(map[string]any); held {
		done, _ := progress["done"].(int)
		total, _ := progress["total"].(int)
		out.Progress = &openapi.EntryProgress{Done: done, Total: total}
	}
	if figures, held := ref["rollup"].(map[string]any); held {
		out.Rollup = rollupResponse(figures)
		truncated, _ := ref["rollup_truncated"].(bool)
		out.RollupTruncated = &truncated
	}
	return out
}

// rollupResponse renders a row's figures: a decimal as the use case spelled it, a moment as JSON
// spells a time, nothing as null.
func rollupResponse(figures map[string]any) *map[string]*string {
	rendered := make(map[string]*string, len(figures))
	for name, value := range figures {
		switch figure := value.(type) {
		case string:
			rendered[name] = &figure
		case time.Time:
			at := figure.Format(time.RFC3339Nano)
			rendered[name] = &at
		default:
			rendered[name] = nil
		}
	}
	return &rendered
}
