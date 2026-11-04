package runner

import (
	"fmt"
	"os"
	"path/filepath"
)

// TODO: remove once local development module overrides are no longer needed.
func localModFile(localModule string) (string, error) {
	rootMod, err := os.ReadFile("go.mod")
	if err != nil {
		return "", fmt.Errorf("reading provider go.mod: %w", err)
	}

	path := filepath.Join(".pterodactyl", "go.dev.mod")
	contents := string(rootMod) + "\nrequire github.com/sreallymatt/pterodactyl v0.0.0\nreplace github.com/sreallymatt/pterodactyl => " + filepath.Clean(localModule) + "\n"
	//nolint:gosec // G703: input only affects file contents.
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		return "", err
	}

	if sums, err := os.ReadFile("go.sum"); err == nil {
		//nolint:gosec // G703: input only affects file contents.
		if err := os.WriteFile(filepath.Join(".pterodactyl", "go.dev.sum"), sums, 0o600); err != nil {
			return "", err
		}
	}

	return path, nil
}
