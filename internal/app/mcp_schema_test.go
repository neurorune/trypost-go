package app

import "testing"

// Claude's connector silently drops tools whose inputSchema is invalid.
// A nil properties map marshals as null, so every no-argument tool vanished
// from the connector while tools with arguments stayed.
func TestMCPToolSchemasHaveObjectProperties(t *testing.T) {
	s := &Server{}
	for _, tool := range s.mcpTools() {
		if tool.InputSchema["type"] != "object" {
			t.Errorf("%s: type = %v, want object", tool.Name, tool.InputSchema["type"])
		}
		if _, ok := tool.InputSchema["properties"].(map[string]any); !ok {
			t.Errorf("%s: properties = %T, want object", tool.Name, tool.InputSchema["properties"])
		}
	}
}
