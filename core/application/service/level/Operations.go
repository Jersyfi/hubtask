// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package level

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"

	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
)

// Output is the shape every door returns: the field names of the contract (schema Level). rank is
// the position among the levels the reader may read; -1 leaves it out. A system level nobody named
// answers a null name, which a client fills with its own word (rule 8).
func Output(l domain.LevelDefinition, rank int) usecase.Output {
	children := l.Children
	if children == nil {
		children = []string{}
	}
	out := usecase.Output{
		"key": l.Key, "system": l.System, "shape": string(l.Shape), "name": nil, "plural_name": nil,
		"icon": l.Icon, "children": children, "standalone": l.Standalone, "nests": l.Nests,
		"board": l.Board, "hub_id": nil, "archived": l.Archived(), "version": l.Version,
	}
	if rank >= 0 {
		out["rank"] = rank
	}
	if l.Name != "" {
		out["name"] = l.Name
	}
	if l.PluralName != "" {
		out["plural_name"] = l.PluralName
	}
	if !l.HubID.IsZero() {
		out["hub_id"] = l.HubID.String()
	}
	translations := map[string]any{}
	for tag, words := range l.Translations {
		member := map[string]any{}
		if words.Name != "" {
			member["name"] = words.Name
		}
		if words.PluralName != "" {
			member["plural_name"] = words.PluralName
		}
		translations[tag] = member
	}
	out["translations"] = translations
	return out
}

func translationsFrom(raw any) (map[string]domain.LevelText, error) {
	if raw == nil {
		return map[string]domain.LevelText{}, nil
	}
	malformed := shared.ErrValidation.WithDetail("levels.name_malformed").
		WithFields(shared.FieldError{Path: "/translations", Code: "levels.name_malformed"})
	document, ok := raw.(map[string]any)
	if !ok {
		return nil, malformed
	}
	out := make(map[string]domain.LevelText, len(document))
	for tag, entry := range document {
		member, ok := entry.(map[string]any)
		if !ok {
			return nil, malformed
		}
		name, _ := member["name"].(string)
		plural, _ := member["plural_name"].(string)
		out[tag] = domain.LevelText{Name: name, PluralName: plural}
	}
	return out, nil
}

// ListLevels reads the workspace's levels in rank order.
type ListLevels struct{ Registry Registry }

// ListLevelsQuery says what to read.
type ListLevelsQuery struct {
	// Hub adds that hub's own levels where the caller may read it.
	Hub             shared.ID
	IncludeArchived bool
	// Cursor continues after a page's last level; empty starts at the top.
	Cursor string
	// Limit is the page's size, DefaultLevelPage where zero, at most MaxLevelPage.
	Limit int
}

// The page of the levels list (contract §2): the levels in use fit on the first page at any size
// a caller leaves to the default; archived ones follow a page at a time.
const (
	DefaultLevelPage = 50
	MaxLevelPage     = 100
)

// Listed is one level and its position among the levels the list answers; Placed is the number a
// change of that level counts - among the levels in use of its own hub, or the workspace's for a
// workspace level -, -1 for an archived one.
type Listed struct {
	Level  domain.LevelDefinition
	Rank   int
	Placed int
}

// LevelPage is one page of the list: its levels, the cursor of the next page (empty on the last)
// and a strong tag that changes with any level it shows.
type LevelPage struct {
	Levels []Listed
	Next   string
	ETag   string
	// ReleaseWaiting is true while levels of the workspace's own wait for the release gate.
	ReleaseWaiting bool
}

// cursorOf is the opaque position after a level: its rank key and its identifier.
func cursorOf(l domain.LevelDefinition) string {
	return base64.RawURLEncoding.EncodeToString([]byte(l.Rank + "\n" + l.ID.String()))
}

func cursorInvalid() error {
	return shared.ErrValidation.WithDetail("shared.cursor_invalid").
		WithFields(shared.FieldError{Path: "/cursor", Code: "shared.cursor_invalid"})
}

