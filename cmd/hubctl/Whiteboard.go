// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	openapitypes "github.com/oapi-codegen/runtime/types"

	"github.com/Jersyfi/hubtask/presentation/openapi"
)

// whiteboardGroup holds the board's hand-written commands; the generated ones join it.
func whiteboardGroup() group {
	return group{
		name:    "whiteboard",
		summary: "a hub's whiteboards: make, draw on, trash and export them",
		commands: []command{
			{
				name:    "import",
				usage:   "<file> --hub <id> [--title <title>] [--format <kind>] [--values-as TABLE|NOTE_PER_ROW|NOTE_PER_CELL] [--no-head-row]",
				summary: "make a board of a file: upload it, convert it, make the board, print the report",
				run:     whiteboardImport,
			},
			{
				name:    "export",
				usage:   "<whiteboard-id> [--frame <id>] [--package [--out <file>]]",
				summary: "export a whiteboard: its native document, or with --package a .whiteboard.zip holding its files",
				run:     whiteboardExport,
			},
		},
	}
}

// conversion is the conversion's answer with its objects kept as they came, so the board is made
// of exactly what the server answered.
type conversion struct {
	Format   string          `json:"format"`
	Title    *string         `json:"title"`
	Elements json.RawMessage `json:"elements"`
	Counts   []struct {
		Kind  string
		Count int
	} `json:"counts"`
	Report openapi.WhiteboardConversionReport `json:"report"`
}

// whiteboardImport walks the import as one command (UC-CNV-11): the upload, staged as an import;
// the conversion; the board made of its objects, whose pictures the server placed as the
// caller's own; and the report of what was approximated and left out.
func whiteboardImport(ctx context.Context, cli *CLI, args []string) error {
	const usage = "whiteboard import <file> --hub <id> [--title <title>] [--format <kind>] [--values-as <as>] [--no-head-row]"
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return usagef("the file comes first: hubctl %s", usage)
	}
	path := args[0]
	flags := commandFlags(cli, "whiteboard", "import", "<file> --hub <id> [--title <title>] [--format <kind>] [--values-as <as>] [--no-head-row]")
	hub := flags.String("hub", "", "the hub the board is made in")
	title := flags.String("title", "", "the board's title; the file's own title, else its name, when unset")
	format := flags.String("format", "", "the kind of file; recognised from its content when unset")
	valuesAs := flags.String("values-as", "", "what values become: TABLE, NOTE_PER_ROW or NOTE_PER_CELL")
	noHead := flags.Bool("no-head-row", false, "the values' first row is a row like the others")
	if err := parseCommand(flags, args[1:]); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return usagef("unexpected argument %q: hubctl %s", flags.Arg(0), usage)
	}
	if *hub == "" {
		return usagef("say where the board is made: --hub <id>")
	}
	hubID, err := cli.parseID("--hub", *hub)
	if err != nil {
		return err
	}
	request := openapi.WhiteboardConvertRequest{}
	if *format != "" {
		kind := openapi.WhiteboardConvertFormat(strings.ToUpper(*format))
		if !kind.Valid() {
			return usagef("%q is not a kind of file a board reads", *format)
		}
		request.Format = &kind
	}
	if *valuesAs != "" {
		as := openapi.WhiteboardConvertRequestValuesAs(strings.ToUpper(*valuesAs))
		if !as.Valid() {
			return usagef("--values-as takes TABLE, NOTE_PER_ROW or NOTE_PER_CELL, got %q", *valuesAs)
		}
		request.ValuesAs = &as
	}
	if *noHead {
		head := false
		request.HeadRow = &head
	}

	data, err := os.ReadFile(path) //nolint:gosec // G304: the file the user named; reading it is the point.
	if err != nil {
		return err
	}
	client, err := cli.client()
	if err != nil {
		return err
	}
	fileName := filepath.Base(path)
	mediaID, err := uploadAsImport(ctx, cli, client, data, fileName)
	if err != nil {
		return err
	}
	request.MediaId = &mediaID
	var converted conversion
	if err := client.Post(ctx, "/hubs/"+hubID.String()+"/whiteboards:convert", request, &converted); err != nil {
		return err
	}
	name := *title
	if name == "" && converted.Title != nil {
		name = *converted.Title
	}
	if name == "" {
		name = strings.TrimSuffix(fileName, filepath.Ext(fileName))
	}
	var board openapi.WhiteboardRead
	if err := client.Post(ctx, "/hubs/"+hubID.String()+"/whiteboards", map[string]any{
		"title": name, "elements": converted.Elements, "scene_version": 2,
	}, &board); err != nil {
		return err
	}
	return cli.Emit(map[string]any{"whiteboard": board, "format": converted.Format, "counts": converted.Counts, "report": converted.Report},
		importedTable(board, converted))
}

// importedTable says what was made and the report, a line per row.
func importedTable(board openapi.WhiteboardRead, converted conversion) Table {
	rows := [][]string{{"board", board.Id.String(), board.Title}, {"format", converted.Format, ""}}
	for _, count := range converted.Counts {
		rows = append(rows, []string{"made", strconv.Itoa(count.Count), count.Kind})
	}
	for _, list := range []struct {
		name string
		rows []openapi.WhiteboardReportRow
	}{{"approximated", converted.Report.Approximated}, {"left out", converted.Report.LeftOut}} {
		for _, row := range list.rows {
			rows = append(rows, []string{list.name, strconv.Itoa(row.Count), string(row.Code)})
		}
	}
	return Table{Columns: []string{"what", "count", "of"}, Rows: rows}
}

// uploadAsImport stages a file as an import, puts its bytes and confirms it.
func uploadAsImport(ctx context.Context, cli *CLI, client *Client, data []byte, fileName string) (openapitypes.UUID, error) {
	var staged openapi.MediaObject
	if err := client.Post(ctx, mediaPath, openapi.MediaUploadRequest{
		Size: int64(len(data)), Usage: openapi.MediaUploadRequestUsageIMPORT, FileName: &fileName,
	}, &staged); err != nil {
		return openapitypes.UUID{}, err
	}
	if staged.Upload == nil {
		return openapitypes.UUID{}, errorString("the installation staged the upload but named no target to put the bytes")
	}
	target := staged.Upload.Url
	if strings.HasPrefix(target, "/") {
		target = cli.Profile.BaseURL + target
	}
	if err := client.Upload(ctx, string(staged.Upload.Method), target, data); err != nil {
		return openapitypes.UUID{}, err
	}
	if err := client.Post(ctx, mediaPath+"/"+staged.Id.String()+":confirm", nil, nil); err != nil {
		return openapitypes.UUID{}, err
	}
	return staged.Id, nil
}
