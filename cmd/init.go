package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/sreallymatt/pterodactyl/internal/config"
	"github.com/sreallymatt/pterodactyl/internal/discover"
)

func initCmd() *cobra.Command {
	var providerDir, providerType string
	var force bool

	cmd := &cobra.Command{
		Use:   "init --provider-type TYPE",
		Short: "Initialize pterodactyl configuration for documentation generation",
		RunE: func(_ *cobra.Command, _ []string) (err error) {
			if !slices.Contains(config.ProviderTypes(), providerType) {
				return fmt.Errorf("--provider-type must be one of %s", strings.Join(config.ProviderTypes(), ","))
			}

			if providerDir == "" {
				providerDir, err = os.Getwd()
				if err != nil {
					return fmt.Errorf("retrieving current working directory: %w", err)
				}
			}

			absolute, err := filepath.Abs(providerDir)
			if err != nil {
				return err
			}

			configPath := filepath.Join(absolute, config.DefaultConfigPath)
			if _, err := os.Stat(configPath); err == nil && !force {
				return fmt.Errorf("`pterodactyl` configuration already exists at `%s` (use --force to overwrite)", configPath)
			}

			defaultConfig := config.DefaultConfig{
				ProviderName: providerFromModule(absolute),
				ProviderType: providerType,
				LocalModule:  localModuleDir(),
				Factories:    make(map[string]config.FactoryConfig),
			}

			integration := discover.Run(absolute, providerType)
			if integration != nil {
				if f := integration.SDKv2; f != nil {
					defaultConfig.Factories[config.ProviderTypeSDKv2] = *f
				}

				if f := integration.Framework; f != nil {
					defaultConfig.Factories[config.ProviderTypeFramework] = *f
				}
			}

			if err := defaultConfig.Generate(configPath, force); err != nil {
				return fmt.Errorf("generating `pterodactyl` configuration file: %w", err)
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&providerDir, "provider-directory", "d", "", "Provider source directory (defaults to current directory)")
	cmd.Flags().StringVarP(&providerType, "provider-type", "t", "", fmt.Sprintf("Provider type: %s", strings.Join(config.ProviderTypes(), ",")))
	cmd.Flags().BoolVarP(&force, "force", "f", false, fmt.Sprintf("Overwrite existing configuration file at the default path (%s)", config.DefaultConfigPath))
	_ = cmd.MarkFlagRequired("provider-type")

	return cmd
}

// providerFromModule determines the provider name based on the module's name
// it parses the module from `go.mod` in the provided directory and returns the module name stripped of any pathing and `terraform-provider-` prefix
func providerFromModule(directory string) string {
	name := "example"

	data, err := os.ReadFile(filepath.Join(directory, "go.mod"))
	if err != nil {
		return name
	}

	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[0] == "module" {
			return strings.TrimPrefix(filepath.Base(fields[1]), "terraform-provider-")
		}
	}

	return name
}

// tODO: remove once local dev is finished
func localModuleDir() string {
	_, source, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(source), "..", ".."))
}
