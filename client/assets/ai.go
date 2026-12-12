package assets

import (
	"os"
	"path/filepath"
)

const (
	// AIAliasesDirName holds AI alias manifests available to MCP/agent tools.
	AIAliasesDirName = "aliases"
	// AIExtensionsDirName holds AI extension packages available to MCP/agent tools.
	AIExtensionsDirName = "extensions"
)

// GetAIDir returns the client-side AI data directory: ~/.sliver-client/ai
func GetAIDir() string {
	return ensureAIDir(filepath.Join(GetRootAppDir(), "ai"))
}

// GetAIAliasesDir returns the client-side AI alias directory.
func GetAIAliasesDir() string {
	return ensureAIDir(filepath.Join(GetAIDir(), AIAliasesDirName))
}

// GetAIExtensionsDir returns the client-side AI extension directory.
func GetAIExtensionsDir() string {
	return ensureAIDir(filepath.Join(GetAIDir(), AIExtensionsDirName))
}

func ensureAIDir(dir string) string {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return dir
		}
	}
	return dir
}
