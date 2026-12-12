# Personal Sliver Fork

This repository is a fork of [BishopFox/sliver](https://github.com/BishopFox/sliver)
with two targeted patches on top of upstream. Everything else tracks upstream
`master` and can be rebased normally.

## 1. MCP `bash` tool

Upstream's MCP server (`client/mcp`) only exposes filesystem tools. This fork
adds a single `bash` tool that executes a command on a session or beacon and
returns structured output.

- Unix: `/bin/sh -c '<command>'`
- Windows: `cmd.exe /c <command>`
- Arguments: `command` (required), `cwd`, `timeout_seconds` (default 300),
  `max_output_bytes` (default 128 KiB per stream)
- Beacons: queues the command as a task; `wait: true` blocks for the result
- Result: `stdout`, `stderr`, `exit_status`, `pid`, `os`, `shell`, truncation flags

Implementation: `client/mcp/shell.go`, registered in `client/mcp/server.go`.
Docs: `docs/sliver-docs/pages/docs/md/MCP.md`.

## 2. External builder reconnect

Upstream's external builder never re-registers after its event stream dies.
A long-idle builder therefore stays alive as a zombie: the process runs,
systemd reports `active`, but the teamserver sees no builder and builds
silently fall back to the teamserver.

This fork makes the builder self-healing (`server/builder/builder.go`,
`server/cli/builder.go`):

- **Reconnect loop** with jittered exponential backoff (1s → 30s), re-dialing
  the teamserver and re-registering `BuilderRegister` whenever the stream ends
  (NAT idle timeout, network change, teamserver restart, duplicate-name window).
- **Liveness probe**: a cheap unary `GetVersion` call every 60s on the same
  gRPC connection. It keeps the NAT mapping warm (real frames, so no gRPC
  keepalive enforcement issues) and converts a half-open connection into a
  reconnect within one probe interval.
- **Fast shutdown**: `Stop()` closes the connection to unblock `Recv()` and
  waits for the event loop, so SIGHUP reloads no longer leave zombie builds.
- **SIGHUP works for single-builder mode**: the builder now runs in a
  goroutine, so the signal loop in `server/cli/builder.go` is reachable.

Tests: `server/builder/builder_test.go`, `client/mcp/shell_test.go`,
`client/mcp/server_test.go`.

## Build

```bash
# client (includes the MCP server)
make macos-arm64   # or: go build -o /tmp/sliver-client ./client/

# server
make   # or: go build -tags 'server go_sqlite' -o /tmp/sliver-server ./server/
```

## External builder usage

```bash
sliver-server builder --config ~/.sliver-client/configs/operator.cfg -n my-builder
```

Leave the process running; it now survives idle network drops and teamserver
restarts without a watchdog.
