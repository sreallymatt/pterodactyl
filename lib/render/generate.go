package render

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/sreallymatt/pterodactyl/internal/colocate"
	"github.com/sreallymatt/pterodactyl/internal/config"
	"github.com/sreallymatt/pterodactyl/internal/fileutils"
	"github.com/sreallymatt/pterodactyl/internal/filter"
	"github.com/sreallymatt/pterodactyl/internal/model"
	"github.com/sreallymatt/pterodactyl/internal/templates"
)

const (
	ModeGenerate = "generate"

	markdownSuffix       = ".md"
	markdownSuffixLegacy = ".html.markdown"
	providerIndexName    = "index"
)

type generator struct {
	config    *config.Config
	provider  *model.Provider
	templates *templates.Engine
	colocated *colocate.Resolver
	filter    *filter.Filter
}

func generate(cfg *config.Config, p *model.Provider, f *filter.Filter) error {
	engine, err := templates.New(*cfg.Templates)
	if err != nil {
		return err
	}

	g := &generator{
		config:    cfg,
		provider:  p,
		templates: engine,
		filter:    f,
	}

	if len(cfg.Templates.ColocationPaths) != 0 {
		g.colocated = colocate.New(p.Name, cfg.Templates.ColocationPaths, []string{
			cmp.Or(cfg.Templates.TemplatesDirectory, templates.DefaultTemplatesDirectory),
			cmp.Or(cfg.Templates.ExamplesDirectory, templates.DefaultExamplesDirectory),
		})
	}

	return g.generate()
}

func (g *generator) generate() error {
	written := 0

	if g.config.Generates(model.EntityKindProvider) && g.filter.Matches(model.EntityKindProvider, g.provider.Name) {
		entity := &model.Entity{
			Kind:       model.EntityKindProvider,
			Name:       g.provider.Name,
			Attributes: g.provider.Configuration,
		}

		if err := g.write(entity); err != nil {
			return err
		}
		written++
	}

	for _, kind := range model.NestedEntityKinds {
		if !g.config.Generates(kind) {
			continue
		}

		entities := g.provider.Entities(kind)
		for _, name := range slices.Sorted(maps.Keys(entities)) {
			if !g.filter.Matches(kind, name) {
				continue
			}

			if err := g.write(entities[name]); err != nil {
				return err
			}
			written++
		}
	}

	if g.filter.Active() && written == 0 {
		return errors.New("entity selection matched no enabled entities")
	}

	return nil
}

// TODO: does more than write, nmot sure what a more accurate name would be, revisit
func (g *generator) write(entity *model.Entity) error {
	view := templates.NewPage(g.provider.Name, g.config.RegistryFormat, entity)

	if g.colocated != nil {
		directories, err := g.colocated.Resolve(entity)
		if err != nil {
			return fmt.Errorf("resolving co-located directories: %w", err)
		}
		view.Colocated = directories
	}

	if err := view.LoadExamples(g.config.Templates.ExamplesDirectory); err != nil {
		return fmt.Errorf("loading examples: %w", err)
	}

	contents, err := g.templates.Render(templates.TemplatePage, view)
	if err != nil {
		return err
	}

	path := g.path(entity)
	if err := fileutils.WriteFile(path, contents); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}

	return nil
}

func (g *generator) path(entity *model.Entity) string {
	suffix := markdownSuffix
	if g.config.RegistryFormat == config.RegistryFormatLegacy {
		suffix = markdownSuffixLegacy
	}

	root := g.config.DocumentationDirectory(".")
	if entity.Kind == model.EntityKindProvider {
		return filepath.Join(root, providerIndexName+suffix)
	}

	return filepath.Join(root, g.config.EntityDirectory(entity.Kind), strings.TrimPrefix(entity.Name, g.provider.Name+"_")+suffix)
}
