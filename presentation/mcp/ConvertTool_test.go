// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package mcp

import (
	"testing"

	"github.com/Jersyfi/hubtask/core/application/service/whiteboard"
	"github.com/Jersyfi/hubtask/core/application/usecase"
)

// UC-CNV-11 check 9, MCP: an agent converts a file it holds as text - it cannot upload bytes - by a
// tool that writes, taking the text, the kind and what values become.
func TestAnAgentConvertsAFileAsText(t *testing.T) {
	tools := ToolsOf([]usecase.Descriptor{whiteboard.ConvertWhiteboardFile{}.Descriptor()})
	if len(tools) != 1 {
		t.Fatalf("%d tools", len(tools))
	}
	tool := tools[0]
	if tool.Name != "convert_whiteboard_file" || tool.Annotations.ReadOnlyHint {
		t.Fatalf("tool %q, %+v", tool.Name, tool.Annotations)
	}
	properties, _ := tool.InputSchema["properties"].(map[string]any)
	for _, field := range []string{"hub_id", "content", "media_id", "format", "values_as", "head_row", "whiteboard_id", "at", "dry_run"} {
		if _, ok := properties[field]; !ok {
			t.Errorf("the tool does not take %s: %v", field, properties)
		}
	}
}
