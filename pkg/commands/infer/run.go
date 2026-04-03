package infer

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/raphaelreyna/confection"
	"github.com/raphaelreyna/lminfer/pkg/api/provider"
	"github.com/spf13/cobra"
)

func (c *Cmd) RunE(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()

	providerName := c.rootConfig.Provider
	if flagProvider, _ := cmd.Flags().GetString("provider"); flagProvider != "" {
		providerName = flagProvider
	}

	var providerConfig *confection.TypedConfig
	for _, p := range c.rootConfig.Providers {
		if p.Name == providerName {
			providerConfig = &p
			break
		}
	}
	if providerConfig == nil {
		return fmt.Errorf("provider '%s' not found in configuration", providerName)
	}

	prvdr, err := confection.MakeCtx[provider.Provider](ctx, nil, *providerConfig)
	if err != nil {
		return fmt.Errorf("failed to create provider: %w", err)
	}

	inputBytes, err := io.ReadAll(os.Stdin)
	if err != nil {
		return fmt.Errorf("failed to read from stdin: %w", err)
	}
	input := string(inputBytes)

	model, _ := cmd.Flags().GetString("model")
	if model == "" {
		model = c.rootConfig.Model
	}

	request := provider.Request{
		Model:        model,
		Prompt:       input,
		SystemPrompt: "",
		MaxTokens:    0,
		Temperature:  nil,
		TopP:         nil,
		Stop:         nil,
	}

	format, _ := cmd.Flags().GetString("format")

	var response *provider.Response
	switch format {
	case "json":
		jf, ok := prvdr.(provider.JSONFormatter)
		if !ok {
			return fmt.Errorf("provider '%s' does not support JSON output format", providerName)
		}
		response, err = jf.CompleteJSON(ctx, &request)
	case "":
		response, err = prvdr.Complete(ctx, &request)
	default:
		// Treat as a JSON schema.
		sf, ok := prvdr.(provider.SchemaFormatter)
		if !ok {
			return fmt.Errorf("provider '%s' does not support schema output format", providerName)
		}
		response, err = sf.CompleteJSONSchema(ctx, &request, json.RawMessage(format))
	}
	if err != nil {
		return fmt.Errorf("inference failed: %w", err)
	}

	output, _ := cmd.Flags().GetString("output")
	jsonOutput := output == "json" || output == "full"

	if jsonOutput {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if output == "full" {
			if err := enc.Encode(response); err != nil {
				return fmt.Errorf("failed to encode response: %w", err)
			}
		} else {
			// output == "json": just the content as JSON
			if err := enc.Encode(response.Content); err != nil {
				return fmt.Errorf("failed to encode response: %w", err)
			}
		}
	} else if format == "json" || json.Valid([]byte(format)) {
		// Format requested JSON from the LLM; pretty-print the content.
		var pretty json.RawMessage
		if err := json.Unmarshal([]byte(response.Content), &pretty); err == nil {
			out, _ := json.MarshalIndent(pretty, "", "  ")
			fmt.Println(string(out))
		} else {
			fmt.Print(response.Content)
		}
	} else {
		fmt.Print(response.Content)
	}

	return nil
}
