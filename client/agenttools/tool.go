package agenttools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/bishopfox/sliver/protobuf/clientpb"
)

// Definition is the transport-agnostic description of a tool. The MCP server
// and the server-side agentic loop both consume exactly this, so a tool can
// never drift between the two surfaces.
type Definition struct {
	Name        string
	Description string
	// Parameters is a JSON Schema object ("type": "object", "properties", ...).
	Parameters map[string]any
	Hints      ToolHints
}

// ToolHints describes the side effects of a tool. Only used by callers that
// can express them (MCP tool annotations); advisory elsewhere.
type ToolHints struct {
	ReadOnly    bool
	Destructive bool
	Idempotent  bool
	OpenWorld   bool
}

// TargetSource supplies a default target when a tool call omits session_id and
// beacon_id. The server-backed adapter returns the active AI conversation
// target; the client-backed adapter returns nothing.
type TargetSource interface {
	Target() (sessionID, beaconID string)
}

// PackageStore resolves the on-disk roots that hold AI aliases and extensions.
// The server points at ~/.sliver/ai, the client at ~/.sliver-client/ai.
type PackageStore interface {
	AliasesDir() string
	ExtensionsDir() string
}

// Store is the loot/credential backend. The server implementation reads the
// server database directly; the client implementation goes through gRPC so a
// remote operator gets the same tools.
type Store interface {
	LootList(ctx context.Context) ([]*clientpb.Loot, error)
	LootContent(ctx context.Context, requestedID string, full bool) (*clientpb.Loot, error)
	LootAdd(ctx context.Context, loot *clientpb.Loot) (*clientpb.Loot, error)
	LootRm(ctx context.Context, requestedID string) error

	CredentialsList(ctx context.Context) ([]*clientpb.Credential, error)
	Credential(ctx context.Context, requestedID string) (*clientpb.Credential, error)
	CredentialAdd(ctx context.Context, credential *clientpb.Credential) (*clientpb.Credential, error)
	CredentialRm(ctx context.Context, requestedID string) error
}

// Executor owns one tool surface. It holds no global state and is safe to
// share: every call carries its own context and target.
type Executor struct {
	backend Backend
	targets TargetSource
	pkgs    PackageStore
	store   Store
}

// New builds a tool executor. targets, pkgs and store may be nil; the tools
// that need a missing dependency return an explicit error instead of panicking.
func New(backend Backend, targets TargetSource, pkgs PackageStore, store Store) *Executor {
	return &Executor{
		backend: backend,
		targets: targets,
		pkgs:    pkgs,
		store:   store,
	}
}

// Backend exposes the RPC surface so adapters can share the same client.
func (e *Executor) Backend() Backend {
	if e == nil {
		return nil
	}
	return e.backend
}

// Definitions returns the complete tool catalogue in a stable order.
func (e *Executor) Definitions() []Definition {
	definitions := []Definition{
		{
			Name:        "list_sessions_and_beacons",
			Description: "List active sessions and beacons so the model can discover valid target IDs before invoking target tools.",
			Parameters: map[string]any{
				"type":                 "object",
				"properties":           map[string]any{},
				"additionalProperties": false,
			},
			Hints: ToolHints{ReadOnly: true, Idempotent: true},
		},
	}
	definitions = append(definitions, e.filesystemDefinitions()...)
	definitions = append(definitions, e.systemDefinitions()...)
	definitions = append(definitions, e.bashDefinitions()...)
	definitions = append(definitions, e.encodingDefinitions()...)
	definitions = append(definitions, e.storeDefinitions()...)
	definitions = append(definitions, e.packageDefinitions()...)
	return definitions
}

// CallTool dispatches a tool call. arguments is the raw JSON object supplied by
// the model (an empty string is treated as "{}"). The result is a JSON document.
func (e *Executor) CallTool(ctx context.Context, name string, arguments string) (string, error) {
	if e == nil {
		return "", fmt.Errorf("tool executor is unavailable")
	}

	switch strings.TrimSpace(name) {
	case "list_sessions_and_beacons":
		return e.callListSessionsAndBeacons(ctx)
	case "fs_ls":
		var args lsToolArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callLS(ctx, args)
	case "fs_cat":
		var args catToolArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callCat(ctx, args)
	case "fs_pwd":
		var args targetArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callPWD(ctx, args)
	case "fs_mv":
		var args moveToolArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callMV(ctx, args)
	case "fs_cp":
		var args copyToolArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callCP(ctx, args)
	case "fs_rm":
		var args removeToolArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callRM(ctx, args)
	case "fs_mkdir":
		var args mkdirToolArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callMkdir(ctx, args)
	case "fs_cd":
		var args cdToolArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callCD(ctx, args)
	case "fs_head":
		var args headTailToolArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callHead(ctx, args)
	case "fs_tail":
		var args headTailToolArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callTail(ctx, args)
	case "fs_chmod":
		var args chmodToolArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callChmod(ctx, args)
	case "fs_chown":
		var args chownToolArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callChown(ctx, args)
	case "fs_chtimes":
		var args chtimesToolArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callChtimes(ctx, args)
	case "fs_mount":
		var args targetArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callMount(ctx, args)
	case "bash":
		var args bashToolArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callBash(ctx, args)
	case "exec_command":
		var args execToolArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callExec(ctx, args)
	case "ifconfig":
		var args targetArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callIfconfig(ctx, args)
	case "netstat":
		var args netstatToolArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callNetstat(ctx, args)
	case "ps":
		var args psToolArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callPS(ctx, args)
	case "env":
		var args envToolArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callEnv(ctx, args)
	case "getpid":
		var args targetArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callGetPID(ctx, args)
	case "getuid":
		var args targetArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callGetUID(ctx, args)
	case "info":
		var args targetArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callInfo(ctx, args)
	case "ping":
		var args pingToolArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callPing(ctx, args)
	case "screenshot":
		var args screenshotToolArgs
		if err := decodeToolArgs(arguments, &args); err != nil {
			return "", err
		}
		return e.callScreenshot(ctx, args)
	default:
		if result, handled, err := e.callEncodingTool(ctx, name, arguments); handled {
			return result, err
		}
		if result, handled, err := e.callStoreTool(ctx, name, arguments); handled {
			return result, err
		}
		if result, handled, err := e.callPackageTool(ctx, name, arguments); handled {
			return result, err
		}
		return "", fmt.Errorf("unsupported tool %q", name)
	}
}

// marshalToolResult is the single result encoder for every tool.
func marshalToolResult(value any) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
