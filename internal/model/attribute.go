package model

// Attribute represents a single attribute/argument for an EntityKind
//
//nolint:govet // Field ordering is intentional for readability, performance benefit of reordering negligible
type Attribute struct {
	Kind NodeKind
	Name string

	// SDKv2 marks attributes whose effective nested block limits follow SDKv2 rules.
	SDKv2 bool

	// TypeOnly marks attributes that only specify a type.
	TypeOnly bool

	// Path is the absolute path to the attribute
	// When nested, this will be a slice of len > 1 containing all steps to get to this attribute
	// otherwise, this is a slice of a single element containing the attribute name
	Path []string

	// Type is a simplified string representation of the SDKv2 or Framework type for this attribute
	Type string

	// Description is the description of the attribute as defined in schema by the `Description` field
	Description string

	// Required, Optional, Computed, Sensitive, WriteOnly are booleans indicating different schema constraints about the attribute
	Required  bool
	Optional  bool
	Computed  bool
	Sensitive bool
	WriteOnly bool

	// Deprecated is the deprecation message as defined in schema by the `Deprecated` field
	Deprecated string

	// Default represents a default defined in schema, if the default is constant, its value is stored here in string format
	Default *Default

	// PossibleValues is a slice of Constraint structs of all accepted values as defined by schema helper functions such as `StringInSlice`, `IntBetween`, etc. (SDKv2 only)
	// population of these values is opt-in and best-effort based on select known functions.
	PossibleValues []Constraint

	// Constraints is populated for Framework providers based on validator descriptions
	Constraints []string

	// ConflictsWith is a slice of strings containing absolute paths to conflicting attributes (SDKv2 only)
	ConflictsWith []string

	// ExactlyOneOf is a slice of strings containing absolute paths to attributes of which only one may be defined (SDKv2 only)
	ExactlyOneOf []string

	// AtLeastOneOf is a slice of strings containing absolute paths to attributes of which at least one must be defined (SDKv2 only)
	AtLeastOneOf []string

	// RequiredWith is a slice of strings containing absolute paths to attributes that must be defined alongside this attribute (SDKv2 only)
	RequiredWith []string

	// ForceNew indicates whether updating this attribute forces Terraform to replace the resource
	ForceNew bool

	NestingMode string

	// MinItems and MaxItems indicate the minimum and maximum number of allowed items for attributes with nested elements (primitive or object)
	// (SDKv2 only) - TODO: determine this for Framework?
	MinItems int
	MaxItems int

	// Nested contains all nested attributes for the parent attribute if the nested element is an object
	Nested *Attributes

	// The remaining items apply only to functions

	// Return indicates whether this attribute is a return value
	Return bool

	// AllowNull indicates whether this attribute allows null values
	AllowNull bool

	// AllowUnknown indicates whether this attribute allows unknown values
	AllowUnknown bool
}
