// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// TestJsonCanvasIsRead holds one row per row of specification.md §6.4.6, read from a canvas written
// for the test from the format's published description.
func TestJsonCanvasIsRead(t *testing.T) {
	converted := convert(t, source(fixture(t, "project.canvas")))
	if converted.Format != domain.FormatJSONCanvas {
		t.Fatalf("read as %s", converted.Format)
	}
	at := byID(converted.Scene)
	if len(converted.Scene.Elements) != 6 || converted.Scene.Elements[0].ID != "g1" {
		t.Fatalf("%d objects: %+v", len(converted.Scene.Elements), converted.Scene.Elements)
	}
	for _, tc := range []struct {
		row  string
		got  domain.Element
		want domain.Element
	}{
		{"text, a preset colour", at["n1"], domain.Element{
			ID: "n1", Kind: domain.KindSticky, Width: 250, Height: 120, Text: "# Plan\n**Bold** words", Colour: shared.LabelTokenRed}},
		{"text, a hex colour", at["n2"], domain.Element{
			ID: "n2", Kind: domain.KindSticky, X: 400, Width: 250, Height: 60, Text: "Next", Colour: colourOf("#8a2be2", true).token}},
		{"link", at["l1"], domain.Element{ID: "l1", Kind: domain.KindLink, Y: 300, Width: 400, Height: 300, URL: "https://example.invalid/page"}},
		{"group", at["g1"], domain.Element{
			ID: "g1", Kind: domain.KindFrame, X: -50, Y: -50, Width: 800, Height: 300, Text: "Ideas", Colour: shared.LabelTokenTeal}},
		{"edge between nodes, its sides, ends, label and colour", at["e1"], domain.Element{
			ID: "e1", Kind: domain.KindConnector, X: 125, Y: 60, Width: 400, Height: -30, From: "n1", To: "n2",
			FromSide: domain.SideRight, ToSide: domain.SideLeft, Start: domain.HeadNone, End: domain.HeadArrow, Text: "then",
			Colour: shared.LabelTokenGreen}},
		{"edge to a file of the vault, free there", at["e2"], domain.Element{
			ID: "e2", Kind: domain.KindConnector, X: 525, Y: 30, Width: 375, Height: 70, From: "n2", FromSide: domain.SideBottom,
			Start: domain.HeadArrow, End: domain.HeadNone}},
	} {
		t.Run(tc.row, func(t *testing.T) {
			if !tc.got.Equal(tc.want) {
				t.Fatalf("got\n%+v\nwant\n%+v", tc.got, tc.want)
			}
		})
	}
	want := map[domain.ReportCode]int{
		domain.ReportColourNearest: 1, domain.ReportEmbedLeftOut: 1, domain.ReportRemotePictureLeftOut: 1,
		domain.ReportVaultFileLeftOut: 1, domain.ReportUnknownElementLeftOut: 1,
	}
	if got := rows(converted.Report); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("report\n%v\nwant\n%v", got, want)
	}
}

func TestJsonCanvasPastTheBoardsBoundIsRefused(t *testing.T) {
	var content strings.Builder
	content.WriteString(`{"nodes":[`)
	for i := range domain.MaxElements {
		fmt.Fprintf(&content, `{"id":"n%d","type":"text","text":"x"},{"id":"f%d","type":"file"},`, i, i)
	}
	content.WriteString(`{"id":"last","type":"text"}],"edges":[]}`)
	if got := refusal(t, source([]byte(content.String()))); got.DetailCode != "whiteboards.convert_too_many_elements" || got.Params["found"] != fmt.Sprint(domain.MaxElements+1) {
		t.Fatalf("got %v", got)
	}
}

// A node that makes nothing is counted at once and never takes the room of one that makes an
// object; an edge to it is still free at its middle, wherever the node stands in the file.
func TestJsonCanvasLeavesNothingOutUnreported(t *testing.T) {
	for _, tc := range []struct {
		name, node string
		code       domain.ReportCode
	}{
		{"files of the vault", `{"type":"file","file":"a.png"}`, domain.ReportVaultFileLeftOut},
		{"unknown nodes", `{"type":"x"}`, domain.ReportUnknownElementLeftOut},
	} {
		t.Run(tc.name, func(t *testing.T) {
			content := `{"edges":[{"id":"e","fromNode":"t","toNode":"far"}],"nodes":[` + strings.Repeat(tc.node+",", 3*domain.MaxElements) +
				`{"id":"far","type":"file","x":100,"y":100,"width":20,"height":40},{"id":"t","type":"text","text":"kept"}]}`
			converted := convert(t, source([]byte(content)))
			at := byID(converted.Scene)
			if at["t"].Kind != domain.KindSticky || at["t"].Text != "kept" {
				t.Fatalf("the text node is lost: %+v", converted.Scene.Elements)
			}
			if e := at["e"]; e.To != "" || e.X+e.Width != 110 || e.Y+e.Height != 120 {
				t.Fatalf("the edge's free end %+v", e)
			}
			left := 3*domain.MaxElements + 1
			if tc.code == domain.ReportUnknownElementLeftOut {
				left = 3 * domain.MaxElements
			}
			if converted.Report.Count(tc.code) != left {
				t.Fatalf("report %v", rows(converted.Report))
			}
		})
	}
}