// after reports whether a level stands after the cursor's position.
func after(cursor string) (func(domain.LevelDefinition) bool, error) {
	if cursor == "" {
		return func(domain.LevelDefinition) bool { return true }, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, cursorInvalid()
	}
	rank, id, held := strings.Cut(string(raw), "\n")
	if !held || rank == "" {
		return nil, cursorInvalid()
	}
	return func(l domain.LevelDefinition) bool {
		return l.Rank > rank || (l.Rank == rank && l.ID.String() > id)
	}, nil
}

// tagOf is the page's strong tag: every level it shows by identity, version, position and archive,
// and where the next page starts.
func tagOf(listed []Listed, next string) string {
	digest := sha256.New()
	for _, l := range listed {
		digest.Write([]byte(l.Level.ID.String() + ":" + l.Level.Key + ":" + strconv.Itoa(l.Level.Version) + ":" +
			strconv.Itoa(l.Rank) + ":" + strconv.FormatBool(l.Level.Archived()) + ";"))
	}
	digest.Write([]byte(next))
	return hex.EncodeToString(digest.Sum(nil))
}

// Execute answers the system levels, the workspace's own and, with a hub the caller may read,
// that hub's own. Any member of the workspace reads it (T-33): every create offers from it.
func (h ListLevels) Execute(ctx context.Context, actor appshared.ActorContext, query ListLevelsQuery) (LevelPage, error) {
	if err := actor.RequireScope(levelsRead); err != nil {
		return LevelPage{}, err
	}
	if err := h.Registry.Authorizer.Authorize(ctx, actor, access.Request{
		AnyMember: true, Action: ReadAction, TokenScope: levelsRead, TargetType: Target,
	}); err != nil {
		return LevelPage{}, err
	}
	limit := query.Limit
	if limit <= 0 {
		limit = DefaultLevelPage
	}
	limit = min(limit, MaxLevelPage)
	follows, err := after(query.Cursor)
	if err != nil {
		return LevelPage{}, err
	}
	var out []Listed
	err = h.Registry.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		order, _, err := h.Registry.order(ctx)
		if err != nil {
			return err
		}
		readable, err := h.Registry.readable(ctx, actor, order.Levels())
		if err != nil {
			return err
		}
		shown := func(l domain.LevelDefinition) bool {
			return l.HubID.IsZero() || (l.HubID == query.Hub && readable[l.HubID])
		}
		inUse := func(l domain.LevelDefinition) bool { return shown(l) && !l.Archived() }
		for _, l := range order.Levels() {
			if !shown(l) || (l.Archived() && !query.IncludeArchived) {
				continue
			}
			rank := order.Position(l.Key, inUse)
			// The number a change of this level counts: the levels its writer sees, which leave a
			// hub's own out of a workspace level's count.
			sees := writerSees(l.HubID)
			placed := order.Position(l.Key, func(x domain.LevelDefinition) bool { return sees(x) && !x.Archived() })
			if l.Archived() {
				rank, placed = order.Position(l.Key, shown), -1
			}
			out = append(out, Listed{Level: l, Rank: rank, Placed: placed})
		}
		return nil
	})
	if err != nil {
		return LevelPage{}, err
	}
	var page LevelPage
	for _, listed := range out {
		if !follows(listed.Level) {
			continue
		}
		if len(page.Levels) == limit {
			page.Next = cursorOf(page.Levels[len(page.Levels)-1].Level)
			break
		}
		page.Levels = append(page.Levels, listed)
	}
	page.ETag = tagOf(page.Levels, page.Next)
	switch err := h.Registry.requireRelease(ctx); {
	case errors.Is(err, shared.ErrConflict):
		page.ReleaseWaiting = true
	case err != nil:
		return LevelPage{}, err
	}
	return page, nil
}

