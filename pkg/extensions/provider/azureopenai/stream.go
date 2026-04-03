package azureopenai

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"

	provider "github.com/raphaelreyna/lminfer/pkg/api/provider"
)

type streamDelta struct {
	Content string `json:"content"`
}

type streamChoice struct {
	Delta        streamDelta `json:"delta"`
	FinishReason *string     `json:"finish_reason"`
}

type streamChunk struct {
	Choices []streamChoice `json:"choices"`
	Usage   *chatUsage     `json:"usage,omitempty"`
}

func (p *Provider) Stream(ctx context.Context, req *provider.Request) (provider.TokenStream, error) {
	cr := p.buildChatReq(req, true, nil)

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

	if httpResp.StatusCode != 200 {
		respBody, _ := io.ReadAll(httpResp.Body)
		httpResp.Body.Close()
		return nil, fmt.Errorf("azureopenai: HTTP %d: %s", httpResp.StatusCode, respBody)
	}

	return &tokenStream{
		scanner: bufio.NewScanner(httpResp.Body),
		body:    httpResp.Body,
	}, nil
}

type tokenStream struct {
	scanner *bufio.Scanner
	body    io.ReadCloser
	usage   *provider.Usage
	mu      sync.Mutex
}

func (ts *tokenStream) Next() (provider.Token, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	for ts.scanner.Scan() {
		line := ts.scanner.Text()

		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" {
			return provider.Token{}, io.EOF
		}

		var chunk streamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return provider.Token{}, fmt.Errorf("azureopenai: decode stream chunk: %w", err)
		}

		if chunk.Usage != nil {
			ts.usage = &provider.Usage{
				InputTokens:  chunk.Usage.PromptTokens,
				OutputTokens: chunk.Usage.CompletionTokens,
			}
		}

		if len(chunk.Choices) == 0 {
			continue
		}
		text := chunk.Choices[0].Delta.Content
		if text == "" {
			continue
		}
		return provider.Token{Text: text}, nil
	}

	if err := ts.scanner.Err(); err != nil {
		return provider.Token{}, err
	}
	return provider.Token{}, io.EOF
}

func (ts *tokenStream) Close() error {
	return ts.body.Close()
}

func (ts *tokenStream) Usage() *provider.Usage {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	return ts.usage
}
