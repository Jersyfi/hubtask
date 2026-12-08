// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package knowledge

import (
	"context"

	objecttrail "github.com/Jersyfi/hubtask/core/application/service/audit"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
)

// ListPostHistoryName is the use case's name.
const ListPostHistoryName = "ListPostHistory"

// postSettingActs are the acts on a post's own settings; who saw or confirmed it is not its
// history, and its words keep theirs in the page's versions.
var postSettingActs = []audit.Action{PostCreatedAction, PostChangedAction, PostPublishedAction}

// ListPostHistory reads a post's settings over time from the trail, for anybody the post is for.
type ListPostHistory struct {
	Space   Space
	History objecttrail.ObjectHistory
}

// Execute reads one page.
func (h ListPostHistory) Execute(ctx context.Context, actor appshared.ActorContext, pageID shared.ID, cursor string, size int) (objecttrail.Page, error) {
	if _, _, err := h.Space.visiblePost(ctx, actor, pageID, PostReadAction); err != nil {
		return objecttrail.Page{}, err
	}
	var page objecttrail.Page
	err := h.Space.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		page, err = h.History.Read(ctx, objecttrail.HistoryQuery{
			TargetType: postTarget, TargetID: pageID, Actions: postSettingActs, Cursor: cursor, Size: size,
		})
		return err
	})
	return page, err
}

// Descriptor is the catalogue entry.
func (h ListPostHistory) Descriptor() usecase.Descriptor {
	return postDescriptor(usecase.Descriptor{
		Name: ListPostHistoryName, Permission: service.PermissionRead,
		Summary: "A post's own settings over time, newest first: who made, scheduled, featured, narrowed or " +
			"published it, and when - not who saw or confirmed it. Read from the audit trail without the " +
			"request's context; a value only as the entry holds it.",
		SideEffects: "None. Reads only.",
		TokenScope:  pagesRead, ReadOnly: true,
		Input:   objecttrail.HistoryFields(usecase.Field{Name: "page_id", Kind: usecase.KindID, Required: true, Description: "The post's page."}),
		Audit:   usecase.AuditDeclaration{Action: PostReadAction, TargetType: postTarget, Severity: audit.SeverityInfo},
		Handler: objecttrail.HistoryHandler("page_id", h.Execute),
	})
}
