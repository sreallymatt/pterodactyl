package templates

import (
	"cmp"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/sreallymatt/pterodactyl/internal/config"
)

const (
	DefaultTemplatesDirectory = ".pterodactyl/templates"
	TemplatePage              = "page"

	builtinDirectory = "builtin"
	builtinPrefix    = "builtin/"
	colocatedPrefix  = "colocated/"
	templateName     = "root"
	templateSuffix   = ".tmpl"
)

//go:embed builtin
var builtinTemplates embed.FS

type Engine struct {
	content           fs.FS
	templates         *template.Template
	providerTemplates map[string]struct{}
	options           config.TemplatesConfig
}

func New(options config.TemplatesConfig) (*Engine, error) {
	if options.Format == "" {
		options.Format = config.FormatTFPluginDocs // TODO: ensure default on config load so this doesn't have to be handled here
	}

	e := &Engine{
		options: options,
	}

	if options.TemplatesDirectory != "" {
		e.content = os.DirFS(options.TemplatesDirectory)
	}

	if err := e.load(); err != nil {
		return nil, err
	}

	return e, nil
}

func (e *Engine) load() error {
	base, err := e.layer(builtinTemplates, path.Join(builtinDirectory, e.options.Format), false)
	if err != nil {
		return err
	}

	selected := maps.Clone(base)
	for name, parsed := range base {
		// Duplicates parsed built-in templates given they may be overridden by providers/resources while still being required elsewhere
		selected[builtinPrefix+e.options.Format+"/"+name] = parsed
	}

	// if provideed with a templates override dir, layer overtop of the built-in templates
	if e.content != nil {
		layer, err := e.layer(e.content, ".", true)
		if err != nil {
			return err
		}

		maps.Copy(selected, layer)
		e.providerTemplates = make(map[string]struct{}, len(layer))
		for name := range layer {
			e.providerTemplates[name] = struct{}{}
		}
	}

	x := &execution{
		engine: e,
	}

	e.templates = template.New(templateName).Option("missingkey=error").Funcs(x.funcs())

	for name, t := range selected {
		if _, err := e.templates.AddParseTree(name, t.Tree); err != nil {
			return fmt.Errorf("loading template `%s`: %w", name, err)
		}
	}

	return nil
}

func (e *Engine) layer(files fs.FS, root string, fromProvider bool) (map[string]*template.Template, error) {
	files, err := fs.Sub(files, root)
	if err != nil {
		return nil, err
	}

	templates := make(map[string]*template.Template)

	err = fs.WalkDir(files, ".", func(filename string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() || !strings.HasSuffix(filename, templateSuffix) {
			return nil
		}

		name := strings.TrimSuffix(filename, templateSuffix)
		for _, prefix := range []string{builtinPrefix, colocatedPrefix} {
			if fromProvider && strings.HasPrefix(name, prefix) {
				return fmt.Errorf("%s: template namespace `%s` is reserved", filename, prefix)
			}
		}

		contents, err := fs.ReadFile(files, filename)
		if err != nil {
			return err
		}

		x := &execution{
			engine: e,
		}

		parsed, err := template.New(name).Funcs(x.funcs()).Parse(string(contents))
		if err != nil {
			return fmt.Errorf("parsing `%s`: %w", filename, err)
		}

		if len(parsed.Templates()) != 1 {
			return fmt.Errorf("%s: use one component per file instead of named definitions", filename)
		}

		templates[name] = parsed

		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("loading template directory %s: %w", root, err)
	}

	return templates, nil
}

func (e *Engine) Render(name string, context any) (string, error) {
	templates, err := e.templates.Clone()
	if err != nil {
		return "", err
	}

	x := &execution{
		engine:    e,
		templates: templates,
	}

	if page, ok := context.(*Page); ok && len(page.Colocated) > 0 {
		if err := x.loadColocated(page.Colocated); err != nil {
			return "", err
		}
	}

	templates.Funcs(x.funcs())

	return x.render(name, context)
}

func (e *Engine) colocated(directory string) (map[string]*template.Template, error) {
	root := filepath.Join(directory, cmp.Or(e.options.TemplatesDirectory, DefaultTemplatesDirectory))

	info, err := os.Stat(root)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && !info.IsDir()) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("stat: colocated templates directory `%s`: %w", root, err)
	}

	layer, err := e.layer(os.DirFS(root), ".", true)
	if err != nil {
		return nil, fmt.Errorf("layering colocated templates `%s`: %w", root, err)
	}

	return layer, nil
}
