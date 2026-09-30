package extract

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/sreallymatt/pterodactyl/internal/model"
)

type extractorFramework struct {
	ProviderName string
	Provider     provider.Provider

	ctx context.Context
}

// TODO: consider handling this internal to the package?
func newFrameworkExtractor(ctx context.Context, name string, provider provider.Provider) *extractorFramework {
	return &extractorFramework{
		ProviderName: name,
		Provider:     provider,

		ctx: ctx,
	}
}

// TODO: revisit framework extraction?
// this uses a bunch of reflection because the alternative is implementing extractors per kind :( (e.g. resource, data source, ephemeral resource, etc.)

func (f *extractorFramework) extract() (*model.Provider, error) {
	if f.Provider == nil {
		return nil, errors.New("provider is nil")
	}

	result := model.NewProvider(f.ProviderName)

	schema, err := f.schema(f.Provider)
	if err != nil {
		return nil, fmt.Errorf("provider schema: %w", err)
	}

	// TODO: type switch instead of conditionals?
	result.Configuration = f.attributes(schema, nil)
	for _, factory := range f.Provider.Resources(f.ctx) {
		entity := factory()

		entityName, err := f.name(entity, f.ProviderName)
		if err != nil {
			return nil, err
		}
		result.Resources[entityName], err = f.entity(model.EntityKindResource, entityName, entity)
		if err != nil {
			return nil, fmt.Errorf("resource %q: %w", entityName, err)
		}
	}

	for _, factory := range f.Provider.DataSources(f.ctx) {
		entity := factory()
		entityName, err := f.name(entity, f.ProviderName)
		if err != nil {
			return nil, err
		}
		result.DataSources[entityName], err = f.entity(model.EntityKindDataSource, entityName, entity)
		if err != nil {
			return nil, fmt.Errorf("data source %q: %w", entityName, err)
		}
	}

	if p, ok := f.Provider.(provider.ProviderWithEphemeralResources); ok {
		for _, factory := range p.EphemeralResources(f.ctx) {
			entity := factory()
			entityName, err := f.name(entity, f.ProviderName)
			if err != nil {
				return nil, err
			}
			result.EphemeralResources[entityName], err = f.entity(model.EntityKindEphemeralResource, entityName, entity)
			if err != nil {
				return nil, fmt.Errorf("ephemeral resource %q: %w", entityName, err)
			}
		}
	}

	if p, ok := f.Provider.(provider.ProviderWithListResources); ok {
		for _, factory := range p.ListResources(f.ctx) {
			entity := factory()
			entityName, err := f.name(entity, f.ProviderName)
			if err != nil {
				return nil, err
			}
			result.ListResources[entityName], err = f.entity(model.EntityKindListResource, entityName, entity)
			if err != nil {
				return nil, fmt.Errorf("list resource %q: %w", entityName, err)
			}
		}
	}

	if p, ok := f.Provider.(provider.ProviderWithActions); ok {
		for _, factory := range p.Actions(f.ctx) {
			entity := factory()
			entityName, err := f.name(entity, f.ProviderName)
			if err != nil {
				return nil, err
			}
			result.Actions[entityName], err = f.entity(model.EntityKindAction, entityName, entity)
			if err != nil {
				return nil, fmt.Errorf("action %q: %w", entityName, err)
			}
		}
	}

	return result, nil
}

func (f *extractorFramework) schema(entity any) (reflect.Value, error) {
	v := reflect.ValueOf(entity)
	// TODO: constants for these strings
	method := v.MethodByName("schema")
	if !method.IsValid() {
		// List resources expose a dedicated configuration schema method.
		method = v.MethodByName("ListResourceConfigSchema")
	}

	if !method.IsValid() || method.Type().NumIn() != 3 {
		return reflect.Value{}, errors.New("does not implement a supported Framework schema method") // TODO: this lacks information, how to track?
	}

	// This is essentially a "generic" way of calling the `schema` method, allowing this function to be reused
	// even though the types are _technically_ different due to them existing in separate packages, e.g.
	// schemaResp := new(provider.SchemaResponse)
	// f.Provider.schema(f.ctx, provider.SchemaRequest{}, schemaResp)
	// Will this cause issues? Who knows ¯\_(ツ)_/¯, if it does, migrate this to the painfully verbose extraction method using the per-entity type packages...
	schemaResponse := reflect.New(method.Type().In(2).Elem())
	method.Call([]reflect.Value{reflect.ValueOf(f.ctx), reflect.Zero(method.Type().In(1)), schemaResponse})

	schema := schemaResponse.Elem().FieldByName("schema") // TODO: const
	if !schema.IsValid() {
		return reflect.Value{}, fmt.Errorf("schema response has no `schema` field") // TODO: const for `schema`
	}
	return schema, nil
}

