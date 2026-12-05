// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package knowledge

import (
	"context"
	"slices"
	"strconv"
	"strings"

	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
)

// The use cases' names and the trail's code.
const (
	PreviewPageMoveToHubName              = "PreviewPageMoveToHub"
	MovePageToHubName                     = "MovePageToHub"
	PageMovedToHubAction     audit.Action = "page.moved_to_hub"
)

// MoveFinding is one obstacle or consequence of a move: a message code and its parameters (rule 8).
type MoveFinding struct {
	Code   string
	Params map[string]string
}

// MovePreview is what a move would meet.
type MovePreview struct {
	Obstacles    []MoveFinding
	Consequences []MoveFinding
}

// MovePageToHubCommand is the input, typed.
type MovePageToHubCommand struct {
	PageID, TargetHubID, AfterID shared.ID
	ExpectedVersion              int
}

// hubMove is a page's move to another hub as read: what stops it, what changes, and what the move
// writes - the place at the top of the target and each restriction kept to the target's readers.
type hubMove struct {
	page     domain.Page
	subtree  []domain.Page
	orderKey string
	// restrictions are the own restrictions the move rewrites, by page; never empty, since an
	// empty list would lift a restriction rather than keep it closed.
	restrictions map[shared.ID][]shared.ID
	// added and narrowed name the pages whose restriction the move writes anew, for the trail: a
	// page that carries the restriction above it as its own, and one that loses people.
	added, narrowed []shared.ID
	preview         MovePreview
	// refusal is the first obstacle as the error the move answers.
	refusal error
}

func (m *hubMove) obstacle(err error, params map[string]string) {
	problem := shared.AsError(err)
	m.preview.Obstacles = append(m.preview.Obstacles, MoveFinding{Code: problem.DetailCode, Params: params})
	if m.refusal == nil {
		m.refusal = err
	}
}

func (m *hubMove) consequence(code string, params map[string]string) {
	m.preview.Consequences = append(m.preview.Consequences, MoveFinding{Code: code, Params: params})
}

// planHubMove reads a page's move to another hub inside the caller's transaction (contract §8).
func (s Space) planHubMove(ctx context.Context, actor appshared.ActorContext, cmd MovePageToHubCommand, lock bool) (hubMove, error) {
	current, err := s.find(ctx, cmd.PageID, lock)
	if err != nil {
		return hubMove{}, err
	}
	if cmd.ExpectedVersion != 0 && cmd.ExpectedVersion != current.Version {
		return hubMove{}, shared.ErrVersionConflict.WithDetail("pages.version_conflict")
	}
	target, err := s.hub(ctx, cmd.TargetHubID)
	if err != nil {
		return hubMove{}, err
	}
	move := hubMove{page: current, restrictions: map[shared.ID][]shared.ID{}}
	if target.ID == current.HubID {
		move.obstacle(shared.ErrValidation.WithDetail("pages.move_same_hub").
			WithFields(shared.FieldError{Path: "/target_hub_id", Code: "pages.move_same_hub"}), map[string]string{})
		return move, nil
	}
	writes, err := s.mayWrite(ctx, actor, target.ID)
	if err != nil {
		return hubMove{}, err
	}
	if !writes {
		move.obstacle(shared.ErrForbidden.WithDetail("access.not_permitted"),
			map[string]string{"permission": string(service.PermissionWriteItems), "hub_id": target.ID.String()})
		// Nothing more of a hub the caller may not write: its readers, keys and room stay unsaid.
		return move, nil
	}
	// The trashed pages under it go too, so that none is left in a space its parent has left.
	if move.subtree, err = s.Pages.Subtree(ctx, current.ID, true, domain.MaxPagesPerHub); err != nil {
		return hubMove{}, err
	}
	ids := make([]shared.ID, 0, len(move.subtree))
	for _, page := range move.subtree {
		ids = append(ids, page.ID)
	}
	if s.Posting.Posts != nil {
		posts, err := s.Posting.Posts.PostPages(ctx, ids)
		if err != nil {
			return hubMove{}, err
		}
		if slices.ContainsFunc(ids, func(id shared.ID) bool { return posts[id] }) {
			move.obstacle(shared.ErrValidation.WithDetail("pages.move_is_post"), map[string]string{})
		}
	}
	if s.Articles != nil {
		for _, id := range ids {
			published, err := s.Articles.Of(ctx, id)
			if err != nil {
				return hubMove{}, err
			}
			if len(published) > 0 {
				move.obstacle(shared.ErrConflict.WithDetail("pages.move_is_article"), map[string]string{})
				break
			}
		}
	}
	if s.Variants != nil {
		// A variant and its source stand in one hub (pages.variant_other_space); a portal of the
		// source's hub would otherwise answer a page of another hub in its place.
		across, err := s.Variants.LinksAcross(ctx, ids)
		if err != nil {
			return hubMove{}, err
		}
		if across > 0 {
			count := map[string]string{"count": strconv.Itoa(across)}
			move.obstacle(shared.ErrConflict.WithDetail("pages.move_has_variants").WithParams(count), count)
		}
	}
	if s.Marks != nil {
		// A template's page keeps its mark where it moves (configuration.md §6); a hub marks one
		// page per key.
		taken, err := s.Marks.KeysTakenAt(ctx, ids, target.ID)
		if err != nil {
			return hubMove{}, err
		}
		if len(taken) > 0 {
			key := map[string]string{"key": taken[0]}
			move.obstacle(shared.ErrConflict.WithDetail("pages.move_template_key_taken").WithParams(key), key)
		}
	}
	held, err := s.Pages.Count(ctx, target.ID)
	if err != nil {
		return hubMove{}, err
	}
	if held+len(ids) > domain.MaxPagesPerHub {
		maximum := strconv.Itoa(domain.MaxPagesPerHub)
		move.obstacle(shared.ErrConflict.WithDetail("pages.space_full").WithParams(map[string]string{"maximum": maximum}),
			map[string]string{"maximum": maximum})
	}
	if len(ids) > 1 {
		move.consequence("pages.move_takes_subpages", map[string]string{"count": strconv.Itoa(len(ids) - 1)})
	}
	if err := s.boardsLeft(ctx, &move); err != nil {
		return hubMove{}, err
	}
	if err := s.accessAfterHubMove(ctx, actor, &move, target.ID); err != nil {
		return hubMove{}, err
	}
	siblings, err := s.Pages.List(ctx, target.ID, true, false, false, domain.MaxPagesPerHub)
	if err != nil {
		return hubMove{}, err
	}
	boards, err := s.boardSiblings(ctx, target.ID, "")
	if err != nil {
		return hubMove{}, err
	}
	if move.orderKey, err = placeAfter(mergedByKey(siblings, boards), current.ID, "", cmd.AfterID); err != nil {
		return hubMove{}, err
	}
	return move, nil
}

