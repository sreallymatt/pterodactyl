package extract

import (
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/sreallymatt/pterodactyl/internal/model"
)

type extractorSDKv2 struct {
	ProviderName string
	Provider     *schema.Provider
}

func newSDKv2Extractor(name string, provider *schema.Provider) *extractorSDKv2 {
	return &extractorSDKv2{
		ProviderName: name,
		Provider:     provider,
	}
}

func (s *extractorSDKv2) extract() (*model.Provider, error) {
	if s.Provider == nil {
		return nil, errors.New("provider is nil")
	}

	result := model.NewProvider(s.ProviderName)

	// Gather provider-level attributes
	result.Configuration = s.attributes(s.Provider.Schema, nil)

	// For SDKv2, the only items to gather are resources and data sources, everything else is framework-based
	for entityName, resource := range s.Provider.ResourcesMap {
		result.Resources[entityName] = s.entity(model.EntityKindResource, entityName, resource)
	}

	for entityName, dataSource := range s.Provider.DataSourcesMap {
		result.DataSources[entityName] = s.entity(model.EntityKindDataSource, entityName, dataSource)
	}

	return result, nil
}

func (s *extractorSDKv2) entity(kind model.EntityKind, name string, resource *schema.Resource) *model.Entity {
	if resource == nil {
		return &model.Entity{
			Kind:       kind,
			Name:       name,
			Attributes: &model.Attributes{},
		}
	}

	entity := &model.Entity{
		Kind:        kind,
		Name:        name,
		Description: resource.Description,
		Attributes:  s.attributes(resource.Schema, nil),
	}

	if t := resource.Timeouts; t != nil {
		for _, timeout := range []model.Timeout{
			{Operation: model.TimeoutCreate, Default: t.Create},
			{Operation: model.TimeoutRead, Default: t.Read},
			{Operation: model.TimeoutUpdate, Default: t.Update},
			{Operation: model.TimeoutDelete, Default: t.Delete},
			{Operation: model.TimeoutDefault, Default: t.Default},
		} {
			if timeout.Default != nil {
				entity.Timeouts = append(entity.Timeouts, timeout)
			}
		}
	}

	if kind == model.EntityKindResource && resource.Importer != nil {
		entity.Import = &model.Import{}
	}

	return entity
}

func (s *extractorSDKv2) attributes(fields map[string]*schema.Schema, parent []string) *model.Attributes {
	attributes := model.NewAttributes(len(fields))
	hasIDField := false
	for name, field := range fields {
		if name == "id" { // TODO: const
			hasIDField = true
		}

		if a := s.attribute(name, field, parent); a != nil {
			attributes.Items = append(attributes.Items, a)
		}
	}

	// SDKv2 providers may not define a top-level `id` in schema, but it is an expected attribute, ensure presence
	if !hasIDField && parent == nil {
		// TODO: "NewIDAttribute" func?
		attributes.Items = append(attributes.Items, &model.Attribute{
			Kind:        model.NodeKindAttribute,
			Name:        "id", // TODO :const
			Path:        []string{"id"},
			Type:        s.typ(schema.TypeString),
			Description: fmt.Sprintf("The ID of the %s", strings.ToTitle(string(model.EntityKindResource))),
			Computed:    true,
		})
	}

	attributes.Sort()
	return attributes
}

func (s *extractorSDKv2) attribute(name string, field *schema.Schema, parent []string) *model.Attribute {
	if field == nil {
		return nil
	}

	attr := &model.Attribute{
		Kind:          model.NodeKindAttribute,
		Name:          name,
		Path:          append(append([]string{}, parent...), name),
		Type:          s.typ(field.Type),
		Description:   field.Description,
		Required:      field.Required,
		Optional:      field.Optional,
		Computed:      field.Computed,
		Sensitive:     field.Sensitive,
		Deprecated:    field.Deprecated,
		ConflictsWith: append([]string{}, field.ConflictsWith...),
		ExactlyOneOf:  append([]string{}, field.ExactlyOneOf...),
		AtLeastOneOf:  append([]string{}, field.AtLeastOneOf...),
		RequiredWith:  append([]string{}, field.RequiredWith...),
		ForceNew:      field.ForceNew,
		MinItems:      field.MinItems,
		MaxItems:      field.MaxItems,
	}

	if field.Default != nil {
		attr.Default = model.NewDefault(field.Default)
	}

	// TODO: do something with DefaultFuncs?
	//if field.DefaultFunc != nil {
	//	attr.Default = TODO
	//}

	// TODO: handle ValidateFunc, attempt resolution of constraints for SDKv2 builtins such as StringInSlice, IntBetween, etc.
	//if field.ValidateFunc != nil {
	//
	//}

	if field.Elem != nil {
		switch elem := field.Elem.(type) {
		case *schema.Resource:
			// SDKv2 nested *schema.Resource is represented as a block unless ConfigModeAttr is set
			if field.ConfigMode != schema.SchemaConfigModeAttr {
				attr.Kind = model.NodeKindBlock
			}

			attr.Nested = s.attributes(elem.Schema, attr.Path)
			attr.NestingMode = s.nesting(field.Type)

			switch attr.Kind {
			case model.NodeKindAttribute:
				attr.Type = strings.ToTitle(attr.NestingMode) + " of Objects" // TODO: constant?
			case model.NodeKindBlock:
				attr.Type = "Block" // TODO: constant
			}
		case *schema.Schema:
			// Arguably this should use some kind of pluralize func but appending "s" works for now, revisit if anything changes
			attr.Type = strings.ToTitle(s.nesting(field.Type)) + " of " + s.typ(elem.Type) + "s"
		}
	}
	return attr
}

func (s *extractorSDKv2) typ(valueType schema.ValueType) string {
	// TODO: these type strings are repeated for framework extraction and probably want to be constants
	switch valueType {
	case schema.TypeBool:
		return "Boolean"
	case schema.TypeInt:
		return "Integer"
	case schema.TypeFloat:
		return "Float"
	case schema.TypeString:
		return "String"
	case schema.TypeList:
		return "List"
	case schema.TypeSet:
		return "Set"
	case schema.TypeMap:
		return "Map"
	default:
		// SDKv2 does not have Dynamic types so this should never be hit
		return "Dynamic"
	}
}

func (s *extractorSDKv2) nesting(valueType schema.ValueType) string {
	// TODO: the strings here should become shared constants between sdkv2 adn framework extraction
	switch valueType {
	case schema.TypeList:
		return "list"
	case schema.TypeSet:
		return "set"
	case schema.TypeMap:
		return "map"
	default:
		return "single"
	}
}
