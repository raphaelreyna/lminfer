package ollama

// Config is the confection config struct for the Ollama provider.
type Config struct {
	BaseURL string `yaml:"base_url"`
	Model   string `yaml:"model"`
}
