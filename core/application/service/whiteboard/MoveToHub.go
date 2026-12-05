// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"context"
	"errors"
	"strconv"
	"strings"

	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
)

// The use cases' names and the trail's code.
const (
	PreviewWhiteboardMoveToHubName              = "PreviewWhiteboardMoveToHub"
	MoveWhiteboardToHubName                     = "MoveWhiteboardToHub"
	BoardMovedToHubAction          audit.Action = "whiteboard.moved_to_hub"
)

// maxPeople bounds the people a move's preview asks about.
const maxPeople = 5000

// Reaching answers the people holding a role that may reach a hub, bounded; whether each reads it
// is the application's to ask.
type Reaching interface {
	PeopleReaching(ctx context.Context, hubID shared.ID, limit int) ([]shared.ID, error)
}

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

// MoveWhiteboardToHubCommand is the input, typed.
type MoveWhiteboardToHubCommand struct {
	WhiteboardID, TargetHubID shared.ID
	ExpectedVersion           int
}

// hubMove is a board's move to another hub as read: what stops it, what changes, and its place at
// the end of the target's top.
type hubMove struct {
	board    domain.Board
	orderKey string
	preview  MovePreview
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

// planHubMove reads a board's move to another hub inside the caller's transaction (contract §8).
func (s Studio) planHubMove(ctx context.Context, actor appshared.ActorContext, cmd MoveWhiteboardToHubCommand, lock bool) (hubMove, error) {
	current, err := s.find(ctx, cmd.WhiteboardID, lock, false)
	if err != nil {
		return hubMove{}, err
	}
	if cmd.ExpectedVersion != 0 && cmd.ExpectedVersion != current.Version {
		return hubMove{}, shared.ErrVersionConflict.WithDetail("whiteboards.version_conflict")
	}
	if err := s.hub(ctx, cmd.TargetHubID); err != nil {
		return hubMove{}, err
	}
	move := hubMove{board: current}
	if cmd.TargetHubID == current.HubID {
		move.obstacle(shared.ErrValidation.WithDetail("whiteboards.move_same_hub").
			WithFields(shared.FieldError{Path: "/target_hub_id", Code: "whiteboards.move_same_hub"}), map[string]string{})
		return move, nil
	}
	writes, err := s.mayWrite(ctx, actor, cmd.TargetHubID)
	if err != nil {
		return hubMove{}, err
	}
	if !writes {
		move.obstacle(shared.ErrForbidden.WithDetail("access.not_permitted"),
			map[string]string{"permission": string(service.PermissionWriteItems), "hub_id": cmd.TargetHubID.String()})
		// Nothing more of a hub the caller may not write: its readers, keys and room stay unsaid.
		return move, nil
	}
	// The gate judged the board's hub; the target is judged here, as a create there would be.
	ref := module.OptionRef{Module: module.Whiteboard}
	inUse := module.OptionRefusal(ref, module.OffCode)
	if s.Products != nil {
		inUse = s.Products.RequireOption(ctx, actor, cmd.TargetHubID, "", ref)
	}
	if inUse != nil {
		if !errors.Is(inUse, shared.ErrForbidden) {
			return hubMove{}, inUse
		}
		move.obstacle(inUse, map[string]string{"module": string(module.Whiteboard)})
	}
	if err := s.room(ctx, cmd.TargetHubID); err != nil {
		if !errors.Is(err, shared.ErrConflict) {
			return hubMove{}, err
		}
		move.obstacle(err, map[string]string{"maximum": strconv.Itoa(domain.MaxBoardsPerHub)})
	}
	if !current.ParentPageID.IsZero() {
		move.preview.Consequences = append(move.preview.Consequences, MoveFinding{Code: "whiteboards.move_leaves_page", Params: map[string]string{}})
	}
	lost, err := s.losingAccess(ctx, actor, current.HubID, cmd.TargetHubID)
	if err != nil {
		return hubMove{}, err
	}
	if len(lost) > 0 {
		names := make([]string, 0, len(lost))
		for _, id := range lost {
			names = append(names, id.String())
		}
		move.preview.Consequences = append(move.preview.Consequences, MoveFinding{Code: "whiteboards.move_loses_access",
			Params: map[string]string{"count": strconv.Itoa(len(lost)), "account_ids": strings.Join(names, ",")}})
	}
	if move.orderKey, err = s.keyAt(ctx, cmd.TargetHubID, "", current.ID, "", true); err != nil {
		return hubMove{}, err
	}
	return move, nil
}

// losingAccess answers the people reaching the board's hub who read it there and would not read
// it at the target: a board's access is its hub's (ADR-0073).
func (s Studio) losingAccess(ctx context.Context, actor appshared.ActorContext, from, to shared.ID) ([]shared.ID, error) {
	if s.Reaching == nil {
		return nil, nil
	}
	people, err := s.Reaching.PeopleReaching(ctx, from, maxPeople)
	if err != nil {
		return nil, err
	}
	var lost []shared.ID
	for _, id := range people {
		person := appshared.ActorContext{Kind: appshared.ActorUser, TenantID: actor.TenantID, AccountID: id, Scopes: []string{boardsRead}}
		here, err := s.Authorizer.Permits(ctx, person, s.request(from, service.PermissionRead, BoardReadAction, boardsRead, from))
		if err != nil {
			return nil, err
		}
		if !here {
			continue
		}
		there, err := s.Authorizer.Permits(ctx, person, s.request(to, service.PermissionRead, BoardReadAction, boardsRead, to))
		if err != nil {
			return nil, err
		}
		if !there {
			lost = append(lost, id)
		}
	}
	return lost, nil
}

// PreviewWhiteboardMoveToHub answers what MoveWhiteboardToHub would meet with the same body,
// writing nothing: its obstacles carry the codes the move refuses with (P-06).
type PreviewWhiteboardMoveToHub struct{ Studio Studio }

// Execute previews the move.
func (h PreviewWhiteboardMoveToHub) Execute(ctx context.Context, actor appshared.ActorContext, cmd MoveWhiteboardToHubCommand) (MovePreview, error) {
	place, err := h.Studio.placeOf(ctx, actor, cmd.WhiteboardID, false)
	if err != nil {
		return MovePreview{}, err
	}
	if err := h.Studio.authorizeWrite(ctx, actor, place.HubID, place.ID, BoardMovedToHubAction); err != nil {
		return MovePreview{}, err
	}
	var move hubMove
	err = h.Studio.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		move, err = h.Studio.planHubMove(ctx, actor, cmd, false)
		return err
	})
	return move.preview, err
}

