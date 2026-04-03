package infer

import (
	"github.com/raphaelreyna/lminfer/pkg/commands/infer/configuration"
	rootconfig "github.com/raphaelreyna/lminfer/pkg/configuration"
	"github.com/spf13/cobra"
)

type Cmd struct {
	cobraCommand *cobra.Command
	rootConfig   *rootconfig.Root
}

func New(config *rootconfig.Root) *Cmd {
	return &Cmd{
		rootConfig: config,
	}
}

func (c *Cmd) Cobra() *cobra.Command {
	if c.cobraCommand != nil {
		return c.cobraCommand
	}

	c.cobraCommand = &cobra.Command{
		Use:   "infer",
		Short: "Infer is a command to perform inference using a language model.",
		Long:  "Infer allows you to perform inference using a language model with various options and configurations.",

		RunE: c.RunE,
	}

	configuration.SetFlags(c.cobraCommand)

	return c.cobraCommand
}
