// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"context"
	"errors"
	"io"
	"math"
	"slices"
	"strconv"
	"sync"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/whiteboard"
	mediaservice "github.com/Jersyfi/hubtask/core/application/service/media"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/storage"
	"github.com/Jersyfi/hubtask/core/shared/concurrency"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

// ConvertWhiteboardFileName is the use case's name (UC-CNV-11).
const ConvertWhiteboardFileName = "ConvertWhiteboardFile"

// BoardConvertedAction is the audit code of a file read as whiteboard objects.
const BoardConvertedAction audit.Action = "whiteboard.converted"

// storeAtOnce is how many carried pictures are stored at the same time.
const storeAtOnce = 4

// Ingest stores the pictures and files a converted file carried, as the caller's uploads.
type Ingest interface {
	IngestOne(ctx context.Context, tenantID shared.ID, file mediaservice.IngestedFile) (mediaservice.Stored, error)
}

// ConvertWhiteboardFile reads a file - an upload of the caller's own, or a text given inline - as
// whiteboard objects and a report of what arrived as it was, approximated or left out (UC-CNV-11).
// It puts nothing on a board: CreateWhiteboard makes a board of the objects, an open board's client
// puts them. With a board named, the pictures are placed there and its room is judged.
//
// It runs synchronously within bounds (specification.md §4.3): one conversion per process at a
// time, under its own deadline, the file read outside any transaction.
type ConvertWhiteboardFile struct {
	Studio    Studio
	Converter repository.FileConverter
	Store     storage.ObjectStore
	Ingest    Ingest
	// MaxUploadBytes bounds the upload read and each file the source carries.
	MaxUploadBytes int64
	// Slots holds the one conversion a process runs at a time; NewConvertSlots makes it.
	Slots chan struct{}
	// Quota is the workspace's media ceiling, judged for the pictures to be stored as for an
	// upload. Nil judges none.
	Quota mediaservice.StorageQuota
}

// NewConvertSlots answers the slots a process converts in: one.
func NewConvertSlots() chan struct{} { return make(chan struct{}, 1) }

// ConvertCommand is the input, typed.
type ConvertCommand struct {
	HubID        shared.ID
	MediaID      shared.ID
	Content      *string
	Format       domain.Format
	ValuesAs     domain.ValuesAs
	HeadRow      bool
	WhiteboardID shared.ID
	AtX, AtY     float64
	DryRun       bool
}

// Conversion is what a conversion answers.
type Conversion struct {
	Format domain.Format
	Title  string
	Scene  domain.Scene
	Files  []ConvertedFile
	Report domain.Report
}

// ConvertedFile is a picture or file the objects draw: stored as the caller's upload, or one
// already held, and whether it waits for the scanner and is placed on the named board.
type ConvertedFile struct {
	MediaID    shared.ID
	ElementIDs []string
	Held       bool
	Placed     bool
}

// target is the board a conversion is for, as read before the file is.
type target struct {
	elements, files int
}

