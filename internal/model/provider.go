package model

import "github.com/hashicorp/hcl/v2"

type Provider struct {
	Name               string
	Configuration      *Attributes
	Resources          map[string]*Entity
	DataSources        map[string]*Entity
	EphemeralResources map[string]*Entity
	ListResources      map[string]*Entity
	Actions            map[string]*Entity
	Functions          map[string]*Entity
	Diagnostics        []hcl.Diagnostic
}

func (p *Provider) Entities(kind EntityKind) map[string]*Entity {
	switch kind {
	case EntityKindResource:
		return p.Resources
	case EntityKindDataSource:
		return p.DataSources
	case EntityKindEphemeralResource:
		return p.EphemeralResources
	case EntityKindListResource:
		return p.ListResources
	case EntityKindAction:
		return p.Actions
	case EntityKindFunction:
		return p.Functions
	default:
		return nil
	}
}

func NewProvider(name string) *Provider {
	return &Provider{
		Name:               name,
		Resources:          make(map[string]*Entity),
		DataSources:        make(map[string]*Entity),
		EphemeralResources: make(map[string]*Entity),
		ListResources:      make(map[string]*Entity),
		Actions:            make(map[string]*Entity),
		Functions:          make(map[string]*Entity),
	}
}

// Merge combines an SDKv2 and Framework provider (SDKv2 and Framework) in muxed provider scenarios
// `p` is used as the base and `additional` is merged into it.
func (p *Provider) Merge(additional *Provider) {
	if p.Configuration == nil || len(p.Configuration.Items) == 0 {
		p.Configuration = additional.Configuration
	}

	for name, entity := range additional.Resources {
		if _, exists := p.Resources[name]; !exists {
			p.Resources[name] = entity
		}
	}

	for name, entity := range additional.DataSources {
		if _, exists := p.DataSources[name]; !exists {
			p.DataSources[name] = entity
		}
	}

	for name, entity := range additional.EphemeralResources {
		p.EphemeralResources[name] = entity
	}

	for name, entity := range additional.ListResources {
		p.ListResources[name] = entity
	}

	for name, entity := range additional.Actions {
		p.Actions[name] = entity
	}

	for name, entity := range additional.Functions {
		p.Functions[name] = entity
	}

	// TODO: either remove since unused or expose diag errors/warnings
	p.Diagnostics = append(p.Diagnostics, additional.Diagnostics...)
}
