package mcp

import (
	"reflect"
	"testing"
)

func TestShellInvocationUnix(t *testing.T) {
	path, args := shellInvocation("linux", "id", "")
	if path != "/bin/sh" {
		t.Fatalf("unexpected shell path: %s", path)
	}
	if !reflect.DeepEqual(args, []string{"-c", "id"}) {
		t.Fatalf("unexpected args: %v", args)
	}
}

func TestShellInvocationUnixWithCwd(t *testing.T) {
	path, args := shellInvocation("darwin", "ls -la", "/tmp/it's here")
	if path != "/bin/sh" {
		t.Fatalf("unexpected shell path: %s", path)
	}
	want := []string{"-c", `cd -- '/tmp/it'\''s here' && ls -la`}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("unexpected args: %v", args)
	}
}

func TestShellInvocationWindows(t *testing.T) {
	path, args := shellInvocation("windows", "whoami", `C:\Users\Public`)
	if path != "cmd.exe" {
		t.Fatalf("unexpected shell path: %s", path)
	}
	want := []string{"/c", `cd /d "C:\Users\Public" && whoami`}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("unexpected args: %v", args)
	}
}

func TestTruncateOutput(t *testing.T) {
	out, truncated := truncateOutput([]byte("hello"), 10)
	if truncated || out != "hello" {
		t.Fatalf("unexpected result: %q truncated=%t", out, truncated)
	}

	out, truncated = truncateOutput([]byte("hello world"), 5)
	if !truncated || out != "hello" {
		t.Fatalf("unexpected result: %q truncated=%t", out, truncated)
	}
}
