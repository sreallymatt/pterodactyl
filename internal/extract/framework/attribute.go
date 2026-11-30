package framework

import (
	"fmt"
	"reflect"
	"strings"

	frameworkattr "github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/sreallymatt/pterodactyl/internal/model"
)

func (f *Framework) attributes(schema reflect.Value, parent []string) *model.Attributes {
	attributes := model.NewAttributes(0)

	for _, fieldName := range []string{"Attributes", "Blocks"} {
		fields := schema.FieldByName(fieldName)
		if !fields.IsValid() || fields.Kind() != reflect.Map {
			continue
		}

		for _, name := range fields.MapKeys() {
			attr := f.attribute(name.String(), fields.MapIndex(name), parent)
			if fieldName == "Blocks" {
				attr.Kind = model.NodeKindBlock
				switch typ := strings.ToLower(attr.Type); {
				case strings.HasPrefix(typ, "list"):
					attr.NestingMode = model.TypeList
				case strings.HasPrefix(typ, "set"):
					attr.NestingMode = model.TypeSet
				case strings.HasPrefix(typ, "map"):
					attr.NestingMode = model.TypeMap
				default:
					attr.NestingMode = "single"
				}
				// Framework blocks are optional but validators can make them required.
				attr.Optional = true
			}
			attributes.Items = append(attributes.Items, attr)
		}
	}

	attributes.Sort()
	return attributes
}

func (f *Framework) attribute(name string, value reflect.Value, parent []string) *model.Attribute {
	switch value.Kind() {
	case reflect.Interface, reflect.Pointer:
		value = value.Elem()
	default:
	}

	attr := &model.Attribute{
		Name:        name,
		Path:        append(append([]string{}, parent...), name),
		Description: f.string(value, "GetDescription"),
		Deprecated:  f.string(value, "GetDeprecationMessage"),
		Required:    f.bool(value, "IsRequired"),
		Optional:    f.bool(value, "IsOptional"),
		Computed:    f.bool(value, "IsComputed"),
		Sensitive:   f.bool(value, "IsSensitive"),
		WriteOnly:   f.bool(value, "IsWriteOnly"),
		Type:        model.TypeName(f.typ(value)),
	}

	attr.Kind = model.NodeKindAttribute
	if attr.Description == "" {
		attr.Description = f.string(value, "GetMarkdownDescription")
	}

	attr.Constraints = f.validatorDescriptions(value)
	for _, modifier := range f.planModifierDescriptions(value) {
		if modifier == "Plan modifier: Requires replacement" {
			attr.ForceNew = true
		}
		attr.Constraints = append(attr.Constraints, modifier)
	}

	// TODO: handling of static defaults? e.g. StaticBool
	if field := value.FieldByName("Default"); field.IsValid() && (field.Kind() != reflect.Interface || !field.IsNil()) {
		attr.Default = &model.Default{
			Value:   fmt.Sprintf("%T", field.Interface()),
			Dynamic: true,
		}
	}

	if nested := f.call(value, "GetNestedObject"); nested.IsValid() {
		for nested.IsValid() && (nested.Kind() == reflect.Pointer || nested.Kind() == reflect.Interface) && !nested.IsNil() {
			nested = nested.Elem()
		}

		if nested.IsValid() && nested.Kind() == reflect.Struct {
			attr.Nested = f.attributes(nested, attr.Path)
		}
	}

	if attr.Nested == nil {
		typ := f.call(value, "GetType")
		if !typ.IsValid() {
			typ = f.call(value, "Type")
		}
		if typ.IsValid() && typ.CanInterface() {
			if frameworkType, ok := reflect.TypeAssert[frameworkattr.Type](typ); ok {
				attr.Nested = f.typeAttributes(frameworkType, attr.Path, attr)
			}
		}
	}

	return attr
}
