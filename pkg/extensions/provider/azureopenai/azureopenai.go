package azureopenai

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	provider "github.com/raphaelreyna/lminfer/pkg/api/provider"
)

// Compile-time interface checks.
var (
	_ provider.Provider        = (*Provider)(nil)
	_ provider.Streamer        = (*Provider)(nil)
	_ provider.SystemPrompter  = (*Provider)(nil)
	_ provider.JSONFormatter   = (*Provider)(nil)
	_ provider.SchemaFormatter = (*Provider)(nil)
)

// Factory is the confection factory function for the Azure OpenAI provider.
func Factory(_ context.Context, cfg *Config) (*Provider, error) {
	if cfg.Endpoint == "" {
		return nil, fmt.Errorf("azureopenai: endpoint is required")
	}
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("azureopenai: api_key is required")
	}
	apiVersion := cfg.APIVersion
	if apiVersion == "" {
		apiVersion = "2024-05-01-preview"
	}
	return &Provider{
		Endpoint:   strings.TrimRight(cfg.Endpoint, "/"),
		Deployment: cfg.Deployment,
		APIVersion: apiVersion,
		APIKey:     cfg.APIKey,
		Model:      cfg.Model,
		Client:     http.DefaultClient,
	}, nil
}

type Provider struct {
	provider.Provider
	Endpoint   string
	Deployment string
	APIVersion string
	APIKey     string
	Model      string
	Client     *http.Client
}

// SupportsSystemPrompt marks that Azure OpenAI handles system prompts natively.
func (p *Provider) SupportsSystemPrompt() {}
