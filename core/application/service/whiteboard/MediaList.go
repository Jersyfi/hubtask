// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"context"

	mediarepo "github.com/Jersyfi/hubtask/core/application/repository/media"
	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	mediaservice "github.com/Jersyfi/hubtask/core/application/service/media"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/storage"
)

const (
	ListWhiteboardMediaName = "ListWhiteboardMedia"

	// mediaRead is the scope a download target needs, as GetMedia asks it: the list hands out
	// the capabilities GetMedia would.
	mediaRead = "media:read"

	// defaultFilesPage and maxFilesPage are the contract's page sizes (PageSize).
	defaultFilesPage = 50
	maxFilesPage     = 200
)

// ListWhiteboardMedia reads a board's files a page at a time, each READY one with its download
// target, so a client draws a board's pictures without reading each record (decisions.md D-01).
type ListWhiteboardMedia struct {
	Studio    Studio
	Files     mediarepo.BoardFiles
	Transfers storage.TransferIssuer
}

// ListedFile is one file of the page and its download target; zero for a file that is not READY.
type ListedFile struct {
	Object   media.Object
	Download storage.Transfer
}

// FilesPage is one page of a board's files.
type FilesPage struct {
	Files []ListedFile
	Info  workrepo.PageInfo
}

// Execute reads the page after cursor, of size files at most.
func (h ListWhiteboardMedia) Execute(ctx context.Context, actor appshared.ActorContext, id shared.ID, cursor string, size int) (FilesPage, error) {
	if err := actor.RequireScope(mediaRead); err != nil {
		return FilesPage{}, err
	}
	board, err := h.Studio.readable(ctx, actor, id, BoardReadAction)
	if err != nil {
		return FilesPage{}, err
	}
	var page mediarepo.ObjectPage
	err = h.Studio.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		page, err = h.Files.ListForBoard(ctx, board.ID, workrepo.Page{Cursor: cursor, Size: filesPageSize(size)})
		return err
	})
	if err != nil {
		return FilesPage{}, err
	}
	// After the permission question, as GetMedia mints: a capability is handed out once minted.
	expires := h.Studio.Clock.Now().Add(mediaservice.DownloadWindow)
	out := FilesPage{Files: make([]ListedFile, 0, len(page.Objects)), Info: page.Info}
	for _, object := range page.Objects {
		file := ListedFile{Object: object}
		if object.Status == media.StatusReady {
			if file.Download, err = h.Transfers.IssueDownload(ctx, object, expires); err != nil {
				return FilesPage{}, err
			}
		}
		out.Files = append(out.Files, file)
	}
	return out, nil
}

// filesPageSize clamps a requested size into the contract's range, as every paged read does.
func filesPageSize(requested int) int {
	switch {
	case requested < 1:
		return defaultFilesPage
	case requested > maxFilesPage:
		return maxFilesPage
	default:
		return requested
	}
}

// Descriptor is the catalogue entry.
func (h ListWhiteboardMedia) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: ListWhiteboardMediaName, Permission: service.PermissionRead,
		Summary: "Reads a whiteboard's files a page at a time, each READY one with its download target, so a client " +
			"draws a board's pictures without reading each record. Readable by whoever reads the board.",
		SideEffects: "None. Reads only, and mints download targets that expire.",
		TokenScope:  boardsRead,
		ReadOnly:    true,
		Input: []usecase.Field{
			{Name: "whiteboard_id", Kind: usecase.KindID, Required: true, Description: "The board."},
			{Name: "cursor", Kind: usecase.KindString, Description: "The opaque cursor of the previous page."},
			{Name: "size", Kind: usecase.KindInt, Description: "How many files to return. Clamped to the contract's maximum."},
		},
		Audit: usecase.AuditDeclaration{Action: BoardReadAction, TargetType: boardTarget, Severity: audit.SeverityInfo},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("whiteboard_id")
			if err != nil {
				return nil, err
			}
			page, err := h.Execute(ctx, actor, id, in.String("cursor"), in.Int("size"))
			if err != nil {
				return nil, err
			}
			data := make([]usecase.Output, 0, len(page.Files))
			for _, file := range page.Files {
				data = append(data, mediaservice.ListedOutput(file.Object, file.Download))
			}
			next := any(nil)
			if page.Info.NextCursor != "" {
				next = page.Info.NextCursor
			}
			return usecase.Output{"data": data, "page": map[string]any{"next_cursor": next, "has_more": page.Info.HasMore}}, nil
		}),
	})
}
