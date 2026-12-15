package templates

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"text/template"

	"github.com/sreallymatt/pterodactyl/internal/model"
)

const maxRenderDepth = 25

type execution struct {
	engine    *Engine
	templates *template.Template
	colocated map[string]struct{}
	scope     scope
	format    string
	depth     int
}

func (x *execution) loadColocated(directories []string) error {
	x.colocated = make(map[string]struct{})
	for _, directory := range slices.Backward(directories) {
		layer, err := x.engine.colocated(directory)
		if err != nil {
			return err
		}

		for name, parsed := range layer {
			name = colocatedPrefix + name
			if _, err := x.templates.AddParseTree(name, parsed.Tree); err != nil {
				return fmt.Errorf("loading colocated template `%s`: %w", name, err)
			}

			x.colocated[name] = struct{}{}
		}
	}

	return nil
}

func (x *execution) provided(candidate string) bool {
	if _, exists := x.colocated[candidate]; exists {
		return true
	}

	_, exists := x.engine.providerTemplates[candidate]
	return exists
}

// TODO: consider exposing general use template funcs defined by masterminds/sprig?
func (x *execution) funcs() template.FuncMap {
	return template.FuncMap{
		"add":                   func(a, b int) int { return a + b }, // TODO: make non-anon func (/set of funcs for arithmetic?)
		"anchor":                (*Entry).Anchor,
		"appendSuffix":          appendSuffix,
		"code":                  code,
		"codeEach":              codeEach,
		"computedOnly":          Entries.ComputedOnly,
		"constraintText":        constraintText,
		"continuation":          continuation,
		"indent":                indent,
		"inputs":                Entries.Inputs,
		"join":                  strings.Join,
		"lines":                 lines,
		"link":                  (*Entry).Link,
		"lower":                 strings.ToLower,
		"nested":                Entries.Nested,
		"optional":              Entries.Optional,
		"oxfordComma":           oxfordComma,
		"paragraphs":            paragraphs,
		"pinFirst":              Entries.PinFirst,
		"plain":                 plain,
		"quote":                 strconv.Quote,
		"readOnly":              Entries.ReadOnly,
		"render":                x.render,
		"renderEntries":         x.renderEntries,
		"renderEntryParagraphs": x.renderEntryParagraphs,
		"renderOptional":        x.renderOptional,
		"required":              Entries.Required,
		"singleLine":            singleLine,
		"sortByName":            Entries.SortByName,
		"trimSpace":             strings.TrimSpace,
		"typeName":              x.typeName,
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
	parts, err := x.renderEach(name, entries)
	if err != nil {
		return "", err
	}

	return lines(parts...), nil
}

func (x *execution) renderEntryParagraphs(name string, entries Entries) (string, error) {
	parts, err := x.renderEach(name, entries)
	if err != nil {
		return "", err
	}

	return paragraphs(parts...), nil
}

func (x *execution) renderEach(name string, entries Entries) ([]string, error) {
	parts := make([]string, 0, len(entries))
	for _, entry := range entries {
		part, err := x.render(name, entry)
		if err != nil {
			return nil, err
		}

		parts = append(parts, part)
	}

	return parts, nil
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

		for _, candidate := range append(x.scope.colocatedCandidates(name), candidates...) {
			if x.provided(candidate) {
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
