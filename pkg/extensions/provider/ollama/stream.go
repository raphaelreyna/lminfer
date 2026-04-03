package ollama

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"

	provider "github.com/raphaelreyna/lminfer/pkg/api/provider"
)

func (p *Provider) Stream(ctx context.Context, req *provider.Request) (provider.TokenStream, error) {
	gr := p.buildGenerateReq(req, true, nil)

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

	if httpResp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(httpResp.Body)
		httpResp.Body.Close()
		return nil, fmt.Errorf("ollama: HTTP %d: %s", httpResp.StatusCode, respBody)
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

	if !ts.scanner.Scan() {
		if err := ts.scanner.Err(); err != nil {
			return provider.Token{}, err
		}
		return provider.Token{}, io.EOF
	}

	var gr generateResponse
	if err := json.Unmarshal(ts.scanner.Bytes(), &gr); err != nil {
		return provider.Token{}, fmt.Errorf("ollama: decode stream chunk: %w", err)
	}

	if gr.Done {
		ts.usage = &provider.Usage{
			InputTokens:  gr.PromptEvalCount,
			OutputTokens: gr.EvalCount,
		}
		return provider.Token{}, io.EOF
	}

	return provider.Token{Text: gr.Response}, nil
}

func (ts *tokenStream) Close() error {
	return ts.body.Close()
}

func (ts *tokenStream) Usage() *provider.Usage {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	return ts.usage
}