// boardsLeft counts the whiteboards under the pages that move: they stay in the hub, where the page
// stood, as when it goes to the trash.
func (s Space) boardsLeft(ctx context.Context, move *hubMove) error {
	if s.Boards == nil {
		return nil
	}
	count := 0
	for _, page := range move.subtree {
		boards, err := s.Boards.Siblings(ctx, move.page.HubID, page.ID)
		if err != nil {
			return err
		}
		count += len(boards)
	}
	if count > 0 {
		move.consequence("pages.move_leaves_boards", map[string]string{"count": strconv.Itoa(count)})
	}
	return nil
}

// accessAfterHubMove names who would no longer read the page and whom its restrictions would drop,
// and keeps each restriction to the people who read the target hub. The moved page carries the
// restriction of the pages above it as its own, since they do not come along.
func (s Space) accessAfterHubMove(ctx context.Context, actor appshared.ActorContext, move *hubMove, target shared.ID) error {
	readers, err := s.Pages.Readers(ctx, []shared.ID{move.page.ID})
	if err != nil {
		return err
	}
	combined := readers[move.page.ID]
	var people []shared.ID
	if s.Posting.Posts != nil {
		if people, err = s.Posting.Posts.PeopleReaching(ctx, move.page.HubID, maxPeople); err != nil {
			return err
		}
	}
	own := map[shared.ID][]shared.ID{}
	asked := slices.Clone(people)
	asked = append(asked, combined.Accounts...)
	for _, page := range move.subtree[1:] {
		if !page.Restricted {
			continue
		}
		if own[page.ID], err = s.Pages.RestrictedTo(ctx, page.ID); err != nil {
			return err
		}
		asked = append(asked, own[page.ID]...)
	}
	slices.Sort(asked)
	asked = slices.Compact(asked)
	reading, err := s.readersOf(ctx, actor.TenantID, hubPath(target), asked)
	if err != nil {
		return err
	}
	readsTarget := func(id shared.ID) bool { return slices.Contains(reading, id) }

	var dropped []shared.ID
	keep := func(page shared.ID, accounts []shared.ID) {
		kept := make([]shared.ID, 0, len(accounts))
		for _, id := range accounts {
			if readsTarget(id) {
				kept = append(kept, id)
			} else if !slices.Contains(dropped, id) {
				dropped = append(dropped, id)
			}
		}
		move.restrictions[page] = kept
	}
	if combined.Restricted {
		keep(move.page.ID, combined.Accounts)
		if !move.page.Restricted {
			move.added = append(move.added, move.page.ID)
		} else {
			before, err := s.Pages.RestrictedTo(ctx, move.page.ID)
			if err != nil {
				return err
			}
			if len(move.restrictions[move.page.ID]) < len(before) {
				move.narrowed = append(move.narrowed, move.page.ID)
			}
		}
	}
	for page, accounts := range own {
		if slices.ContainsFunc(accounts, func(id shared.ID) bool { return !readsTarget(id) }) {
			keep(page, accounts)
			move.narrowed = append(move.narrowed, page)
		}
	}
	slices.Sort(move.narrowed)

	now, err := s.readersOf(ctx, actor.TenantID, hubPath(move.page.HubID), people)
	if err != nil {
		return err
	}
	var lost []shared.ID
	for _, id := range now {
		after := readsTarget(id) && (!combined.Restricted || slices.Contains(move.restrictions[move.page.ID], id))
		if combined.Admits(id) && !after {
			lost = append(lost, id)
		}
	}
	if len(lost) > 0 {
		move.consequence("pages.move_loses_access", accountsParams(lost))
	}
	if len(dropped) > 0 {
		move.consequence("pages.move_drops_restriction", accountsParams(dropped))
	}
	return nil
}

