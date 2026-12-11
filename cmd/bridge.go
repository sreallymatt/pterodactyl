package cmd

import (
	"github.com/spf13/cobra"
	"github.com/sreallymatt/pterodactyl/internal/filter"
	"github.com/sreallymatt/pterodactyl/internal/runner"
)

// bridge creates a command backed by the ephemeral provider runner.
func bridge(mode, short string, selection *filter.Selection) *cobra.Command {
	return &cobra.Command{
		Use:   mode,
		Short: short,
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			return runner.Run(command.Context(), mode, selection, runner.Streams{
				Stdin:  command.InOrStdin(),
				Stdout: command.OutOrStdout(),
				Stderr: command.ErrOrStderr(),
			})
		},
	}
}
