// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/text"
)

// The bounds of the levels (UC-WRK-47, L-1).
const (
	// MaxWorkspaceLevels is how many levels a workspace uses at most - the three system levels and
	// every hub's own included, an archived one not counted.
	MaxWorkspaceLevels = 30
	// MaxHubLevels is how many levels of its own a hub keeps at most.
	MaxHubLevels = 10
	// MaxLevelNests is how many times an entry may stand under its own level.
	MaxLevelNests = 11
	// MaxLevelLanguages bounds a level's translations.
	MaxLevelLanguages = 20
	// MaxLevelChildren bounds the levels allowed directly under one.
	MaxLevelChildren = 30
)

var (
	levelKeyPattern      = regexp.MustCompile(`^[a-z][a-z0-9_]{0,49}$`)
	levelIconPattern     = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)
	levelLanguagePattern = regexp.MustCompile(`^[a-zA-Z]{2,8}(-[a-zA-Z0-9]{1,8}){0,3}$`)
)

// LevelText is a level's name and plural in one language.
type LevelText struct {
	Name       string
	PluralName string
}

// LevelDefinition is a level of a workspace (UC-WRK-47, concept "levels" §4): a rung entries stand
// on, of one shape - what its entries carry -, at one place in the workspace's one rank order. The
// three system levels (task, work package, activity) are SystemLevels and gain rows only with the
// workspace's first level of its own. Not work.Level, which is a rung of a ladder.
//
// Its names are a person's content (rule 10): never logged, never a problem parameter.
type LevelDefinition struct {
	// ID is zero for a system level of a workspace that has no level of its own.
	ID       shared.ID
	TenantID shared.ID
	// HubID is the hub whose own level it is; zero is the whole workspace's.
	HubID  shared.ID
	Key    string
	System bool
	Shape  ItemType
	// Name is empty on a system level nobody named: the client shows its own word.
	Name         string
	PluralName   string
	Translations map[string]LevelText
	Icon         string
	// Rank is a fractional order key, compared byte by byte; the position is computed at read.
	Rank string
	// Children are the keys of the levels allowed directly under it - the workspace's answer.
	Children   []string
	Standalone bool
	// Nests is how many times it may stand under its own level; zero is not at all.
	Nests int
	// Board is the workspace's answer whether its entries stand in columns; only a TASK level.
	Board      bool
	ArchivedAt *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
	// Version is zero for a system level without a row.
	Version int
}

// NameIn answers the level's name in a language: the language's own translation, else its base
// language's, else the name; empty for a system level nobody named, whose word the reader's
// catalogue holds.
func (l LevelDefinition) NameIn(locale string) string {
	if text, ok := l.Translations[locale]; ok && text.Name != "" {
		return text.Name
	}
	if base, _, regional := strings.Cut(locale, "-"); regional {
		if text, ok := l.Translations[base]; ok && text.Name != "" {
			return text.Name
		}
	}
	return l.Name
}

// Archived reports whether the level is archived.
func (l LevelDefinition) Archived() bool { return l.ArchivedAt != nil }

// SystemLevelKey is the key of the system level of a shape: task, work_package, activity.
func SystemLevelKey(shape ItemType) string { return strings.ToLower(string(shape)) }

// IsSystemLevelKey reports whether key belongs to one of the system levels.
func IsSystemLevelKey(key string) bool {
	return slices.ContainsFunc(itemTypes[:], func(shape ItemType) bool { return SystemLevelKey(shape) == key })
}

// systemRanks are the system levels' rank keys before a workspace moved one: far enough apart
// that levels fit above, between and below without touching them.
var systemRanks = map[ItemType]string{ItemTask: "a0", ItemWorkPackage: "a4", ItemActivity: "a8"}

// SystemLevels are the three levels Hubtask ships, in rank order, as a workspace without a level of
// its own reads them: a task stands alone and holds work packages and activities, a work package
// holds activities, an activity holds nothing. Today's placement, which a workspace that changed
// nothing keeps.
func SystemLevels() []LevelDefinition {
	return []LevelDefinition{
		{Key: "task", System: true, Shape: ItemTask, Icon: "task", Rank: systemRanks[ItemTask],
			Children: []string{"work_package", "activity"}, Standalone: true, Board: true},
		{Key: "work_package", System: true, Shape: ItemWorkPackage, Icon: "work-package",
			Rank: systemRanks[ItemWorkPackage], Children: []string{"activity"}},
		{Key: "activity", System: true, Shape: ItemActivity, Icon: "activity",
			Rank: systemRanks[ItemActivity]},
	}
}