func accountsParams(ids []shared.ID) map[string]string {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		names = append(names, id.String())
	}
	return map[string]string{"count": strconv.Itoa(len(ids)), "account_ids": strings.Join(names, ",")}
}

// PreviewPageMoveToHub answers what MovePageToHub would meet with the same body, writing nothing:
// its obstacles carry the codes the move refuses with (P-06).
type PreviewPageMoveToHub struct{ Space Space }

// Execute previews the move.
func (h PreviewPageMoveToHub) Execute(ctx context.Context, actor appshared.ActorContext, cmd MovePageToHubCommand) (MovePreview, error) {
	place, err := h.Space.placeOf(ctx, actor, cmd.PageID)
	if err != nil {
		return MovePreview{}, err
	}
	if err := h.Space.authorizeWrite(ctx, actor, place.HubID, place.ID, PageMovedToHubAction, pageTarget); err != nil {
		return MovePreview{}, err
	}
	var move hubMove
	err = h.Space.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		move, err = h.Space.planHubMove(ctx, actor, cmd, false)
		return err
	})
	return move.preview, err
}

// MovePageToHub moves a page with the pages under it to the top of another hub's space, keeping
// their ids, versions, comments and references (contract §8).
type MovePageToHub struct{ Space Space }

// Execute moves the page.
func (h MovePageToHub) Execute(ctx context.Context, actor appshared.ActorContext, cmd MovePageToHubCommand) (domain.Page, error) {
	place, err := h.Space.placeOf(ctx, actor, cmd.PageID)
	if err != nil {
		return domain.Page{}, err
	}
	if err := h.Space.authorizeWrite(ctx, actor, place.HubID, place.ID, PageMovedToHubAction, pageTarget); err != nil {
		return domain.Page{}, err
	}
	if place.HubID != cmd.TargetHubID {
		// The target's refusal is recorded as any refused write is.
		if err := h.Space.authorizeWrite(ctx, actor, cmd.TargetHubID, place.ID, PageMovedToHubAction, pageTarget); err != nil {
			return domain.Page{}, err
		}
	}
	var page domain.Page
	err = h.Space.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		move, err := h.Space.planHubMove(ctx, actor, cmd, true)
		if err != nil {
			return err
		}
		if move.refusal != nil {
			return move.refusal
		}
		return h.write(ctx, actor, move, cmd.TargetHubID)
	})
	if err != nil {
		return domain.Page{}, err
	}
	err = h.Space.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		page, err = h.Space.find(ctx, cmd.PageID, false)
		return err
	})
	return page, err
}

func (h MovePageToHub) write(ctx context.Context, actor appshared.ActorContext, move hubMove, target shared.ID) error {
	s, now := h.Space, h.Space.Clock.Now()
	if err := s.liftBoards(ctx, actor, move.page); err != nil {
		return err
	}
	for id, accounts := range move.restrictions {
		page, err := s.Pages.Find(ctx, id)
		if err != nil {
			return err
		}
		page.Restricted, page.UpdatedBy, page.UpdatedAt = true, actor.AccountID, now
		if err := s.Pages.Restrict(ctx, page, accounts, page.Version); err != nil {
			return err
		}
	}
	fresh, err := s.Pages.Find(ctx, move.page.ID)
	if err != nil {
		return err
	}
	next := fresh
	next.ParentID, next.OrderKey, next.UpdatedBy, next.UpdatedAt = "", move.orderKey, actor.AccountID, now
	if err := s.Pages.Update(ctx, next, fresh.Version); err != nil {
		return err
	}
	if _, err := s.Pages.MoveToHub(ctx, move.page.ID, target, actor.AccountID, now); err != nil {
		return err
	}
	if s.Changes != nil {
		// The devices holding the hub it left drop the pages; those of the target read them anew.
		for _, page := range move.subtree {
			if err := s.Changes.Record(ctx, changelog.Change{
				TenantID: actor.TenantID, Entity: domain.DocumentKind, EntityID: page.ID, Op: changelog.Delete,
				ContainerID: move.page.HubID, ActorID: actor.AccountID, HLC: s.HLC.Next(),
			}); err != nil {
				return err
			}
		}
		if err := s.announceSubtree(ctx, actor, move.page.ID, false); err != nil {
			return err
		}
	}
	changes := []audit.Change{
		{Field: "hub_id", Classification: audit.Open, From: move.page.HubID.String(), To: target.String()},
		{Field: "parent_id", Classification: audit.Open, From: idOrNil(move.page.ParentID), To: nil},
	}
	// The pages alone, never whom a restriction names (rule 10).
	for field, pages := range map[string][]shared.ID{"restriction_added": move.added, "restriction_narrowed": move.narrowed} {
		if len(pages) > 0 {
			changes = append(changes, audit.Change{Field: field, Classification: audit.Open, To: idStrings(pages)})
		}
	}
	return s.record(ctx, actor, PageMovedToHubAction, pageTarget, move.page.ID, changes, now)
}

