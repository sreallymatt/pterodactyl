package templates

import (
	"path"
	"strings"

	"github.com/sreallymatt/pterodactyl/internal/model"
)

const (
	fieldDirectory = "field"
	entryPrefix    = "entry/"
)

// handles overrides for templates: entity-specific field -> entity-specific component -> kind-specific field -> kind-specific component -> global field -> global component -> (repeat flow for builtins)
// field: a property within a resource/datasource/etc. (entity). This only applies when rendering `entry/...` with entry context.
// component: a template (e.g. `page.tmpl`, `entry/description.tmpl`
//
// entity-specific: an override for a specific entity (e.g. `resource/resource_group/page.tmpl`, note that the provider prefix is stripped, this would represent `azurerm_resource_group`)
// kind-specific: an override for a specific kind (e.g. resource/page.tmpl, an override that applies to all resources)
// global: applies across all entity kinds (e.g. page.tmpl)

type scope struct {
	entity   *model.Entity
	entry    *Entry
	provider string
}

func (s scope) with(context any) scope {
	switch view := context.(type) {
	case *Page:
		return scope{
			entity:   view.Entity,
			provider: view.Provider,
		}
	case *Entry:
		return scope{
			entity:   view.Entity,
			entry:    view,
			provider: view.Provider,
		}
	case *Timeout:
		return scope{
			entity:   view.Page.Entity,
			provider: view.Page.Provider,
		}
	case Entries:
		s.entry = nil
		if len(view) > 0 {
			s.entity = view[0].Entity
			s.provider = view[0].Provider
		}
	}

	return s
}

func (s scope) prefixes() []string {
	if s.entity == nil {
		return []string{""}
	}

	return []string{path.Join(string(s.entity.Kind), s.shortName()), string(s.entity.Kind), ""}
}

func (s scope) shortName() string {
	name := s.entity.Name
	if s.provider != "" && s.entity.Kind != model.EntityKindProvider && s.entity.Kind != model.EntityKindFunction {
		name = strings.TrimPrefix(name, s.provider+"_")
	}

	return name
}

func (s scope) candidates(name string) []string {
	var candidates []string
	for _, prefix := range s.prefixes() {
		if s.entry != nil && strings.HasPrefix(name, entryPrefix) {
			field := path.Join(s.entry.Path...)
			part := strings.TrimPrefix(name, entryPrefix)

			candidates = append(candidates, path.Join(prefix, fieldDirectory, field, part))
		}

		candidates = append(candidates, path.Join(prefix, name))
	}

	return candidates
}