func (f *extractorFramework) entity(kind model.EntityKind, name string, entity any) (*model.Entity, error) {
	schema, err := f.schema(entity)
	if err != nil {
		return nil, err
	}
	result := &model.Entity{
		Kind:        kind,
		Name:        name,
		Description: f.schemaDescription(schema),
		Attributes:  f.attributes(schema, nil),
	}

	if kind == model.EntityKindResource {
		if _, supported := entity.(resource.ResourceWithImportState); supported {
			result.Import = &model.Import{}
		}
	}

	// TODO: does this want to be run for specific Kinds only?
	f.timeouts(schema, result)

	return result, nil
}

func (f *extractorFramework) attributes(schema reflect.Value, parent []string) *model.Attributes {
	attributes := model.NewAttributes(0)

	for _, fieldName := range []string{"Attributes", "Blocks"} { // TODO: consts
		fields := schema.FieldByName(fieldName)
		if !fields.IsValid() || fields.Kind() != reflect.Map {
			continue
		}

		for _, name := range fields.MapKeys() {
			attr := f.attribute(name.String(), fields.MapIndex(name), parent)
			if fieldName == "Blocks" { // TODO: const
				attr.Kind = model.NodeKindBlock
				// Framework blocks are optional but validators can make them required.
				// TODO: should blocks be marked as "required" if validator is `IsRequired`?
				attr.Optional = true
			}
			attributes.Items = append(attributes.Items, attr)
		}
	}

	attributes.Sort()
	return attributes
}

func (f *extractorFramework) attribute(name string, value reflect.Value, parent []string) *model.Attribute {
	switch value.Kind() {
	case reflect.Interface, reflect.Pointer:
		value = value.Elem()
	default:
	}

	attr := &model.Attribute{
		Name: name,
		Path: append(append([]string{}, parent...), name),
		// TODO: all of these want constants
		Description: f.string(value, "GetDescription"),
		Deprecated:  f.string(value, "GetDeprecationMessage"),
		Required:    f.bool(value, "IsRequired"),
		Optional:    f.bool(value, "IsOptional"),
		Computed:    f.bool(value, "IsComputed"),
		Sensitive:   f.bool(value, "IsSensitive"),
		WriteOnly:   f.bool(value, "IsWriteOnly"),
		Type:        f.typ(value),
	}

	attr.Kind = model.NodeKindAttribute
	if attr.Description == "" {
		attr.Description = f.string(value, "GetMarkdownDescription")
	}

	attr.Constraints = f.validatorDescriptions(value)
	for _, modifier := range f.planModifierDescriptions(value) {
		if modifier == "Plan modifier: Requires replacement" { // TODO: improve? func/map for special cases so it's extensible
			attr.ForceNew = true
		}
		attr.Constraints = append(attr.Constraints, modifier)
	}

	// TODO: handling of static defaults? e.g. StaticBool
	if field := value.FieldByName("Default"); field.IsValid() && !(field.Kind() == reflect.Interface && field.IsNil()) {
		attr.Default = &model.Default{Value: fmt.Sprintf("%T", field.Interface()), Dynamic: true}
	}

	if nested := f.call(value, "GetNestedObject"); nested.IsValid() {
		for nested.IsValid() && (nested.Kind() == reflect.Pointer || nested.Kind() == reflect.Interface) && !nested.IsNil() {
			nested = nested.Elem()
		}

		if nested.IsValid() && nested.Kind() == reflect.Struct {
			attr.Nested = f.attributes(nested, attr.Path)
		}
	}

	return attr
}