// MoveWhiteboardToHub moves a board to the end of the top of another hub, keeping its id, objects,
// versions, comments and files (contract §8).
type MoveWhiteboardToHub struct{ Studio Studio }

// Execute moves the board.
func (h MoveWhiteboardToHub) Execute(ctx context.Context, actor appshared.ActorContext, cmd MoveWhiteboardToHubCommand) (domain.Board, error) {
	place, err := h.Studio.placeOf(ctx, actor, cmd.WhiteboardID, false)
	if err != nil {
		return domain.Board{}, err
	}
	if err := h.Studio.authorizeWrite(ctx, actor, place.HubID, place.ID, BoardMovedToHubAction); err != nil {
		return domain.Board{}, err
	}
	if place.HubID != cmd.TargetHubID {
		// The target's refusal is recorded as any refused write is.
		if err := h.Studio.authorizeWrite(ctx, actor, cmd.TargetHubID, place.ID, BoardMovedToHubAction); err != nil {
			return domain.Board{}, err
		}
	}
	var board domain.Board
	err = h.Studio.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		move, err := h.Studio.planHubMove(ctx, actor, cmd, true)
		if err != nil {
			return err
		}
		if move.refusal != nil {
			return move.refusal
		}
		from := move.board.HubID
		next := move.board
		next.HubID, next.ParentPageID, next.OrderKey = cmd.TargetHubID, "", move.orderKey
		next.UpdatedBy, next.UpdatedAt = actor.AccountID, h.Studio.Clock.Now()
		if err := h.Studio.Boards.MoveToHub(ctx, next, move.board.Version); err != nil {
			return err
		}
		next.Version = move.board.Version + 1
		board = next
		if h.Studio.Changes != nil {
			// The devices holding the hub it left drop the board; those of the target read it anew.
			if err := h.Studio.Changes.Record(ctx, changelog.Change{
				TenantID: actor.TenantID, Entity: domain.DocumentKind, EntityID: board.ID, Op: changelog.Delete,
				ContainerID: from, ActorID: actor.AccountID, HLC: h.Studio.HLC.Next(),
			}); err != nil {
				return err
			}
		}
		if err := h.Studio.announce(ctx, actor, board); err != nil {
			return err
		}
		return h.Studio.recordWith(ctx, actor, BoardMovedToHubAction, board, nil,
			audit.Change{Field: "hub_id", Classification: audit.Open, From: from.String(), To: board.HubID.String()})
	})
	return board, err
}