// NewLevelInput is what a level of a workspace's own is made of.
type NewLevelInput struct {
	ID, TenantID, HubID shared.ID
	Key                 string
	Shape               ItemType
	Name, PluralName    string
	Translations        map[string]LevelText
	Icon                string
	Children            []string
	Standalone          bool
	Nests               int
	Board               bool
	Now                 time.Time
	Text                text.Normalizer
}

// NewLevelDefinition builds a level of the workspace's own and checks what it holds by itself. Its
// rank, its children's existence and the bounds are the RankOrder's to check.
func NewLevelDefinition(in NewLevelInput) (LevelDefinition, error) {
	if in.ID.IsZero() || in.TenantID.IsZero() {
		return LevelDefinition{}, shared.ErrInternal.WithDetail("levels.identity_incomplete")
	}
	key := strings.TrimSpace(in.Key)
	if !levelKeyPattern.MatchString(key) {
		return LevelDefinition{}, levelInvalid("/key", "levels.key_malformed")
	}
	if IsSystemLevelKey(key) {
		return LevelDefinition{}, levelInvalid("/key", "levels.key_reserved")
	}
	if !in.Shape.Valid() {
		return LevelDefinition{}, levelInvalid("/shape", "levels.shape_order")
	}
	l := LevelDefinition{
		ID: in.ID, TenantID: in.TenantID, HubID: in.HubID, Key: key, Shape: in.Shape,
		CreatedAt: in.Now, UpdatedAt: in.Now, Version: 1,
	}
	return l.with(LevelChange{
		Name: &in.Name, PluralName: &in.PluralName, Translations: &in.Translations, Icon: &in.Icon,
		Children: &in.Children, Standalone: &in.Standalone, Nests: &in.Nests, Board: &in.Board,
	}, in.Text)
}

// LevelChange is what a change of a level may set; a pointer per field, so that "leave it" and
// "set it" stay apart. Position is the RankOrder's.
type LevelChange struct {
	Name         *string
	PluralName   *string
	Translations *map[string]LevelText
	Icon         *string
	Position     *int
	Children     *[]string
	Standalone   *bool
	Nests        *int
	Board        *bool
	Archived     *bool
}

// IsEmpty reports whether the change asks for nothing.
func (c LevelChange) IsEmpty() bool {
	return c.Name == nil && c.PluralName == nil && c.Translations == nil && c.Icon == nil &&
		c.Position == nil && c.Children == nil && c.Standalone == nil && c.Nests == nil &&
		c.Board == nil && c.Archived == nil
}

// TouchesPlacement reports whether the change reaches what an entry's placement reads: a system
// level keeps that fixed, and only its names, icon and position change.
func (c LevelChange) TouchesPlacement() bool {
	return c.Children != nil || c.Standalone != nil || c.Nests != nil || c.Board != nil || c.Archived != nil
}

// Changed applies a change at now and reports which fields moved. A system level keeps its
// placement and is never archived.
func (l LevelDefinition) Changed(change LevelChange, now time.Time, form text.Normalizer) (LevelDefinition, []FieldChange, error) {
	if change.IsEmpty() {
		return LevelDefinition{}, nil, shared.ErrValidation.WithDetail("levels.update_empty")
	}
	if l.System && change.Archived != nil && *change.Archived {
		return LevelDefinition{}, nil, levelInvalid("/archived", "levels.system_not_archivable")
	}
	if l.System && change.TouchesPlacement() {
		return LevelDefinition{}, nil, levelInvalid("", "levels.fixed")
	}
	next, err := l.with(change, form)
	if err != nil {
		return LevelDefinition{}, nil, err
	}
	if change.Archived != nil {
		switch {
		case *change.Archived && next.ArchivedAt == nil:
			at := now
			next.ArchivedAt = &at
		case !*change.Archived:
			next.ArchivedAt = nil
		}
	}
	changes := l.diff(next)
	if len(changes) > 0 {
		next.UpdatedAt = now
	}
	return next, changes, nil
}

