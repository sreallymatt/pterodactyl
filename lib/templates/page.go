package templates

import (
	"fmt"
	"slices"

	"github.com/sreallymatt/pterodactyl/internal/model"
)

// Page is the context for page and schema components.
type Page struct {
	Entity               *model.Entity
	ImportCommand        *Example
	ImportIDConfig       *Example
	ImportIdentityConfig *Example
	Invocation           *Example
	Provider             string
	RegistryFormat       string
	TitleKind            string
	Description          string
	Entries              Entries
	Examples             []Example
}

func NewPage(provider, registryFormat string, entity *model.Entity) *Page {
	p := &Page{
		Provider:       provider,
		RegistryFormat: registryFormat,
		Entity:         entity,
		TitleKind:      entity.Kind.Title(),
		Description:    entity.Description,
	}

	if p.Description == "" {
		p.Description = fmt.Sprintf("Documentation for %s.", entity.Name)
	}

	p.Entries = p.entries(entity.Attributes, nil)

	return p
}

func (p *Page) HasStaticImport() bool {
	return p.ImportCommand != nil || p.ImportIDConfig != nil || p.ImportIdentityConfig != nil
}

func (p *Page) entries(attributes *model.Attributes, parent *Entry) Entries {
	if attributes == nil {
		return nil
	}

	entries := make(Entries, 0, len(attributes.Items))
	for _, attr := range attributes.Items {
		entry := &Entry{
			Schema:     attr,
			Entity:     p.Entity,
			Provider:   p.Provider,
			Parent:     parent,
			Appearance: AppearanceCombined,
		}

		if parent != nil {
			entry.Path = slices.Clone(parent.Path)
			entry.Depth = parent.Depth + 1
		}

		entry.Path = append(entry.Path, attr.Name)
		entry.ReadOnly = (attr.Computed && !attr.Optional && !attr.Required) || (parent != nil && parent.ReadOnly) // 2nd condition accounts for schemas that define nested fields with Optional/Required while ancestor (any level) is Computed only, this would result in nested fields that are also read-only even though schema does not define them that way
		entry.Children = p.entries(attr.Nested, entry)

		entries = append(entries, entry)
	}

	return entries.SortByName()
}

func (p *Page) EntriesWithoutTimeout() Entries {
	return p.Entries.selectEntries(func(entry *Entry) bool {
		return entry.Name() != p.Entity.TimeoutsAttribute
	})
}

func (p *Page) Timeouts() []*Timeout {
	timeouts := make([]*Timeout, 0, len(p.Entity.Timeouts))
	for _, timeout := range p.Entity.Timeouts {
		timeouts = append(timeouts, &Timeout{
			Schema: timeout,
			Page:   p,
		})
	}

	return timeouts
}

func (p *Page) ImportID() string {
	if p.Entity.Import != nil && p.Entity.Import.ExampleID != "" {
		return p.Entity.Import.ExampleID
	}

	return "<resource-id>"
}
