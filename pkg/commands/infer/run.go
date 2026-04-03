package infer

import (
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

	response, err := prvdr.Complete(ctx, &request)
	if err != nil {
		return fmt.Errorf("inference failed: %w", err)
	}

	fmt.Printf("%+v\n", response)

	return nil
}
