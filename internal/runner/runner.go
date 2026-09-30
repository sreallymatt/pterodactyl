package runner

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"github.com/sreallymatt/pterodactyl/internal/config"
)

const (
	Path = ".pterodactyl/.runner/main.go"
)

//go:embed main.go.tmpl
var mainTemplate string

type Runner struct {
	SDKv2     *Factory
	Framework *Factory
}

func NewRunner(cfg *config.Config) (*Runner, error) {
	r := &Runner{}

	if cfg.Integration.SDKv2 != nil {
		factory := cfg.Integration.SDKv2
		if factory.Package == "" || factory.Factory == "" {
			return nil, fmt.Errorf("both `integration.sdkv2.package` and `integration.sdkv2.factory` must be set in config") // TODO: config error
		}

		r.SDKv2 = &Factory{
			Package:        factory.Package,
			Factory:        factory.Factory,
			RequireContext: factory.RequireContext,
		}
	}

	if cfg.Integration.Framework != nil {
		factory := cfg.Integration.Framework
		if factory.Package == "" || factory.Factory == "" {
			return nil, fmt.Errorf("both `integration.framework.package` and `integration.framework.factory` must be set in config") // TODO: config error
		}

		r.Framework = &Factory{
			Package:        factory.Package,
			Factory:        factory.Factory,
			RequireContext: factory.RequireContext,
			Arguments:      factory.Arguments,
		}
	}

	if r.SDKv2 == nil && r.Framework == nil {
		return nil, fmt.Errorf("configure integration.sdkv2 and/or integration.framework before generating documentation") // TODO: config error
	}

	return r, nil
}

// TODO: rename / better name?
type Factory struct {
	Package        string
	Factory        string
	RequireContext bool     // TODO: rename RequireContext
	Arguments      []string // TODO: rename AdditionalArguments?
}

func (r *Runner) Template() ([]byte, error) {
	tmpl, err := template.New("main.go").Parse(mainTemplate)
	if err != nil {
		return nil, fmt.Errorf("parsing runner template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, r); err != nil {
		return nil, fmt.Errorf("executing runner template: %w", err)
	}
	return buf.Bytes(), nil
}

func (r *Runner) Write() error {
	rTemplate, err := r.Template()
	if err != nil {
		return fmt.Errorf("templating runner file: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(Path), 0o700); err != nil {
		return fmt.Errorf("creating directory: %w", err)
	}

	if err := os.WriteFile(Path, rTemplate, 0o600); err != nil {
		return fmt.Errorf("writing runner template: %w", err)
	}

	return nil
}

func (r *Runner) Cleanup() error {
	errs := make([]error, 0)

	for _, p := range []string{Path, filepath.Dir(Path)} {
		if err := os.Remove(p); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("cleaning up runner: %s", errors.Join(errs...))
	}

	return nil
}
