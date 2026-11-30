package framework

import (
	"reflect"

	frameworkattr "github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/sreallymatt/pterodactyl/internal/model"
)

const functionReturnName = "return"

func (f *Framework) function(name string, entity any) (*model.Entity, error) {
	// While we're calling `schema` this actually returns the function definition
	definition, err := f.schema(model.EntityKindFunction, entity)
	if err != nil {
		return nil, err
	}

	result := &model.Entity{
		Kind:        model.EntityKindFunction,
		Name:        name,
		Description: f.schemaDescription(definition),
		Attributes:  f.functionAttributes(definition),
	}

	return result, nil
}

func (f *Framework) functionAttributes(definition reflect.Value) *model.Attributes {
	attributes := model.NewAttributes(0)

	parameters := definition.FieldByName("Parameters")
	if parameters.IsValid() && parameters.Kind() == reflect.Slice {
		for _, p := range parameters.Seq2() {
			attributes.Items = append(attributes.Items, f.functionAttribute(p))
		}
	}

	variadic := definition.FieldByName("VariadicParameter")
	if variadic.IsValid() && !f.isNil(variadic) {
		attr := f.functionAttribute(variadic)
		attr.Kind = model.NodeKindVariadicParameter
		attr.Required, attr.Optional = false, true
		attributes.Items = append(attributes.Items, attr)
	}

	if result := f.functionReturn(definition); result != nil {
		attributes.Items = append(attributes.Items, result)
	}

	return attributes
}

func (f *Framework) functionReturn(definition reflect.Value) *model.Attribute {
	value := definition.FieldByName("Return")
	if !value.IsValid() || f.isNil(value) {
		return nil
	}

	attr := &model.Attribute{
		Kind:     model.NodeKindAttribute,
		Name:     functionReturnName,
		Computed: true,
		Return:   true,
		Type:     model.TypeName(f.typ(value)),
	}

	if typ := f.call(value, "GetType"); typ.IsValid() && typ.CanInterface() {
		if frameworkType, ok := reflect.TypeAssert[frameworkattr.Type](typ); ok {
			attr.Nested = f.typeAttributes(frameworkType, attr.Path, attr)
		}
	}

	return attr
}

func (f *Framework) functionAttribute(parameter reflect.Value) *model.Attribute {
	attr := &model.Attribute{
		Kind:         model.NodeKindParameter,
		Name:         f.string(parameter, "GetName"),
		Required:     true,
		Description:  f.string(parameter, "GetDescription"),
		AllowNull:    f.bool(parameter, "GetAllowNullValue"),
		AllowUnknown: f.bool(parameter, "GetAllowUnknownValues"),
		Type:         model.TypeName(f.typ(parameter)),
	}

	if attr.Description == "" {
		attr.Description = f.string(parameter, "GetMarkdownDescription")
	}

	// TODO: Validator handling?

	return attr
}
