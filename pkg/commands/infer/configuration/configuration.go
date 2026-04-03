package configuration

import (
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

type Configuration struct{}

func SetFlags(cmd *cobra.Command) {
	fs := pflag.NewFlagSet("send flags", pflag.ExitOnError)
	defer cmd.Flags().AddFlagSet(fs)

	cobra.AddTemplateFunc("sendFlags", func() *pflag.FlagSet {
		return fs
	})
}

func (c *Configuration) Validate() error {
	return nil
}
