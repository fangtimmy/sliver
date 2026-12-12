package mcp

import (
	"context"
	"encoding/json"
	"log"

	"github.com/bishopfox/sliver/client/agenttools"
	"github.com/bishopfox/sliver/protobuf/rpcpb"
	mcpapi "github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"
)

// SliverMCPServer wraps the MCP server with the shared Sliver tool registry.
type SliverMCPServer struct {
	Rpc    rpcpb.SliverRPCClient
	server *mcpserver.MCPServer
	tools  *agenttools.Executor
	logger *log.Logger
}

func newServer(cfg Config, rpc rpcpb.SliverRPCClient, logger *log.Logger) *SliverMCPServer {
	base := mcpserver.NewMCPServer(
		cfg.ServerName,
		cfg.ServerVersion,
		mcpserver.WithToolCapabilities(false),
	)

	tools := agenttools.New(rpcBackend{rpc: rpc}, nil, clientPackages{}, clientStore{rpc: rpc})
	srv := &SliverMCPServer{
		Rpc:    rpc,
		server: base,
		tools:  tools,
		logger: logger,
	}

	for _, definition := range tools.Definitions() {
		base.AddTool(srv.toMCPTool(definition), srv.toolHandler(definition.Name))
	}
	return srv
}

// toMCPTool converts a shared tool definition into an MCP tool. The JSON Schema
// is passed through verbatim, so both surfaces always advertise the same input.
func (s *SliverMCPServer) toMCPTool(definition agenttools.Definition) mcpapi.Tool {
	schema, err := json.Marshal(definition.Parameters)
	if err != nil {
		schema = []byte(`{"type":"object","properties":{},"additionalProperties":false}`)
	}
	return mcpapi.Tool{
		Name:           definition.Name,
		Description:    definition.Description,
		RawInputSchema: schema,
		Annotations: mcpapi.ToolAnnotation{
			Title:           definition.Name,
			ReadOnlyHint:    &definition.Hints.ReadOnly,
			DestructiveHint: &definition.Hints.Destructive,
			IdempotentHint:  &definition.Hints.Idempotent,
			OpenWorldHint:   &definition.Hints.OpenWorld,
		},
	}
}

func (s *SliverMCPServer) toolHandler(name string) mcpserver.ToolHandlerFunc {
	return func(ctx context.Context, request mcpapi.CallToolRequest) (*mcpapi.CallToolResult, error) {
		arguments, err := json.Marshal(request.GetArguments())
		if err != nil {
			return mcpapi.NewToolResultError("invalid arguments: " + err.Error()), nil
		}
		s.logf("mcp tool=%s args_bytes=%d", name, len(arguments))

		result, err := s.tools.CallTool(ctx, name, string(arguments))
		if err != nil {
			s.logf("mcp tool=%s error=%v", name, err)
			return mcpapi.NewToolResultErrorFromErr("tool "+name+" failed", err), nil
		}
		return mcpapi.NewToolResultStructuredOnly(json.RawMessage(result)), nil
	}
}