func (f *extractorFramework) string(value reflect.Value, method string) string {
	result := f.call(value, method)
	if result.IsValid() && result.Kind() == reflect.String {
		return result.String()
	}
	return ""
}

func (f *extractorFramework) stringContext(value reflect.Value, method string) string {
	result := f.callContext(value, method)
	if result.IsValid() && result.Kind() == reflect.String {
		return result.String()
	}
	return ""
}

func (f *extractorFramework) bool(value reflect.Value, method string) bool {
	result := f.call(value, method)
	return result.IsValid() && result.Kind() == reflect.Bool && result.Bool()
}

func (f *extractorFramework) typ(value reflect.Value) string {
	result := f.call(value, "GetType") // TODO: const
	if !result.IsValid() {
		result = f.call(value, "Type") // tODO: const
	}

	if !result.IsValid() {
		return "Unknown" // TODO: const, should this return Dynamic?
	}

	return f.typeValue(result)
}

func (f *extractorFramework) typeValue(value reflect.Value) string {
	if value.Kind() == reflect.Interface {
		if value.IsNil() {
			return "Dynamic"
		}
		value = value.Elem()
	}

	name := value.Type().Name()
	if name == "" {
		name = value.Type().String()
	}

	compact := strings.TrimSuffix(strings.ToLower(strings.ReplaceAll(name, "_", "")), "type") // TODO: const?

	// This switch covers the Framework basetypes but does not account for custom types
	switch compact {
	case "string":
		return "String"
	case "bool", "boolean":
		return "Boolean"
	case "int", "int64", "int32":
		return "Integer"
	case "float", "float64", "float32":
		return "Float"
	case "number":
		return "Number"
	case "object":
		return "Object"
	case "dynamic":
		return "Dynamic"
	case "list", "set", "map":
		element := value.MethodByName("ElementType")
		if element.IsValid() && element.Type().NumIn() == 0 && element.Type().NumOut() == 1 {
			// Arguably this should use some kind of pluralize func but appending "s" works for now, revisit if anything changes
			return strings.ToTitle(compact) + " of " + f.typeValue(element.Call(nil)[0]) + "s"
		}
		return strings.ToTitle(compact)
	}

	// Then attempt to guess custom types based on substrings
	switch {
	case strings.Contains(compact, "string"):
		return "String"
	case strings.Contains(compact, "bool"):
		return "Boolean"
	case strings.Contains(compact, "int"):
		return "Integer"
	case strings.Contains(compact, "float"):
		return "Float"
	case strings.Contains(compact, "number"):
		return "Number"
	}

	return "Value" // TODO: should this return unknown?
}

func (f *extractorFramework) schemaDescription(schema reflect.Value) string {
	// TODO: should MarkdownDescription take precedence? Or configurable?
	for _, fieldName := range []string{"Description", "MarkdownDescription"} {
		field := schema.FieldByName(fieldName)
		if field.IsValid() && field.Kind() == reflect.String && field.String() != "" {
			return field.String()
		}
	}
	return ""
}

func (f *extractorFramework) validatorDescriptions(value reflect.Value) []string {
	return f.descriptions(value, "Validators", "Validation") // TODO: consts?
}

func (f *extractorFramework) planModifierDescriptions(value reflect.Value) []string {
	return f.descriptions(value, "PlanModifiers", "Plan modifier") // TODO: consts?
}

func (f *extractorFramework) descriptions(value reflect.Value, field, prefix string) []string {
	items := value.FieldByName(field)
	if !items.IsValid() || items.Kind() != reflect.Slice {
		return nil
	}

	result := make([]string, 0, items.Len())
	for i := range items.Len() {
		item := items.Index(i)
		if f.isNil(item) {
			continue
		}

		if item.Kind() == reflect.Interface {
			item = item.Elem()
		}

		if !item.IsValid() || f.isNil(item) {
			continue
		}

		description := f.stringContext(item, "Description")
		if description == "" {
			description = f.stringContext(item, "MarkdownDescription")
		}

		if description == "" {
			description = fmt.Sprintf("%T", item.Interface()) // TODO: allow empty descriptions?
		}
		result = append(result, prefix+": "+description) // TODO: consider removing prefix/allowing opt-out via flag?
	}

	return result
}