// Descriptor is the catalogue entry.
func (h ListLevels) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name: ListLevelsName,
		Summary: "Lists the workspace's levels in rank order: the three system levels (task, " +
			"work_package, activity) and its own, and with hub_id that hub's own where the caller may " +
			"read it. rank is the position among the levels the list answers, 0 highest; position the " +
			"number a change of that level counts, among the levels in use of its own hub, or the " +
			"workspace's for a workspace level. " +
			"Archived levels only with include_archived.",
		SideEffects: "None. Reads only.",
		TokenScope:  levelsRead,
		ReadOnly:    true,
		Input: []usecase.Field{
			{Name: "hub_id", Kind: usecase.KindID, Description: "Adds that hub's own levels where the caller may read the hub."},
			{Name: "include_archived", Kind: usecase.KindBool, Description: "Lists the archived levels as well."},
			{Name: "cursor", Kind: usecase.KindString, CallerOnly: true, Description: "The page's next_cursor of the previous page."},
			{Name: "limit", Kind: usecase.KindInt, CallerOnly: true, Description: "How many levels a page holds, 1 to 100, 50 by default."},
		},
		Audit:    usecase.AuditDeclaration{Action: ReadAction, TargetType: Target, Severity: audit.SeverityInfo},
		Activity: usecase.ActivityDeclaration{Exempt: "a read changes nothing."},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			hub, err := in.ID("hub_id")
			if err != nil {
				return nil, err
			}
			page, err := h.Execute(ctx, actor, ListLevelsQuery{
				Hub: hub, IncludeArchived: in.Bool("include_archived"), Cursor: in.String("cursor"), Limit: in.Int("limit"),
			})
			if err != nil {
				return nil, err
			}
			data := make([]usecase.Output, 0, len(page.Levels))
			for _, l := range page.Levels {
				row := Output(l.Level, l.Rank)
				if l.Placed >= 0 {
					row["position"] = l.Placed
				}
				data = append(data, row)
			}
			var next any
			if page.Next != "" {
				next = page.Next
			}
			// etag is the answer's ETag header and no member of the body (contract §2).
			return usecase.Output{
				"data": data, "page": map[string]any{"next_cursor": next, "has_more": page.Next != ""}, "etag": page.ETag,
				"release_waiting": page.ReleaseWaiting,
			}, nil
		}),
	}
}

// CreateLevelCommand is the input, typed.
type CreateLevelCommand struct {
	Key, Name, PluralName string
	Shape                 domain.ItemType
	Translations          map[string]domain.LevelText
	Icon                  string
	Position              int
	Children              []string
	Standalone            bool
	Nests                 int
	Board                 bool
	Hub                   shared.ID
}

// CreateLevel adds a level of the workspace's own, or of a hub's own (UC-WRK-47 check 2).
type CreateLevel struct{ Registry Registry }

// Execute creates the level. The workspace's first also writes the three system rows.
func (h CreateLevel) Execute(ctx context.Context, actor appshared.ActorContext, cmd CreateLevelCommand) (domain.LevelDefinition, error) {
	if err := h.Registry.authorizeAt(ctx, actor, CreatedAction, cmd.Hub); err != nil {
		return domain.LevelDefinition{}, err
	}
	now := h.Registry.Clock.Now()
	made, err := domain.NewLevelDefinition(domain.NewLevelInput{
		ID: h.Registry.IDs.NewID(), TenantID: actor.TenantID, HubID: cmd.Hub, Key: cmd.Key, Shape: cmd.Shape,
		Name: cmd.Name, PluralName: cmd.PluralName, Translations: cmd.Translations, Icon: cmd.Icon,
		Children: cmd.Children, Standalone: cmd.Standalone, Nests: cmd.Nests, Board: cmd.Board,
		Now: now, Text: h.Registry.Text,
	})
	if err != nil {
		return domain.LevelDefinition{}, err
	}
	if err := h.Registry.requireRelease(ctx); err != nil {
		return domain.LevelDefinition{}, err
	}
	err = h.Registry.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if err := h.Registry.Levels.LockVocabulary(ctx); err != nil {
			return err
		}
		if !cmd.Hub.IsZero() {
			if err := h.Registry.requireHub(ctx, cmd.Hub); err != nil {
				return err
			}
		}
		taken, err := h.Registry.Levels.KeyTaken(ctx, made.Key)
		if err != nil {
			return err
		}
		order, stored, err := h.Registry.order(ctx)
		if err != nil {
			return err
		}
		if taken {
			return order.KeyTaken(made.Key, made.HubID)
		}
		bound, err := h.Registry.bound(ctx)
		if err != nil {
			return err
		}
		sees := writerSees(made.HubID)
		placed, err := order.Insert(made, order.Seen(cmd.Position, made.Key, sees), bound, service.OrderKeyBetween)
		if err != nil {
			return conceal(err, order, made.Key, sees)
		}
		if !stored {
			system, err := h.Registry.writeSystemRows(ctx, actor, now)
			if err != nil {
				return err
			}
			for _, row := range system {
				if err := h.Registry.record(ctx, actor, row, changelog.Upsert, "", nil, now); err != nil {
					return err
				}
			}
		}
		if err := h.Registry.Levels.Insert(ctx, placed); err != nil {
			return err
		}
		made = placed
		return h.Registry.record(ctx, actor, placed, changelog.Upsert, CreatedAction, []domain.FieldChange{
			{Field: "name"}, {Field: "shape", To: string(placed.Shape)},
		}, now)
	})
	if err != nil {
		return domain.LevelDefinition{}, err
	}
	return made, nil
}

