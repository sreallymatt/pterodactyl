package filter

import (
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/sreallymatt/pterodactyl/internal/model"
)

const kindSeparator = "."

var kindPrefixes = map[string]model.EntityKind{
	"r": model.EntityKindResource,
	"d": model.EntityKindDataSource,
	"e": model.EntityKindEphemeralResource,
	"l": model.EntityKindListResource,
	"a": model.EntityKindAction,
	"f": model.EntityKindFunction,
}

type Selection struct {
	Entities []string
	Globs    []string
}

type Filter struct {
	rules []match
}

type match struct {
	kind    model.EntityKind
	pattern string
	anyKind bool
}

func (s Selection) Compile() (*Filter, error) {
	if len(s.Entities) == 0 && len(s.Globs) == 0 {
		return nil, nil
	}

	f := &Filter{}

	for _, raw := range s.Entities {
		r, err := parseRule(raw)
		if err != nil {
			return nil, err
		}

		f.rules = append(f.rules, r)
	}

	for _, raw := range s.Globs {
		r, err := parseRule(raw)
		if err != nil {
			return nil, err
		}

		if _, err := path.Match(r.pattern, ""); err != nil {
			return nil, fmt.Errorf("invalid glob `%s`: %w", raw, err)
		}

		f.rules = append(f.rules, r)
	}

	return f, nil
}

func parseRule(raw string) (match, error) {
	prefix, name, prefixed := strings.Cut(raw, kindSeparator)
	if !prefixed {
		return match{pattern: raw, anyKind: true}, nil
	}

	kind, ok := kindPrefixes[prefix]
	if !ok {
		return match{}, fmt.Errorf("unknown entity kind prefix `%s` in `%s` (expected one of %s)", prefix, raw, strings.Join(slices.Sorted(maps.Keys(kindPrefixes)), ", "))
	}

	if name == "" {
		return match{}, fmt.Errorf("missing entity name after prefix in `%s`", raw)
	}

	return match{kind: kind, pattern: name}, nil
}

func (f *Filter) Active() bool {
	return f != nil
}

func (f *Filter) Matches(kind model.EntityKind, name string) bool {
	if f == nil {
		return true
	}

	for _, r := range f.rules {
		if !r.anyKind && r.kind != kind {
			continue
		}

		if ok, _ := path.Match(r.pattern, name); ok {
			return true
		}
	}

	return false
}
