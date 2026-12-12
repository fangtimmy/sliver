package mcp

import (
	"io"
	"log"
	"testing"
)

// TestToolSurface asserts that every shared tool definition is exposed over MCP
// with a schema, and that names are unique.
func TestToolSurface(t *testing.T) {
	srv := newServer(DefaultConfig(), nil, log.New(io.Discard, "", 0))
	tools := srv.server.ListTools()

	definitions := srv.tools.Definitions()
	if len(tools) != len(definitions) {
		t.Fatalf("tool count mismatch: mcp=%d registry=%d", len(tools), len(definitions))
	}

	seen := map[string]bool{}
	for _, definition := range definitions {
		if seen[definition.Name] {
			t.Errorf("duplicate tool name %s", definition.Name)
		}
		seen[definition.Name] = true

		tool, ok := tools[definition.Name]
		if !ok {
			t.Errorf("missing tool %s", definition.Name)
			continue
		}
		if len(tool.Tool.RawInputSchema) == 0 {
			t.Errorf("tool %s has no input schema", definition.Name)
		}
	}

	for _, name := range []string{"list_sessions_and_beacons", "bash", "exec_command", "fs_ls", "ps", "netstat", "screenshot", "credentials_list", "loot_list", "execute_alias"} {
		if !seen[name] {
			t.Errorf("expected tool %s to be registered", name)
		}
	}
	if len(definitions) < 46 {
		t.Errorf("unexpectedly small tool surface: %d", len(definitions))
	}
}
