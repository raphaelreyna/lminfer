package configuration

import (
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

type Configuration struct{}

func SetFlags(cmd *cobra.Command) {
	fs := pflag.NewFlagSet("infer flags", pflag.ExitOnError)
	defer cmd.Flags().AddFlagSet(fs)

	fs.StringP("model", "m", "", "model to use for inference (overrides provider config)")
	fs.StringP("provider", "p", "", "provider to use for inference (overrides config)")
	fs.StringP("format", "f", "", "output format: 'json' for structured JSON output")
	fs.StringP("output", "o", "", "response output mode: 'full' for complete response object (default: content only)")

	cobra.AddTemplateFunc("inferFlags", func() *pflag.FlagSet {
		return fs
	})
}

func (c *Configuration) Validate() error {
	return nil
}
