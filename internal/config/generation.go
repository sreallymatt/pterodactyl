package config

import "github.com/sreallymatt/pterodactyl/internal/model"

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
