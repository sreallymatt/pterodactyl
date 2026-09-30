package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/sreallymatt/pterodactyl/internal/config"
	"github.com/sreallymatt/pterodactyl/internal/runner"
)

// bridge is a helper for all commands that require the ephemeral provider runner
func bridge(mode, short string) *cobra.Command {
	return &cobra.Command{
		Use:   mode,
		Short: short,
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			cfg, err := config.Load(config.DefaultConfigPath)
			if err != nil {
				return fmt.Errorf("loading config: %w", err)
			}

			r, err := runner.NewRunner(cfg)
			if err != nil {
				return fmt.Errorf("instantiating runner: %w", err)
			}

			if err := r.Write(); err != nil {
				// TODO: better err msg
				return fmt.Errorf("writing output: %w", err)
			}
			if false { // TODO: remove, this is temporary for testing / development purposes
				defer func() {
					if err := r.Cleanup(); err != nil {
						command.PrintErrf("cleaning up runner: %+v\n", err)
					}
				}()
			}

			args := []string{"run", runner.Path}

			// TODO: remove, only used for local dev while module unpublished
			if cfg.Development != nil && cfg.Development.LocalModule != "" {
				modfile, err := localModFile(cfg.Development.LocalModule)
				if err != nil {
					return err
				}
				args = []string{"run", "-mod=mod", "-modfile=" + modfile, runner.Path}
			}
			///

			//nolint:gosec // G204: executable and arguments are fixed internally.
			cmd := exec.CommandContext(command.Context(), "go", args...)
			cmd.Env = append(os.Environ(), "PTERODACTYL_MODE="+mode) // TODO: constant for env vars
			cmd.Stdin = os.Stdin
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Run(); err != nil {
				return fmt.Errorf("running ephemeral provider runner: %w", err)
			}
			return nil
		},
	}
}

// TODO: remove
func localModFile(localModule string) (string, error) {
	rootMod, err := os.ReadFile("go.mod")
	if err != nil {
		return "", fmt.Errorf("reading provider go.mod: %w", err)
	}

	path := filepath.Join(".pterodactyl", "go.dev.mod")
	contents := string(rootMod) + "\nrequire github.com/sreallymatt/pterodactyl v0.0.0\nreplace github.com/sreallymatt/pterodactyl => " + filepath.Clean(localModule) + "\n"
	//nolint:gosec // G703: input only affects file contents
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		return "", err
	}

	if sums, err := os.ReadFile("go.sum"); err == nil {
		//nolint:gosec // G703: input only affects file contents
		if err := os.WriteFile(filepath.Join(".pterodactyl", "go.dev.sum"), sums, 0o600); err != nil {
			return "", err
		}
	}

	return path, nil
}