var moveToHubInput = []usecase.Field{
	{Name: "whiteboard_id", Kind: usecase.KindID, Required: true, Description: "The board to move."},
	{Name: "target_hub_id", Kind: usecase.KindID, Required: true, Description: "The hub it moves to."},
}

func moveToHubCommand(in usecase.Input) (MoveWhiteboardToHubCommand, error) {
	id, err := in.ID("whiteboard_id")
	if err != nil {
		return MoveWhiteboardToHubCommand{}, err
	}
	target, err := in.ID("target_hub_id")
	if err != nil {
		return MoveWhiteboardToHubCommand{}, err
	}
	return MoveWhiteboardToHubCommand{WhiteboardID: id, TargetHubID: target, ExpectedVersion: in.Int("expected_version")}, nil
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

// Descriptor is the catalogue entry.
func (h PreviewWhiteboardMoveToHub) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: PreviewWhiteboardMoveToHubName, Permission: service.PermissionWriteItems,
		Summary: "Answers what moving a board to another hub would meet, writing nothing: its obstacles - " +
			"the codes the move refuses with, a target without WRITE_ITEMS or without Whiteboard in use " +
			"among them - and its consequences: who loses read access and the page it leaves.",
		SideEffects: "None. Reads only.",
		TokenScope:  boardsWrite,
		ReadOnly:    true,
		Input:       moveToHubInput,
		Audit:       usecase.AuditDeclaration{Action: BoardMovedToHubAction, TargetType: boardTarget, Required: false},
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
	})
}

// Descriptor is the catalogue entry.
func (h MoveWhiteboardToHub) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: MoveWhiteboardToHubName, Permission: service.PermissionWriteItems,
		Summary: "Moves a board to the end of the top of another hub, keeping its id, objects, versions, " +
			"comments and files; a board under a page leaves it. Needs WRITE_ITEMS on both hubs and " +
			"Whiteboard in use at the target.",
		SideEffects: "Writes the board's hub and place and an audit entry.",
		TokenScope:  boardsWrite,
		Input: append(append([]usecase.Field{}, moveToHubInput...),
			usecase.Field{Name: "expected_version", Kind: usecase.KindInt, CallerOnly: true, Description: "The version last read."}),
		Audit: usecase.AuditDeclaration{Action: BoardMovedToHubAction, TargetType: boardTarget, Severity: audit.SeverityInfo, Required: true},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			cmd, err := moveToHubCommand(in)
			if err != nil {
				return nil, err
			}
			board, err := h.Execute(ctx, actor, cmd)
			if err != nil {
				return nil, err
			}
			out := BoardOutput(board, len(board.Scene.Elements), true)
			out["writable"] = true
			return out, nil
		}),
	})
}