var moveToHubInput = []usecase.Field{
	{Name: "page_id", Kind: usecase.KindID, Required: true, Description: "The page to move."},
	{Name: "target_hub_id", Kind: usecase.KindID, Required: true, Description: "The hub it moves to."},
	{Name: "after_id", Kind: usecase.KindID, Description: "The page or board at the top of the target it follows; empty to place it first."},
}

func moveToHubCommand(in usecase.Input) (MovePageToHubCommand, error) {
	ids := map[string]shared.ID{}
	for _, field := range []string{"page_id", "target_hub_id", "after_id"} {
		id, err := optionalID(in, field)
		if err != nil {
			return MovePageToHubCommand{}, err
		}
		ids[field] = id
	}
	return MovePageToHubCommand{
		PageID: ids["page_id"], TargetHubID: ids["target_hub_id"], AfterID: ids["after_id"],
		ExpectedVersion: in.Int("expected_version"),
	}, nil
}

// Descriptor is the catalogue entry.
func (h PreviewPageMoveToHub) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: PreviewPageMoveToHubName, Permission: service.PermissionWriteItems,
		Summary: "Answers what moving a page with the pages under it to another hub would meet, writing " +
			"nothing: its obstacles - the codes the move refuses with, a target without WRITE_ITEMS among " +
			"them - and its consequences: the pages that go along, who loses read access, whom a " +
			"restriction drops and the boards that stay.",
		SideEffects: "None. Reads only.",
		TokenScope:  pagesWrite,
		ReadOnly:    true,
		Input:       moveToHubInput,
		Audit:       usecase.AuditDeclaration{Action: PageMovedToHubAction, TargetType: pageTarget, Required: false},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			cmd, err := moveToHubCommand(in)
			if err != nil {
				return nil, err
			}
			preview, err := h.Execute(ctx, actor, cmd)
			if err != nil {
				return nil, err
			}
			return usecase.Output{
				"movable":      len(preview.Obstacles) == 0,
				"obstacles":    findingsOutput(preview.Obstacles),
				"consequences": findingsOutput(preview.Consequences),
			}, nil
		}),
	}, base)
}

// Descriptor is the catalogue entry.
func (h MovePageToHub) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: MovePageToHubName, Permission: service.PermissionWriteItems,
		Summary: "Moves a page with the pages under it to the top of another hub's space, keeping their " +
			"ids, versions, comments and references; the boards under them stay where the page stood, " +
			"and each restriction keeps the people who read the target. Needs WRITE_ITEMS on both hubs.",
		SideEffects: "Writes the pages' hub and place and an audit entry.",
		TokenScope:  pagesWrite,
		Input: append(slices.Clone(moveToHubInput),
			usecase.Field{Name: "expected_version", Kind: usecase.KindInt, CallerOnly: true, Description: "The version last read."}),
		Audit: usecase.AuditDeclaration{Action: PageMovedToHubAction, TargetType: pageTarget, Severity: audit.SeverityInfo, Required: true},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			cmd, err := moveToHubCommand(in)
			if err != nil {
				return nil, err
			}
			page, err := h.Execute(ctx, actor, cmd)
			if err != nil {
				return nil, err
			}
			return PageOutput(page, false, h.Space.Clock.Now()), nil
		}),
	}, base)
}

func findingsOutput(findings []MoveFinding) []usecase.Output {
	out := make([]usecase.Output, 0, len(findings))
	for _, finding := range findings {
		params := map[string]any{}
		for k, v := range finding.Params {
			params[k] = v
		}
		out = append(out, usecase.Output{"code": finding.Code, "params": params})
	}
	return out
}
