package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type embedRequest struct {
	Model string `json:"model"`
	Input string `json:"input"`
}

type embedResponse struct {
	Embeddings [][]float64 `json:"embeddings"`
}

func (p *Provider) Embed(ctx context.Context, input string) ([]float64, error) {
	body, err := json.Marshal(embedRequest{Model: p.Model, Input: input})
	if err != nil {
		return nil, fmt.Errorf("ollama: marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.BaseURL+"/api/embed", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("ollama: create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := p.Client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("ollama: request: %w", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(httpResp.Body)
		return nil, fmt.Errorf("ollama: HTTP %d: %s", httpResp.StatusCode, respBody)
	}

	var er embedResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&er); err != nil {
		return nil, fmt.Errorf("ollama: decode response: %w", err)
	}

	if len(er.Embeddings) == 0 {
		return nil, fmt.Errorf("ollama: empty embedding response")
	}
	return er.Embeddings[0], nil
}
