package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/hashicorp/hcl/v2/hclsimple"
)

const (
	// TODO: review visibility for each of these
	FormatTFPluginDocs         = "tfplugindocs"
	FormatTFPluginDocsEnhanced = "tfplugindocs-enhanced"
	FormatFlat                 = "flat"

	ProviderTypeFramework = "framework"
	ProviderTypeSDKv2     = "sdkv2"
	ProviderTypeMux       = "mux"

	RegistryFormatDocs   = "docs"   // `docs/` with `.md` suffixes
	RegistryFormatLegacy = "legacy" // `website/docs/` structure with `.html.markdown` suffixes

	defaultConfigDirectory = ".pterodactyl"
	defaultConfigFileName  = "config.hcl"
)

var DefaultConfigPath = filepath.Join(defaultConfigDirectory, defaultConfigFileName)

//nolint:govet // Field ordering is intentional for readability, performance benefit of reordering negligible
type Config struct {
	RegistryFormat string             `hcl:"registry_format"`
	Provider       ProviderConfig     `hcl:"provider,block"`
	Integration    IntegrationConfig  `hcl:"integration,block"`
	Generation     *GenerationConfig  `hcl:"generation,block"`
	Extraction     *ExtractionConfig  `hcl:"extraction,block"`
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

type ExtractionConfig struct {
	SDKv2Validators bool `hcl:"sdkv2_validators,optional"`
}

type TemplatesConfig struct {
	Format             string `hcl:"format,optional"`
	TemplatesDirectory string `hcl:"templates_directory,optional"`
	ExamplesDirectory  string `hcl:"examples_directory,optional"`
	TFPluginDocsTypes  bool   `hcl:"tfplugindocs_types,optional"`

	// ColocationPaths opts in to templates and examples that live alongside the code defining an entity.
	//
	// Each entry is a glob, relative to the working directory, containing `{name}` and/or `{short_name}` that locates an
	// entity's directory. `templates_directory` and `examples_directory` are then also resolved relative to that directory.
	// Colocated templates take precedence over `templates_directory` (falling back to it, then builtins, for anything not
	// colocated). Colocated examples replace only the central examples for that same entity (`examples_directory/<short_name>`),
	// examples for every other entity are unaffected.
	ColocationPaths []string `hcl:"colocation_paths,optional"`
}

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
