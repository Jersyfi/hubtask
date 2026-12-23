// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package knowledge

import (
	"context"

	"github.com/Jersyfi/hubtask/core/application/service/realtime"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
)

// Locator says where a page's live document sits for the realtime service (kind `page`): at the
// page's hub, read with READ and written with WRITE_ITEMS, as the page itself (UC-DOC-02). A page
// in the trash has no live document to open, and a restricted one none for a reader it keeps out.
// A post's document asks Posts; a note's asks no product.
type Locator struct{ Space Space }

// Locate answers the page's place. It runs inside the realtime service's read-only transaction.
func (l Locator) Locate(ctx context.Context, actor appshared.ActorContext, id shared.ID) (realtime.Place, error) {
	page, err := l.Space.find(ctx, id, false)
	if err != nil {
		return realtime.Place{}, err
	}
	// A restricted page's document is open to the people it admits alone.
	if err := l.Space.admitted(ctx, actor, page.ID); err != nil {
		return realtime.Place{}, err
	}
	// A post's document is open to those the post is for at this moment (UC-DOC-17/2), and only
	// where Posts is on at its hub, as the post's operations are.
	post, err := l.Space.seesPost(ctx, actor, page)
	if err != nil {
		return realtime.Place{}, err
	}
	// In a space with drafts the live document holds words not yet published: its writers alone
	// open it, and its readers read the page as published (UC-DOC-15).
	drafts, err := l.Space.pageDrafting(ctx, actor.TenantID, page)
	if err != nil {
		return realtime.Place{}, err
	}
	read := service.PermissionRead
	if drafts {
		read = service.PermissionWriteItems
	}
	place := realtime.Place{Path: hubPath(page.HubID), HubID: page.HubID, Read: read, Write: service.PermissionWriteItems}
	if post {
		place.Product = module.Posts
	}
	return place, nil
}

// SeedText answers the text a new generation of the page's live document starts from: what its
// writers last wrote, which is the waiting draft's body only while the page keeps drafts. A draft
// left behind by a space that no longer does is not the page's text.
func (l Locator) SeedText(ctx context.Context, actor appshared.ActorContext, id shared.ID) (string, error) {
	page, err := l.Space.find(ctx, id, false)
	if err != nil {
		return "", err
	}
	drafts, err := l.Space.pageDrafting(ctx, actor.TenantID, page)
	if err != nil || !drafts {
		return page.Body, err
	}
	draft, err := l.Space.draftOf(ctx, page.ID)
	if err != nil || draft == nil || !draft.Pending() {
		return page.Body, err
	}
	return draft.Body, nil
}

var _ realtime.Seeder = Locator{}