func (f *extractorFramework) name(entity any, providerTypeName string) (string, error) {
	v := reflect.ValueOf(entity)
	method := v.MethodByName("Metadata")
	if !method.IsValid() || method.Type().NumIn() != 3 {
		return "", fmt.Errorf("does not implement Framework Metadata") // TODO: more information added to err msg?
	}

	request := reflect.New(method.Type().In(1)).Elem()
	response := reflect.New(method.Type().In(2).Elem())
	if field := request.FieldByName("ProviderTypeName"); field.IsValid() && field.CanSet() && field.Kind() == reflect.String {
		field.SetString(providerTypeName)
	}

	method.Call([]reflect.Value{reflect.ValueOf(f.ctx), request, response})

	name := response.Elem().FieldByName("TypeName")
	if !name.IsValid() || name.String() == "" {
		return "", fmt.Errorf("framework entity returned an empty type name") // TODO: more info here or from caller wrapped err
	}

	return name.String(), nil
}

func (f *extractorFramework) call(value reflect.Value, method string) reflect.Value {
	methodValue := value.MethodByName(method)
	if !methodValue.IsValid() || methodValue.Type().NumIn() != 0 || methodValue.Type().NumOut() != 1 {
		return reflect.Value{} // TODO: does this return false for `IsValid`? if not, instantiate zero explicitly using var
	}
	return methodValue.Call(nil)[0]
}

func (f *extractorFramework) callContext(value reflect.Value, method string) reflect.Value {
	methodValue := value.MethodByName(method)
	if !methodValue.IsValid() || methodValue.Type().NumIn() != 1 || methodValue.Type().NumOut() != 1 {
		return reflect.Value{}
	}
	return methodValue.Call([]reflect.Value{reflect.ValueOf(f.ctx)})[0]
}

func (f *extractorFramework) isNil(value reflect.Value) bool {
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

// Timeout related, TODO clean up/split into its own file?

const (
	frameworkTimeoutsField             = "timeouts"
	frameworkResourceTimeoutsPackage   = "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	frameworkDataSourceTimeoutsPackage = "github.com/hashicorp/terraform-plugin-framework-timeouts/datasource/timeouts"
)

// frameworkTimeouts checks for the standard helper's custom type, not arbitrary fields named timeouts.
func (f *extractorFramework) timeouts(schema reflect.Value, entity *model.Entity) {
	for _, fieldName := range []string{"Attributes", "Blocks"} { // TODO: consts
		fields := schema.FieldByName(fieldName)
		if !fields.IsValid() || fields.Kind() != reflect.Map {
			continue
		}

		field := f.timeoutValue(fields.MapIndex(reflect.ValueOf(frameworkTimeoutsField)))
		if !field.IsValid() {
			continue
		}

		typeValue := f.call(field, "GetType") // TODO: const
		if !typeValue.IsValid() {
			typeValue = f.call(field, "Type") // TODO: const
		}

		typeValue = f.timeoutValue(typeValue)
		if !typeValue.IsValid() {
			continue
		}

		switch typeValue.Type().PkgPath() {
		case frameworkResourceTimeoutsPackage, frameworkDataSourceTimeoutsPackage:
		default:
			continue
		}

		for _, attr := range entity.Attributes.Items {
			if attr.Name != frameworkTimeoutsField || attr.Nested == nil {
				continue
			}

			for _, operation := range []string{model.TimeoutCreate, model.TimeoutRead, model.TimeoutUpdate, model.TimeoutDelete} {
				for _, child := range attr.Nested.Items {
					if child.Name == operation {
						entity.Timeouts = append(entity.Timeouts, model.Timeout{Operation: operation})
					}
				}
			}

			if len(entity.Timeouts) > 0 {
				entity.TimeoutsAttribute = attr.Name
			}
		}
	}
}

func (f *extractorFramework) timeoutValue(value reflect.Value) reflect.Value {
	for value.IsValid() && (value.Kind() == reflect.Interface || value.Kind() == reflect.Pointer) {
		if value.IsNil() {
			return reflect.Value{}
		}

		value = value.Elem()
	}

	return value
}
