package config

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

//go:embed templates/default.tmpl
var defaultConfigTemplate string

type DefaultConfig struct {
	ProviderName string
	ProviderType string
	LocalModule  string // TODO: remove
	Factories    map[string]FactoryConfig
}

func (d DefaultConfig) Generate(path string, force bool) error {
	content, err := d.template()
	if err != nil {
		return fmt.Errorf("templating default config: %w", err)
	}

	if missing := d.MissingFactories(); len(missing) > 0 {
		fmt.Fprintf(os.Stderr, "warning: unable to discover provider initialization for supported SDK/Framework registrations. Fill in the placeholders for missing types (%s) in %s\n", strings.Join(missing, ", "), path)
	}

	if err := d.write(content, path, force); err != nil {
		return fmt.Errorf("writing default config: %w", err)
	}

	return nil
}

// MissingFactories lists the requested implementations discovery did not resolve.
func (d DefaultConfig) MissingFactories() []string {
	kinds := []string{d.ProviderType}
	if d.ProviderType == ProviderTypeMux {
		kinds = []string{ProviderTypeSDKv2, ProviderTypeFramework}
	}

	var missing []string
	for _, kind := range kinds {
		if _, ok := d.Factories[kind]; !ok {
			missing = append(missing, kind)
		}
	}
	return missing
}

// template templates a config with defaults and the discovered provider implementation
func (d DefaultConfig) template() ([]byte, error) {
	funcMap := template.FuncMap{
		"quote": func(s string) string { return fmt.Sprintf("%q", s) },
		"quoteSlice": func(ss []string) string {
			quoted := make([]string, len(ss))
			for i, s := range ss {
				quoted[i] = fmt.Sprintf("%q", s)
			}
			return "[" + strings.Join(quoted, ", ") + "]"
		},
	}

	tmpl, err := template.New("default.tmpl").Funcs(funcMap).Parse(defaultConfigTemplate)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, d); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// write writes the generated config to the filesystem at the specified path
func (d DefaultConfig) write(content []byte, path string, force bool) error {
	if _, err := os.Stat(path); err == nil && !force {
		return fmt.Errorf("an existing config was found at path %q (use --force to overwrite)", path)
	} else if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("checking for existing config at path %q: %w", path, err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("creating config directory at path %q: %w", filepath.Dir(path), err)
	}

	return os.WriteFile(path, content, 0o600)
}
