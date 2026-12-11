package cmd

import (
	"github.com/spf13/cobra"
	"github.com/sreallymatt/pterodactyl/internal/filter"
	"github.com/sreallymatt/pterodactyl/lib/render"
)

func generateCmd() *cobra.Command {
	var selection filter.Selection

	cmd := bridge(render.ModeGenerate, "Generate documentation from current provider contents", &selection)
	cmd.Long = `Generate documentation from current provider contents.

Without --entity or --filter, every enabled entity is generated.

--entity selects entities by exact name. Prefix the name with a kind to restrict it:
  "r" - resource, "d" - data source, "e" - ephemeral resource, "l" - list resource, "a" - action, "f" - function
  
  e.g. "d.azurerm_resource_group" (data source only)
       "azurerm_resource_group"   (every kind with that name)

--filter selects entities by glob pattern, optionally prefixed with the kind:
  e.g. "azurerm_mssql_*" or "d.azurerm_mssql_*"

Both flags are repeatable. An entity matching any selector is generated.`

	cmd.Flags().StringArrayVar(&selection.Entities, "entity", nil, "entity name to generate, optionally prefixed with the kind (repeatable)")
	cmd.Flags().StringArrayVar(&selection.Globs, "filter", nil, "glob pattern of entity names to generate, optionally prefixed with the kind (repeatable)")

	return cmd
}
