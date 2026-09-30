package model

import (
	"slices"
	"strings"
)

// Attributes contains all discovered attributes for an EntityKind or parent Attribute
type Attributes struct {
	Items []*Attribute
}

func NewAttributes(length int) *Attributes {
	return &Attributes{
		Items: make([]*Attribute, 0, length),
	}
}

// Sort sorts all attributes and nested attributes by name
func (a *Attributes) Sort() {
	if a == nil {
		return
	}

	slices.SortFunc(a.Items, func(a, b *Attribute) int {
		return strings.Compare(a.Name, b.Name)
	})

	for _, attr := range a.Items {
		attr.Nested.Sort()
	}
}
