package runner

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"text/template"

	"github.com/sreallymatt/pterodactyl/internal/config"
	"github.com/sreallymatt/pterodactyl/internal/filter"
)

const (
	Path = ".pterodactyl/.runner/main.go"

	binaryName           = "runner"
	goosWindows          = "windows"
	goosWindowsExtension = ".exe"
)

//go:embed templates/main.go.tmpl
var mainTemplate string

type Runner struct {
	SDKv2     *Factory
	Framework *Factory
	Selection filter.Selection
}

func New(cfg *config.Config) (*Runner, error) {
	r := &Runner{}

	if cfg.Integration.SDKv2 != nil {
		factory := cfg.Integration.SDKv2
		if factory.Package == "" || factory.Factory == "" {
			return nil, errors.New("both `integration.sdkv2.package` and `integration.sdkv2.factory` must be set in config") // TODO: config error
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
			return nil, errors.New("both `integration.framework.package` and `integration.framework.factory` must be set in config") // TODO: config error
		}

		r.Framework = &Factory{
			Package:        factory.Package,
			Factory:        factory.Factory,
			RequireContext: factory.RequireContext,
			Arguments:      factory.Arguments,
		}
	}

	if r.SDKv2 == nil && r.Framework == nil {
		return nil, errors.New("configure integration.sdkv2 and/or integration.framework before generating documentation") // TODO: config error
	}

	return r, nil
}

func (*Runner) BinaryPath() string {
	name := binaryName
	if runtime.GOOS == goosWindows {
		name += goosWindowsExtension
	}
	return filepath.Join(filepath.Dir(Path), name)
}

// Factory - TODO: rename / better name?
type Factory struct {
	Package        string
	Factory        string
	Arguments      []string
	RequireContext bool
}

func (r *Runner) Template() ([]byte, error) {
	tmpl, err := template.New("main.go").Funcs(template.FuncMap{"quote": strconv.Quote}).Parse(mainTemplate)
	if err != nil {
		return nil, fmt.Errorf("parsing runner template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, r); err != nil {
		return nil, fmt.Errorf("executing runner template: %w", err)
	}
	result, err := format.Source(buf.Bytes())
	if err != nil {
		return nil, fmt.Errorf("formatting runner source: %w", err)
	}

	return result, nil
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

	for _, p := range []string{r.BinaryPath(), Path, filepath.Dir(Path)} {
		if err := os.Remove(p); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("cleaning up runner: %w", errors.Join(errs...))
	}

	return nil
}
