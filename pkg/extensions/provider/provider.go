package provider

import (
	"github.com/raphaelreyna/confection"
	"github.com/raphaelreyna/lminfer/pkg/api/provider"
	"github.com/raphaelreyna/lminfer/pkg/extensions/provider/azureopenai"
	"github.com/raphaelreyna/lminfer/pkg/extensions/provider/ollama"
)

func RegisterExtensions() {
	// Register the interfaces first that extensions will implement.
	confection.RegisterInterface[provider.Provider](nil)

	// Register the extensions.
	confection.RegisterFactory(nil, "providers.ollama", ollama.Factory)
	confection.RegisterFactory(nil, "providers.azureopenai", azureopenai.Factory)
}
