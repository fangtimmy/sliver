package mcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
	mcpapi "github.com/mark3labs/mcp-go/mcp"
)

const (
	bashToolName = "bash"

	bashDefaultTimeoutSeconds = int64(300)
	bashDefaultMaxOutputBytes = 131072
)

type bashArgs struct {
	SessionID      string `json:"session_id,omitempty"`
	BeaconID       string `json:"beacon_id,omitempty"`
	Command        string `json:"command"`
	Cwd            string `json:"cwd,omitempty"`
	TimeoutSeconds int64  `json:"timeout_seconds,omitempty"`
	MaxOutputBytes int64  `json:"max_output_bytes,omitempty"`
	Wait           bool   `json:"wait,omitempty"`
}

type bashResult struct {
	SessionID     string `json:"session_id,omitempty"`
	BeaconID      string `json:"beacon_id,omitempty"`
	OS            string `json:"os"`
	Shell         string `json:"shell"`
	Command       string `json:"command"`
	Cwd           string `json:"cwd,omitempty"`
	ExitStatus    uint32 `json:"exit_status"`
	PID           uint32 `json:"pid"`
	Stdout        string `json:"stdout"`
	Stderr        string `json:"stderr"`
	StdoutLen     int    `json:"stdout_len"`
	StderrLen     int    `json:"stderr_len"`
	Truncated     bool   `json:"truncated"`
	MaxOutputByte int64  `json:"max_output_bytes"`
}

func (s *SliverMCPServer) bashHandler(ctx context.Context, request mcpapi.CallToolRequest) (*mcpapi.CallToolResult, error) {
	var args bashArgs
	if err := request.BindArguments(&args); err != nil {
		return mcpapi.NewToolResultError(fmt.Sprintf("invalid arguments: %v", err)), nil
	}

	if strings.TrimSpace(args.Command) == "" {
		return mcpapi.NewToolResultError("command is required"), nil
	}

	return s.handleBash(ctx, args)
}

// handleBash executes a command on the target through the platform shell and
// returns stdout/stderr/exit status. Unlike the fs_* tools this is a
// read/write tool: it can run any command the implant has privileges for.
func (s *SliverMCPServer) handleBash(ctx context.Context, args bashArgs) (*mcpapi.CallToolResult, error) {
	if s.Rpc == nil {
		return mcpapi.NewToolResultError("rpc client not configured"), nil
	}

	s.logToolCall(bashToolName, args.SessionID, args.BeaconID, fmt.Sprintf("command=%q", args.Command))

	timeoutSeconds := args.TimeoutSeconds
	if timeoutSeconds <= 0 {
		timeoutSeconds = bashDefaultTimeoutSeconds
	}
	ctx, cancel := withTimeout(ctx, timeoutSeconds)
	if cancel != nil {
		defer cancel()
	}

	maxOutputBytes := args.MaxOutputBytes
	if maxOutputBytes <= 0 {
		maxOutputBytes = bashDefaultMaxOutputBytes
	}

	req, isBeacon, err := buildRequest(args.SessionID, args.BeaconID, timeoutSeconds)
	if err != nil {
		return mcpapi.NewToolResultError(err.Error()), nil
	}

	targetOS, err := s.resolveTargetOS(ctx, args.SessionID, args.BeaconID)
	if err != nil {
		return mcpapi.NewToolResultErrorFromErr("failed to resolve target OS", err), nil
	}

	shellPath, shellArgs := shellInvocation(targetOS, args.Command, args.Cwd)

	execResp, err := s.Rpc.Execute(ctx, &sliverpb.ExecuteReq{
		Request: req,
		Path:    shellPath,
		Args:    shellArgs,
		Output:  true,
	})
	if err != nil {
		return mcpapi.NewToolResultErrorFromErr("failed to execute command", err), nil
	}

	if execResp.Response != nil && execResp.Response.Err != "" {
		return mcpapi.NewToolResultError(execResp.Response.Err), nil
	}

	if isBeacon && execResp.Response != nil && execResp.Response.Async {
		if !args.Wait {
			return newAsyncResult("bash", execResp.Response.TaskID, execResp.Response.BeaconID), nil
		}
		resolved := &sliverpb.Execute{}
		if err := s.waitForBeaconTaskResponse(ctx, execResp.Response.TaskID, resolved); err != nil {
			return mcpapi.NewToolResultErrorFromErr("failed to await bash task", err), nil
		}
		execResp = resolved
		if execResp.Response != nil && execResp.Response.Err != "" {
			return mcpapi.NewToolResultError(execResp.Response.Err), nil
		}
	}

	stdout, stdoutTruncated := truncateOutput(execResp.Stdout, maxOutputBytes)
	stderr, stderrTruncated := truncateOutput(execResp.Stderr, maxOutputBytes)

	return mcpapi.NewToolResultStructuredOnly(bashResult{
		SessionID:     args.SessionID,
		BeaconID:      args.BeaconID,
		OS:            targetOS,
		Shell:         shellPath,
		Command:       args.Command,
		Cwd:           args.Cwd,
		ExitStatus:    execResp.Status,
		PID:           execResp.Pid,
		Stdout:        stdout,
		Stderr:        stderr,
		StdoutLen:     len(execResp.Stdout),
		StderrLen:     len(execResp.Stderr),
		Truncated:     stdoutTruncated || stderrTruncated,
		MaxOutputByte: maxOutputBytes,
	}), nil
}

// resolveTargetOS looks up the target's operating system so the right shell can
// be used. Sessions have no Get-by-id RPC, so the full list is scanned.
func (s *SliverMCPServer) resolveTargetOS(ctx context.Context, sessionID, beaconID string) (string, error) {
	if beaconID != "" {
		beacon, err := s.Rpc.GetBeacon(ctx, &clientpb.Beacon{ID: beaconID})
		if err != nil {
			return "", err
		}
		return beacon.GetOS(), nil
	}

	sessions, err := s.Rpc.GetSessions(ctx, &commonpb.Empty{})
	if err != nil {
		return "", err
	}
	for _, session := range sessions.GetSessions() {
		if session == nil || session.GetID() != sessionID {
			continue
		}
		return session.GetOS(), nil
	}
	return "", fmt.Errorf("session %s not found", sessionID)
}

// shellInvocation builds the shell command line for the target platform.
func shellInvocation(targetOS, command, cwd string) (string, []string) {
	if strings.EqualFold(targetOS, "windows") {
		cmd := command
		if cwd != "" {
			cmd = fmt.Sprintf("cd /d \"%s\" && %s", cwd, command)
		}
		return "cmd.exe", []string{"/c", cmd}
	}

	cmd := command
	if cwd != "" {
		cmd = fmt.Sprintf("cd -- %s && %s", singleQuote(cwd), command)
	}
	return "/bin/sh", []string{"-c", cmd}
}

func singleQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func truncateOutput(data []byte, limit int64) (string, bool) {
	if limit > 0 && int64(len(data)) > limit {
		return string(data[:limit]), true
	}
	return string(data), false
}
