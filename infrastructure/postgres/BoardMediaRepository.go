// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	mediarepo "github.com/Jersyfi/hubtask/core/application/repository/media"
	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/infrastructure/postgres/sqlc"
	"github.com/Jersyfi/hubtask/infrastructure/security"
)

var _ mediarepo.BoardFiles = MediaRepository{}

// ListForBoard returns one page of a board's files that are not deleted, by their id: the keyset
// is the primary key of whiteboard_media, so a page reads no file it does not answer.
func (r MediaRepository) ListForBoard(ctx context.Context, boardID shared.ID, page repository.Page) (mediarepo.ObjectPage, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return mediarepo.ObjectPage{}, err
	}
	board, err := uuidOf(boardID)
	if err != nil {
		return mediarepo.ObjectPage{}, err
	}
	var after pgtype.UUID
	if page.Cursor != "" {
		position, err := r.cursors.Decode(page.Cursor)
		if err != nil {
			return mediarepo.ObjectPage{}, err
		}
		if after, err = uuidOf(position.ID); err != nil {
			return mediarepo.ObjectPage{}, err
		}
	}
	rows, err := queries.PageBoardMedia(ctx, sqlc.PageBoardMediaParams{WhiteboardID: board, After: after, PageSize: pageProbe(page.Size)})
	if err != nil {
		return mediarepo.ObjectPage{}, shared.ErrUnavailable.WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the files of board %s: %w", boardID, err))
	}
	objects := make([]media.Object, 0, len(rows))
	for _, row := range rows {
		object, err := mediaObjectFrom(
			row.ID, row.TenantID, row.StorageKey, row.FileName, row.MimeType, row.ByteSize,
			row.Checksum, row.Usage, row.Status, row.RefCount, row.CreatedBy, row.CreatedAt, row.DeletedAt,
		)
		if err != nil {
			return mediarepo.ObjectPage{}, err
		}
		objects = append(objects, object)
	}
	kept, info := pageOf(objects, page.Size, r.cursors, func(object media.Object) security.Position {
		return security.At("", object.ID)
	})
	return mediarepo.ObjectPage{Objects: kept, Info: info}, nil
}
