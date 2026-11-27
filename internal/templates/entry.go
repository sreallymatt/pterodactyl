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
	if strings.TrimSpace(e.Schema.Description) == "" && e.Schema.Nested == nil && !e.Schema.TypeOnly {
		return "No description provided."
	}

	return fullStop(e.Schema.Description)
}

func (e *Entry) IsListOrSet() bool {
	mode := strings.ToLower(e.Schema.NestingMode)
	typ := strings.ToLower(e.Schema.Type)

	return mode == model.TypeList || mode == model.TypeSet || typ == model.TypeList || typ == model.TypeSet || strings.HasPrefix(typ, "list of ") || strings.HasPrefix(typ, "set of ")
}

func (e *Entry) ObjectCollection() string {
	if !e.isNestedAttribute() {
		return ""
	}

	for _, collection := range []string{model.TypeList, model.TypeSet} {
		if strings.EqualFold(e.Schema.Type, collection+" of objects") {
			return collection
		}
	}

	return ""
}

func (e *Entry) IsObject() bool {
	return e.isNestedAttribute() && strings.EqualFold(e.Schema.Type, model.TypeObject)
}

func (e *Entry) isNestedAttribute() bool {
	return e.Schema.Kind != model.NodeKindBlock && e.Schema.Nested != nil
}

func (e *Entry) MinimumItems() int {
	if e.Schema.SDKv2 && e.Schema.Kind == model.NodeKindBlock && e.Schema.Required && e.Schema.MinItems == 0 {
		return 1
	}

	return e.Schema.MinItems
}

func (e *Entry) TFPluginDocsBlockType() string {
	mode := strings.ToLower(e.Schema.NestingMode)
	result := "Block"

	switch mode {
	case model.TypeList, model.TypeSet, model.TypeMap:
		result += " " + strings.ToUpper(mode[:1]) + mode[1:]
	default:
		switch {
		case e.Schema.Required:
			result += ", Required"
		case e.Schema.Optional:
			result += ", Optional"
		case e.Schema.Computed:
			result += ", Read-only"
		}
	}

	minimum, maximum := e.Schema.MinItems, e.Schema.MaxItems
	if e.Schema.SDKv2 {
		minimum = e.MinimumItems()
		if e.Schema.Optional {
			minimum = 0
		}

		if e.Schema.Computed && !e.Schema.Optional {
			minimum, maximum = 0, 0
		}
	}

	if (mode == model.TypeList || mode == model.TypeSet || mode == model.TypeMap) && minimum > 0 {
		result += fmt.Sprintf(", Min: %d", minimum)
	}
	if maximum > 0 {
		result += fmt.Sprintf(", Max: %d", maximum)
	}

	return result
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

// Anchor generates a hexadecimal ID prefixed with `schema` used to link top-level attrbutes to the nested schema documentation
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
