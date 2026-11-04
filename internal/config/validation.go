package config

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

func (t TemplatesConfig) Validate() error {
	if t.Format == "" || slices.Contains(t.Formats(), t.Format) {
		return nil
	}

	return fmt.Errorf("unknown template `format` %q (expected one of %s)", t.Format, strings.Join(t.Formats(), ", "))
}

func (t TemplatesConfig) Formats() []string {
	return []string{FormatTFPluginDocs, FormatTFPluginDocsEnhanced, FormatReference}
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
