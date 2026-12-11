package sdkv2

import (
	"errors"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/sreallymatt/pterodactyl/internal/config"
	"github.com/sreallymatt/pterodactyl/internal/model"
	"github.com/sreallymatt/pterodactyl/internal/stringutils"
)

type SDKv2 struct {
	Provider          *schema.Provider
	Generates         func(model.EntityKind) bool
	ProviderName      string
	ExtractValidators bool
}

func NewExtractor(cfg *config.Config, provider *schema.Provider) *SDKv2 {
	return &SDKv2{
		ProviderName:      cfg.Provider.Name,
		Provider:          provider,
		Generates:         cfg.Generates,
		ExtractValidators: cfg.Extraction != nil && cfg.Extraction.SDKv2Validators,
	}
}

func (s *SDKv2) Extract() (*model.Provider, error) {
	if s.Provider == nil {
		return nil, errors.New("provider is nil")
	}

	result := model.NewProvider(s.ProviderName)

	// Gather provider-level attributes
	if s.Generates(model.EntityKindProvider) {
		result.Configuration = s.attributes(s.Provider.Schema, nil)
	}

	// For SDKv2, the only items to gather are resources and data sources, everything else is framework-based
	if s.Generates(model.EntityKindResource) {
		for entityName, resource := range s.Provider.ResourcesMap {
			result.Resources[entityName] = s.entity(model.EntityKindResource, entityName, resource)
		}
	}

	if s.Generates(model.EntityKindDataSource) {
		for entityName, dataSource := range s.Provider.DataSourcesMap {
			result.DataSources[entityName] = s.entity(model.EntityKindDataSource, entityName, dataSource)
		}
	}

	return result, nil
}

func (s *SDKv2) entity(kind model.EntityKind, name string, resource *schema.Resource) *model.Entity {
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
		Attributes:  s.attributes(resourceSchema(resource), nil),
	}

	// SDKv2 adds an implicit `id` to resources and data sources that do not define one, ensure presence
	if kind == model.EntityKindResource || kind == model.EntityKindDataSource {
		s.ensureID(entity.Attributes, kind)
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

func (s *SDKv2) attributes(fields map[string]*schema.Schema, parent []string) *model.Attributes {
	attributes := model.NewAttributes(len(fields))
	for name, field := range fields {
		if a := s.attribute(name, field, parent); a != nil {
			attributes.Items = append(attributes.Items, a)
		}
	}

	attributes.Sort()
	return attributes
}

func (s *SDKv2) ensureID(attributes *model.Attributes, kind model.EntityKind) {
	for _, attribute := range attributes.Items {
		if attribute.Name == "id" { // TODO: const
			return
		}
	}

	attributes.Items = append(attributes.Items, &model.Attribute{
		Kind:        model.NodeKindAttribute,
		Name:        "id", // TODO :const
		Path:        []string{"id"},
		Type:        model.TypeName(s.typ(schema.TypeString)),
		Description: "The ID of the " + kind.Title(),
		Computed:    true,
	})

	attributes.Sort()
}

func resourceSchema(resource *schema.Resource) map[string]*schema.Schema {
	if resource.SchemaFunc != nil {
		return resource.SchemaFunc()
	}

	return resource.Schema
}

func (s *SDKv2) attribute(name string, field *schema.Schema, parent []string) *model.Attribute {
	if field == nil {
		return nil
	}

	attr := &model.Attribute{
		Kind:          model.NodeKindAttribute,
		SDKv2:         true,
		Name:          name,
		Path:          append(append([]string{}, parent...), name),
		Type:          s.typ(field.Type),
		Description:   field.Description,
		Required:      field.Required,
		Optional:      field.Optional,
		Computed:      field.Computed,
		Sensitive:     field.Sensitive,
		WriteOnly:     field.WriteOnly,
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
	// if field.DefaultFunc != nil {
	//	attr.Default = TODO
	//}

	if s.ExtractValidators {
		attr.PossibleValues = extractConstraints(field.ValidateFunc, field.ValidateDiagFunc, field.Type)
	}

	switch elem := field.Elem.(type) {
	case nil:
		// SDKv2 assumes string elements for maps without an explicit Elem.
		if field.Type == schema.TypeMap {
			attr.Type = stringutils.ToTitle(s.nesting(field.Type)) + " of " + s.typ(schema.TypeString) + "s"
		}
	case *schema.Resource:
		// SDKv2 auto mode treats nested Resource types as blocks unless they are computed-only
		if field.ConfigMode == schema.SchemaConfigModeBlock || (field.ConfigMode != schema.SchemaConfigModeAttr && (!field.Computed || field.Optional)) {
			attr.Kind = model.NodeKindBlock
		}

		attr.Nested = s.attributes(resourceSchema(elem), attr.Path)
		attr.NestingMode = s.nesting(field.Type)

		switch attr.Kind {
		case model.NodeKindAttribute:
			attr.Type = stringutils.ToTitle(attr.NestingMode) + " of Objects" // TODO: constant/func?
		case model.NodeKindBlock:
			attr.Type = "Block" // TODO: constant
		}
	case *schema.Schema:
		// Arguably this should use some kind of pluralize func but appending "s" works for now, revisit if anything changes
		attr.Type = stringutils.ToTitle(s.nesting(field.Type)) + " of " + s.typ(elem.Type) + "s"
		if s.ExtractValidators {
			constraints := extractConstraints(elem.ValidateFunc, elem.ValidateDiagFunc, elem.Type)
			for i := range constraints {
				constraints[i].Element = true
			}
			attr.PossibleValues = append(attr.PossibleValues, constraints...)
		}
	case schema.ValueType:
		attr.Type = stringutils.ToTitle(s.nesting(field.Type)) + " of " + s.typ(elem) + "s"
	}
	attr.Type = model.TypeName(attr.Type)

	return attr
}

func (s *SDKv2) typ(valueType schema.ValueType) string {
	switch valueType {
	case schema.TypeBool:
		return model.TypeBoolean
	case schema.TypeInt:
		return model.TypeInteger
	case schema.TypeFloat:
		return model.TypeFloat
	case schema.TypeString:
		return model.TypeString
	case schema.TypeList:
		return model.TypeList
	case schema.TypeSet:
		return model.TypeSet
	case schema.TypeMap:
		return model.TypeMap
	default:
		// SDKv2 does not have Dynamic types so this should never be hit
		return model.TypeDynamic
	}
}

func (s *SDKv2) nesting(valueType schema.ValueType) string {
	switch valueType {
	case schema.TypeList:
		return model.TypeList
	case schema.TypeSet:
		return model.TypeSet
	case schema.TypeMap:
		return model.TypeMap
	default:
		return "single"
	}
}