// Execute converts the file.
func (h ConvertWhiteboardFile) Execute(ctx context.Context, actor appshared.ActorContext, cmd ConvertCommand) (Conversion, error) {
	if err := actor.RequireScope(boardsWrite); err != nil {
		return Conversion{}, err
	}
	if err := h.Studio.authorizeWrite(ctx, actor, cmd.HubID, cmd.HubID, BoardConvertedAction); err != nil {
		return Conversion{}, err
	}
	if cmd.MediaID.IsZero() == (cmd.Content == nil) {
		return Conversion{}, shared.ErrValidation.WithDetail("whiteboards.convert_source_missing").
			WithFields(shared.FieldError{Path: "/media_id", Code: "whiteboards.convert_source_missing"})
	}
	if cmd.Content != nil && len(*cmd.Content) > domain.MaxConvertContent {
		return Conversion{}, shared.ErrValidation.WithDetail("whiteboards.convert_file_too_large").
			WithParams(map[string]string{"maximum": strconv.Itoa(domain.MaxConvertContent)})
	}
	release, err := h.slot(ctx)
	if err != nil {
		return Conversion{}, err
	}
	defer release()
	ctx, cancel := context.WithTimeout(ctx, domain.ConvertSeconds*time.Second)
	defer cancel()

	board, object, err := h.read(ctx, actor, cmd)
	if err != nil {
		return Conversion{}, h.timedOut(ctx, err)
	}
	content, err := h.bytes(ctx, cmd, object)
	if err != nil {
		return Conversion{}, h.timedOut(ctx, err)
	}
	converted, err := h.Converter.Convert(ctx, repository.ConvertSource{
		Content: content, Format: cmd.Format, Uploaded: cmd.Content == nil, ValuesAs: cmd.ValuesAs,
		HeadRow: cmd.HeadRow, MaxFileBytes: h.MaxUploadBytes, Text: h.Studio.Text,
	})
	if err != nil {
		return Conversion{}, h.timedOut(ctx, err)
	}
	result, err := h.bound(cmd, board, converted)
	if err != nil {
		return Conversion{}, err
	}
	pictures, minted := h.source(cmd, object, content, &result, converted.Pictures)
	if err := h.judgeKept(ctx, actor, &result, minted); err != nil {
		return Conversion{}, h.timedOut(ctx, err)
	}
	if err := h.check(&result, cmd.DryRun); err != nil {
		return Conversion{}, err
	}
	if err := h.judgeQuota(ctx, actor, pictures); err != nil {
		return Conversion{}, h.timedOut(ctx, err)
	}
	if cmd.DryRun {
		for _, each := range pictures {
			result.Files = append(result.Files, ConvertedFile{ElementIDs: naming(result.Scene, shared.ID(each.Ref))})
		}
		return result, nil
	}
	if err := h.store(ctx, actor, &result, pictures); err != nil {
		return Conversion{}, h.timedOut(ctx, err)
	}
	return result, h.timedOut(ctx, h.finish(ctx, actor, cmd, &result))
}

// slot takes the process's one conversion, waiting up to five seconds for the one before.
func (h ConvertWhiteboardFile) slot(ctx context.Context) (func(), error) {
	wait, cancel := context.WithTimeout(ctx, domain.ConvertWaitSeconds*time.Second)
	defer cancel()
	select {
	case h.Slots <- struct{}{}:
		return func() { <-h.Slots }, nil
	case <-wait.Done():
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, shared.ErrUnavailable.WithDetail("whiteboards.convert_busy").
			WithParams(map[string]string{"retry_after_seconds": strconv.Itoa(domain.ConvertWaitSeconds)})
	}
}

// timedOut answers the conversion's deadline as its own refusal; nothing is answered, and what was
// stored is an unreferenced upload the reconciliation reclaims (§6.7).
func (h ConvertWhiteboardFile) timedOut(ctx context.Context, err error) error {
	if err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return shared.ErrUnavailable.WithDetail("whiteboards.convert_timeout").
			WithParams(map[string]string{"seconds": strconv.Itoa(domain.ConvertSeconds)})
	}
	return err
}

// read reads, in one read-only transaction, the hub, the board named and the upload named.
func (h ConvertWhiteboardFile) read(ctx context.Context, actor appshared.ActorContext, cmd ConvertCommand) (*target, media.Object, error) {
	var board *target
	var object media.Object
	err := h.Studio.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if err := h.Studio.hub(ctx, cmd.HubID); err != nil {
			return err
		}
		if !cmd.WhiteboardID.IsZero() {
			found, err := h.Studio.find(ctx, cmd.WhiteboardID, false, false)
			if err != nil {
				return err
			}
			if found.HubID != cmd.HubID {
				return shared.ErrNotFound.WithDetail("whiteboards.not_found")
			}
			files, err := h.Studio.Boards.CountMedia(ctx, found.ID)
			if err != nil {
				return err
			}
			board = &target{elements: len(found.Scene.Elements), files: files}
		}
		if cmd.MediaID.IsZero() {
			return nil
		}
		if h.Studio.Media == nil {
			return fileNotFound()
		}
		var err error
		object, err = h.Studio.Media.Find(ctx, cmd.MediaID)
		if errors.Is(err, shared.ErrNotFound) {
			return fileNotFound()
		}
		return err
	})
	if err != nil {
		return nil, media.Object{}, err
	}
	if !cmd.MediaID.IsZero() {
		if err := usable(object, actor); err != nil {
			return nil, media.Object{}, err
		}
	}
	if !cmd.MediaID.IsZero() && object.ByteSize > h.MaxUploadBytes {
		return nil, media.Object{}, fileTooLarge(h.MaxUploadBytes)
	}
	return board, object, nil
}

