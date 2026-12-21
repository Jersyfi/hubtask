// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package access decides whether an actor may do something.
//
// This is the one place authorisation happens (rule 2, ADR-0005). Not in an adapter,
// not in a repository, not in a middleware: a check in an adapter covers the channel it sits in,
// and the same use case reached through MCP or through an automation rule would then be checked
// by nobody. It also has to be one place for the audit trail's sake - a refusal is recorded here,
// which is what makes `outcome=DENIED` complete without every developer having to remember it
// (audit.md §7).
package access

import (
	"context"
	"log/slog"
	"slices"
	"strings"

	repository "github.com/Jersyfi/hubtask/core/application/repository/identity"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

// Request is one permission question, plus what the trail needs in order to record the answer if
// it is no.
//
// There is no target label. A container's name is user content, and rule 10 keeps user content
// out of the audit trail; the name reaches the entry as a fingerprint through the `changes`
// field, which is enough to compare two entries and not enough to read one.
type Request struct {
	// Permission is what is being asked for.
	Permission service.Permission
	// Alternative is a second permission that satisfies the request on its own, and empty where
	// there is none (A-4).
	//
	// It exists for the configuration *reads* and for nothing else. Their first permission is the
	// writing one somebody who administers the workspace holds; the second is the read-only one an
	// auditor holds, and answering the request by either is what lets the auditor read what the
	// workspace is configured to do without gaining the right to change it.
	//
	// The refusal names the permission that was *asked for* rather than the pair. A caller told
	// "you need READ_CONFIGURATION" for a call every administrator makes through STRUCTURE would
	// be sent to fix the wrong thing.
	Alternative service.Permission
	// Path runs from the tenant downwards. It decides which memberships count.
	Path []identity.Scope
	// Action is the audit code of the operation being attempted, e.g. `container.created`. A
	// refusal is recorded against the action that was refused, not against a generic "denied".
	Action audit.Action
	// TokenScope is the second, independent bound (ADR-0005): the role may allow it and the
	// token still may not. Empty means the operation needs no particular scope.
	TokenScope string
	TargetType string
	TargetID   shared.ID
	// On names the entry the request is about, when it is about one. Zero means the request is
	// about a container and the permission alone decides it.
	On ItemSubject
	// Grants is the role the request places or takes away, empty where it touches none. The actor
	// must then also hold a role along the path at least as strong (service.MayGrant):
	// MANAGE_MEMBERS alone would let an administrator make somebody an owner, or unmake one.
	// A revocation and a change of who is in a group name it as a grant does - one rule, one name.
	Grants identity.Role
	// HandsOut are the permissions of a custom role the request defines or grants, empty where it
	// touches none: the actor must hold every one along the path (service.MayHandOut, UC-ID-26).
	HandsOut []string
	// AnyMember asks for a member of the workspace instead of a permission along a path: a read of
	// the workspace's own that a role on one hub is enough for - its groups, the names behind its
	// identifiers, its vocabulary. A requester (service.IsRequester) and an account holding nothing
	// are refused it as READ (anyMember); Permission and Path are not asked.
	AnyMember bool
}

// ItemSubject is what the per-entry half of the role matrix needs in order to be applied: the
// entry, what the request does to it, and whose it is (domain-model.md §3.2).
//
// The use case fills it in; the use case does not decide from it. It has already read the entry -
// the path to it is what the check is about - so naming it here costs nothing, while reading it
// again in this package would be a round trip for a row already in hand. Every judgement made
// about what is named here is made below, in one place (ADR-0005).
type ItemSubject struct {
	// Does is the kind of access. Empty means this is not a request about a single entry.
	Does service.ItemAction
	// ID is the entry. Zero for a creation: there is nothing yet to share or to assign, so the
	// path ends at the container the entry would be created under.
	ID shared.ID
	// Assignee is who the entry belongs to, zero for nobody. It is what "assigned only" is
	// measured against, and it is read from the stored entry rather than from the request that
	// wants to change it - a caller that could name the assignee would be naming its own
	// permission.
	Assignee shared.ID
}

// aboutAnEntry reports whether the per-entry decision applies.
func (r Request) aboutAnEntry() bool { return r.On.Does != "" }

// scopePath is the path the memberships are resolved along: the one the use case gave, with the
// entry's own scope at the bottom when there is an entry.
//
// Appending here rather than at every call site is the point of the whole file: a share is a
// membership at ITEM scope (identity.ItemScope), and a path that stopped at the collection would
// resolve no role for the person it was shared with - silently, and in every use case that forgot.
func (r Request) scopePath() []identity.Scope {
	if !r.aboutAnEntry() || r.On.ID.IsZero() {
		return r.Path
	}

	path := make([]identity.Scope, len(r.Path), len(r.Path)+1)
	copy(path, r.Path)
	return append(path, identity.ItemScope(r.On.ID))
}

// Service answers permission questions and records the refusals.
type Service struct {
	Memberships repository.Memberships
	UnitOfWork  persistence.UnitOfWork
	Audit       audit.Sink
	Clock       clock.Clock
}

// Authorize returns nil when the actor may proceed, and a typed refusal otherwise.
//
// It must be called *before* the transaction that performs the operation, not inside it. A
// refusal writes an audit entry, and an entry written inside the caller's transaction would be
// rolled back together with the refusal - leaving exactly the record an auditor is looking for
// missing (test AT-3).
func (s Service) Authorize(ctx context.Context, actor appshared.ActorContext, request Request) error {
	if !actor.IsAuthenticated() {
		// No tenant, so no entry could be written and none is owed: an unauthenticated request
		// performs no auditable action. The credential itself was already judged, and its failure
		// recorded, by authentication.
		return shared.ErrUnauthenticated.WithDetail("access.credential_required")
	}
	if request.TokenScope != "" {
		if err := actor.RequireScope(request.TokenScope); err != nil {
			s.recordRefusal(ctx, actor, request, "scope")
			return err
		}
	}
	if request.AnyMember {
		return s.authorizeMember(ctx, actor, request)
	}

	memberships, path, err := s.heldAlong(ctx, actor.PersistenceScope(), actor.AccountID, request.scopePath(),
		opensFor(actor, actor.AccountID))
	if err != nil {
		// Not a refusal: nobody was denied anything, the question could not be answered. Reporting
		// it as forbidden would send a client off to fix a permission that is not the problem.
		return err
	}

	if request.aboutAnEntry() {
		if err := s.decideAboutTheEntry(ctx, actor, request, memberships, path); err != nil {
			return err
		}
		return s.delegatorAllows(ctx, actor, request)
	}

	if !request.satisfiedBy(memberships, path) {
		if hidden(memberships, path) {
			s.recordRefusal(ctx, actor, request, "private")
			return appshared.ContainerNotFound(deepestContainer(path.path))
		}
		s.recordRefusal(ctx, actor, request, "permission")
		return notPermitted(request)
	}
	if request.Grants != "" && !service.MayGrant(memberships, path.path, path.privacy, request.Grants) {
		s.recordRefusal(ctx, actor, request, "role")
		return shared.ErrForbidden.
			WithDetail("access.role_above_own").
			WithParams(map[string]string{"role": string(request.Grants)})
	}
	if len(request.HandsOut) > 0 && !service.MayHandOut(memberships, path.path, path.privacy, request.HandsOut) {
		s.recordRefusal(ctx, actor, request, "role")
		lacking := service.Lacking(memberships, path.path, path.privacy, request.HandsOut)
		return shared.ErrForbidden.
			WithDetail("access.permission_above_own").
			WithParams(map[string]string{"permissions": strings.Join(lacking, ",")})
	}
	return s.delegatorAllows(ctx, actor, request)
}

// delegatorAllows asks of the person a registered agent acts for what was just asked of the agent
// (M9, G2): an agent never does what its owner may not, whatever its own account holds. The
// refusal is recorded as the agent's, with the reason `delegator`, and reads to the caller as any
// other refusal does.
func (s Service) delegatorAllows(ctx context.Context, actor appshared.ActorContext, request Request) error {
	if _, reason := alsoAsked(actor); reason == "" {
		return nil
	}
	allowed, err := s.delegatorPermits(ctx, actor, request)
	if err != nil {
		return err
	}
	if allowed {
		return nil
	}
	_, reason := alsoAsked(actor)
	s.recordRefusal(ctx, actor, request, reason)
	if request.aboutAnEntry() && !request.On.ID.IsZero() {
		return appshared.ItemNotFound(request.On.ID)
	}
	return notPermitted(request)
}

// alsoAsked is the second account a request is asked of, and the reason a refusal by it records:
// the person a registered agent acts for (G2), or the administrator whose session shows the app as
// this actor's person (UC-ID-29) - a view shows only what both may read. Empty for every other
// request.
func alsoAsked(actor appshared.ActorContext) (shared.ID, string) {
	switch {
	case !actor.OnBehalfOf.IsZero():
		return actor.OnBehalfOf, "delegator"
	case actor.IsViewingAs():
		return actor.ViewedBy, "viewer"
	}
	return shared.ID(""), ""
}

// delegatorPermits is the second account's answer (alsoAsked), recorded nowhere.
func (s Service) delegatorPermits(ctx context.Context, actor appshared.ActorContext, request Request) (bool, error) {
	person, _ := alsoAsked(actor)
	memberships, path, err := s.heldAlong(ctx, actor.PersistenceScope(), person, request.scopePath(), false)
	if err != nil {
		return false, err
	}
	if request.aboutAnEntry() {
		verdict, found := service.AllowsItemActionAlong(
			memberships, path.path, path.privacy, request.On.Does, person, request.On.Assignee)
		return found && verdict == service.ItemPermitted, nil
	}
	if !request.satisfiedBy(memberships, path) {
		return false, nil
	}
	if request.Grants != "" && !service.MayGrant(memberships, path.path, path.privacy, request.Grants) {
		return false, nil
	}
	if len(request.HandsOut) > 0 && !service.MayHandOut(memberships, path.path, path.privacy, request.HandsOut) {
		return false, nil
	}
	return true, nil
}

// GrantableRoles answers which roles the actor may hand out along the path, strongest first: the
// list a client offers before anybody presses anything, decided as Authorize decides a request
// that Grants one (P-05). Empty where the token may not write what the request names.
//
// Nothing is audited. Nobody was refused anything: the actor asked what they may give.
func (s Service) GrantableRoles(
	ctx context.Context, actor appshared.ActorContext, request Request,
) ([]identity.Role, error) {
	if !actor.IsAuthenticated() {
		return []identity.Role{}, nil
	}
	if request.TokenScope != "" && actor.RequireScope(request.TokenScope) != nil {
		return []identity.Role{}, nil
	}
	memberships, path, err := s.heldAlong(ctx, actor.PersistenceScope(), actor.AccountID, request.scopePath(),
		opensFor(actor, actor.AccountID))
	if err != nil {
		// Not "none": the question could not be answered, and an empty list would read as a
		// refusal nobody made.
		return nil, err
	}
	return service.GrantableRoles(memberships, path.path, path.privacy), nil
}

// satisfiedBy is the permission half of the decision: the one asked for, or the alternative where
// the request names one (A-4).
func (r Request) satisfiedBy(memberships []identity.Membership, at resolved) bool {
	if service.Allows(memberships, at.path, at.privacy, r.Permission) {
		return true
	}
	return r.Alternative != "" && service.Allows(memberships, at.path, at.privacy, r.Alternative)
}

// Permits answers whether the actor holds the permission along the path, and records nothing.
//
// The counterpart of Authorize for a *filter* rather than an attempt, and the distinction is
// audit.md §4's rather than a convenience. The trail records what somebody tried to do and was
// refused; a change stream deciding that ninety of a hundred records are not for this client is
// nobody trying anything, and an entry per withheld record would bury the refusals that matter
// under a feed nobody even read.
//
// It is not a second permission model: the resolution and the decision are the ones Authorize
// uses, and a caller that wants the entry writes Authorize instead. What it does not do is
// speak - so a token scope is checked once where a connection is accepted rather than per record
// in here (core/application/service/sync).
func (s Service) Permits(
	ctx context.Context, actor appshared.ActorContext, request Request,
) (bool, error) {
	if !actor.IsAuthenticated() {
		return false, nil
	}
	if request.AnyMember {
		reason, err := s.anyMember(ctx, actor)
		return reason == "", err
	}

	memberships, path, err := s.heldAlong(ctx, actor.PersistenceScope(), actor.AccountID, request.scopePath(),
		opensFor(actor, actor.AccountID))
	if err != nil {
		// Not "may not": nobody was refused anything, the question could not be answered. A caller
		// that read this as a refusal would silently shorten a stream on a database blip.
		return false, err
	}
	if !request.satisfiedBy(memberships, path) {
		return false, nil
	}
	if _, reason := alsoAsked(actor); reason == "" {
		return true, nil
	}
	return s.delegatorPermits(ctx, actor, request)
}

// HeldOnWorkspace answers every permission the actor holds on the workspace itself, and records
// nothing: what the manifest tells a client it may offer at that level before anybody presses
// anything (P-05). Asking is not an attempt (audit.md §4) - the alternative, a client probing a
// route to see whether it is refused, fills the trail with refusals nobody meant.
//
// The account's roles only, as Permits: a token's scopes bound what it may do further, and are
// checked by Authorize where something is actually done.
func (s Service) HeldOnWorkspace(ctx context.Context, actor appshared.ActorContext) ([]service.Permission, error) {
	if !actor.IsAuthenticated() {
		return []service.Permission{}, nil
	}
	memberships, at, err := s.heldAlong(ctx, actor.PersistenceScope(), actor.AccountID,
		[]identity.Scope{identity.TenantScope()}, opensFor(actor, actor.AccountID))
	if err != nil {
		// Not "nothing": the question could not be answered, and an empty list would read as a
		// workspace that offers this person nothing.
		return nil, err
	}
	return service.Held(memberships, at.path, at.privacy), nil
}

// Reach is how much of a container's entries an actor may see.
type Reach struct {
	// All is true when a role held on the container's own path answers for every entry in it -
	// which is the ordinary case, and the one that costs nothing extra.
	All bool
	// Shared is the entries that were shared with the actor individually, and is meaningful only
	// when All is false. Never empty when All is false: an actor who reaches neither the container
	// nor anything in it has already been refused rather than handed an empty answer.
	Shared []shared.ID
}

// ReachInto answers how far the actor reaches into one container's entries.
//
// A list anchored to a container asks this rather than Authorize, because for a list there are two
// right answers rather than one. A role on the container answers for every row in it. An actor who
// holds none may still hold a membership on entries inside it - that is what "shared items only"
// is (domain-model.md §3.2) - and their level is those entries rather than a refusal.
//
// The refusal is recorded once, and only when both come back empty. Asking Authorize first and then
// looking for shares would write a DENIED entry for somebody who was not in the end denied
// anything, which is a trail an auditor cannot read (audit.md §4).
//
// The second query runs only for an actor who holds no role on the container, so the ordinary list
// pays one membership read exactly as it did before.
func (s Service) ReachInto(
	ctx context.Context, actor appshared.ActorContext, request Request, containerID shared.ID,
) (Reach, error) {
	if !actor.IsAuthenticated() {
		return Reach{}, shared.ErrUnauthenticated.WithDetail("access.credential_required")
	}
	if request.TokenScope != "" {
		if err := actor.RequireScope(request.TokenScope); err != nil {
			s.recordRefusal(ctx, actor, request, "scope")
			return Reach{}, err
		}
	}

	reach, memberships, path, err := s.reachOf(ctx, actor, actor.AccountID, request, containerID,
		opensFor(actor, actor.AccountID))
	if err != nil {
		return Reach{}, err
	}
	if second, reason := alsoAsked(actor); reason != "" && (reach.All || len(reach.Shared) > 0) {
		// An agent reaches no further than the person it acts for, a view no further than its
		// viewer: the entries both reach.
		theirs, _, _, err := s.reachOf(ctx, actor, second, request, containerID, false)
		if err != nil {
			return Reach{}, err
		}
		reach = reach.within(theirs)
		if !reach.All && len(reach.Shared) == 0 {
			s.recordRefusal(ctx, actor, request, reason)
			return Reach{}, notPermitted(request)
		}
	}
	if reach.All || len(reach.Shared) > 0 {
		return reach, nil
	}

	if hidden(memberships, path) {
		s.recordRefusal(ctx, actor, request, "private")
		return Reach{}, appshared.ContainerNotFound(containerID)
	}
	s.recordRefusal(ctx, actor, request, "permission")
	return Reach{}, notPermitted(request)
}

// reachOf is one account's reach into a container, recorded nowhere: all of it, the entries
// shared with the account, or nothing.
func (s Service) reachOf(
	ctx context.Context, actor appshared.ActorContext, account shared.ID, request Request,
	containerID shared.ID, opens bool,
) (Reach, []identity.Membership, resolved, error) {
	memberships, path, err := s.heldAlong(ctx, actor.PersistenceScope(), account, request.Path, opens)
	if err != nil {
		return Reach{}, nil, resolved{}, err
	}
	if request.satisfiedBy(memberships, path) {
		return Reach{All: true}, memberships, path, nil
	}
	var sharedWith []shared.ID
	err = s.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		sharedWith, err = s.Memberships.SharedItemsIn(ctx, account, containerID)
		return err
	})
	if err != nil {
		return Reach{}, nil, resolved{}, err
	}
	return Reach{Shared: sharedWith}, memberships, path, nil
}

