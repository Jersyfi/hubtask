// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package mcp

import (
	"testing"

	"github.com/Jersyfi/hubtask/core/application/service/whiteboard"
	"github.com/Jersyfi/hubtask/core/application/usecase"
)

// UC-CNV-01 check 32, MCP: an agent sets a board's background by the tool that renames it; the
// value is a string without an enumeration, so the domain's whiteboards.background_invalid is
// what refuses another.
func TestAnAgentSetsABoardsBackground(t *testing.T) {
	tools := ToolsOf([]usecase.Descriptor{whiteboard.UpdateWhiteboard{}.Descriptor()})
	if len(tools) != 1 || tools[0].Name != "update_whiteboard" {
		t.Fatalf("tools %+v", tools)
	}
	properties, _ := tools[0].InputSchema["properties"].(map[string]any)
	background, ok := properties["background"].(map[string]any)
	if !ok {
		t.Fatalf("the tool does not take background: %v", properties)
	}
	if background["type"] != "string" || background["enum"] != nil {
		t.Fatalf("background is %v, want a string without an enumeration", background)
	}
}

// UC-CNV-01 check 36, MCP: the same tool takes the board's colour as a string without an
// enumeration, so the domain's whiteboards.background_color_invalid is what refuses another. That
// AMBER reaches the change and the output answers it is the handler's, held by
// TestUpdateWhiteboardSetsTheBackgroundColor, which calls the handler this tool calls.
func TestAnAgentSetsABoardsBackgroundColor(t *testing.T) {
	tools := ToolsOf([]usecase.Descriptor{whiteboard.UpdateWhiteboard{}.Descriptor()})
	properties, _ := tools[0].InputSchema["properties"].(map[string]any)
	colour, ok := properties["background_color"].(map[string]any)
	if !ok {
		t.Fatalf("the tool does not take background_color: %v", properties)
	}
	if colour["type"] != "string" || colour["enum"] != nil {
		t.Fatalf("background_color is %v, want a string without an enumeration", colour)
	}
}
