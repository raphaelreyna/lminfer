package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	provider "github.com/raphaelreyna/lminfer/pkg/api/provider"
)

type generateRequest struct {
	Model   string          `json:"model"`
	Prompt  string          `json:"prompt"`
	System  string          `json:"system,omitempty"`
	Stream  bool            `json:"stream"`
	Format  json.RawMessage `json:"format,omitempty"`
	Options generateOptions `json:"options,omitempty"`
}

type generateOptions struct {
	Temperature *float64 `json:"temperature,omitempty"`
	TopP        *float64 `json:"top_p,omitempty"`
	NumPredict  int      `json:"num_predict,omitempty"`
	Stop        []string `json:"stop,omitempty"`
}

type generateResponse struct {
	Response        string `json:"response"`
	Done            bool   `json:"done"`
	DoneReason      string `json:"done_reason"`
	PromptEvalCount int    `json:"prompt_eval_count"`
	EvalCount       int    `json:"eval_count"`
}

func (p *Provider) buildGenerateReq(req *provider.Request, stream bool, format json.RawMessage) generateRequest {
	model := p.Model
	if req.Model != "" {
		model = req.Model
	}
	gr := generateRequest{
		Model:  model,
		Prompt: req.Prompt,
		System: req.SystemPrompt,
		Stream: stream,
		Format: format,
		Options: generateOptions{
			Temperature: req.Temperature,
			TopP:        req.TopP,
			Stop:        req.Stop,
		},
	}
	if req.MaxTokens > 0 {
		gr.Options.NumPredict = req.MaxTokens
	}
	return gr
}

func mapFinishReason(reason string) provider.FinishReason {
	switch reason {
	case "stop":
		return provider.FinishStop
	case "length":
		return provider.FinishLength
	default:
		return provider.FinishStop
	}
}

func (p *Provider) Complete(ctx context.Context, req *provider.Request) (*provider.Response, error) {
	return p.doGenerate(ctx, req, nil)
}

func (p *Provider) CompleteJSON(ctx context.Context, req *provider.Request) (*provider.Response, error) {
	return p.doGenerate(ctx, req, json.RawMessage(`"json"`))
}

func (p *Provider) CompleteJSONSchema(ctx context.Context, req *provider.Request, schema json.RawMessage) (*provider.Response, error) {
	return p.doGenerate(ctx, req, schema)
}

func (p *Provider) doGenerate(ctx context.Context, req *provider.Request, format json.RawMessage) (*provider.Response, error) {
	gr := p.buildGenerateReq(req, false, format)

	body, err := json.Marshal(gr)
	if err != nil {
		return nil, fmt.Errorf("ollama: marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.BaseURL+"/api/generate", bytes.NewReader(body))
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

	var resp generateResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return nil, fmt.Errorf("ollama: decode response: %w", err)
	}

	return &provider.Response{
		Content:      resp.Response,
		FinishReason: mapFinishReason(resp.DoneReason),
		Usage: &provider.Usage{
			InputTokens:  resp.PromptEvalCount,
			OutputTokens: resp.EvalCount,
		},
	}, nil
}
