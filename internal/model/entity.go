package model

// TODO: better name?
// Entity represents a Terraform Provider element (child?), e.g. `resource`/`datasource`/`list resource`/`action`/etc but also the top-level `provider` as a whole

type Entity struct {
	Kind              EntityKind
	Name              string
	Description       string
	Subcategory       string
	Attributes        *Attributes
	Timeouts          []Timeout
	TimeoutsAttribute string
	Import            *Import
}
