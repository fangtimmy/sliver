package aitools

import (
	"context"

	"github.com/bishopfox/sliver/client/agenttools"
	"github.com/bishopfox/sliver/protobuf/clientpb"
	serverai "github.com/bishopfox/sliver/server/ai"
)

// NewExecutor returns the tool executor used by the server-side agentic loop.
// The tool implementations live in client/agenttools and are shared with the
// MCP server; this adapter only supplies the server-bound dependencies.
func NewExecutor(backend agenttools.Backend, conversation *clientpb.AIConversation) serverai.AgenticToolExecutor {
	return &executor{
		tools: agenttools.New(backend, conversationTargets{conversation: conversation}, serverPackages{}, serverStore{}),
	}
}

type executor struct {
	tools *agenttools.Executor
}

func (e *executor) ToolDefinitions() []serverai.AgenticToolDefinition {
	definitions := e.tools.Definitions()
	result := make([]serverai.AgenticToolDefinition, 0, len(definitions))
	for _, definition := range definitions {
		result = append(result, serverai.AgenticToolDefinition{
			Name:        definition.Name,
			Description: definition.Description,
			Parameters:  definition.Parameters,
		})
	}
	return result
}

func (e *executor) CallTool(ctx context.Context, name string, arguments string) (string, error) {
	return e.tools.CallTool(ctx, name, arguments)
}

// conversationTargets lets a model omit session_id/beacon_id and fall back to
// the target selected in the AI conversation.
type conversationTargets struct {
	conversation *clientpb.AIConversation
}

func (t conversationTargets) Target() (string, string) {
	if t.conversation == nil {
		return "", ""
	}
	return t.conversation.GetTargetSessionID(), t.conversation.GetTargetBeaconID()
}

// serverPackages points the package tools at the server-side AI store.
type serverPackages struct{}

func (serverPackages) AliasesDir() string    { return serverAIAliasesDir() }
func (serverPackages) ExtensionsDir() string { return serverAIExtensionsDir() }
