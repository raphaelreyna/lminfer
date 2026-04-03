package ollama

import (
	"context"
	"net/http"

	provider "github.com/raphaelreyna/lminfer/pkg/api/provider"
)

// Compile-time interface checks.
var (
	_ provider.Provider        = (*Provider)(nil)
	_ provider.Streamer        = (*Provider)(nil)
	_ provider.JSONFormatter   = (*Provider)(nil)
	_ provider.SchemaFormatter = (*Provider)(nil)
	_ provider.SystemPrompter  = (*Provider)(nil)
	_ provider.ModelLister     = (*Provider)(nil)
	_ provider.Embedder        = (*Provider)(nil)
)

// Factory is the confection factory function for the Ollama provider.
func Factory(_ context.Context, cfg *Config) (*Provider, error) {
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	return &Provider{
		BaseURL: baseURL,
		Model:   cfg.Model,
		Client:  http.DefaultClient,
	}, nil
}

type Provider struct {
	provider.Provider
	BaseURL string // e.g. "http://localhost:11434"
	Model   string
	Client  *http.Client
}

func New(baseURL, model string) *Provider {
	return &Provider{
		BaseURL: baseURL,
		Model:   model,
		Client:  http.DefaultClient,
	}
}

// SupportsSystemPrompt marks that Ollama handles system prompts natively.
func (p *Provider) SupportsSystemPrompt() {}
