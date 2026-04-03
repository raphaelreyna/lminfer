package provider

import (
	"context"
	"encoding/json"

	"github.com/raphaelreyna/confection"
)

type Request struct {
	Model        string
	Prompt       string
	SystemPrompt string // CLI layer handles prepending if provider isn't a SystemPrompter
	MaxTokens    int
	Temperature  *float64 // nil = provider default
	TopP         *float64
	Stop         []string
}

type Response struct {
	Content      string
	FinishReason FinishReason
	Usage        *Usage // nil if provider doesn't report it
}

type FinishReason int

const (
	FinishStop   FinishReason = iota
	FinishLength              // hit max tokens — useful to warn the user
	FinishError
)

type Usage struct {
	InputTokens  int
	OutputTokens int
}

type TokenStream interface {
	Next() (Token, error) // io.EOF when done
	Close() error
	Usage() *Usage // available after EOF
}

type Token struct {
	Text string
}

// Base — every provider must do this
type Provider interface {
	confection.Interface
	Complete(ctx context.Context, req *Request) (*Response, error)
}

// Optional capabilities — type-assert to check
type Streamer interface {
	Stream(ctx context.Context, req *Request) (TokenStream, error)
}

type JSONFormatter interface {
	CompleteJSON(ctx context.Context, req *Request) (*Response, error)
}

type SchemaFormatter interface {
	CompleteJSONSchema(ctx context.Context, req *Request, schema json.RawMessage) (*Response, error)
}

type SystemPrompter interface {
	// marker — if the provider implements this, it handles system prompts natively
	// otherwise the CLI prepends it to the user prompt
	SupportsSystemPrompt()
}

type ModelInfo struct {
	ID           string   // what you pass as model name: "llama3", "gpt-4o"
	Name         string   // human-friendly: "LLaMA 3 8B"
	Provider     string   // "ollama", "openai", "anthropic"
	ContextSize  int      // max tokens the model supports
	Capabilities []string // quick tags: "json", "vision", "embedding"
}

type ModelLister interface {
	ListModels(ctx context.Context) ([]ModelInfo, error)
}

type Embedder interface {
	Embed(ctx context.Context, input string) ([]float64, error)
}
