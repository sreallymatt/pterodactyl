package framework

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/sreallymatt/pterodactyl/internal/model"
)

type Framework struct {
	Provider     provider.Provider
	ctx          context.Context
	ProviderName string
}

func NewExtractor(ctx context.Context, name string, p provider.Provider) *Framework {
	return &Framework{
		ProviderName: name,
		Provider:     p,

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

	schema, err := f.schema(f.Provider)
	if err != nil {
		return nil, fmt.Errorf("provider schema: %w", err)
	}

	// TODO: type switch instead of conditionals?
	result.Configuration = f.attributes(schema, nil)
	for _, factory := range f.Provider.Resources(f.ctx) {
		entity := factory()

		entityName, err := f.name(entity, f.ProviderName)
		if err != nil {
			return nil, err
		}
		result.Resources[entityName], err = f.entity(model.EntityKindResource, entityName, entity)
		if err != nil {
			return nil, fmt.Errorf("resource %q: %w", entityName, err)
		}
	}

	for _, factory := range f.Provider.DataSources(f.ctx) {
		entity := factory()
		entityName, err := f.name(entity, f.ProviderName)
		if err != nil {
			return nil, err
		}
		result.DataSources[entityName], err = f.entity(model.EntityKindDataSource, entityName, entity)
		if err != nil {
			return nil, fmt.Errorf("data source %q: %w", entityName, err)
		}
	}

	if p, ok := f.Provider.(provider.ProviderWithEphemeralResources); ok {
		for _, factory := range p.EphemeralResources(f.ctx) {
			entity := factory()
			entityName, err := f.name(entity, f.ProviderName)
			if err != nil {
				return nil, err
			}
			result.EphemeralResources[entityName], err = f.entity(model.EntityKindEphemeralResource, entityName, entity)
			if err != nil {
				return nil, fmt.Errorf("ephemeral resource %q: %w", entityName, err)
			}
		}
	}

	if p, ok := f.Provider.(provider.ProviderWithListResources); ok {
		for _, factory := range p.ListResources(f.ctx) {
			entity := factory()
			entityName, err := f.name(entity, f.ProviderName)
			if err != nil {
				return nil, err
			}
			result.ListResources[entityName], err = f.entity(model.EntityKindListResource, entityName, entity)
			if err != nil {
				return nil, fmt.Errorf("list resource %q: %w", entityName, err)
			}
		}
	}

	if p, ok := f.Provider.(provider.ProviderWithActions); ok {
		for _, factory := range p.Actions(f.ctx) {
			entity := factory()
			entityName, err := f.name(entity, f.ProviderName)
			if err != nil {
				return nil, err
			}
			result.Actions[entityName], err = f.entity(model.EntityKindAction, entityName, entity)
			if err != nil {
				return nil, fmt.Errorf("action %q: %w", entityName, err)
			}
		}
	}

	return result, nil
}

func (f *Framework) entity(kind model.EntityKind, name string, entity any) (*model.Entity, error) {
	schema, err := f.schema(entity)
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

	// TODO: does this want to be run for specific Kinds only?
	f.timeouts(schema, result)

	return result, nil
}
