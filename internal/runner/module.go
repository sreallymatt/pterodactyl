package runner

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sreallymatt/pterodactyl/internal/config"
	"github.com/sreallymatt/pterodactyl/internal/version"
)

const (
	modFileName = "go.runner.mod"
	sumFileName = "go.runner.sum"
)

func moduleArgs(cfg *config.Config, cliVersion string) ([]string, error) {
	if cfg.Runner != nil && cfg.Runner.Vendor {
		return []string{"-mod=vendor"}, nil
	}

	localModule := ""
	if cfg.Development != nil {
		localModule = cfg.Development.LocalModule
	}

	modFile, err := writeModAndSum(filepath.Dir(config.DefaultConfigPath), cliVersion, localModule)
	if err != nil {
		return nil, err
	}

	return []string{"-mod=mod", "-modfile=" + modFile}, nil
}

func writeModAndSum(directory, cliVersion, localModule string) (string, error) {
	contents, err := modContents(cliVersion, localModule)
	if err != nil {
		return "", err
	}

	if err := os.MkdirAll(directory, 0o750); err != nil {
		return "", err
	}

	modFile := filepath.Join(directory, modFileName)
	//nolint:gosec // G703: input only affects file contents.
	if err := os.WriteFile(modFile, []byte(contents), 0o600); err != nil {
		return "", err
	}

	if sums, err := os.ReadFile("go.sum"); err == nil {
		//nolint:gosec // G703: input only affects file contents.
		if err := os.WriteFile(filepath.Join(directory, sumFileName), sums, 0o600); err != nil {
			return "", err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("reading provider `go.sum`: %w", err)
	}

	return modFile, nil
}

func modContents(cliVersion, localModule string) (string, error) {
	rootMod, err := os.ReadFile("go.mod")
	if err != nil {
		return "", fmt.Errorf("reading provider `go.mod`: %w", err)
	}

	requireVersion := cliVersion
	if localModule != "" {
		requireVersion = "v0.0.0"
	}

	if requireVersion == "" {
		return "", errors.New("unable to determine the pterodactyl version to build the runner against, install a released version or set `development.local_module` in the config")
	}

	var contents strings.Builder
	contents.Write(rootMod)
	contents.WriteString("\n")

	fmt.Fprintf(&contents, "require %s %s\n", version.Module, requireVersion)

	if localModule != "" {
		fmt.Fprintf(&contents, "replace %s => %s\n", version.Module, filepath.ToSlash(filepath.Clean(localModule)))
	}

	return contents.String(), nil
}