// within is the part of this reach the other reaches too.
func (r Reach) within(other Reach) Reach {
	switch {
	case other.All:
		return r
	case r.All:
		return other
	}
	kept := make([]shared.ID, 0, len(r.Shared))
	for _, id := range r.Shared {
		if slices.Contains(other.Shared, id) {
			kept = append(kept, id)
		}
	}
	return Reach{Shared: kept}
}

// decideAboutTheEntry applies the qualifiers the permission column cannot express.
//
// Two answers, and the difference between them is the whole of T-04. An actor who holds a role
// somewhere on the entry's path may reach it and is refused on what that role does not do: a
// forbidden, naming the permission, exactly as any other refusal reads. An actor who holds nothing
// on the path is not refused but told the entry is not there - because it is not, for them, and
// telling them otherwise would confirm that an identifier they guessed names something real.
//
// Nothing distinguishes a guest from a stranger here, deliberately. "Shared items only" is not a
// rule about the role: it is where the membership was granted, and an entry nobody granted anything
// on is out of everybody's reach by the same sentence.
func (s Service) decideAboutTheEntry(
	ctx context.Context, actor appshared.ActorContext, request Request,
	memberships []identity.Membership, at resolved,
) error {
	verdict, found := service.AllowsItemActionAlong(
		memberships, at.path, at.privacy, request.On.Does, actor.AccountID, request.On.Assignee)
	if !found {
		s.recordRefusal(ctx, actor, request, "sharing")
		if request.On.ID.IsZero() {
			if at.privacy == service.PrivatePath {
				// Except inside a private hub, which is not there for whoever holds nothing in it.
				return appshared.ContainerNotFound(deepestContainer(at.path))
			}
			// A creation names no entry, so there is no existence to disclose: the caller named a
			// container it already holds an identifier for, and hiding that is the container
			// list's business rather than this call's. It is refused as it always was.
			return notPermitted(request)
		}
		return appshared.ItemNotFound(request.On.ID)
	}

	switch verdict {
	case service.ItemPermitted:
		return nil
	case service.ItemRefusedByAssignment:
		// The trail says which narrowing refused; the client is told what it is told for every
		// other refusal. Distinguishing the two answers to the caller would tell a contributor
		// which entries exist that are not theirs.
		s.recordRefusal(ctx, actor, request, "assignment")
	case service.ItemRefusedByRole:
		s.recordRefusal(ctx, actor, request, "permission")
	}
	return notPermitted(request)
}

