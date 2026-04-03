package root

import (
	"context"
	"fmt"
	"os"

	"github.com/raphaelreyna/lminfer/pkg/configuration"
	"github.com/raphaelreyna/lminfer/pkg/output"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

type rootCommand struct {
	cobra.Command
	config *configuration.Root
}

func (c *rootCommand) init(cmd *cobra.Command, args []string) error {
	// Viper handles scalar/map fields via mapstructure.
	err := viper.Unmarshal(c.config)
	if err != nil {
		return fmt.Errorf("failed to unmarshal configuration: %w", err)
	}

	// Providers use confection.TypedConfig which requires YAML's custom
	// UnmarshalYAML to parse the @type discriminator — viper can't do this.
	if err := c.config.LoadProviders(configuration.ConfigPath()); err != nil {
		return fmt.Errorf("failed to load providers: %w", err)
	}

	c.config.Init()

	err = c.config.Validate()
	if err != nil {
		return fmt.Errorf("configuration validation failed: %w", err)
	}

	return nil
}

func (c *rootCommand) setSubCommands() {
	for _, subCmd := range subCommands(c.config) {
		c.AddCommand(subCmd)
	}
}

func (r *rootCommand) errorSuppressor(next func(cmd *cobra.Command, args []string) error) func(cmd *cobra.Command, args []string) error {
	return func(cmd *cobra.Command, args []string) error {
		err := next(cmd, args)
		// if the context was cancelled, then its not an error
		if cmd.Context().Err() != nil {
			if !output.IsPrintable(err) {
				err = nil
			}
		}
		return err
	}
}

func (c *rootCommand) run(cmd *cobra.Command, args []string) error {
	return nil
}

func ExecuteContext(ctx context.Context) error {
	// template funcs need to be added before any commands are created
	// since they register usage templates
	cobra.AddTemplateFunc("wrappedFlagUsages", output.WrappedFlagUsages)
	cobra.AddTemplateFunc("indent", output.Indent)

	var (
		root rootCommand
		cmd  = &root.Command
	)

	root.Use = "lminfer"
	root.PersistentPreRunE = root.init
	root.PersistentPostRunE = output.HandleUsageErrors(
		func() { cmd.SilenceUsage = false },
		root.errorSuppressor(root.run),
	)
	root.config = configuration.EmptyRoot()
	root.config.Init()

	root.setSubCommands()

	cmd, _, err := root.Find(os.Args[1:])
	if err == nil && cmd.Use == root.Use && cmd.Flags().Parse(os.Args[1:]) != pflag.ErrHelp {
		args := append([]string{"infer"}, os.Args[1:]...)
		root.SetArgs(args)
	}

	err = root.ExecuteContext(ctx)
	if err != nil {
		return fmt.Errorf("command execution failed: %w", err)
	}

	return nil
}
