package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hashicorp/hcl/v2/hclsimple"
	"github.com/sreallymatt/pterodactyl/internal/model"
)

const (
	// TODO: review visibility for each of these
	FormatTFPluginDocs         = "tfplugindocs"
	FormatTFPluginDocsEnhanced = "tfplugindocs-enhanced"
	FormatReference            = "reference" // TODO: rename, `flat`?

	ProviderTypeFramework = "framework"
	ProviderTypeSDKv2     = "sdkv2"
	ProviderTypeMux       = "mux"

	RegistryFormatDocs   = "docs"   // `docs/` with `.md` suffixes
	RegistryFormatLegacy = "legacy" // `website/docs/` structure with `.html.markdown` suffixes

	defaultConfigDirectory = ".pterodactyl"
	defaultConfigFileName  = "config.hcl"
)

var (
	DefaultConfigPath = filepath.Join(defaultConfigDirectory, defaultConfigFileName)

	// TODO: revisit this, should this be exposed in a different manner? (e.g. receiver func for Model)
	docsSubdirectory = map[model.EntityKind]string{
		model.EntityKindResource:          "resources",
		model.EntityKindDataSource:        "data-sources",
		model.EntityKindEphemeralResource: "ephemeral-resources",
		model.EntityKindListResource:      "list-resources",
		model.EntityKindAction:            "actions",
		model.EntityKindFunction:          "functions",
	}

	// TODO: same as above
	legacyDocsSubdirectory = map[model.EntityKind]string{
		model.EntityKindResource:          "r",
		model.EntityKindDataSource:        "d",
		model.EntityKindEphemeralResource: "ephemeral-resources",
		model.EntityKindListResource:      "list-resources",
		model.EntityKindAction:            "actions",
		model.EntityKindFunction:          "functions",
	}
)

//nolint:govet // Field ordering is intentional for readability, performance benefit of reordering negligible
type Config struct {
	RegistryFormat string             `hcl:"registry_format"`
	Provider       ProviderConfig     `hcl:"provider,block"`
	Integration    IntegrationConfig  `hcl:"integration,block"`
	Generation     *GenerationConfig  `hcl:"generation,block"`
	Templates      *TemplatesConfig   `hcl:"templates,block"`
	Development    *DevelopmentConfig `hcl:"development,block"`
	// Plugins        []PluginConfig     `hcl:"plugin,block"`
}

type ProviderConfig struct {
	Name string `hcl:"name"`
	Type string `hcl:"type"`
}

type IntegrationConfig struct {
	SDKv2     *FactoryConfig `hcl:"sdkv2,block"`
	Framework *FactoryConfig `hcl:"framework,block"`
}

type FactoryConfig struct {
	Package        string   `hcl:"package"`
	Factory        string   `hcl:"factory"`
	Arguments      []string `hcl:"arguments,optional"`
	RequireContext bool     `hcl:"require_context,optional"`
}

// GenerationConfig requires each output category to be deliberately enabled.
// A missing block is equivalent to every category being disabled.
type GenerationConfig struct {
	ProviderIndex      bool `hcl:"provider_index,optional"`
	Resources          bool `hcl:"resources,optional"`
	DataSources        bool `hcl:"data_sources,optional"`
	EphemeralResources bool `hcl:"ephemeral_resources,optional"`
	ListResources      bool `hcl:"list_resources,optional"`
	Actions            bool `hcl:"actions,optional"`
	Functions          bool `hcl:"functions,optional"`
}

type TemplatesConfig struct {
	Format             string `hcl:"format,optional"`
	TemplatesDirectory string `hcl:"templates_directory,optional"`
	ExamplesDirectory  string `hcl:"examples_directory,optional"`
	TFPluginDocsTypes  bool   `hcl:"tfplugindocs_types,optional"`
}

func (t TemplatesConfig) Validate() error {
	if t.Format == "" || slices.Contains(t.Formats(), t.Format) {
		return nil
	}

	return fmt.Errorf("unknown template `format` %q (expected one of %s)", t.Format, strings.Join(t.Formats(), ", "))
}

func (t TemplatesConfig) Formats() []string {
	return []string{FormatTFPluginDocs, FormatTFPluginDocsEnhanced, FormatReference}
}

// DevelopmentConfig is intentionally local-only. It lets a provider bridge use
// this checkout before pterodactylv2 has been published as a Go module.
// TODO: remove
type DevelopmentConfig struct {
	LocalModule string `hcl:"local_module"`
}

// TODO: future expansion, plugins to allow providers to load additional info req'd for custom templates
// type PluginConfig struct {
//	Name    string            `hcl:",label"`
//	Command []string          `hcl:"command"`
//	Stages  []string          `hcl:"stages"`
//	Timeout string            `hcl:"timeout,optional"`
//	Config  map[string]string `hcl:"config,optional"`
//}

func Load(path string) (*Config, error) {
	// TODO: allow config location overrides?
	if filepath.Clean(path) != DefaultConfigPath {
		return nil, fmt.Errorf("configuration must be loaded from %q", DefaultConfigPath)
	}

	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("stat: `%s` - run `pterodactyl init --provider-type <type>` to initialise a default configuration file: %w", path, err)
	}

	var cfg Config
	if err := hclsimple.DecodeFile(path, nil, &cfg); err != nil {
		return nil, err
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// ProviderTypes - TODO: this probably wants to live in `model`?
func ProviderTypes() []string {
	return []string{
		ProviderTypeFramework,
		ProviderTypeSDKv2,
		ProviderTypeMux,
	}
}

func (c *Config) Generates(kind model.EntityKind) bool {
	if c.Generation == nil {
		return false
	}

	switch kind {
	case model.EntityKindProvider:
		return c.Generation.ProviderIndex
	case model.EntityKindResource:
		return c.Generation.Resources
	case model.EntityKindDataSource:
		return c.Generation.DataSources
	case model.EntityKindEphemeralResource:
		return c.Generation.EphemeralResources
	case model.EntityKindListResource:
		return c.Generation.ListResources
	case model.EntityKindAction:
		return c.Generation.Actions
	case model.EntityKindFunction:
		return c.Generation.Functions
	default:
		return false
	}
}

func (c *Config) Validate() error {
	// TODO: make error msgs consistent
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

func (c *Config) DocumentationDirectory(path string) string {
	if c.RegistryFormat == RegistryFormatLegacy {
		return filepath.Join(path, "website", "docs")
	}
	return filepath.Join(path, "docs")
}

func (c *Config) EntityDirectory(kind model.EntityKind) string {
	if c.RegistryFormat == RegistryFormatLegacy {
		return legacyDocsSubdirectory[kind]
	}
	return docsSubdirectory[kind]
}