// hidden is whether a refusal must read as "not found": the path runs through a private hub and
// the actor holds nothing on it or below it. A private hub is not there for anybody outside it
// (ADR-0073 §1, UC-ID-16 check 2), so telling them it exists and they may not touch it would
// be the disclosure T-04 forbids. Somebody who does hold a role inside it is refused as anywhere.
func hidden(memberships []identity.Membership, at resolved) bool {
	if at.privacy != service.PrivatePath {
		return false
	}
	return !service.HoldsAnything(memberships, at.path, at.privacy)
}

// deepestContainer is the lowest hub or collection on a path: the one a caller named.
func deepestContainer(path []identity.Scope) shared.ID {
	var id shared.ID
	for _, step := range path {
		if step.Type == identity.ScopeHub || step.Type == identity.ScopeCollection {
			id = step.ID
		}
	}
	return id
}

// notPermitted is the one refusal, so that every path to it reads the same to a client.
func notPermitted(request Request) error {
	return shared.ErrForbidden.
		WithDetail("access.not_permitted").
		WithParams(map[string]string{"permission": string(request.Permission)})
}

// Permitted answers the same question as Authorize for many paths at once: which of these may the
// actor do this to.
//
// It exists for the one read the single check cannot serve. A list anchored to a container asks about
// one path and goes through Authorize; the hub level is anchored to nothing, and a check at the tenant
// scope would refuse everybody whose membership sits on a hub rather than on the workspace - which is
// most of the point of hub-scoped memberships (domain-model.md §3.2). So the rows are read first and
// the ones the actor may not see are dropped.
//
// One membership read for the whole page, not one per row. The port's comment is explicit that the
// query may be generous and must not be unbounded, and the union of a page's scopes is bounded by the
// page size - which the use case has already clamped to the contract's maximum.
//
// Nothing here is audited. A row left out of a list is not a denied access: nobody was refused
// anything, the actor asked what they can see and was told. The refusal that *is* recorded is the
// token scope, because that one refuses the whole operation rather than narrowing its answer
// (audit.md §4).
func (s Service) Permitted(
	ctx context.Context, actor appshared.ActorContext, request Request, paths [][]identity.Scope,
) ([]bool, error) {
	if !actor.IsAuthenticated() {
		return nil, shared.ErrUnauthenticated.WithDetail("access.credential_required")
	}
	if request.TokenScope != "" {
		if err := actor.RequireScope(request.TokenScope); err != nil {
			s.recordRefusal(ctx, actor, request, "scope")
			return nil, err
		}
	}
	if len(paths) == 0 {
		return nil, nil
	}

	memberships, answers, err := s.held(ctx, actor.PersistenceScope(), actor.AccountID, paths, opensFor(actor, actor.AccountID))
	if err != nil {
		// Not a refusal: nobody was denied anything, the question could not be answered.
		return nil, err
	}

	allowed := make([]bool, len(paths))
	for i, path := range answers {
		allowed[i] = request.satisfiedBy(memberships, path)
	}
	if second, reason := alsoAsked(actor); reason != "" {
		// An agent sees no more than the person it acts for (G2), a view no more than its viewer.
		delegated, theirs, err := s.held(ctx, actor.PersistenceScope(), second, paths, false)
		if err != nil {
			return nil, err
		}
		for i, path := range theirs {
			allowed[i] = allowed[i] && request.satisfiedBy(delegated, path)
		}
	}
	return allowed, nil
}