func (l LevelDefinition) with(change LevelChange, form text.Normalizer) (LevelDefinition, error) {
	next := l
	next.Children = slices.Clone(l.Children)
	if change.Name != nil {
		name := strings.TrimSpace(*change.Name)
		if name == "" && l.System {
			next.Name = ""
		} else {
			normalised, err := definitionName(name, "/name", form)
			if err != nil {
				return LevelDefinition{}, err
			}
			next.Name = normalised
		}
	}
	if change.PluralName != nil {
		plural := strings.TrimSpace(*change.PluralName)
		if plural == "" {
			next.PluralName = ""
		} else {
			normalised, err := definitionName(plural, "/plural_name", form)
			if err != nil {
				return LevelDefinition{}, err
			}
			next.PluralName = normalised
		}
	}
	if change.Translations != nil {
		translations, err := levelTranslations(*change.Translations, form)
		if err != nil {
			return LevelDefinition{}, err
		}
		next.Translations = translations
	}
	if change.Icon != nil {
		icon := strings.TrimSpace(*change.Icon)
		if !levelIconPattern.MatchString(icon) {
			return LevelDefinition{}, levelInvalid("/icon", "levels.icon_malformed")
		}
		next.Icon = icon
	}
	if change.Children != nil {
		children := slices.Clone(*change.Children)
		if len(children) > MaxLevelChildren {
			return LevelDefinition{}, levelBound("/children", MaxLevelChildren)
		}
		if next.Shape == ItemActivity && len(children) > 0 {
			return LevelDefinition{}, levelInvalid("/children", "levels.shape_order")
		}
		next.Children = children
	}
	if change.Standalone != nil {
		next.Standalone = *change.Standalone
	}
	if change.Nests != nil {
		if *change.Nests < 0 || *change.Nests > MaxLevelNests {
			return LevelDefinition{}, levelBound("/nests", MaxLevelNests)
		}
		next.Nests = *change.Nests
	}
	if change.Board != nil {
		if *change.Board && next.Shape != ItemTask {
			return LevelDefinition{}, levelInvalid("/board", "structure.board_level_invalid")
		}
		next.Board = *change.Board
	}
	return next, nil
}

func (l LevelDefinition) diff(next LevelDefinition) []FieldChange {
	var changes []FieldChange
	add := func(field string, moved bool) {
		if moved {
			// The names are content (rule 10): a change says which field moved, never its words.
			changes = append(changes, FieldChange{Field: field})
		}
	}
	add("name", l.Name != next.Name)
	add("plural_name", l.PluralName != next.PluralName)
	add("translations", !translationsEqual(l.Translations, next.Translations))
	add("icon", l.Icon != next.Icon)
	add("rank", l.Rank != next.Rank)
	add("children", !slices.Equal(l.Children, next.Children))
	add("standalone", l.Standalone != next.Standalone)
	add("nests", l.Nests != next.Nests)
	add("board", l.Board != next.Board)
	add("archived", (l.ArchivedAt == nil) != (next.ArchivedAt == nil))
	return changes
}

func translationsEqual(a, b map[string]LevelText) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

func definitionName(raw, path string, form text.Normalizer) (string, error) {
	name, err := shared.NFC(strings.TrimSpace(raw), form)
	if err != nil {
		return "", err
	}
	switch {
	case name == "":
		return "", levelInvalid(path, "levels.name_empty")
	case utf8.RuneCountInString(name) > MaxLevelNameLength:
		return "", shared.ErrValidation.WithDetail("levels.name_too_long").
			WithParams(map[string]string{"maximum": strconv.Itoa(MaxLevelNameLength)}).
			WithFields(shared.FieldError{Path: path, Code: "levels.name_too_long"})
	case hasControlCharacter(name):
		return "", levelInvalid(path, "levels.name_malformed")
	}
	return name, nil
}

func levelTranslations(raw map[string]LevelText, form text.Normalizer) (map[string]LevelText, error) {
	if len(raw) > MaxLevelLanguages {
		return nil, levelBound("/translations", MaxLevelLanguages)
	}
	out := map[string]LevelText{}
	for tag, words := range raw {
		at := "/translations/" + tag
		if !levelLanguagePattern.MatchString(tag) {
			return nil, levelInvalid(at, "levels.name_malformed")
		}
		var t LevelText
		if strings.TrimSpace(words.Name) != "" {
			name, err := definitionName(words.Name, at+"/name", form)
			if err != nil {
				return nil, err
			}
			t.Name = name
		}
		if strings.TrimSpace(words.PluralName) != "" {
			plural, err := definitionName(words.PluralName, at+"/plural_name", form)
			if err != nil {
				return nil, err
			}
			t.PluralName = plural
		}
		if t != (LevelText{}) {
			out[tag] = t
		}
	}
	return out, nil
}

func levelInvalid(path, code string) error {
	err := shared.ErrValidation.WithDetail(code)
	if path == "" {
		return err
	}
	return err.WithFields(shared.FieldError{Path: path, Code: code})
}

func levelBound(path string, maximum int) error {
	return shared.ErrValidation.WithDetail("levels.bound").
		WithParams(map[string]string{"maximum": strconv.Itoa(maximum)}).
		WithFields(shared.FieldError{Path: path, Code: "levels.bound"})
}
