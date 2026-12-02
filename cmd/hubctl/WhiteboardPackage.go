// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"unicode"

	openapitypes "github.com/oapi-codegen/runtime/types"

	"github.com/Jersyfi/hubtask/presentation/openapi"
)

const whiteboardExportUsage = "whiteboard export <whiteboard-id> [--frame <id>] [--package [--out <file>]]"

// whiteboardExport answers the native document as the generated command does; with --package it
// writes the board as a package with its files (specification.md §2.9), which another workspace's
// `whiteboard import` makes into the same board.
func whiteboardExport(ctx context.Context, cli *CLI, args []string) error {
	if !slices.ContainsFunc(args, func(a string) bool { return a == "--package" || a == "-package" }) {
		for _, d := range generatedCommands {
			if d.Group == "whiteboard" && d.Verb == "export" {
				return d.run(ctx, cli, args)
			}
		}
	}
	board, rest, err := cli.takeID(args, whiteboardExportUsage)
	if err != nil {
		return err
	}
	flags := commandFlags(cli, "whiteboard", "export", whiteboardExportUsage)
	frame := flags.String("frame", "", "the identifier of one frame to export alone")
	flags.Bool("package", false, "write a .whiteboard.zip holding the board and its files")
	out := flags.String("out", "", "the file to write; the board's title and .whiteboard.zip when unset")
	if err := parseOnlyFlags(flags, rest, whiteboardExportUsage); err != nil {
		return err
	}
	client, err := cli.client()
	if err != nil {
		return err
	}
	request := openapi.WhiteboardExportRequest{}
	if *frame != "" {
		request.Frame = frame
	}
	var document map[string]json.RawMessage
	if err := client.Post(ctx, "/whiteboards/"+board.String()+":export", request, &document); err != nil {
		return err
	}
	var files []exportedFile
	if raw := document["files"]; raw != nil {
		if err := json.Unmarshal(raw, &files); err != nil {
			return err
		}
	}
	var capabilities struct {
		Limits map[string]any `json:"limits"`
	}
	if err := client.Get(ctx, "/meta/capabilities", nil, &capabilities); err != nil {
		return err
	}
	limits := packageLimitsOf(capabilities.Limits)
	listed := 0
	for _, raw := range document {
		listed += len(raw)
	}
	for _, file := range files {
		listed += int(file.ByteSize)
	}
	// Before any file is read, by the records' sizes: one entry for the board, one per file.
	if err := limits.judge(1+len(files), int64(listed), int64(listed)); err != nil {
		return err
	}

	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	written, packed := map[string]bool{}, make([]map[string]any, 0, len(files))
	unpacked := int64(0)
	for _, file := range files {
		data, err := fileOf(ctx, cli, client, file)
		if err != nil {
			// A file that cannot be read is left out of the list, so an import draws its place.
			printf(cli.Err, "left out: %s (%v)\n", file.MediaID, err)
			continue
		}
		sum := sha256.Sum256(data)
		hash := hex.EncodeToString(sum[:])
		path := "files/" + hash
		if !written[path] {
			entry, err := archive.CreateHeader(&zip.FileHeader{Name: path, Method: zip.Store})
			if err != nil {
				return err
			}
			if _, err := entry.Write(data); err != nil {
				return err
			}
			written[path] = true
			unpacked += int64(len(data))
		}
		packed = append(packed, map[string]any{
			"media_id": file.MediaID, "name": file.Name, "content_type": file.ContentType, "byte_size": file.ByteSize,
			"path": path, "sha256": hash,
		})
	}
	if document["files"], err = json.Marshal(packed); err != nil {
		return err
	}
	board64, err := json.Marshal(document)
	if err != nil {
		return err
	}
	entry, err := archive.CreateHeader(&zip.FileHeader{Name: "hubtask-board.json", Method: zip.Deflate})
	if err != nil {
		return err
	}
	if _, err := entry.Write(board64); err != nil {
		return err
	}
	if err := archive.Close(); err != nil {
		return err
	}
	if err := limits.judge(1+len(written), unpacked+int64(len(board64)), int64(buffer.Len())); err != nil {
		return err
	}
	name := *out
	if name == "" {
		var title string
		_ = json.Unmarshal(document["title"], &title)
		name = boardFileName(title) + ".whiteboard.zip"
	}
	if err := os.WriteFile(name, buffer.Bytes(), 0o600); err != nil {
		return err
	}
	printf(cli.Err, "written: %s (%d bytes, %d files)\n", name, buffer.Len(), len(packed))
	return nil
}

// exportedFile is a file the native export names.
type exportedFile struct {
	MediaID     openapitypes.UUID `json:"media_id"`
	Name        *string           `json:"name"`
	ContentType string            `json:"content_type"`
	ByteSize    int64             `json:"byte_size"`
}

// fileOf reads one file's bytes through its record's download address.
func fileOf(ctx context.Context, cli *CLI, client *Client, file exportedFile) ([]byte, error) {
	var record openapi.MediaObject
	if err := client.Get(ctx, mediaPath+"/"+file.MediaID.String(), nil, &record); err != nil {
		return nil, err
	}
	if record.Download == nil {
		return nil, errorString("the file has no download address")
	}
	target := record.Download.Url
	if strings.HasPrefix(target, "/") {
		target = cli.Profile.BaseURL + target
	}
	return client.FetchFile(ctx, target, record.Size)
}

// boardFileName is a file name of a board's title: its letters and digits, the rest a hyphen.
func boardFileName(title string) string {
	var out strings.Builder
	hyphen := false
	for _, r := range title {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			out.WriteRune(r)
			hyphen = false
		} else if !hyphen && out.Len() > 0 {
			out.WriteByte('-')
			hyphen = true
		}
	}
	name := strings.TrimRight(out.String(), "-")
	if len([]rune(name)) > 80 {
		name = string([]rune(name)[:80])
	}
	if name == "" {
		return "whiteboard"
	}
	return name
}

// packageLimits are the bounds a package is read back within, as the installation names them.
type packageLimits struct{ entries, bytes, upload int64 }

func packageLimitsOf(limits map[string]any) packageLimits {
	number := func(key string) int64 {
		if value, ok := limits[key].(float64); ok && value > 0 {
			return int64(value)
		}
		return 0
	}
	return packageLimits{entries: number("max_package_entries"), bytes: number("max_package_bytes"), upload: number("max_upload_bytes")}
}

// judge refuses a package the installation could not read back: past its entries, its bytes
// unpacked, or the upload it would arrive as.
func (l packageLimits) judge(entries int, unpacked, packed int64) error {
	switch {
	case l.entries > 0 && int64(entries) > l.entries:
		return errorString(fmt.Sprintf("the package would hold %d entries; a package is read back with at most %d. Export a frame (--frame) instead", entries, l.entries))
	case l.bytes > 0 && unpacked > l.bytes:
		return errorString(fmt.Sprintf("the package would hold %d bytes; a package is read back up to %d. Export a frame (--frame) instead", unpacked, l.bytes))
	case l.upload > 0 && packed > l.upload:
		return errorString(fmt.Sprintf("the package would be %d bytes; an upload is at most %d. Export a frame (--frame) instead", packed, l.upload))
	}
	return nil
}
