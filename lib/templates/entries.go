package templates

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

type Entries []*Entry

func (e Entries) selectEntries(include func(*Entry) bool) Entries {
	var selected Entries
	for _, entry := range e {
		if include(entry) {
			selected = append(selected, entry)
		}
	}

	return selected
}

func (e Entries) Required() Entries {
	return e.selectEntries(func(e *Entry) bool {
		return e.Schema.Required && !e.ReadOnly
	})
}

func (e Entries) Optional() Entries {
	return e.selectEntries(func(e *Entry) bool {
		return e.Schema.Optional && !e.Schema.Required && !e.ReadOnly
	})
}

func (e Entries) ReadOnly() Entries {
	return e.selectEntries(func(e *Entry) bool {
		return e.ReadOnly || (e.Schema.Computed && !e.Schema.Required && !e.Schema.Optional)
	})
}

func (e Entries) Inputs() Entries {
	return e.show(AppearanceInput, nil)
}

// Outputs includes O+C attributes.
func (e Entries) Outputs() Entries {
	return e.show(AppearanceOutput, nil)
}

func (e Entries) ComputedOnly() Entries {
	return e.show(AppearanceComputedOnly, nil)
}

func (e Entries) show(appearance string, parent *Entry) Entries {
	var result Entries
	for _, original := range e {
		entry := *original
		entry.Parent = parent
		entry.ReadOnly = original.ReadOnly || (parent != nil && parent.ReadOnly)

		if appearance == AppearanceInput && entry.ReadOnly {
			continue
		}

		entry.Appearance = appearance
		if appearance == AppearanceComputedOnly {
			entry.Appearance = AppearanceOutput
		}

		entry.Children = original.Children.show(appearance, &entry)

		include := entry.Schema.Required || entry.Schema.Optional
		if appearance != AppearanceInput {
			include = entry.Schema.Computed || entry.ReadOnly
			if appearance == AppearanceComputedOnly {
				include = entry.ReadOnly
			}
		}

		if include || len(entry.Children) != 0 {
			result = append(result, &entry)
		}
	}

	return result
}

func (e Entries) SortByName() Entries {
	result := slices.Clone(e)
	slices.SortStableFunc(result, func(a, b *Entry) int {
		return cmp.Compare(a.Name(), b.Name())
	})

	return result
}

// PinFirst preserves the order of unpinned entries.
func (e Entries) PinFirst(names ...string) Entries {
	result := slices.Clone(e)

	rank := func(name string) int {
		if index := slices.Index(names, name); index >= 0 {
			return index
		}

		return len(names)
	}

	slices.SortStableFunc(result, func(a, b *Entry) int {
		return cmp.Compare(rank(a.Name()), rank(b.Name()))
	})

	return result
}

func (e Entries) Descendants() Entries {
	var result Entries
	for _, entry := range e {
		for _, child := range entry.Children {
			result = append(result, child)
			result = append(result, Entries{child}.Descendants()...)
		}
	}

	return result
}

func (e Entries) Nested() Entries {
	var result Entries
	for _, entry := range e {
		if entry.Schema.Nested != nil {
			result = append(result, entry)
			result = append(result, entry.Children.Nested()...)
		}
	}

	return result
}

func (e Entries) At(path string) (*Entry, error) {
	for _, entry := range e {
		if strings.Join(entry.Path, ".") == path {
			return entry, nil
		}

		if found, err := entry.Children.At(path); err == nil {
			return found, nil
		}
	}

	return nil, fmt.Errorf("schema path %q not found", path)
}