// CanSee answers the same membership question about somebody other than the actor: is there a role
// anywhere on this path that this account holds?
//
// It exists because an assignment is a decision about a second person. Giving an entry to somebody
// who gets a 404 on it is a piece of work nobody can do, and a contributor's write right pointing
// at nothing, so the account has to hold a membership along the path (domain-model.md §3.2,
// service.EffectiveRole). Read rather than write, because that is what "can see it" means; every
// role in the matrix reads, so this is in practice "holds a role at all", and it is asked as the
// permission rather than as the presence of a row so that a role added later without a read right
// does not silently become assignable.
//
// It is here rather than in the use case for the reason this whole package exists: an answer about
// who may reach what is one answer, and a second implementation of it in a work-management service
// is a second place for it to be wrong (ADR-0005).
//
// The transaction is the actor's, so what it can see is the actor's tenant. An account of another
// tenant therefore holds no memberships this query can find and comes back false - which is the
// same answer as an account that does not exist, and deliberately: the caller must not be able to
// tell the two apart (T-04, multi-tenancy.md §2).
//
// Nothing is audited. Nobody was refused anything - the actor's own permission was decided by
// Authorize before this runs, and this is a question about an argument they passed (audit.md §4).
func (s Service) CanSee(
	ctx context.Context, actor appshared.ActorContext, accountID shared.ID, path []identity.Scope,
) (bool, error) {
	if accountID.IsZero() {
		return false, nil
	}

	memberships, completed, err := s.heldAlong(ctx, actor.PersistenceScope(), accountID, path, opensFor(actor, accountID))
	if err != nil {
		// Not an answer of "no": the question could not be asked. Reporting it as a refusal would
		// send a client off to grant a permission that is not the problem.
		return false, err
	}
	return service.Allows(memberships, completed.path, completed.privacy, service.PermissionRead), nil
}