// usable answers whether the caller may convert the upload. Another person's upload, or another
// workspace's, is answered as not existing in any state (T-04); the caller's own is answered by its
// state, which the caller may read anyway (ReadMedia).
func usable(object media.Object, actor appshared.ActorContext) error {
	if object.CreatedBy != actor.AccountID || object.DeletedAt != nil ||
		(object.Usage != media.UsageImport && object.Usage != media.UsageAttachment) {
		return fileNotFound()
	}
	switch object.Status {
	case media.StatusReady:
		return nil
	case media.StatusPendingScan:
		return shared.ErrConflict.WithDetail("whiteboards.convert_file_held")
	case media.StatusInfected:
		return media.Infected()
	case media.StatusUnscannable:
		return media.TooLargeToScan()
	}
	return fileNotFound()
}

func fileNotFound() error {
	return shared.ErrNotFound.WithDetail("whiteboards.convert_file_not_found")
}

func fileTooLarge(limit int64) error {
	return shared.ErrValidation.WithDetail("whiteboards.convert_file_too_large").
		WithParams(map[string]string{"maximum": strconv.FormatInt(limit, 10)})
}

// bytes answers the source: the text given, or the upload read from the store outside any
// transaction, bounded by the upload limit whatever its record says.
func (h ConvertWhiteboardFile) bytes(ctx context.Context, cmd ConvertCommand, object media.Object) ([]byte, error) {
	if cmd.Content != nil {
		return []byte(*cmd.Content), nil
	}
	stored, err := h.Store.Get(ctx, object.StorageKey)
	if err != nil {
		return nil, err
	}
	defer func() { _ = stored.Content.Close() }()
	content, err := io.ReadAll(io.LimitReader(stored.Content, h.MaxUploadBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(content)) > h.MaxUploadBytes {
		return nil, fileTooLarge(h.MaxUploadBytes)
	}
	return content, nil
}

// bound holds the objects and files against the board's room, then places them at the point asked.
func (h ConvertWhiteboardFile) bound(cmd ConvertCommand, board *target, converted repository.Converted) (Conversion, error) {
	room, files := domain.MaxElements, domain.MaxFiles
	if board != nil {
		room, files = max(domain.MaxElements-board.elements, 0), max(domain.MaxFiles-board.files, 0)
	}
	if found := len(converted.Scene.Elements); found > room {
		return Conversion{}, domain.ConvertTooManyElements(found, room)
	}
	if found := len(converted.Scene.Media()); found > files {
		return Conversion{}, domain.ConvertTooManyFiles(found, files)
	}
	report := converted.Report
	scene := domain.PlaceAt(converted.Scene, cmd.AtX, cmd.AtY, &report)
	return Conversion{Format: converted.Format, Title: converted.Title, Scene: scene, Report: report}, nil
}

// picture is a carried file waiting to be stored, under the identifier minted for it.
type picture struct {
	repository.Picture
	id shared.ID
}

// source mints an identifier per carried picture and writes it into its objects; a dry run mints
// none, and its objects keep the picture's ref until the answer leaves them without. A picture or a
// PDF draws the upload itself where it was staged as an attachment; one staged as an import is
// stored again as an attachment, since an import attaches to nothing. minted names every file the
// conversion brought, which judgeKept does not judge.
func (h ConvertWhiteboardFile) source(cmd ConvertCommand, object media.Object, content []byte, result *Conversion, carried []repository.Picture) ([]picture, map[shared.ID]bool) {
	pictures := make([]picture, 0, len(carried)+1)
	for _, each := range carried {
		pictures = append(pictures, picture{Picture: each})
	}
	if names(result.Scene, repository.SourceRef) {
		if object.Usage == media.UsageAttachment {
			result.Files = append(result.Files, ConvertedFile{MediaID: object.ID, ElementIDs: naming(result.Scene, repository.SourceRef)})
			rename(&result.Scene, repository.SourceRef, object.ID)
		} else {
			pictures = append(pictures, picture{Picture: repository.Picture{
				Ref: repository.SourceRef, Bytes: content, ClaimedType: object.ContentType, Name: object.FileName,
			}})
		}
	}
	minted := map[shared.ID]bool{object.ID: true}
	for i := range pictures {
		minted[shared.ID(pictures[i].Ref)] = true
		if cmd.DryRun {
			continue
		}
		pictures[i].id = h.Studio.IDs.NewID()
		minted[pictures[i].id] = true
		rename(&result.Scene, shared.ID(pictures[i].Ref), pictures[i].id)
	}
	return pictures, minted
}

// rename makes every object that draws one media draw another.
func rename(scene *domain.Scene, from, to shared.ID) {
	for i, e := range scene.Elements {
		if e.Media == from && (e.Kind == domain.KindImage || e.Kind == domain.KindFile) {
			scene.Elements[i].Media = to
		}
	}
}

func names(scene domain.Scene, media shared.ID) bool {
	return slices.Contains(scene.Media(), media)
}

// judgeKept judges each file a native file names that did not come with it (§6.4.1): one the
// caller may place - their own, or one a board they may read holds - is answered among the files,
// held and reported where the scanner still holds it; any other is reported, and its object keeps
// it and draws as its place.
func (h ConvertWhiteboardFile) judgeKept(ctx context.Context, actor appshared.ActorContext, result *Conversion, minted map[shared.ID]bool) error {
	var kept []shared.ID
	for _, id := range result.Scene.Media() {
		if !minted[id] {
			kept = append(kept, id)
		}
	}
	if h.Studio.Media == nil {
		for _, id := range kept {
			result.Report.Add(domain.ReportFileNotCarried, naming(result.Scene, id)...)
		}
		return nil
	}
	if len(kept) == 0 {
		return nil
	}
	var mayPlace, held map[shared.ID]bool
	err := h.Studio.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		objects, err := h.Studio.Media.FindMany(ctx, kept)
		if err != nil {
			return err
		}
		mayPlace, held = map[shared.ID]bool{}, map[shared.ID]bool{}
		for _, object := range objects {
			if object.Attachable(media.UsageAttachment) != nil {
				continue
			}
			held[object.ID] = object.Status == media.StatusPendingScan
			if object.CreatedBy == actor.AccountID {
				mayPlace[object.ID] = true
				continue
			}
			hubs, err := h.Studio.Media.ReferencingBoards(ctx, object.ID)
			if err != nil {
				return err
			}
			mayPlace[object.ID] = len(hubs) > 0
			if len(hubs) > 0 {
				readable, err := h.Studio.readableHubs(ctx, actor, hubs)
				if err != nil {
					return err
				}
				mayPlace[object.ID] = slices.Contains(mapValues(readable), true)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, id := range kept {
		if mayPlace[id] {
			file := ConvertedFile{MediaID: id, ElementIDs: naming(result.Scene, id), Held: held[id]}
			if file.Held {
				result.Report.Add(domain.ReportPictureHeldForScan, file.ElementIDs...)
			}
			result.Files = append(result.Files, file)
		} else {
			result.Report.Add(domain.ReportFileNotCarried, naming(result.Scene, id)...)
		}
	}
	return nil
}

func mapValues(m map[shared.ID]bool) []bool {
	out := make([]bool, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func naming(scene domain.Scene, id shared.ID) []string {
	var out []string
	for _, e := range scene.Elements {
		if e.Media == id && (e.Kind == domain.KindImage || e.Kind == domain.KindFile) {
			out = append(out, e.ID)
		}
	}
	return out
}

// judgeQuota judges the bytes of the pictures to be stored, all together, against the workspace's
// media ceiling by the rule an upload is judged by (multi-tenancy.md §4), before any is stored.
func (h ConvertWhiteboardFile) judgeQuota(ctx context.Context, actor appshared.ActorContext, pictures []picture) error {
	if h.Quota == nil || len(pictures) == 0 {
		return nil
	}
	var adding int64
	for _, each := range pictures {
		adding += int64(len(each.Bytes))
	}
	return h.Studio.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		return h.Quota.MediaBytes(ctx, actor.TenantID.String(), adding)
	})
}

// stored is what became of one carried picture.
type stored struct {
	held bool
	code domain.ReportCode
	err  error
}

// store stores the carried pictures as the caller's uploads, four at a time. A picture refused as
// infected or unreadable is taken out with its objects and reported; one held for the scanner
// stays and is reported.
func (h ConvertWhiteboardFile) store(ctx context.Context, actor appshared.ActorContext, result *Conversion, pictures []picture) error {
	outcomes := make([]stored, len(pictures))
	gate := make(chan struct{}, storeAtOnce)
	var wait sync.WaitGroup
	for i, each := range pictures {
		gate <- struct{}{}
		wait.Add(1)
		concurrency.Go(ctx, "whiteboard.convert.store", func(ctx context.Context) {
			defer func() { <-gate; wait.Done() }()
			name := each.Name
			if name == "" {
				name = "picture"
			}
			answer, err := h.Ingest.IngestOne(ctx, actor.TenantID, mediaservice.IngestedFile{
				ID: each.id, UploadedBy: actor.AccountID, FileName: name, ClaimedType: each.ClaimedType, Content: each.Bytes,
			})
			outcomes[i] = outcomeOf(answer, err)
		})
	}
	wait.Wait()
	refused := map[shared.ID]domain.ReportCode{}
	for i, outcome := range outcomes {
		if outcome.err != nil {
			return outcome.err
		}
		id := pictures[i].id
		if outcome.code != "" {
			refused[id] = outcome.code
			continue
		}
		file := ConvertedFile{MediaID: id, ElementIDs: naming(result.Scene, id), Held: outcome.held}
		if outcome.held {
			result.Report.Add(domain.ReportPictureHeldForScan, file.ElementIDs...)
		}
		result.Files = append(result.Files, file)
	}
	for id, code := range refused {
		result.Report.Add(code, naming(result.Scene, id)...)
	}
	result.Scene = without(result.Scene, refused)
	return nil
}

func outcomeOf(answer mediaservice.Stored, err error) stored {
	if err == nil {
		return stored{held: answer.Held}
	}
	refusal := shared.AsError(err)
	switch {
	case refusal.DetailCode == "media.infected":
		return stored{code: domain.ReportPictureInfected}
	case refusal.Category == shared.CategoryValidation:
		return stored{code: domain.ReportPictureUnreadable}
	}
	return stored{err: err}
}

// without takes the objects drawing a refused file out, and frees a connector's end at one.
func without(scene domain.Scene, refused map[shared.ID]domain.ReportCode) domain.Scene {
	if len(refused) == 0 {
		return scene
	}
	gone := map[string]bool{}
	kept := make([]domain.Element, 0, len(scene.Elements))
	for _, e := range scene.Elements {
		if _, out := refused[e.Media]; out && (e.Kind == domain.KindImage || e.Kind == domain.KindFile) {
			gone[e.ID] = true
			continue
		}
		kept = append(kept, e)
	}
	for i := range kept {
		if gone[kept[i].From] {
			kept[i].From, kept[i].FromSide = "", ""
		}
		if gone[kept[i].To] {
			kept[i].To, kept[i].ToSide = "", ""
		}
	}
	return domain.Scene{Elements: kept}
}

// check judges the result as a save would, and its stored size. A refusal here after a reading
// that succeeded is a converter's defect, not the caller's; a dry run's pictures have no
// identifier yet and are judged under a stand-in.
func (h ConvertWhiteboardFile) check(result *Conversion, dryRun bool) error {
	scene := result.Scene
	if dryRun {
		scene = domain.Scene{Elements: slices.Clone(scene.Elements)}
		for i := range scene.Elements {
			if _, err := shared.ParseID(scene.Elements[i].Media.String()); err != nil {
				scene.Elements[i].Media = shared.ID("00000000-0000-7000-8000-000000000000")
			}
		}
	}
	checked, err := domain.CheckScene(scene, h.Studio.Text)
	if err != nil {
		return shared.ErrInternal.WithDetail("whiteboards.convert_defect").WithCause(err)
	}
	if _, err := h.Studio.checkSize(&checked); err != nil {
		return err
	}
	if !dryRun {
		result.Scene = checked
	}
	return nil
}

// finish places the stored READY pictures on the board named, recounting its files under its lock,
// and records the conversion - both in one transaction.
func (h ConvertWhiteboardFile) finish(ctx context.Context, actor appshared.ActorContext, cmd ConvertCommand, result *Conversion) error {
	return h.Studio.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		targetType, targetID := "hub", cmd.HubID
		if !cmd.WhiteboardID.IsZero() {
			board, err := h.Studio.find(ctx, cmd.WhiteboardID, true, false)
			if err != nil {
				return err
			}
			targetType, targetID = boardTarget, board.ID
			placing := make([]int, 0, len(result.Files))
			for i, file := range result.Files {
				held, err := h.Studio.Boards.HoldsMedia(ctx, board.ID, file.MediaID)
				if err != nil {
					return err
				}
				result.Files[i].Placed = held
				// Only a READY file is placed, as AttachWhiteboardMedia places (§6.6 step 9).
				if !held && !file.Held {
					placing = append(placing, i)
				}
			}
			count, err := h.Studio.Boards.CountMedia(ctx, board.ID)
			if err != nil {
				return err
			}
			if count+len(placing) > domain.MaxFiles {
				return shared.ErrConflict.WithDetail("whiteboards.media_full").
					WithParams(map[string]string{"maximum": strconv.Itoa(domain.MaxFiles)})
			}
			ids := make([]shared.ID, 0, len(placing))
			for _, i := range placing {
				ids = append(ids, result.Files[i].MediaID)
			}
			if err := h.Studio.placeFiles(ctx, board.ID, board.Scene, ids); err != nil {
				return err
			}
			for _, i := range placing {
				result.Files[i].Placed = true
			}
			if len(placing) > 0 {
				if err := h.entry(ctx, actor, BoardMediaPlacedAction, boardTarget, board.ID,
					audit.Change{Field: "placed", Classification: audit.Open, To: len(placing)}); err != nil {
					return err
				}
			}
		}
		return h.entry(ctx, actor, BoardConvertedAction, targetType, targetID,
			audit.Change{Field: "format", Classification: audit.Open, To: string(result.Format)},
			audit.Change{Field: "elements", Classification: audit.Open, To: len(result.Scene.Elements)},
			audit.Change{Field: "pictures", Classification: audit.Open, To: len(result.Files)},
			audit.Change{Field: "approximated", Classification: audit.Open, To: total(result.Report.Approximated())},
			audit.Change{Field: "left_out", Classification: audit.Open, To: total(result.Report.LeftOut())},
			audit.Change{Field: "source", Classification: audit.Open, To: sourceOf(cmd)},
		)
	})
}

func total(rows []domain.ReportRow) int {
	sum := 0
	for _, row := range rows {
		sum += row.Count
	}
	return sum
}

func sourceOf(cmd ConvertCommand) any {
	if cmd.MediaID.IsZero() {
		return nil
	}
	return cmd.MediaID.String()
}

// entry writes an audit entry; no file name, no title and no word of the file (rule 10).
func (h ConvertWhiteboardFile) entry(ctx context.Context, actor appshared.ActorContext, action audit.Action, targetType string, targetID shared.ID, changes ...audit.Change) error {
	return h.Studio.Audit.Append(ctx, audit.Entry{
		TenantID: actor.TenantID, OccurredAt: h.Studio.Clock.Now(), Action: action,
		Outcome: audit.OutcomeSuccess, Severity: audit.SeverityInfo,
		ActorKind: actor.Kind, ActorID: actor.AccountID, ActorLabel: actor.AccountName,
		TargetType: targetType, TargetID: targetID,
		Context: audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes: audit.Changes(changes...),
	})
}

// Descriptor is the catalogue entry.
func (h ConvertWhiteboardFile) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: ConvertWhiteboardFileName, Permission: service.PermissionWriteItems,
		Summary: "Reads a file as whiteboard objects - an upload of the caller's own (media_id) or a text given inline " +
			"(content), its kind recognised from its content - and answers the objects, the pictures it carried " +
			"stored as the caller's uploads, and a report of what was approximated and left out. Puts nothing on a " +
			"board: CreateWhiteboard makes a board of the objects. With whiteboard_id the pictures are placed on that " +
			"board and its room is judged. Fetches nothing from elsewhere.",
		SideEffects: "Stores the pictures the file carried as the caller's uploads, places them on whiteboard_id, and " +
			"writes an audit entry; a dry run writes nothing.",
		TokenScope: boardsWrite,
		Input: []usecase.Field{
			{Name: "hub_id", Kind: usecase.KindID, Required: true, Description: "The hub the objects are for."},
			{Name: "media_id", Kind: usecase.KindID, Description: "An upload of the caller's own, confirmed. Exactly one of media_id and content."},
			{Name: "content", Kind: usecase.KindString, Description: "The file's text, UTF-8, at most 524288 bytes - a clipboard's. Exactly one of media_id and content."},
			{Name: "format", Kind: usecase.KindString, Enum: domain.Formats(), Description: "The kind of file; recognised from the content when not sent."},
			{Name: "values_as", Kind: usecase.KindString, Enum: domain.ValuesAsAll(), Description: "What values (CSV, TSV) become; TABLE when not sent."},
			{Name: "head_row", Kind: usecase.KindBool, Description: "Whether the values' first row is a head; true when not sent."},
			{Name: "whiteboard_id", Kind: usecase.KindID, Description: "The board of this hub the objects are for: its pictures are placed there and its room is judged."},
			{Name: "at", Kind: usecase.KindObject, Description: "Where the objects' top left lands, {x, y}; (0, 0) when not sent."},
			{Name: "dry_run", Kind: usecase.KindBool, Description: "Answer the objects and the report and store nothing."},
		},
		Audit: usecase.AuditDeclaration{Action: BoardConvertedAction, TargetType: boardTarget, Severity: audit.SeverityInfo, Required: true},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			cmd, err := convertCommandOf(in)
			if err != nil {
				return nil, err
			}
			result, err := h.Execute(ctx, actor, cmd)
			if err != nil {
				return nil, err
			}
			return ConversionOutput(result, cmd.DryRun), nil
		}),
	})
}

