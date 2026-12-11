package framework

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/sreallymatt/pterodactyl/internal/config"
	"github.com/sreallymatt/pterodactyl/internal/model"
)

type Framework struct {
	Provider     provider.Provider
	Generates    func(model.EntityKind) bool
	ctx          context.Context
	ProviderName string
}

func NewExtractor(ctx context.Context, cfg *config.Config, p provider.Provider) *Framework {
	return &Framework{
		ProviderName: cfg.Provider.Name,
		Provider:     p,
		Generates:    cfg.Generates,

		ctx: ctx,
	}
}

// TODO: revisit framework extraction?
// this uses a bunch of reflection because the alternative is implementing extractors per kind :( (e.g. resource, data source, ephemeral resource, etc.)

func (f *Framework) Extract() (*model.Provider, error) {
	if f.Provider == nil {
		return nil, errors.New("provider is nil")
	}

	result := model.NewProvider(f.ProviderName)

	if f.Generates(model.EntityKindProvider) {
		schema, err := f.schema(model.EntityKindProvider, f.Provider)
		if err != nil {
			return nil, fmt.Errorf("provider schema: %w", err)
		}

		result.Configuration = f.attributes(schema, nil)
	}

	if f.Generates(model.EntityKindResource) {
		for _, function := range f.Provider.Resources(f.ctx) {
			entity := function()

			entityName, err := f.name(model.EntityKindResource, entity, f.ProviderName)
			if err != nil {
				return nil, err
			}
			result.Resources[entityName], err = f.entity(model.EntityKindResource, entityName, entity)
			if err != nil {
				return nil, fmt.Errorf("resource %q: %w", entityName, err)
			}
		}
	}

	if f.Generates(model.EntityKindDataSource) {
		for _, function := range f.Provider.DataSources(f.ctx) {
			entity := function()
			entityName, err := f.name(model.EntityKindDataSource, entity, f.ProviderName)
			if err != nil {
				return nil, err
			}
			result.DataSources[entityName], err = f.entity(model.EntityKindDataSource, entityName, entity)
			if err != nil {
				return nil, fmt.Errorf("data source %q: %w", entityName, err)
			}
		}
	}

	// TODO: type switch instead of conditionals?
	if p, ok := f.Provider.(provider.ProviderWithEphemeralResources); ok && f.Generates(model.EntityKindEphemeralResource) {
		for _, function := range p.EphemeralResources(f.ctx) {
			entity := function()
			entityName, err := f.name(model.EntityKindEphemeralResource, entity, f.ProviderName)
			if err != nil {
				return nil, err
			}
			result.EphemeralResources[entityName], err = f.entity(model.EntityKindEphemeralResource, entityName, entity)
			if err != nil {
				return nil, fmt.Errorf("ephemeral resource %q: %w", entityName, err)
			}
		}
	}

	if p, ok := f.Provider.(provider.ProviderWithListResources); ok && f.Generates(model.EntityKindListResource) {
		for _, function := range p.ListResources(f.ctx) {
			entity := function()
			entityName, err := f.name(model.EntityKindListResource, entity, f.ProviderName)
			if err != nil {
				return nil, err
			}
			result.ListResources[entityName], err = f.entity(model.EntityKindListResource, entityName, entity)
			if err != nil {
				return nil, fmt.Errorf("list resource %q: %w", entityName, err)
			}
		}
	}

	if p, ok := f.Provider.(provider.ProviderWithActions); ok && f.Generates(model.EntityKindAction) {
		for _, function := range p.Actions(f.ctx) {
			entity := function()
			entityName, err := f.name(model.EntityKindAction, entity, f.ProviderName)
			if err != nil {
				return nil, err
			}
			result.Actions[entityName], err = f.entity(model.EntityKindAction, entityName, entity)
			if err != nil {
				return nil, fmt.Errorf("action %q: %w", entityName, err)
			}
		}
	}

	if p, ok := f.Provider.(provider.ProviderWithFunctions); ok && f.Generates(model.EntityKindFunction) {
		for _, function := range p.Functions(f.ctx) {
			entity := function()
			entityName, err := f.name(model.EntityKindFunction, entity, f.ProviderName)
			if err != nil {
				return nil, err
			}
			result.Functions[entityName], err = f.entity(model.EntityKindFunction, entityName, entity)
			if err != nil {
				return nil, fmt.Errorf("function %q: %w", entityName, err)
			}
		}
	}

	// TODO: state stores

	return result, nil
}

func (f *Framework) entity(kind model.EntityKind, name string, entity any) (*model.Entity, error) {
	if kind == model.EntityKindFunction {
		return f.function(name, entity)
	}

	schema, err := f.schema(kind, entity)
	if err != nil {
		return nil, err
	}

	result := &model.Entity{
		Kind:        kind,
		Name:        name,
		Description: f.schemaDescription(schema),
		Attributes:  f.attributes(schema, nil),
	}

	if kind == model.EntityKindResource {
		if _, supported := entity.(resource.ResourceWithImportState); supported {
			result.Import = &model.Import{}
		}
	}

	f.timeouts(schema, result)

	return result, nil
}