// RoleAlong returns the actor's own effective role along the path, and whether they hold one at
// all.
//
// It exists for the qualifiers the permission matrix deliberately does not fold in
// (service.Permission): "only the author or an administrator may change a comment" is a rule
// about *which* role the actor holds, not about a permission a role carries, and the use case
// that enforces it needs the role to say so. Here rather than in that use case for the reason
// CanSee is here: an answer about who may reach what is one answer (ADR-0005).
//
// Nothing is audited. Nobody was refused anything - the caller asked a question, and whatever it
// refuses on the answer is its own act to record.
func (s Service) RoleAlong(
	ctx context.Context, actor appshared.ActorContext, path []identity.Scope,
) (identity.Role, bool, error) {
	return s.RoleOf(ctx, actor, actor.AccountID, path)
}

// RolesAlong is RoleAlong for several paths in one read: the hub list's `viewer` (a person's own
// role at each hub they may read). held[i] is false where the actor holds no role of their own
// along paths[i].
//
// Nothing is audited, for RoleAlong's reason.
func (s Service) RolesAlong(
	ctx context.Context, actor appshared.ActorContext, paths [][]identity.Scope,
) (roles []identity.Role, held []bool, err error) {
	roles, held = make([]identity.Role, len(paths)), make([]bool, len(paths))
	if !actor.IsAuthenticated() || actor.AccountID.IsZero() || len(paths) == 0 {
		return roles, held, nil
	}
	memberships, answers, err := s.held(ctx, actor.PersistenceScope(), actor.AccountID, paths, opensFor(actor, actor.AccountID))
	if err != nil {
		return nil, nil, err
	}
	for i, at := range answers {
		roles[i], held[i] = service.EffectiveRole(memberships, at.path, at.privacy)
	}
	return roles, held, nil
}

