package cmd

import (
	"github.com/spf13/cobra"
	"github.com/sreallymatt/pterodactyl/lib/render"
)

func generateCmd() *cobra.Command {
	return bridge(render.ModeGenerate, "Generate documentation from current provider contents")
}
