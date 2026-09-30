package cmd

import (
	"github.com/spf13/cobra"
)

func rootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "pterodactyl",
		Short:        "Generate Terraform provider documentation",
		SilenceUsage: true,
	}
	cmd.AddCommand(initCmd(), generateCmd(), templatesCmd())
	return cmd
}

func Execute() error {
	return rootCmd().Execute()
}