// RoleOf is RoleAlong about another account, read in the actor's tenant: the role an automation
// rule's `run_as` holds where the rule acts, which its writer may not exceed (automation.md
// §2.1). Here rather than in the automation service so that a private hub on the path is judged
// as everywhere else (ADR-0073 §1). An account of another tenant holds nothing this can find.
//
// Nothing is audited, for RoleAlong's reason.
func (s Service) RoleOf(
	ctx context.Context, actor appshared.ActorContext, accountID shared.ID, path []identity.Scope,
) (identity.Role, bool, error) {
	if accountID.IsZero() {
		return "", false, nil
	}
	memberships, at, err := s.heldAlong(ctx, actor.PersistenceScope(), accountID, path, opensFor(actor, accountID))
	if err != nil {
		return "", false, err
	}

	role, found := service.EffectiveRole(memberships, at.path, at.privacy)
	return role, found, nil
}

// WritesOnlyWhatIsAssigned reports whether the role the actor holds along this path reaches only
// the entries assigned to them.
//
// It is the one thing about the narrowing a use case has to know *before* it writes rather than
// after. A creation by somebody whose writes are narrowed that way has to land on them, or the
// entry they just made would be out of their own reach the moment it existed - so the create path
// asks this and assigns accordingly (domain-model.md §3.2).
//
// What it hands back is "this entry has to be yours", not "you are a contributor". The role stays
// here and the matrix answers the question (service.ItemAccessOf), so a role added later with the
// same qualifier is covered without the create path being edited - which is the difference between
// consulting the decision point and copying a check out of it (ADR-0005).
//
// Nothing is audited. Nobody was refused anything: the actor's own permission is decided by
// Authorize, and this asks what shape their write has to take (audit.md §4).
func (s Service) WritesOnlyWhatIsAssigned(
	ctx context.Context, actor appshared.ActorContext, path []identity.Scope,
) (bool, error) {
	if !actor.IsAuthenticated() {
		return false, nil
	}
	memberships, at, err := s.heldAlong(ctx, actor.PersistenceScope(), actor.AccountID, path,
		opensFor(actor, actor.AccountID))
	if err != nil {
		return false, err
	}
	reach, found := service.ItemReach(memberships, at.path, at.privacy, service.ItemChange)
	return found && reach == service.AccessAssigned, nil
}

