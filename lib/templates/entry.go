package templates

import (
	"fmt"
	"strings"

	"github.com/sreallymatt/pterodactyl/internal/model"
)

const (
	AppearanceCombined     = "combined"
	AppearanceComputedOnly = "computed-only" // differs from output as it does not contain O+C attributes
	AppearanceInput        = "input"
	AppearanceOutput       = "output"
)

type Entry struct {
	Schema     *model.Attribute
	Entity     *model.Entity
	Parent     *Entry
	Provider   string
	Appearance string
	Path       []string
	Children   Entries
	Depth      int
	ReadOnly   bool
}

func (e *Entry) Name() string {
	return e.Schema.Name
}

func (e *Entry) Description() string {
	if e.Schema.Description == "" {
		return "No description provided."
	}

	return e.Schema.Description
}

// NestedKind - TODO: NodeKindObject then just return string?
func (e *Entry) NestedKind() string {
	if e.Schema.Kind == model.NodeKindBlock {
		return string(model.NodeKindBlock)
	}

	return "object"
}

func (e *Entry) Location() string {
	return string(e.Entity.Kind) + "." + e.Entity.Name + "." + strings.Join(e.Path, ".")
}

// Anchor generates IDs used to link top-level attrbutes to the nested schema documentation
func (e *Entry) Anchor(namespace string) string {
	var id strings.Builder
	id.WriteString("schema")

	for _, segment := range append([]string{namespace, e.Appearance}, e.Path...) {
		fmt.Fprintf(&id, "-%x", segment)
	}

	return id.String()
}

func (e *Entry) Link(namespace string) string {
	return "#" + e.Anchor(namespace)
}