func convertCommandOf(in usecase.Input) (ConvertCommand, error) {
	hub, err := in.ID("hub_id")
	if err != nil {
		return ConvertCommand{}, err
	}
	object, err := in.ID("media_id")
	if err != nil {
		return ConvertCommand{}, err
	}
	board, err := in.ID("whiteboard_id")
	if err != nil {
		return ConvertCommand{}, err
	}
	cmd := ConvertCommand{
		HubID: hub, MediaID: object, WhiteboardID: board, Format: domain.Format(in.String("format")),
		ValuesAs: domain.ValuesAs(in.String("values_as")), HeadRow: true, DryRun: in.Bool("dry_run"),
	}
	// The text as sent: its leading tabs and spaces are values' and an outline's structure.
	if content, ok := in["content"].(string); ok {
		cmd.Content = &content
	}
	if head, ok := in["head_row"].(bool); ok {
		cmd.HeadRow = head
	}
	if raw, ok := in["at"].(map[string]any); ok {
		for _, member := range []struct {
			name string
			into *float64
		}{{"x", &cmd.AtX}, {"y", &cmd.AtY}} {
			value, ok := asNumber(raw[member.name])
			if !ok || math.Abs(value) > domain.MaxCoordinate || math.IsNaN(value) {
				return ConvertCommand{}, shared.ErrValidation.WithDetail("whiteboards.element_out_of_bounds").
					WithFields(shared.FieldError{Path: "/at/" + member.name, Code: "whiteboards.element_out_of_bounds"})
			}
			*member.into = value
		}
	}
	return cmd, nil
}