// union flattens the paths into the scopes to ask about, without duplicates. The resolution ignores
// whatever is not on the path it is checking, so asking about all of them at once is safe - and it is
// the difference between one query per page and one per row.
func union(paths [][]identity.Scope) []identity.Scope {
	seen := make(map[identity.Scope]bool)
	var scopes []identity.Scope

	for _, path := range paths {
		for _, scope := range path {
			if !seen[scope] {
				seen[scope] = true
				scopes = append(scopes, scope)
			}
		}
	}
	return scopes
}

// recordRefusal writes the DENIED entry where it can be stored.
//
// Called before the caller's transaction, as Authorize asks, it opens its own. Called from inside a
// read-only one - a reader that asks the catalogue for its target, and the target's reader refuses -
// joining would make the insert fail, so a unit of work that can write beside the read does
// (persistence.Writable). Inside a read-write transaction it joins, and the entry shares that
// transaction's fate: Authorize's rule about being called first is what keeps it - and where a use
// case calls others inside its transaction and cannot keep that rule for them, HoldRefusals keeps
// the entry until the transaction has ended.
//
// A failed write does not turn into a different answer for the client - the refusal stands either
// way - but it is an error rather than a warning: the trail is evidence, and a gap in it is an
// operational problem even though nobody's request was affected.
func (s Service) recordRefusal(ctx context.Context, actor appshared.ActorContext, request Request, reason string) {
	changes := []audit.Change{
		{Field: "denied_by", Classification: audit.Open, To: reason},
		{Field: "permission", Classification: audit.Open, To: string(request.Permission)},
	}
	if request.Grants != "" {
		// The role somebody tried to hand out is what an access review of a refused grant asks.
		changes = append(changes, audit.Change{Field: "role", Classification: audit.Open, To: string(request.Grants)})
	}
	entry := audit.Entry{
		TenantID:   actor.TenantID,
		OccurredAt: s.Clock.Now(),
		Action:     request.Action,
		Outcome:    audit.OutcomeDenied,
		// A refusal is worth more than a note and less than an alarm: one of them is somebody
		// clicking the wrong thing, a hundred of them is an attempt.
		Severity:   audit.SeverityNotice,
		ActorKind:  actor.Kind,
		ActorID:    actor.AccountID,
		TargetType: request.TargetType,
		TargetID:   request.TargetID,
		Context:    audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes:    audit.Changes(changes...),
	}

	write := func(ctx context.Context) { s.writeRefusal(ctx, actor, request, entry) }
	if hold(ctx, write) {
		return
	}
	write(ctx)
}

