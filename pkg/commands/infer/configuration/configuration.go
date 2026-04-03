package configuration

import (
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

type Configuration struct{}

func SetFlags(cmd *cobra.Command) {
	fs := pflag.NewFlagSet("infer flags", pflag.ExitOnError)
	defer cmd.Flags().AddFlagSet(fs)

	cobra.AddTemplateFunc("inferFlags", func() *pflag.FlagSet {
		return fs
	})
}

func (c *Configuration) Validate() error {
	return nil
}