// ConversionOutput is a conversion as the contract carries it (schema WhiteboardConversion).
func ConversionOutput(result Conversion, dryRun bool) usecase.Output {
	scene := result.Scene
	elements := ElementsOutput(scene)
	if dryRun {
		for i, e := range scene.Elements {
			if e.Kind == domain.KindImage || e.Kind == domain.KindFile {
				if _, err := shared.ParseID(e.Media.String()); err != nil {
					elements[i]["media_id"] = nil
				}
			}
		}
	}
	files := make([]usecase.Output, 0, len(result.Files))
	for _, file := range result.Files {
		state := "READY"
		if file.Held {
			state = "PENDING_SCAN"
		}
		files = append(files, usecase.Output{
			"media_id": nilIfEmpty(file.MediaID.String()), "element_ids": nonNil(file.ElementIDs), "state": state, "placed": file.Placed,
		})
	}
	counts := []usecase.Output{}
	for _, count := range scene.CountsByKind() {
		counts = append(counts, usecase.Output{"kind": string(count.Kind), "count": count.Count})
	}
	width, height := 0.0, 0.0
	if left, top, right, bottom, ok := scene.Bounds(); ok {
		width, height = right-left, bottom-top
	}
	return usecase.Output{
		"format": string(result.Format), "title": nilIfEmpty(result.Title), "elements": elements, "files": files,
		"counts": counts, "width": width, "height": height,
		"report": usecase.Output{"approximated": rowsOutput(result.Report.Approximated()), "left_out": rowsOutput(result.Report.LeftOut())},
	}
}

func rowsOutput(rows []domain.ReportRow) []usecase.Output {
	out := make([]usecase.Output, len(rows))
	for i, row := range rows {
		line := usecase.Output{"code": string(row.Code), "count": row.Count}
		if len(row.Sources) > 0 {
			line["sources"] = row.Sources
		}
		if len(row.ElementIDs) > 0 {
			line["element_ids"] = row.ElementIDs
		}
		out[i] = line
	}
	return out
}

func nonNil(ids []string) []string {
	if ids == nil {
		return []string{}
	}
	return ids
}