// writeRefusal appends one DENIED entry, in a transaction of its own unless ctx already carries one.
func (s Service) writeRefusal(ctx context.Context, actor appshared.ActorContext, request Request, entry audit.Entry) {
	within := s.UnitOfWork.Within
	if writable, ok := s.UnitOfWork.(persistence.Writable); ok {
		within = writable.WithinWritable
	}
	err := within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		return s.Audit.Append(ctx, entry)
	})
	if err != nil {
		slog.ErrorContext(ctx, "recording a denied access failed",
			slog.String("action", string(request.Action)),
			slog.String("error", err.Error()))
	}
}

// Held is what an account holds along one path: every role by key - a built-in role's name, a
// custom role's key - and every permission, as Allows decides them.
type Held struct {
	Roles       []string
	Permissions []service.Permission
	// Sources are the memberships that count, one per role and place: where each is held.
	Sources []Source
	// Requester is whether the account is the portal's principal there (service.IsRequester).
	Requester bool
}

// Source is one role held at one place on the path.
type Source struct {
	// Role is a built-in role's name or a custom role's key.
	Role        string
	Custom      bool
	Scope       identity.Scope
	permissions []string
}

// Carries reports whether the role carries the permission, as the decision reads it.
func (s Source) Carries(permission service.Permission) bool {
	if s.Custom {
		return slices.Contains(s.permissions, string(permission))
	}
	return service.RoleAllows(identity.Role(s.Role), permission)
}

// HeldAlong answers what the actor holds along the path, and records nothing: for a step limited
// by role, a field or step permission, and the person a screen is shown as (A6).
func (s Service) HeldAlong(
	ctx context.Context, actor appshared.ActorContext, path []identity.Scope,
) (Held, error) {
	if !actor.IsAuthenticated() {
		return Held{}, nil
	}
	return s.HeldBy(ctx, actor, actor.AccountID, path)
}

// HeldBy is HeldAlong about another account, read in the actor's tenant: what *view as* and *who
// may do what* show for a person (A6, A11). Whether the actor may ask is the caller's
// authorisation.
func (s Service) HeldBy(
	ctx context.Context, actor appshared.ActorContext, accountID shared.ID, path []identity.Scope,
) (Held, error) {
	if accountID.IsZero() {
		return Held{}, nil
	}
	memberships, at, err := s.heldAlong(ctx, actor.PersistenceScope(), accountID, path, opensFor(actor, accountID))
	if err != nil {
		return Held{}, err
	}
	return heldOf(memberships, at), nil
}

// RolesBy answers the role keys another account holds along the path that count there - a private
// hub judged as everywhere else (ADR-0073 §1) -, the most specific scope first: what a role's
// cost rate is looked up by. Whether the actor may ask is the caller's authorisation.
func (s Service) RolesBy(
	ctx context.Context, actor appshared.ActorContext, accountID shared.ID, path []identity.Scope,
) ([]string, error) {
	if accountID.IsZero() {
		return nil, nil
	}
	memberships, at, err := s.heldAlong(ctx, actor.PersistenceScope(), accountID, path, opensFor(actor, accountID))
	if err != nil {
		return nil, err
	}
	counting := service.Counting(memberships, at.path, at.privacy)
	slices.SortStableFunc(counting, func(a, b identity.Membership) int { return scopeDepth(b.Scope) - scopeDepth(a.Scope) })
	keys := []string{}
	for _, membership := range counting {
		key := string(membership.Role)
		if membership.IsCustom() {
			key = membership.Custom
		}
		if !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}
	return keys, nil
}

func scopeDepth(s identity.Scope) int {
	switch s.Type {
	case identity.ScopeTenant:
		return 0
	case identity.ScopeHub:
		return 1
	case identity.ScopeCollection:
		return 2
	}
	return 3
}

func heldOf(memberships []identity.Membership, at resolved) Held {
	held := Held{
		Roles: []string{}, Permissions: service.Held(memberships, at.path, at.privacy),
		Requester: service.IsRequester(memberships, at.path, at.privacy),
	}
	for _, membership := range service.Counting(memberships, at.path, at.privacy) {
		key := string(membership.Role)
		if membership.IsCustom() {
			key = membership.Custom
		}
		if !slices.Contains(held.Roles, key) {
			held.Roles = append(held.Roles, key)
		}
		held.Sources = append(held.Sources, Source{
			Role: key, Custom: membership.IsCustom(), Scope: membership.Scope, permissions: membership.Permissions,
		})
	}
	return held
}
