package templates

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/sreallymatt/pterodactyl/internal/config"
)

// Export writes the format's built-in template tree, allowing users to view and modify all componenets without cloning the repo
func Export(cfg config.TemplatesConfig, destination string) error {
	components := make(map[string][]byte)

	format := cfg.Format
	if format == "" {
		format = config.FormatTFPluginDocs
	}

	source, err := fs.Sub(builtinTemplates, path.Join(builtinDirectory, format))
	if err != nil {
		return err
	}

	if err := fs.WalkDir(source, ".", func(filename string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}

		if !strings.HasSuffix(filename, templateSuffix) {
			return nil
		}

		contents, err := fs.ReadFile(source, filename)
		if err != nil {
			return err
		}

		components[filename] = contents

		return nil
	}); err != nil {
		return fmt.Errorf("exporting %s templates: %w", format, err)
	}

	if err := os.Mkdir(destination, 0o700); err != nil {
		return fmt.Errorf("creating template export directory: %w", err)
	}

	for filename := range maps.Keys(components) {
		target := filepath.Join(destination, filepath.FromSlash(filename))
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return err
		}

		if err := os.WriteFile(target, components[filename], 0o600); err != nil {
			return fmt.Errorf("exporting %s: %w", filename, err)
		}
	}

	return nil
}
