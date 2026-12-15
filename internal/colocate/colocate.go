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

// Resolve resolves colocated templates
// precedence: entity, service (e.g. in AzureRM - `internal/services/*/resources/{short_name}`, `*/<templates_directory>/*.tmpl` applies to all entities in the service package)
func (r *Resolver) Resolve(entity *model.Entity) ([]string, error) {
	if entity.Kind == model.EntityKindProvider {
		return nil, nil
	}

	replacer := strings.NewReplacer(
		placeholderName, entity.Name,
		placeholderShortName, r.shortName(entity),
	)

	var entities, services []string
	for _, pattern := range r.patterns {
		matches, err := filepath.Glob(replacer.Replace(pattern))
		if err != nil {
			return nil, fmt.Errorf("pattern `%s`: %w", pattern, err)
		}

		for _, match := range matches {
			if r.colocated(match) && !slices.Contains(entities, match) {
				entities = append(entities, match)
			}

			service, ok := serviceDirectory(pattern, match)
			if ok && r.colocated(service) && !slices.Contains(services, service) {
				services = append(services, service)
			}
		}
	}

	if len(entities) > 1 {
		return nil, fmt.Errorf("`%s.%s` has co-located content (examples/templates) in more than one directory: `%s`", entity.Kind, entity.Name, strings.Join(entities, ", "))
	}

	if len(services) > 1 {
		return nil, fmt.Errorf("`%s.%s` has service-level content (examples/templates) in more than one directory: `%s`", entity.Kind, entity.Name, strings.Join(services, ", "))
	}

	return append(entities, services...), nil
}

// matches the first glob widlcard character in a co-located path, e.g. `internal/services/*/resources/{short_name}`
func serviceDirectory(pattern, match string) (string, bool) {
	patternParts := strings.Split(filepath.ToSlash(pattern), "/")

	wildcard := slices.IndexFunc(patternParts, func(part string) bool {
		return strings.ContainsAny(part, "*?[")
	})

	if wildcard == -1 {
		return "", false
	}

	matchParts := strings.Split(filepath.ToSlash(match), "/")
	if len(matchParts) <= wildcard+1 {
		return "", false
	}

	return filepath.FromSlash(strings.Join(matchParts[:wildcard+1], "/")), true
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
