package config

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/sreallymatt/pterodactyl/internal/colocate"
)

func (t TemplatesConfig) Validate() error {
	if t.Format != "" && !slices.Contains(t.Formats(), t.Format) {
		return fmt.Errorf("unknown template `format` %q (expected one of %s)", t.Format, strings.Join(t.Formats(), ", "))
	}

	return t.validateColocation()
}

func (t TemplatesConfig) Formats() []string {
	return []string{FormatTFPluginDocs, FormatTFPluginDocsEnhanced, FormatFlat}
}

func (t TemplatesConfig) validateColocation() error {
	if len(t.ColocationPaths) == 0 {
		return nil
	}

	for _, pattern := range t.ColocationPaths {
		if err := colocate.ValidatePattern(pattern); err != nil {
			return fmt.Errorf("`colocation_paths`: %w", err)
		}
	}

	// Both are resolved relative to each entity directory, so they cannot point elsewhere
	for name, directory := range map[string]string{
		"templates_directory": t.TemplatesDirectory,
		"examples_directory":  t.ExamplesDirectory,
	} {
		if filepath.IsAbs(directory) || slices.Contains(strings.Split(filepath.ToSlash(directory), "/"), "..") {
			return fmt.Errorf("`%s` must be relative and within the project when `colocation_paths` is used", name)
		}
	}

	return nil
}

func (c *Config) Validate() error {
	if err := c.Templates.Validate(); err != nil {
		return fmt.Errorf("validating `templates`: %w", err)
	}

	switch c.Provider.Type {
	case ProviderTypeFramework, ProviderTypeSDKv2, ProviderTypeMux:
	default:
		return fmt.Errorf("`provider.type` must be one of `%s`, `%s`, or `%s`", ProviderTypeFramework, ProviderTypeSDKv2, ProviderTypeMux)
	}

	if c.Provider.Name == "" {
		return errors.New("`provider.name` is required")
	}
	if c.RegistryFormat != RegistryFormatLegacy && c.RegistryFormat != RegistryFormatDocs {
		return fmt.Errorf("`registry_format` must be `%s` or `%s`", RegistryFormatDocs, RegistryFormatLegacy)
	}

	return nil
}
