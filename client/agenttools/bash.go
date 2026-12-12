package agenttools

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
)

const (
	bashDefaultTimeoutSeconds = int64(300)
	bashDefaultMaxOutputBytes = int64(131072)
)

type bashToolArgs struct {
	SessionID      string `json:"session_id,omitempty"`
	BeaconID       string `json:"beacon_id,omitempty"`
	Command        string `json:"command"`
	Cwd            string `json:"cwd,omitempty"`
	TimeoutSeconds int64  `json:"timeout_seconds,omitempty"`
	MaxOutputBytes int64  `json:"max_output_bytes,omitempty"`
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

func (e *Executor) bashDefinitions() []Definition {
	return []Definition{
		{
			Name:        "bash",
			Description: "Execute a shell command on a remote target and return stdout, stderr and the exit status. Unix targets use /bin/sh -c, Windows targets use cmd.exe /c. Supports pipes, redirection and compound commands.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"session_id":       map[string]any{"type": "string", "description": "Interactive session ID to run the command against."},
					"beacon_id":        map[string]any{"type": "string", "description": "Beacon ID to run the command against."},
					"command":          map[string]any{"type": "string", "description": "Shell command line to execute on the target."},
					"cwd":              map[string]any{"type": "string", "description": "Optional working directory to change into before running the command."},
					"timeout_seconds":  map[string]any{"type": "integer", "description": "Command timeout in seconds. Defaults to 300."},
					"max_output_bytes": map[string]any{"type": "integer", "description": "Maximum bytes returned per stream. Defaults to 131072."},
				},
				"required":             []string{"command"},
				"additionalProperties": false,
			},
			Hints: ToolHints{Destructive: true, OpenWorld: true},
		},
	}
}

func (e *Executor) callBash(ctx context.Context, args bashToolArgs) (string, error) {
	command := strings.TrimSpace(args.Command)
	if command == "" {
		return "", fmt.Errorf("command is required")
	}

	target, err := e.resolveTarget(args.SessionID, args.BeaconID)
	if err != nil {
		return "", err
	}

	session, beacon, err := e.lookupTargetMetadata(ctx, args.SessionID, args.BeaconID)
	if err != nil {
		return "", err
	}
	targetOS := ""
	switch {
	case session != nil:
		targetOS = session.OS
	case beacon != nil:
		targetOS = beacon.OS
	}
	shellPath, shellArgs := shellInvocation(targetOS, command, args.Cwd)

	timeoutSeconds := args.TimeoutSeconds
	if timeoutSeconds <= 0 {
		timeoutSeconds = bashDefaultTimeoutSeconds
	}
	maxOutputBytes := args.MaxOutputBytes
	if maxOutputBytes <= 0 {
		maxOutputBytes = bashDefaultMaxOutputBytes
	}

	callCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSeconds)*time.Second)
	defer cancel()

	resp, err := e.executeWithOutput(callCtx, target, shellPath, shellArgs)
	if err != nil {
		return "", err
	}

	stdout, stdoutTruncated := truncateOutput(resp.Stdout, maxOutputBytes)
	stderr, stderrTruncated := truncateOutput(resp.Stderr, maxOutputBytes)

	return marshalToolResult(bashResult{
		SessionID:     target.SessionID,
		BeaconID:      target.BeaconID,
		OS:            targetOS,
		Shell:         shellPath,
		Command:       command,
		Cwd:           args.Cwd,
		ExitStatus:    resp.Status,
		PID:           resp.Pid,
		Stdout:        string(stdout),
		Stderr:        string(stderr),
		StdoutLen:     len(resp.Stdout),
		StderrLen:     len(resp.Stderr),
		Truncated:     stdoutTruncated || stderrTruncated,
		MaxOutputByte: maxOutputBytes,
	})
}

// executeWithOutput runs a program with output capture, waiting for beacon tasks.
func (e *Executor) executeWithOutput(ctx context.Context, target toolTarget, path string, argv []string) (*sliverpb.Execute, error) {
	return callTargetRPC(
		ctx,
		e,
		target,
		func(callCtx context.Context, req *commonpb.Request) (*sliverpb.Execute, error) {
			return e.backend.Execute(callCtx, &sliverpb.ExecuteReq{
				Request: req,
				Path:    path,
				Args:    argv,
				Output:  true,
			})
		},
		func() *sliverpb.Execute { return &sliverpb.Execute{} },
	)
}

// shellInvocation builds the platform shell command line.
func shellInvocation(targetOS, command, cwd string) (string, []string) {
	if strings.EqualFold(targetOS, "windows") {
		line := command
		if cwd != "" {
			line = fmt.Sprintf("cd /d \"%s\" && %s", cwd, command)
		}
		return "cmd.exe", []string{"/c", line}
	}

	line := command
	if cwd != "" {
		line = fmt.Sprintf("cd -- %s && %s", singleQuote(cwd), command)
	}
	return "/bin/sh", []string{"-c", line}
}

func singleQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func truncateOutput(data []byte, limit int64) ([]byte, bool) {
	if limit > 0 && int64(len(data)) > limit {
		return data[:limit], true
	}
	return data, false
}