func placementFields() []usecase.Field {
	return []usecase.Field{
		{Name: "plural_name", Kind: usecase.KindString, Description: "Up to 60 characters, on one line."},
		{Name: "translations", Kind: usecase.KindObject, Description: "The name and plural in further languages by BCP 47 tag, at most 20; replaces the ones before."},
		{Name: "position", Kind: usecase.KindInt, Description: "The rank to insert at among the levels in use the list answers with this level's hub_id, 0 highest: above, between or below."},
		{Name: "children", Kind: usecase.KindList, Description: "The keys of the levels allowed directly under it, each of an equal or smaller shape and ranked below."},
		{Name: "standalone", Kind: usecase.KindBool, Description: "Its entries may stand without a parent."},
		{Name: "nests", Kind: usecase.KindInt, Description: "How many times it may stand under its own level, 0 to 11."},
		{Name: "board", Kind: usecase.KindBool, Description: "Its entries stand in columns; only a TASK level."},
	}
}

// Descriptor is the catalogue entry.
func (h CreateLevel) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Permission: service.PermissionStructure,
		Name:       CreateLevelName,
		Summary: "Adds a level of the workspace's own, or with hub_id of that hub's own, of one shape " +
			"(TASK, WORK_PACKAGE or ACTIVITY), at a position of the workspace's one rank order. The key is " +
			"free among the workspace's levels and entry types and is not a system level's. Waits for " +
			"the release gate: levels.release_incomplete until every server runs this release. Needs the " +
			"option Own levels of Workflows in use at the hub, or allowed at the workspace.",
		SideEffects: "Writes the level (the workspace's first also writes the three system levels), " +
			"records a change for offline clients, and writes an audit entry.",
		TokenScope: levelsWrite,
		Module:     module.Workflows,
		Option:     module.OwnLevels,
		Input: append([]usecase.Field{
			{Name: "key", Kind: usecase.KindString, Required: true, Description: "Small letters, digits and underscores, starting with a letter, at most 50."},
			{Name: "shape", Kind: usecase.KindString, Required: true, Enum: []string{string(domain.ItemTask), string(domain.ItemWorkPackage), string(domain.ItemActivity)}, Description: "What its entries carry."},
			{Name: "name", Kind: usecase.KindString, Required: true, Description: "Up to 60 characters, on one line."},
			{Name: "icon", Kind: usecase.KindString, Required: true, Description: "The name of an icon of the design system's set."},
			{Name: "hub_id", Kind: usecase.KindID, Description: "Makes it that hub's own level; unset is the whole workspace's."},
		}, placementFields()...),
		Audit:    usecase.AuditDeclaration{Action: CreatedAction, TargetType: Target, Severity: audit.SeverityInfo, Required: true},
		Activity: usecase.ActivityDeclaration{Exempt: "a level is the workspace's configuration, not an entry."},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			children, err := in.StringList("children")
			if err != nil {
				return nil, err
			}
			translations, err := translationsFrom(in["translations"])
			if err != nil {
				return nil, err
			}
			hub, err := in.ID("hub_id")
			if err != nil {
				return nil, err
			}
			made, err := h.Execute(ctx, actor, CreateLevelCommand{
				Key: in.String("key"), Shape: domain.ItemType(in.String("shape")), Name: in.String("name"),
				PluralName: in.String("plural_name"), Translations: translations, Icon: in.String("icon"),
				Position: in.Int("position"), Children: children, Standalone: in.Bool("standalone"),
				Nests: in.Int("nests"), Board: in.Bool("board"), Hub: hub,
			})
			if err != nil {
				return nil, err
			}
			return Output(made, -1), nil
		}),
	}
}

