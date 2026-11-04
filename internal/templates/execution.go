package templates

import (
	"fmt"
	"strconv"
	"strings"
	"text/template"

	"github.com/sreallymatt/pterodactyl/internal/model"
)

const maxRenderDepth = 25

type execution struct {
	engine    *Engine
	templates *template.Template
	scope     scope
	format    string
	depth     int
}

// TODO: consider exposing general use template funcs defined by masterminds/sprig?
func (x *execution) funcs() template.FuncMap {
	return template.FuncMap{
		"anchor":         (*Entry).Anchor,
		"appendSuffix":   appendSuffix,
		"code":           code,
		"computedOnly":   Entries.ComputedOnly,
		"possibleValues": possibleValues,
		"constraintText": constraintText,
		"continuation":   continuation,
		"indent":         indent,
		"inputs":         Entries.Inputs,
		"join":           strings.Join,
		"lines":          lines,
		"link":           (*Entry).Link,
		"nested":         Entries.Nested,
		"optional":       Entries.Optional,
		"paragraphs":     paragraphs,
		"pinFirst":       Entries.PinFirst,
		"plain":          plain,
		"quote":          strconv.Quote,
		"readOnly":       Entries.ReadOnly,
		"render":         x.render,
		"renderEntries":  x.renderEntries,
		"renderOptional": x.renderOptional,
		"required":       Entries.Required,
		"singleLine":     singleLine,
		"sortByName":     Entries.SortByName,
		"trimSpace":      strings.TrimSpace,
		"typeName":       x.typeName,
	}
}

func (x *execution) typeName(value string) string {
	value = model.TypeName(value)

	if x.engine.options.TFPluginDocsTypes {
		return tfpluginDocsType(value)
	}

	return value
}

func (x *execution) renderEntries(name string, entries Entries) (string, error) {
	parts := make([]string, 0, len(entries))
	for _, entry := range entries {
		part, err := x.render(name, entry)
		if err != nil {
			return "", err
		}

		parts = append(parts, part)
	}

	return paragraphs(parts...), nil
}

func (x *execution) render(name string, context any) (string, error) {
	return x.renderTemplate(name, context, false)
}

func (x *execution) renderOptional(name string, context any) (string, error) {
	return x.renderTemplate(name, context, true)
}

func (x *execution) renderTemplate(component string, context any, optional bool) (string, error) {
	if x.depth >= maxRenderDepth {
		return "", fmt.Errorf("template %q: maximum render depth %d exceeded", component, maxRenderDepth)
	}

	previous := x.scope
	previousFormat := x.format

	x.scope = x.scope.with(context)

	if x.format == "" {
		x.format = x.engine.options.Format
	}

	if remainder, explicit := strings.CutPrefix(component, builtinPrefix); explicit {
		x.format, _, _ = strings.Cut(remainder, "/")
	}

	defer func() {
		// restore rendering options
		x.scope = previous
		x.format = previousFormat
	}()

	resolved, err := x.resolveTemplateName(component)
	if err != nil {
		// if optional we won't error out to allow for optional sections, e.g. AzureAD with API Permissions that apply to most but not all docs
		if optional {
			return "", nil
		}

		return "", fmt.Errorf("rendering %q: %w", component, err)
	}

	x.depth++
	defer func() {
		x.depth--
	}()

	var output strings.Builder
	if err := x.templates.ExecuteTemplate(&output, resolved, context); err != nil {
		location := ""
		switch view := context.(type) {
		case *Entry:
			location = view.Location()
		case *Page:
			location = string(view.Entity.Kind) + "." + view.Entity.Name
		}

		return "", fmt.Errorf("rendering %q (%s): %w", resolved, location, err)
	}

	return output.String(), nil
}

func (x *execution) resolveTemplateName(names ...string) (string, error) {
	for _, name := range names {
		if strings.HasPrefix(name, builtinPrefix) {
			if x.templates.Lookup(name) != nil {
				return name, nil
			}

			continue
		}

		candidates := x.scope.candidates(name)
		for _, candidate := range candidates {
			// check provider defined templates
			if _, exists := x.engine.providerTemplates[candidate]; exists {
				return candidate, nil
			}
		}

		for _, candidate := range candidates {
			// fallback to builtins
			builtin := builtinPrefix + x.format + "/" + candidate
			if x.templates.Lookup(builtin) != nil {
				return builtin, nil
			}
		}
	}

	return "", fmt.Errorf("none of the templates %q exist", names)
}
