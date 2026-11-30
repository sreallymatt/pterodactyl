package colocate

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/sreallymatt/pterodactyl/internal/model"
)

const (
	placeholderName      = "{name}"
	placeholderShortName = "{short_name}"
)

var placeholder = regexp.MustCompile(`\{[^{}]*\}`)

type Resolver struct {
	provider string
	patterns []string
	markers  []string
}

func New(provider string, patterns, markers []string) *Resolver {
	return &Resolver{
		provider: provider,
		patterns: patterns,
		markers:  markers,
	}
}

func ValidatePattern(pattern string) error {
	if pattern == "" {
		return errors.New("pattern must not be empty")
	}

	if filepath.IsAbs(pattern) {
		return fmt.Errorf("pattern `%s` must be a relative path from the root of the provider repository", pattern)
	}

	if slices.Contains(strings.Split(filepath.ToSlash(pattern), "/"), "..") {
		return fmt.Errorf("pattern `%s` must not contain `..`", pattern)
	}

	used := false
	for _, found := range placeholder.FindAllString(pattern, -1) {
		if found != placeholderName && found != placeholderShortName {
			return fmt.Errorf("pattern `%s` uses unknown placeholder `%s` (expected `%s` or `%s`)", pattern, found, placeholderName, placeholderShortName)
		}

		used = true
	}

	if !used {
		return fmt.Errorf("pattern `%s` must contain `%s` or `%s`", pattern, placeholderName, placeholderShortName)
	}

	sample := strings.NewReplacer(placeholderName, "name", placeholderShortName, "name").Replace(pattern)
	if _, err := filepath.Match(sample, ""); err != nil {
		return fmt.Errorf("pattern `%s`: %w", pattern, err)
	}

	return nil
}

func (r *Resolver) Resolve(entity *model.Entity) (string, error) {
	if entity.Kind == model.EntityKindProvider {
		return "", nil
	}

	replacer := strings.NewReplacer(
		placeholderName, entity.Name,
		placeholderShortName, r.shortName(entity),
	)

	var found []string
	for _, pattern := range r.patterns {
		matches, err := filepath.Glob(replacer.Replace(pattern))
		if err != nil {
			return "", fmt.Errorf("pattern `%s`: %w", pattern, err)
		}

		for _, match := range matches {
			if r.colocated(match) && !slices.Contains(found, match) {
				found = append(found, match)
			}
		}
	}

	switch len(found) {
	case 0:
		return "", nil
	case 1:
		return found[0], nil
	default:
		return "", fmt.Errorf("`%s.%s` has co-located content (examples/templates) in more than one directory: `%s`", entity.Kind, entity.Name, strings.Join(found, ", "))
	}
}

// tODO: common shortname helper func, scope.go also has this logic
func (r *Resolver) shortName(entity *model.Entity) string {
	name := entity.Name
	if r.provider != "" {
		name = strings.TrimPrefix(name, r.provider+"_")
	}

	return name
}

func (r *Resolver) colocated(directory string) bool {
	if info, err := os.Stat(directory); err != nil || !info.IsDir() {
		return false
	}

	for _, marker := range r.markers {
		if _, err := os.Stat(filepath.Join(directory, marker)); err == nil {
			return true
		}
	}

	return false
}