// ChangeLevelCommand is the input, typed.
type ChangeLevelCommand struct {
	Key             string
	Change          domain.LevelChange
	ExpectedVersion int
}

// ChangeLevel changes a level: a system level's names, icon and position, an own level's
// placement as well, or archives one (UC-WRK-47 checks 2 and 15).
type ChangeLevel struct{ Registry Registry }

// Execute changes the level. A move in the rank writes only the level that moved.
func (h ChangeLevel) Execute(ctx context.Context, actor appshared.ActorContext, cmd ChangeLevelCommand) (domain.LevelDefinition, error) {
	hub, err := h.Registry.placeOf(ctx, actor, cmd.Key)
	if err != nil {
		return domain.LevelDefinition{}, err
	}
	action := ChangedAction
	if cmd.Change.Archived != nil && *cmd.Change.Archived {
		action = ArchivedAction
	}
	if err := h.Registry.authorizeAt(ctx, actor, action, hub); err != nil {
		return domain.LevelDefinition{}, err
	}
	if !domain.IsSystemLevelKey(cmd.Key) {
		// A system level's names, icon and position are the base's; an own level is Own levels'.
		if err := h.Registry.requireOwnLevels(ctx, actor, hub); err != nil {
			return domain.LevelDefinition{}, err
		}
		if err := h.Registry.requireRelease(ctx); err != nil {
			return domain.LevelDefinition{}, err
		}
	}
	var changed domain.LevelDefinition
	err = h.Registry.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if err := h.Registry.Levels.LockVocabulary(ctx); err != nil {
			return err
		}
		order, stored, err := h.Registry.order(ctx)
		if err != nil {
			return err
		}
		current, found := order.Find(cmd.Key)
		if !found {
			return shared.ErrNotFound.WithDetail("levels.not_found")
		}
		if cmd.ExpectedVersion != 0 && cmd.ExpectedVersion != current.Version {
			return shared.ErrVersionConflict.WithDetail("levels.version_conflict")
		}
		now := h.Registry.Clock.Now()
		next, changes, after, err := h.Registry.proposed(ctx, order, current, cmd.Change, now)
		if err != nil {
			return err
		}
		broken, readable, err := h.Registry.partsBroken(ctx, actor, order, after)
		if err != nil {
			return err
		}
		if broken {
			return shared.ErrConflict.WithDetail("levels.rank_breaks_parents").
				WithParams(map[string]string{"count": strconv.Itoa(readable)})
		}
		changed = next
		if len(changes) == 0 {
			return nil
		}
		if !stored {
			// A system level's first change gives the workspace its three rows.
			system, err := h.Registry.writeSystemRows(ctx, actor, now)
			if err != nil {
				return err
			}
			for _, row := range system {
				if row.Key == cmd.Key {
					current, next.ID, next.TenantID, next.CreatedAt, next.Version = row, row.ID, row.TenantID, now, 1
					continue
				}
				if err := h.Registry.record(ctx, actor, row, changelog.Upsert, "", nil, now); err != nil {
					return err
				}
			}
		}
		if err := h.Registry.Levels.Update(ctx, next, current.Version); err != nil {
			return err
		}
		next.Version = current.Version + 1
		next.UpdatedAt = now
		changed = next
		return h.Registry.record(ctx, actor, next, changelog.Upsert, action, changes, now)
	})
	if err != nil {
		return domain.LevelDefinition{}, err
	}
	return changed, nil
}

