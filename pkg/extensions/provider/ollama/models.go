package ollama

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	provider "github.com/raphaelreyna/lminfer/pkg/api/provider"
)

type tagsResponse struct {
	Models []tagModel `json:"models"`
}

type tagModel struct {
	Name    string         `json:"name"`
	Model   string         `json:"model"`
	Size    int64          `json:"size"`
	Details tagModelDetail `json:"details"`
}

type tagModelDetail struct {
	Family            string `json:"family"`
	ParameterSize     string `json:"parameter_size"`
	QuantizationLevel string `json:"quantization_level"`
}

func (p *Provider) ListModels(ctx context.Context) ([]provider.ModelInfo, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, p.BaseURL+"/api/tags", nil)
	if err != nil {
		return nil, fmt.Errorf("ollama: create request: %w", err)
	}

	httpResp, err := p.Client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("ollama: request: %w", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(httpResp.Body)
		return nil, fmt.Errorf("ollama: HTTP %d: %s", httpResp.StatusCode, respBody)
	}

	var tr tagsResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&tr); err != nil {
		return nil, fmt.Errorf("ollama: decode response: %w", err)
	}

	models := make([]provider.ModelInfo, len(tr.Models))
	for i, m := range tr.Models {
		models[i] = provider.ModelInfo{
			ID:       m.Name,
			Name:     m.Name,
			Provider: "ollama",
		}
	}
	return models, nil
}
