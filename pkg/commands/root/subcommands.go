package root

import (
	"github.com/raphaelreyna/lminfer/pkg/commands/infer"
	"github.com/raphaelreyna/lminfer/pkg/configuration"
	"github.com/spf13/cobra"
)

func subCommands(config *configuration.Root) []*cobra.Command {
	return []*cobra.Command{
		infer.New(config).Cobra(),
	}
}
