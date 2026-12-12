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

## 1. Unified tool surface: MCP parity with the server-side AI agent

Upstream maintains two unrelated tool catalogues: `server/rpc/aitools` (45 tools
for the built-in AI agent) and `client/mcp` (11 filesystem-only tools). This fork
replaces both with one registry, `client/agenttools`, and two thin adapters:

```
                   client/agenttools (45 tools + bash)
                     │                                 │
        server/rpc/aitools                    client/mcp
        (agentic loop adapter)           (MCP stdio/HTTP adapter)
```

- **Single definition**: name, description, JSON Schema and dispatch live in one
  place; MCP serializes the same schema into `RawInputSchema`, so the two
  surfaces cannot drift (a test asserts the MCP tool set equals `Definitions()`).
- **No server imports**: `client/agenttools` runs inside `sliver-client`. Loot /
  credential tools use a `Store` interface (server: database, client: multiplayer
  RPCs); package tools use a `PackageStore` interface (`~/.sliver/ai` vs
  `~/.sliver-client/ai`); the AI conversation target becomes an optional
  `TargetSource`.
- **MCP went from 11 to 46 tools**: shell, process, network, screenshot, loot,
  credentials, encoding and AI package execution are all reachable from an MCP
  client now.
- **`bash`** is the new ergonomic execution tool: platform shell, `cwd`, timeout,
  output truncation, beacon task support. `exec_command` (path + argv) stays for
  precise control.

See `client/agenttools/README.md` for the architecture and how to add a tool.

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

## CI and releases

Two workflows are fork-specific; the rest come from upstream.

| Workflow | Trigger | What it does |
| --- | --- | --- |
| `ci.yml` | push to `master`, PRs, manual | `gofmt` on touched packages, `go vet`, `go test ./client/...` (includes the MCP surface test), server `builder` + AI tests, cross-builds the client for linux/darwin/windows |
| `release.yml` | tag `v*`, manual dispatch | publishes clients (8 platforms) and servers (6 platforms) as a GitHub Release with `SHA256SUMS` |

`autorelease.yml` is guarded with `github.repository_owner == 'BishopFox'` so
upstream's pipeline (which needs their signing key and release environment)
never runs in a fork.

### Publishing

```bash
# from a tag
git tag v1.7.0-fork.1 && git push fork v1.7.0-fork.1

# or without tagging
gh workflow run release.yml -f version=v1.7.0-fork.2
```

The published binaries are stamped with the version and commit
(`-X .../version.Version`), so `sliver-client version` reports the release
they came from.

The client release job needs no toolchains; the server job downloads the Go,
zig and garble assets first (`go run ./util/cmd/assets`), which is why it takes
longer than the client matrix.

### Self-update

`GithubReleasesURL` points at this fork's releases, so `sliver-client update`
never silently replaces the binary with an upstream build that lacks these
changes. The signature check still uses the built-in upstream minisign key, so
self-update fails until the fork signs its own artifacts:

1. `minisign -G` to create a key pair.
2. Add the base64 private key as the `MINISIGN_KEY` secret.
3. Add the public key as the `MINISIGN_PUBLIC_KEY` secret.

Without those secrets the release is unsigned and you upgrade by downloading
from the Releases page.
