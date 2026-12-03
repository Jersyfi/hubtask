// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package service

import (
	"slices"
	"strconv"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// MaxDepth is how deep an entry may stand in its collection (L-3), the page tree's bound.
const MaxDepth = 12

// WithLadder answers the hierarchy of one place: where an entry may stand comes from the place's
// ladder (D-6) and the workspace's rank, what it may carry still from the profiles. The ladder is
// read whole (work.ReadLadder), so an old value works as the three system levels did.
func (h Hierarchy) WithLadder(ladder []work.Level, rank work.RankOrder) Hierarchy {
	h.ladder = work.ReadLadder(ladder)
	h.rank = rank
	return h
}

// Ladder answers the place's ladder, every rung complete.
func (h Hierarchy) Ladder() []work.Level { return slices.Clone(h.ladder) }

// Rung answers the ladder's rung of a level.
func (h Hierarchy) Rung(level string) (work.Level, bool) {
	i := slices.IndexFunc(h.ladder, func(l work.Level) bool { return l.Key == level })
	if i < 0 {
		return work.Level{}, false
	}
	return h.ladder[i], true
}

// Standalone reports whether an entry of level may stand without a parent (L-5).
func (h Hierarchy) Standalone(level string) bool {
	rung, offered := h.Rung(level)
	return offered && rung.Standalone
}

// StandsAlone reports whether some level of shape on the ladder may stand without a parent: where
// a template's root or a draft's may be of that shape.
func (h Hierarchy) StandsAlone(shape work.ItemType) bool {
	return slices.ContainsFunc(h.ladder, func(l work.Level) bool { return l.Type == shape && l.Standalone })
}

// BoardLevel answers the ladder's level whose entries stand in the columns (L-6).
func (h Hierarchy) BoardLevel() string {
	for _, rung := range h.ladder {
		if rung.Board {
			return rung.Key
		}
	}
	return work.SystemLevelKey(work.ItemTask)
}

// DefaultLevel answers the level an entry of shape gets where its door names none (concept §4.2):
// under a parent the first level the ladder allows there for that shape, without one the
// ladder's first standalone level of that shape - so an old client's type=TASK lands there.
func (h Hierarchy) DefaultLevel(parent *work.WorkItem, shape work.ItemType) (string, error) {
	return h.DefaultLevelWhere(parent, shape, nil)
}

// DefaultLevelWhere is DefaultLevel among the rungs accept takes, nil taking every one: an entry
// of a named type lands on the first level that offers its type.
func (h Hierarchy) DefaultLevelWhere(parent *work.WorkItem, shape work.ItemType, accept func(work.Level) bool) (string, error) {
	for _, rung := range h.ladder {
		if rung.Type != shape || accept != nil && !accept(rung) {
			continue
		}
		if parent == nil && rung.Standalone {
			return rung.Key, nil
		}
		if parent != nil {
			if above, offered := h.Rung(parent.EffectiveLevel()); offered &&
				(slices.Contains(above.Children, rung.Key) || (above.Key == rung.Key && rung.NestsUnder(1))) {
				return rung.Key, nil
			}
		}
	}
	return "", shared.ErrValidation.WithDetail("items.level_required").
		WithFields(shared.FieldError{Path: "/level", Code: "items.level_required"})
}

// PlaceOn validates a placement on a level of the place's ladder and derives it (D-6). An empty
// level takes DefaultLevel. run is how many consecutive ancestors, the parent first, stand on the
// level already (L-5's nesting). It answers the level the entry stands on.
func (h Hierarchy) PlaceOn(parent *work.WorkItem, level string, shape work.ItemType, run int) (Placement, string, error) {
	if _, err := h.Profile(shape); err != nil {
		return Placement{}, "", err
	}
	if level == "" {
		chosen, err := h.DefaultLevel(parent, shape)
		if err != nil {
			return Placement{}, "", err
		}
		level = chosen
	}
	rung, offered := h.Rung(level)
	if !offered {
		return Placement{}, "", h.notOffered(level)
	}
	if rung.Type != shape {
		return Placement{}, "", levelRefusal("items.level_shape_differs", "/level", level)
	}
	if parent == nil {
		if !rung.Standalone {
			return Placement{}, "", shared.ErrValidation.WithDetail("items.parent_item_required").
				WithParams(map[string]string{"item_type": string(shape), "level": level}).
				WithFields(shared.FieldError{Path: "/parent_id", Code: "items.parent_item_required"})
		}
		return Placement{parentPath: work.PathSeparator, Depth: 1}, level, nil
	}
	if err := standable(*parent); err != nil {
		return Placement{}, "", err
	}
	if err := h.allowsUnder(parent.EffectiveLevel(), rung, run); err != nil {
		return Placement{}, "", err
	}
	if parent.Depth+1 > MaxDepth {
		return Placement{}, "", depthExceeded(shape, MaxDepth)
	}
	return Placement{ParentID: parent.ID, Depth: parent.Depth + 1, parentPath: parent.Path}, level, nil
}

// MoveOn re-answers where an existing entry may stand: PlaceOn under the new parent, after the
// questions only a move asks - not under itself, not into its own subtree, and not under a tree
// parent while it has a parent in another place (items.parent_has_part_of).
func (h Hierarchy) MoveOn(item work.WorkItem, parent *work.WorkItem, level string, run int) (Placement, string, error) {
	if parent != nil {
		if err := intoOwnSubtree(item, *parent); err != nil {
			return Placement{}, "", err
		}
		if !item.PartOf.IsZero() {
			return Placement{}, "", shared.ErrConflict.WithDetail("items.parent_has_part_of").
				WithFields(shared.FieldError{Path: "/target_parent_id", Code: "items.parent_has_part_of"})
		}
	}
	if level == "" {
		level = item.EffectiveLevel()
	}
	return h.PlaceOn(parent, level, item.Type, run)
}

// Carries judges what moves with an entry placed at spot on level (L-3 to L-5): the deepest entry
// below stays within MaxDepth; where the level changed, the level allows each child's (D-7); a
// run of its level reaching down from it stays within the rung's nests, the destination's run
// above added; on another ladder every link below is judged as a create would be.
func (h Hierarchy) Carries(item work.WorkItem, spot Placement, level string, run int, below work.Subtree, otherLadder bool) error {
	if spot.Depth+max(below.Height, 1)-1 > MaxDepth {
		return depthExceeded(item.Type, MaxDepth)
	}
	if otherLadder {
		for _, link := range below.Links {
			if _, held := h.Rung(link.Child); !held {
				return levelRefusal("items.level_not_offered", "/target_collection_id", link.Child)
			}
		}
	}
	relevelled := level != item.EffectiveLevel()
	for _, link := range below.Links {
		sameLevel := link.Parent == link.Child
		judged := otherLadder || (link.Direct && relevelled) || (sameLevel && link.FromRoot)
		if !judged {
			continue
		}
		rung, _ := h.Rung(link.Child)
		if link.Direct && relevelled && !sameLevel {
			if parent, _ := h.Rung(link.Parent); !slices.Contains(parent.Children, link.Child) {
				return shared.ErrValidation.WithDetail("items.level_refuses_children").
					WithParams(map[string]string{"level": link.Parent, "child_level": link.Child}).
					WithFields(shared.FieldError{Path: "/target_level", Code: "items.level_refuses_children"})
			}
			continue
		}
		total := link.Run
		if link.FromRoot {
			total += run
		}
		if err := h.allowsUnder(link.Parent, rung, total); err != nil {
			return err
		}
	}
	return nil
}

// LevelChange is what a change of an entry's level is judged against besides the ladder: the
// levels of its children, and of its parent in another place and its parts for the rank.
type LevelChange struct {
	Parent *work.WorkItem
	// Run is how many consecutive ancestors, the parent first, stand on the level asked for.
	Run         int
	ChildLevels []string
	PartOf      string
	PartLevels  []string
}

// ChangeLevel judges moving an entry to another level of the same shape (D-7): the parent allows
// it, it allows every child's level, it stands alone where it has no parent, and the rank holds
// both ways against its parent in another place and its parts (links.part_of_level, links.parts_rank_below).
func (h Hierarchy) ChangeLevel(item work.WorkItem, to string, change LevelChange) error {
	rung, offered := h.Rung(to)
	if !offered {
		return h.notOffered(to)
	}
	if rung.Type != item.Type {
		return levelRefusal("items.level_shape_differs", "/level", to)
	}
	if change.Parent == nil {
		if !rung.Standalone {
			return shared.ErrValidation.WithDetail("items.parent_item_required").
				WithParams(map[string]string{"item_type": string(item.Type), "level": to}).
				WithFields(shared.FieldError{Path: "/level", Code: "items.parent_item_required"})
		}
	} else if err := h.allowsUnder(change.Parent.EffectiveLevel(), rung, change.Run); err != nil {
		return err
	}
	for _, child := range change.ChildLevels {
		if child == to && rung.NestsUnder(1) {
			continue
		}
		if !slices.Contains(rung.Children, child) {
			return shared.ErrValidation.WithDetail("items.level_refuses_children").
				WithParams(map[string]string{"level": to, "child_level": child}).
				WithFields(shared.FieldError{Path: "/level", Code: "items.level_refuses_children"})
		}
	}
	return h.RankHolds(to, change.PartOf, change.PartLevels)
}

// RankHolds checks an entry about to stand on level against the workspace's rank, both ways: below
// its parent in another place (partOf, empty for none), above every part naming it.
func (h Hierarchy) RankHolds(level, partOf string, parts []string) error {
	return work.RankHolds(level, partOf, parts, h.rankOrder())
}

// PartOfAllowed decides whether parent may become child's parent in another place against the
// workspace's rank (D-10); chain and ended are the walk upwards from parent.
func (h Hierarchy) PartOfAllowed(child, parent work.WorkItem, chain []shared.ID, ended bool) error {
	return work.PartOfAllowed(child, parent, h.rankOrder(), chain, ended)
}

// notOffered refuses a level the ladder leaves out: items.level_unknown where the workspace holds
// no such level at all, items.level_not_offered where it does but this place does not use it.
func (h Hierarchy) notOffered(level string) error {
	if _, known := h.rankOrder().Find(level); !known && !work.IsSystemLevelKey(level) {
		return levelRefusal("items.level_unknown", "/level", level)
	}
	return levelRefusal("items.level_not_offered", "/level", level)
}

func (h Hierarchy) rankOrder() work.RankOrder {
	if len(h.rank.Levels()) == 0 {
		return work.NewRankOrder(nil)
	}
	return h.rank
}

// allowsUnder answers whether an entry on rung may stand directly under an entry on parentLevel:
// a child the parent's rung names (L-4), or its own level where the rung nests deep enough (L-5).
func (h Hierarchy) allowsUnder(parentLevel string, rung work.Level, run int) error {
	above, offered := h.Rung(parentLevel)
	if !offered {
		return levelRefusal("items.level_hidden", "/parent_id", parentLevel)
	}
	if above.Key == rung.Key {
		// A parent on the level is one time under it, whatever run the caller counted.
		if !rung.NestsUnder(max(run, 1)) {
			return shared.ErrValidation.WithDetail("items.nesting_too_deep").
				WithParams(map[string]string{"level": rung.Key, "maximum": strconv.Itoa(rung.Nests)}).
				WithFields(shared.FieldError{Path: "/parent_id", Code: "items.nesting_too_deep"})
		}
		return nil
	}
	if !slices.Contains(above.Children, rung.Key) {
		return shared.ErrValidation.WithDetail("items.parent_type_invalid").
			WithParams(map[string]string{
				"item_type": string(rung.Type), "parent_type": string(above.Type),
				"level": rung.Key, "parent_level": above.Key,
			}).
			WithFields(shared.FieldError{Path: "/parent_id", Code: "items.parent_type_invalid"})
	}
	return nil
}

func levelRefusal(code, path, level string) error {
	return shared.ErrValidation.WithDetail(code).WithParams(map[string]string{"level": level}).
		WithFields(shared.FieldError{Path: path, Code: code, Params: map[string]string{"level": level}})
}

// MoveLevel judges Move to of L-8 on the new ladder: the entries of level from, of shape, take
// level to. The target is of the same shape, allows every child's level, stands under every
// parent's and alone where one stands alone, nests as deep as the longest run of entries on it
// afterwards (L-5), and keeps the rank both ways; otherwise
// levels.move_refuses_children (the choice is Hide) or links.part_of_level. moved maps the other
// levels this change moves in the same collection, so a link is judged where it lands; a link to
// a level the new ladder hides is not judged - it stays hidden itself.
func (h Hierarchy) MoveLevel(from, to string, shape work.ItemType, links work.LevelLinks, moved map[string]string) error {
	path := "/removed_levels/" + from
	rung, offered := h.Rung(to)
	if !offered {
		return levelRefusal("levels.unknown", path, to)
	}
	refused := levelRefusal("levels.move_refuses_children", path, to)
	if rung.Type != shape || (links.Standalone && !rung.Standalone) {
		return refused
	}
	// A chain of Run entries puts its last one Run-1 times under the level.
	if !rung.NestsUnder(links.Run - 1) {
		return refused
	}
	landed := func(level string) string {
		if level == from {
			return to
		}
		if target, held := moved[level]; held {
			return target
		}
		return level
	}
	for _, child := range links.Children {
		child = landed(child)
		if child == to {
			if !rung.NestsUnder(1) {
				return refused
			}
			continue
		}
		if _, shown := h.Rung(child); shown && !slices.Contains(rung.Children, child) {
			return refused
		}
	}
	for _, parent := range links.Parents {
		parent = landed(parent)
		if parent == to {
			if !rung.NestsUnder(1) {
				return refused
			}
			continue
		}
		if above, shown := h.Rung(parent); shown && !slices.Contains(above.Children, to) {
			return refused
		}
	}
	for _, partOf := range links.PartOf {
		if err := h.RankHolds(to, partOf, nil); err != nil {
			return err
		}
	}
	return h.RankHolds(to, "", links.Parts)
}