// Descriptor is the catalogue entry.
func (h ChangeLevel) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Permission: service.PermissionStructure,
		Name:       ChangeLevelName,
		Summary: "Changes a level: its names, icon and position for every level; its children, " +
			"standalone, nests and board for a level of the workspace's own, or archives one. A system " +
			"level moves only among the levels of its shape and is never archived. The key, shape and hub " +
			"stay as they were made. A level of the workspace's own needs the option Own levels of Workflows " +
			"in use where it is defined; a system level needs none.",
		SideEffects: "Writes the level (a move in the rank writes only it), records a change for offline " +
			"clients, and writes an audit entry.",
		TokenScope: levelsWrite,
		Input: append(changeFields(),
			usecase.Field{Name: "expected_version", Kind: usecase.KindInt, CallerOnly: true, Description: "The version last read, for optimistic locking."}),
		Audit:    usecase.AuditDeclaration{Action: ChangedAction, TargetType: Target, Severity: audit.SeverityInfo, Required: true},
		Activity: usecase.ActivityDeclaration{Exempt: "a level is the workspace's configuration, not an entry."},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			change, err := changeOf(in)
			if err != nil {
				return nil, err
			}
			changed, err := h.Execute(ctx, actor, ChangeLevelCommand{
				Key: in.String("key"), Change: change, ExpectedVersion: in.Int("expected_version"),
			})
			if err != nil {
				return nil, err
			}
			return Output(changed, -1), nil
		}),
	}
}

// changeOf reads a change of a level from the input: what is sent, and nothing else.
func changeOf(in usecase.Input) (domain.LevelChange, error) {
	var change domain.LevelChange
	change.Name, change.PluralName, change.Icon = in.OptionalString("name"), in.OptionalString("plural_name"), in.OptionalString("icon")
	if in.Present("translations") {
		translations, err := translationsFrom(in["translations"])
		if err != nil {
			return domain.LevelChange{}, err
		}
		change.Translations = &translations
	}
	if in.Present("children") {
		children, err := in.StringList("children")
		if err != nil {
			return domain.LevelChange{}, err
		}
		change.Children = &children
	}
	for field, target := range map[string]**int{"position": &change.Position, "nests": &change.Nests} {
		if in.Present(field) {
			value := in.Int(field)
			*target = &value
		}
	}
	for field, target := range map[string]**bool{"standalone": &change.Standalone, "board": &change.Board, "archived": &change.Archived} {
		if in.Present(field) {
			value := in.Bool(field)
			*target = &value
		}
	}
	return change, nil
}

// changeFields are the inputs of a change of a level, its preview's as well.
func changeFields() []usecase.Field {
	return append([]usecase.Field{
		{Name: "key", Kind: usecase.KindString, Required: true, Description: "The level to change."},
		{Name: "name", Kind: usecase.KindString, Description: "Up to 60 characters; empty gives a system level back the client's own word."},
		{Name: "icon", Kind: usecase.KindString, Description: "The name of an icon of the design system's set."},
		{Name: "archived", Kind: usecase.KindBool, Description: "true archives it, false brings it back."},
	}, placementFields()...)
}

// PreviewLevelChange answers what a change of a level would break, writing nothing (UC-WRK-47
// check 16): the entries whose parent in another place would no longer rank higher, and the stored
// ladders that would no longer stand in rank order.
type PreviewLevelChange struct{ Registry Registry }

// LevelChangePreview is the answer.
type LevelChangePreview struct {
	PartsBroken, LaddersBroken int
}

// Execute checks the change as ChangeLevel would and counts what it breaks.
func (h PreviewLevelChange) Execute(ctx context.Context, actor appshared.ActorContext, key string, change domain.LevelChange) (LevelChangePreview, error) {
	hub, err := h.Registry.placeOf(ctx, actor, key)
	if err != nil {
		return LevelChangePreview{}, err
	}
	if err := h.Registry.authorizeAt(ctx, actor, ReadAction, hub); err != nil {
		return LevelChangePreview{}, err
	}
	if !domain.IsSystemLevelKey(key) {
		if err := h.Registry.requireOwnLevels(ctx, actor, hub); err != nil {
			return LevelChangePreview{}, err
		}
		if err := h.Registry.requireRelease(ctx); err != nil {
			return LevelChangePreview{}, err
		}
	}
	var preview LevelChangePreview
	err = h.Registry.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		order, _, err := h.Registry.order(ctx)
		if err != nil {
			return err
		}
		current, found := order.Find(key)
		if !found {
			return shared.ErrNotFound.WithDetail("levels.not_found")
		}
		_, _, after, err := h.Registry.proposed(ctx, order, current, change, h.Registry.Clock.Now())
		if err != nil {
			return err
		}
		if _, preview.PartsBroken, err = h.Registry.partsBroken(ctx, actor, order, after); err != nil {
			return err
		}
		preview.LaddersBroken, err = h.Registry.laddersBroken(ctx, actor, order, after)
		return err
	})
	return preview, err
}

