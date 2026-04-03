package azureopenai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	provider "github.com/raphaelreyna/lminfer/pkg/api/provider"
)

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model       string          `json:"model,omitempty"`
	Messages    []chatMessage   `json:"messages"`
	MaxTokens   int             `json:"max_tokens,omitempty"`
	Temperature *float64        `json:"temperature,omitempty"`
	TopP        *float64        `json:"top_p,omitempty"`
	Stop        []string        `json:"stop,omitempty"`
	Stream      bool            `json:"stream"`
	Format      json.RawMessage `json:"response_format,omitempty"`
}

type chatChoice struct {
	Index        int         `json:"index"`
	Message      chatMessage `json:"message"`
	FinishReason string      `json:"finish_reason"`
}

type chatUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
}

type chatResponse struct {
	Choices []chatChoice `json:"choices"`
	Usage   chatUsage    `json:"usage"`
}

func (p *Provider) buildChatReq(req *provider.Request, stream bool, format json.RawMessage) chatRequest {
	var msgs []chatMessage
	if req.SystemPrompt != "" {
		msgs = append(msgs, chatMessage{Role: "system", Content: req.SystemPrompt})
	}
	msgs = append(msgs, chatMessage{Role: "user", Content: req.Prompt})

	model := p.Model
	if req.Model != "" {
		model = req.Model
	}

	cr := chatRequest{
		Model:       model,
		Messages:    msgs,
		Temperature: req.Temperature,
		TopP:        req.TopP,
		Stop:        req.Stop,
		Stream:      stream,
		Format:      format,
	}
	if req.MaxTokens > 0 {
		cr.MaxTokens = req.MaxTokens
	}
	return cr
}

func (p *Provider) chatURL() string {
	if p.Deployment != "" {
		// Classic Azure OpenAI: deployment in URL path.
		return fmt.Sprintf("%s/openai/deployments/%s/chat/completions?api-version=%s",
			p.Endpoint, p.Deployment, p.APIVersion)
	}
	// Azure AI Foundry: model specified in request body.
	return fmt.Sprintf("%s/models/chat/completions?api-version=%s",
		p.Endpoint, p.APIVersion)
}

func (p *Provider) newHTTPRequest(ctx context.Context, body []byte) (*http.Request, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.chatURL(), bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("azureopenai: create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("api-key", p.APIKey)
	return httpReq, nil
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
	return p.doChat(ctx, req, nil)
}

func (p *Provider) CompleteJSON(ctx context.Context, req *provider.Request) (*provider.Response, error) {
	return p.doChat(ctx, req, json.RawMessage(`{"type":"json_object"}`))
}

func (p *Provider) CompleteJSONSchema(ctx context.Context, req *provider.Request, schema json.RawMessage) (*provider.Response, error) {
	return p.doChat(ctx, req, schema)
}

func (p *Provider) doChat(ctx context.Context, req *provider.Request, format json.RawMessage) (*provider.Response, error) {
	cr := p.buildChatReq(req, false, format)

	body, err := json.Marshal(cr)
	if err != nil {
		return nil, fmt.Errorf("azureopenai: marshal request: %w", err)
	}

	httpReq, err := p.newHTTPRequest(ctx, body)
	if err != nil {
		return nil, err
	}

	httpResp, err := p.Client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("azureopenai: request: %w", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(httpResp.Body)
		return nil, fmt.Errorf("azureopenai: HTTP %d: %s", httpResp.StatusCode, respBody)
	}

	var resp chatResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return nil, fmt.Errorf("azureopenai: decode response: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("azureopenai: no choices in response")
	}

	return &provider.Response{
		Content:      resp.Choices[0].Message.Content,
		FinishReason: mapFinishReason(resp.Choices[0].FinishReason),
		Usage: &provider.Usage{
			InputTokens:  resp.Usage.PromptTokens,
			OutputTokens: resp.Usage.CompletionTokens,
		},
	}, nil
}
