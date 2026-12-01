package framework

import (
	"reflect"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/sreallymatt/pterodactyl/internal/model"
	"github.com/sreallymatt/pterodactyl/internal/stringutils"
)

func (f *Framework) typeAttributes(typ attr.Type, parent []string, outer *model.Attribute) *model.Attributes {
	if typ == nil {
		return nil
	}

	if collection, ok := typ.(attr.TypeWithElementType); ok {
		return f.typeAttributes(collection.ElementType(), parent, outer)
	}

	object, ok := typ.(attr.TypeWithAttributeTypes)
	if !ok {
		return nil
	}

	fields := object.AttributeTypes()
	attributes := model.NewAttributes(len(fields))
	for name, field := range fields {
		if field == nil {
			continue
		}

		member := &model.Attribute{
			Kind:     model.NodeKindAttribute,
			TypeOnly: true,
			Name:     name,
			Path:     append(append([]string{}, parent...), name),
			Type:     model.TypeName(f.typeValue(reflect.ValueOf(field))),
			Required: outer.Required,
			Optional: outer.Optional,
			Computed: outer.Computed,
		}
		member.Nested = f.typeAttributes(field, member.Path, member)
		attributes.Items = append(attributes.Items, member)
	}

	attributes.Sort()
	return attributes
}

func (f *Framework) typ(value reflect.Value) string {
	result := f.call(value, "GetType")
	if !result.IsValid() {
		result = f.call(value, "Type")
	}

	if !result.IsValid() {
		return "Unknown"
	}

	return f.typeValue(result)
}

func (f *Framework) typeValue(value reflect.Value) string {
	if value.Kind() == reflect.Interface {
		if value.IsNil() {
			return model.TypeDynamic
		}
		value = value.Elem()
	}

	name := value.Type().Name()
	if name == "" {
		name = value.Type().String()
	}

	compact := strings.TrimSuffix(strings.ToLower(strings.ReplaceAll(name, "_", "")), "type")

	switch compact {
	case "bool", "boolean":
		return model.TypeBoolean
	case "int", "int64", "int32":
		return model.TypeInteger
	case "float", "float64", "float32":
		return model.TypeFloat
	case "string":
		return model.TypeString
	case "number":
		return model.TypeNumber
	case "object":
		return model.TypeObject
	case "dynamic":
		return model.TypeDynamic
	case "list", "set", "map":
		element := value.MethodByName("ElementType")
		if element.IsValid() && element.Type().NumIn() == 0 && element.Type().NumOut() == 1 {
			return stringutils.ToTitle(compact) + " of " + f.typeValue(element.Call(nil)[0]) + "s"
		}
		return stringutils.ToTitle(compact)
	}

	// Guess custom types based on substrings.
	switch {
	case strings.Contains(compact, "string"):
		return model.TypeString
	case strings.Contains(compact, "bool"):
		return model.TypeBoolean
	case strings.Contains(compact, "int"):
		return model.TypeInteger
	case strings.Contains(compact, "float"):
		return model.TypeFloat
	case strings.Contains(compact, "number"):
		return model.TypeNumber
	}

	return "Value"
}
