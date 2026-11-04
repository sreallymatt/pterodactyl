package config

import (
	"path/filepath"

	"github.com/sreallymatt/pterodactyl/internal/model"
)

var (
	docsSubdirectory = map[model.EntityKind]string{
		model.EntityKindResource:          "resources",
		model.EntityKindDataSource:        "data-sources",
		model.EntityKindEphemeralResource: "ephemeral-resources",
		model.EntityKindListResource:      "list-resources",
		model.EntityKindAction:            "actions",
		model.EntityKindFunction:          "functions",
	}
	legacyDocsSubdirectory = map[model.EntityKind]string{
		model.EntityKindResource:          "r",
		model.EntityKindDataSource:        "d",
		model.EntityKindEphemeralResource: "ephemeral-resources",
		model.EntityKindListResource:      "list-resources",
		model.EntityKindAction:            "actions",
		model.EntityKindFunction:          "functions",
	}
)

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
