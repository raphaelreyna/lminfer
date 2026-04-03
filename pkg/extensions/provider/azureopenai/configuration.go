package azureopenai

// Config is the confection config struct for the Azure OpenAI provider.
type Config struct {
	Endpoint   string `yaml:"endpoint"`    // e.g. "https://myresource.openai.azure.com" or "https://myresource.services.ai.azure.com"
	Deployment string `yaml:"deployment"`  // deployment name (classic Azure OpenAI only; omit for Foundry)
	APIVersion string `yaml:"api_version"` // e.g. "2024-10-21"
	APIKey     string `yaml:"api_key"`
	Model      string `yaml:"model"` // model name; required for Foundry, default for requests
}
