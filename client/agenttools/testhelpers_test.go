package agenttools

import (
	"os"
	"path/filepath"
	"testing"
)

// staticTargets emulates the AI conversation target fallback.
type staticTargets struct {
	session string
	beacon  string
}

func (t staticTargets) Target() (string, string) { return t.session, t.beacon }

// testPackages is a throwaway AI package store rooted in a temp dir.
type testPackages struct {
	aliases    string
	extensions string
}

func (p testPackages) AliasesDir() string    { return p.aliases }
func (p testPackages) ExtensionsDir() string { return p.extensions }

func newTestPackages(t *testing.T) testPackages {
	t.Helper()
	root := t.TempDir()
	packages := testPackages{
		aliases:    filepath.Join(root, "aliases"),
		extensions: filepath.Join(root, "extensions"),
	}
	for _, dir := range []string{packages.aliases, packages.extensions} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatalf("create test package dir: %v", err)
		}
	}
	return packages
}
