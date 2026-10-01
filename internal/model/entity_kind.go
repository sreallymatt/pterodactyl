package model

// EntityKind - TODO: Consider adding a `String` method
type EntityKind string

const (
	EntityKindProvider          EntityKind = "provider"
	EntityKindResource          EntityKind = "resource"
	EntityKindDataSource        EntityKind = "data-source"
	EntityKindEphemeralResource EntityKind = "ephemeral-resource"
	EntityKindListResource      EntityKind = "list-resource"
	EntityKindAction            EntityKind = "action"
	EntityKindFunction          EntityKind = "function"
	EntityKindStateStore        EntityKind = "state-store" // TODO: this needs implementing, placeholder
)

// NestedEntityKinds returns a slice of all possible child elements of a provider
var NestedEntityKinds = []EntityKind{
	EntityKindResource,
	EntityKindDataSource,
	EntityKindEphemeralResource,
	EntityKindListResource,
	EntityKindAction,
	EntityKindFunction,
	// EntityKindStateStore,
}

// Title - TODO: could be replaced with a Title template func of some sort
func (e EntityKind) Title() string {
	switch e {
	case EntityKindProvider:
		return "Provider"
	case EntityKindResource:
		return "Resource"
	case EntityKindDataSource:
		return "Data Source"
	case EntityKindEphemeralResource:
		return "Ephemeral Resource"
	case EntityKindListResource:
		return "List Resource"
	case EntityKindAction:
		return "Action"
	case EntityKindFunction:
		return "Function"
	case EntityKindStateStore:
		return "State Store"
	default:
		return "Unknown"
	}
}
