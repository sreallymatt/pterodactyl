package cmd

import (
	"strings"

	"github.com/spf13/cobra"
	"github.com/sreallymatt/pterodactyl/internal/config"
	"github.com/sreallymatt/pterodactyl/internal/templates"
)

func templatesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "templates",
		Short: "Perform operations on built-in templates",
	}

	// TODO: ensure config gets loaded here but allow flag to override it
	var options config.TemplatesConfig
	export := &cobra.Command{
		Use:   "export DIRECTORY",
		Short: "Export a built-in template set into a new directory",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return templates.Export(options, args[0])
		},
	}

	export.Flags().StringVar(&options.Format, "format", config.FormatTFPluginDocs, "Template format ("+strings.Join(options.Formats(), ", ")+")")
	cmd.AddCommand(export)

	return cmd
}
