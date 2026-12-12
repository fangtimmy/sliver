package aitools

import (
	"github.com/bishopfox/sliver/server/assets"
)

func serverAIAliasesDir() string {
	return assets.GetAIAliasesDir()
}

func serverAIExtensionsDir() string {
	return assets.GetAIExtensionsDir()
}
