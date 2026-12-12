package mcp

import (
	"io"
	"log"
	"testing"
)

// TestToolSurface guards the exposed MCP tool set, including the bash tool.
func TestToolSurface(t *testing.T) {
	srv := newServer(DefaultConfig(), nil, log.New(io.Discard, "", 0))
	tools := srv.server.ListTools()

	required := []string{
		listSessionsAndBeaconsToolName,
		lsToolName,
		cdToolName,
		catToolName,
		pwdToolName,
		rmToolName,
		mvToolName,
		cpToolName,
		mkdirToolName,
		chmodToolName,
		chownToolName,
		bashToolName,
	}
	for _, name := range required {
		if _, ok := tools[name]; !ok {
			t.Errorf("missing tool %s", name)
		}
	}

	if got, want := len(tools), len(required); got != want {
		t.Errorf("unexpected tool count: got %d want %d", got, want)
	}
}
