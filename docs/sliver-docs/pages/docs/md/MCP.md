__IMPORTANT:__ MCP (Model Context Protocol) support is _experimental_ and NOT ALL FUNCTIONALITY IS SUPPORTED YET. Pull requests and testing feedback are welcome!

There are two main ways to connect an AI model to sliver using MCP: locally over stdio, or over a network using HTTP/SSE transports. The `sliver-client` supports both stdio and http/sse, but the `sliver-server` binary only supports HTTP/SSE. We recommend using the `sliver-client` and [Multiplayer Mode](/docs?name=Multi-player+Mode) to connect to a remote server with the stdio transport.


## MCP Over STDIO

Example configurations for various AIs, you'll need to configure [Multiplayer Mode](/docs?name=Multi-player+Mode) first:

### OpenAI Codex

```
[mcp_servers.sliver]
args = ["mcp", "--config", "/path/to/multiplayer.cfg"]
command = "/path/to/sliver-client"
```

### Anthropic Claude Code

```
claude mcp add sliver -- /path/to/sliver-client mcp --config /path/to/multiplayer.cfg
```

## MCP Over HTTP/SSE

The MCP HTTP/SSE server can be started from either the `sliver-client` or `sliver-server`, however _where you run the command is where the server will start_ i.e., starting the HTTP/SSE MCP using `sliver-client` will turn that `sliver-client` binary into the MCP server (connected to whatever Sliver server you're currently connected to). Running the command from the `sliver-server` console will start a HTTP/SSE MCP server locally bound on the server.

```
.------..------..------..------..------..------.
|S.--. ||L.--. ||I.--. ||V.--. ||E.--. ||R.--. |
| :/\: || :/\: || (\/) || :(): || (\/) || :(): |
| :\/: || (__) || :\/: || ()() || :\/: || ()() |
| '--'S|| '--'L|| '--'I|| '--'V|| '--'E|| '--'R|
`------'`------'`------'`------'`------'`------'

All hackers gain skulk
[*] Server v1.6.4 - 4d0d46afd6e1cbcaafde92687144cb28694a68ce
[*] Welcome to the sliver shell, please type 'help' for options
sliver > mcp

Status: stopped
Transport: sse
Listen: 127.0.0.1:8080
Endpoint: http://127.0.0.1:8080/sse

sliver > mcp start --transport http

[*] Starting MCP server (http) on 127.0.0.1:8080
[*] Endpoint: http://127.0.0.1:8080/mcp
[*] Auth Header: Authorization
[*] Auth Token: 6f90c3b3c6058fa59f570e281f3f8d39
```

You can use `mcp stop` to stop the server, see `mcp start --help` for additional options when starting the MCP server.

On first HTTP/SSE use, Sliver generates a random 128-bit token and saves it to `~/.sliver-client/mcp.yaml`. Every MCP HTTP/SSE request must include that token exactly in the `Authorization` header. If `mcp.yaml` already exists, the listener will only start when the token is at least 8 characters long.

## Tools

Every MCP tool comes from the same registry as the server-side AI agent
(`client/agenttools`), so the two surfaces cannot drift. Tools take either
`session_id` or `beacon_id`; the server-side AI loop may omit both and fall back
to the conversation target.

| Group | Tools |
| --- | --- |
| Discovery | `list_sessions_and_beacons` |
| Shell / execution | `bash`, `exec_command` |
| Filesystem | `fs_ls`, `fs_cat`, `fs_pwd`, `fs_cd`, `fs_head`, `fs_tail`, `fs_mv`, `fs_cp`, `fs_rm`, `fs_mkdir`, `fs_chmod`, `fs_chown`, `fs_chtimes`, `fs_mount` |
| System / recon | `ps`, `netstat`, `ifconfig`, `env`, `info`, `getpid`, `getuid`, `ping`, `screenshot` |
| Encoding | `base32_encode`, `base32_decode`, `base64_encode`, `base64_decode`, `gzip_encode`, `gzip_decode`, `hex_encode`, `hex_decode` |
| Loot | `loot_list`, `loot_read`, `loot_add`, `loot_delete` |
| Credentials | `credentials_list`, `credentials_read`, `credentials_add`, `credentials_delete` |
| AI packages | `search_aliases`, `search_extensions`, `execute_alias`, `execute_extension` |

Notes:

- `bash` runs a command line through the platform shell (`/bin/sh -c` on Unix,
  `cmd.exe /c` on Windows) and returns `stdout`, `stderr` and `exit_status`.
  Optional `cwd`, `timeout_seconds` (default 300) and `max_output_bytes`
  (default 128 KiB per stream).
- `exec_command` starts a specific program with an argument vector and extra
  options (env, background, Windows token/PPID).
- Loot and credential tools are backed by the server's stores. The client
  implementation goes through the multiplayer RPCs, so a remote operator sees
  and edits the same data as the teamserver console.
- AI alias/extension tools read the local `ai/aliases` and `ai/extensions`
  directories (`~/.sliver/ai` on the server, `~/.sliver-client/ai` on a client).
- Beacon targets queue commands as tasks; tools wait for the task result before
  returning.

> Execution tools run with the implant's privileges and are logged to the MCP
> log, but there is no approval prompt: only expose the MCP listener to clients
> you trust.
