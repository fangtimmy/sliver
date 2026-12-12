# agenttools

One tool catalogue, two transports.

```
                 client/agenttools
        ┌──────────────────────────────────┐
        │ Definition{name, desc, schema}   │
        │ Executor.CallTool(ctx,name,json) │──┐
        │ Backend / Store / PackageStore   │  │
        └──────────────────────────────────┘  │
                    ▲                         │
        ┌───────────┴───────────┐             │
        │                       │             │
 server/rpc/aitools      client/mcp          │
 AgenticToolExecutor     MCP tools  ◄────────┘
 (server-side AI loop)   (sliver-client mcp)
```

## Why

Upstream had two independent tool surfaces: the server-side AI agent
(`server/rpc/aitools`, 45 tools) and the MCP server (`client/mcp`, 11 filesystem
tools). They drifted, and MCP users could not execute anything. This package is
the single source of truth: a tool is defined once and both surfaces expose it.

## Layout

| File | Contents |
| --- | --- |
| `tool.go` | `Definition`, `Executor`, `Definitions()`, `CallTool()` dispatch |
| `helpers.go` | target resolution, request building, beacon task waiting |
| `filesystem_tools.go` | `fs_*` (14) |
| `system_tools.go` | `exec_command`, `ps`, `netstat`, `ifconfig`, `env`, `info`, `screenshot`, … (10) |
| `bash.go` | `bash` — shell command with platform interpreter selection |
| `encoding_tools.go` | base32/base64/gzip/hex encode/decode (8) |
| `store_tools.go` | loot + credentials (8) over the `Store` interface |
| `package_tools.go` | AI alias/extension search + execution (4) |
| `packages.go`, `package_bof.go` | manifest parsing and BOF argument packing |

## Dependencies

`agenttools` imports only protobufs, `client/core`, `client/packages`,
`client/credentials` and stdlib. It must never import `server/...`: the same code
runs inside `sliver-client`.

Environment-specific behaviour is injected:

- `Backend` — the RPC surface (server method shape; the MCP adapter wraps the
  gRPC client).
- `Store` — loot/credentials. Server implementation uses the database, client
  implementation uses the multiplayer RPCs.
- `PackageStore` — alias/extension roots (`~/.sliver/ai`, `~/.sliver-client/ai`).
- `TargetSource` — default target when a call omits `session_id`/`beacon_id`
  (the AI conversation target on the server, empty for MCP).

## Adding a tool

1. Add the argument struct and handler (`func (e *Executor) callX`).
2. Add a `Definition` to the matching `*Definitions()` group.
3. Add the `case` to `CallTool`.
4. Both surfaces get it automatically; `client/mcp` has a test that asserts the
   MCP tool set equals `Definitions()`.