// Descriptor is the catalogue entry.
func (h PreviewLevelChange) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Permission: service.PermissionStructure,
		Name:       PreviewLevelChangeName,
		Summary: "Answers, writing nothing, what a change of a level would break: parents_broken, the " +
			"entries whose parent in another place would no longer rank higher, and ladders_broken, the " +
			"stored ladders whose levels would no longer stand in rank order. Refused as ChangeLevel " +
			"refuses the same change, except for its version and levels.rank_breaks_parents.",
		SideEffects: "None. Reads only.",
		TokenScope:  levelsWrite,
		ReadOnly:    true,
		Input:       changeFields(),
		Audit:       usecase.AuditDeclaration{Action: ReadAction, TargetType: Target, Severity: audit.SeverityInfo},
		Activity:    usecase.ActivityDeclaration{Exempt: "a preview changes nothing."},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			change, err := changeOf(in)
			if err != nil {
				return nil, err
			}
			preview, err := h.Execute(ctx, actor, in.String("key"), change)
			if err != nil {
				return nil, err
			}
			return usecase.Output{"parents_broken": preview.PartsBroken, "ladders_broken": preview.LaddersBroken}, nil
		}),
	}
}

// DeleteLevel deletes a level of the workspace's own that nothing names; one in use is archived
// instead (P-03).
type DeleteLevel struct{ Registry Registry }

// Execute deletes the level.
func (h DeleteLevel) Execute(ctx context.Context, actor appshared.ActorContext, key string) error {
	if domain.IsSystemLevelKey(key) {
		return shared.ErrValidation.WithDetail("levels.system_not_deletable")
	}
	hub, err := h.Registry.placeOf(ctx, actor, key)
	if err != nil {
		return err
	}
	if err := h.Registry.authorizeAt(ctx, actor, DeletedAction, hub); err != nil {
		return err
	}
	if err := h.Registry.requireOwnLevels(ctx, actor, hub); err != nil {
		return err
	}
	return h.Registry.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if err := h.Registry.Levels.LockVocabulary(ctx); err != nil {
			return err
		}
		current, err := h.Registry.Levels.Find(ctx, key)
		if err != nil {
			return err
		}
		inUse, err := h.Registry.Levels.InUse(ctx, key)
		if err != nil {
			return err
		}
		if inUse {
			return shared.ErrConflict.WithDetail("levels.in_use").WithParams(map[string]string{"level": key})
		}
		if err := h.Registry.Levels.Delete(ctx, key); err != nil {
			return err
		}
		return h.Registry.record(ctx, actor, current, changelog.Delete, DeletedAction, nil, h.Registry.Clock.Now())
	})
}

// Descriptor is the catalogue entry.
func (h DeleteLevel) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Permission:        service.PermissionStructure,
		Name:              DeleteLevelName,
		JudgedAtWorkspace: "names a level by its key; the use case asks for Own levels at the level's own hub.",
		Summary: "Deletes a level of the workspace's own that no entry (trashed ones included), entry " +
			"type, ladder or saved view names; one in use is refused levels.in_use and is archived " +
			"instead. The system levels are never deleted.",
		SideEffects: "Deletes the level, records a change for offline clients, and writes an audit entry.",
		TokenScope:  levelsWrite,
		Destructive: true,
		Module:      module.Workflows,
		Option:      module.OwnLevels,
		Input: []usecase.Field{
			{Name: "key", Kind: usecase.KindString, Required: true, Description: "The level to delete."},
		},
		Audit:    usecase.AuditDeclaration{Action: DeletedAction, TargetType: Target, Severity: audit.SeverityInfo, Required: true},
		Activity: usecase.ActivityDeclaration{Exempt: "a level is the workspace's configuration, not an entry."},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			return nil, h.Execute(ctx, actor, in.String("key"))
		}),
	}
}
