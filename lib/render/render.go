package render

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/sreallymatt/pterodactyl/internal/config"
	"github.com/sreallymatt/pterodactyl/internal/extract/provider"
	"github.com/sreallymatt/pterodactyl/internal/filter"
	"github.com/sreallymatt/pterodactyl/internal/model"
)

func Generate(ctx context.Context, options Options) error {
	path := options.ConfigPath
	if path == "" {
		path = config.DefaultConfigPath
	}

	if options.Mode == "" {
		if m := os.Getenv("PTERODACTYL_MODE"); m != "" {
			options.Mode = m
		}
	}

	if options.Mode == "" {
		return errors.New("expected mode to be set by runner")
	}

	cfg, err := config.Load(path)
	if err != nil {
		return err
	}

	p, err := provider.Extract(ctx, cfg, options.SDKv2Provider, options.FrameworkProvider)
	if err != nil {
		return fmt.Errorf("extracting provider data: %w", err)
	}

	f, err := filter.Selection{Entities: options.Entities, Globs: options.Globs}.Compile()
	if err != nil {
		return fmt.Errorf("compiling entity selection: %w", err)
	}

	return generateProvider(cfg, p, options.Mode, f)
}

func generateProvider(cfg *config.Config, p *model.Provider, mode string, f *filter.Filter) error {
	switch mode {
	case ModeGenerate:
		return generate(cfg, p, f)
	default:
		return fmt.Errorf("unsupported mode `%s`", mode)
	}
}
